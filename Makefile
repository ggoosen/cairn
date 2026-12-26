# Cairn build convention: FTS5 requires the sqlite_fts5 build tag on
# mattn/go-sqlite3 (see CLAUDE.md library table). ALWAYS build/test via
# these targets or pass -tags sqlite_fts5 manually.
GOTAGS := -tags sqlite_fts5
# Tests additionally enable `cairn_testhooks`, which compiles in the
# volume-status fault injector used by the TESTING.md encryption rows.
# `build` deliberately omits it: a RELEASE binary must have no way to be
# told "this volume is encrypted" by its environment.
GOTESTTAGS := -tags sqlite_fts5,cairn_testhooks

# D1: `cairn_novec` compiles sqlite-vec OUT, so the brute-force fallback that
# rulings §7 requires is exercised on a binary where the extension genuinely
# does not exist — not merely switched off. It is a TEST configuration, never
# a release one; `build` and `deploy` do not use it.
GONOVECTAGS := -tags sqlite_fts5,cairn_testhooks,cairn_novec

# D13: a release artifact must be able to name the tag it was released under.
# `cairn --version` otherwise derives everything from Go build info, which
# knows the commit but has never heard of the tag — so a downloaded binary
# could not say which release it was. Set CAIRN_VERSION and the tag is linked
# in; leave it unset (every development build, every test build) and the
# binary reports commit + dirty state and claims no tag at all.
#
#   make build CAIRN_VERSION=v0.3.0
#
# GOLDFLAGS is exported so the D13 test can link a stamped binary using the
# SAME string this file produces, rather than a copy of it that can drift.
CAIRN_VERSION ?=
ifneq ($(strip $(CAIRN_VERSION)),)
GOLDFLAGS := -ldflags=-X=main.releaseVersion=$(CAIRN_VERSION)
endif

.PHONY: build test test-short test-race test-novec vet verify all install deploy fuzz eval eval-vet eval-test killtest print-ldflags

all: vet test build

# FIX-G4: install the built binary. macOS AMFI KILLS a code-signed binary that
# is overwritten in place (cost the operator a debugging cycle), so we REMOVE
# then copy — never `cp` over a running/installed binary.
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
install: build
	@mkdir -p "$(BINDIR)" 2>/dev/null || { echo "ERROR: cannot create $(BINDIR) — retry with sudo (sudo make install) or install non-root (make install PREFIX=$$HOME/.local)"; exit 1; }
	@rm -f "$(BINDIR)/cairn" 2>/dev/null || { echo "ERROR: cannot remove old $(BINDIR)/cairn — retry with sudo (sudo make install) or non-root (make install PREFIX=$$HOME/.local)"; exit 1; }
	@cp bin/cairn "$(BINDIR)/cairn" 2>/dev/null || { echo "ERROR: cannot write $(BINDIR)/cairn — retry with sudo (sudo make install) or non-root (make install PREFIX=$$HOME/.local)"; exit 1; }
	@echo "installed cairn -> $(BINDIR)/cairn (remove-before-copy; AMFI-safe)"
	@# FIX-H7: end the stale-binary saga — a daemon running the OLD binary keeps
	@# running stale code until restarted. Detect and instruct (safer than auto-
	@# killing a daemon that may be mid-sync; launchd KeepAlive would also race).
	@# CAIRN_INSTALL_QUIET suppresses this when `make deploy` will restart it next.
	@if [ -z "$$CAIRN_INSTALL_QUIET" ] && pgrep -f "cairn daemon" >/dev/null 2>&1; then \
	  echo "NOTE: a cairn daemon is RUNNING the OLD binary — it will keep running stale code until you restart it:"; \
	  echo "      cairn daemon --install     # launchd/systemd: reloads + restarts with the new binary"; \
	  echo "      (hand-run daemon: pkill -f 'cairn daemon', then start the new one)"; \
	  echo "      until you restart, 'cairn --version' and 'cairn daemon' will warn about the mismatch."; \
	else \
	  echo "next: cairn daemon --install   # launchd (macOS) / systemd --user (Linux) — restarts + supervises"; \
	fi

# One-shot deploy for a new/updated machine: build + install to the USER prefix
# (~/.local, no sudo) + run the setup wizard (mesh, daemon service, MCP clients).
# Because `cairn setup` registers the launchd/systemd service at THIS binary path,
# deploying to ~/.local keeps everything user-owned — no /usr/local, no root.
# Override the location with `make deploy DEPLOY_PREFIX=/somewhere`.
DEPLOY_PREFIX ?= $(HOME)/.local
deploy: build
	@CAIRN_INSTALL_QUIET=1 $(MAKE) --no-print-directory install PREFIX="$(DEPLOY_PREFIX)"
	@echo "== cairn setup (mesh + daemon service + MCP clients) =="
	@# `cairn setup` prints its OWN PATH note — correct, conditional, and only
	@# when $(DEPLOY_PREFIX)/bin is actually missing from PATH. (An earlier echo
	@# here was unconditional AND expanded $$PATH into the suggestion — removed.)
	@"$(DEPLOY_PREFIX)/bin/cairn" setup

# FIX-F4: the plain (untagged) build must FAIL AT COMPILE TIME with an
# instructive error; the tagged suite must be green.
verify:
	@echo "== verifying the untagged build fails with the instructive guard =="
	@ERR=$$(mktemp); 	if go build ./... 2>"$$ERR"; then 		echo "FAIL: plain 'go build ./...' unexpectedly succeeded"; rm -f "$$ERR"; exit 1; 	elif grep -q "sqlite_fts5" "$$ERR"; then 		echo "OK: untagged build fails with the instructive message"; rm -f "$$ERR"; 	else 		echo "FAIL: untagged build failed WITHOUT the instructive message:"; cat "$$ERR"; rm -f "$$ERR"; exit 1; 	fi
	@echo "== running the tagged suite =="
	$(MAKE) vet test
	@echo "== running the suite with sqlite-vec compiled OUT (D1 fallback) =="
	$(MAKE) test-novec

build:
	go build $(GOTAGS) ./...
	go build $(GOTAGS) $(GOLDFLAGS) -o bin/cairn ./cmd/cairn

# The exact linker flags `build` would use for a given CAIRN_VERSION. The D13
# test reads this instead of hard-coding the flag, so a rename of the stamped
# symbol cannot leave the test passing against a string nothing else uses.
print-ldflags:
	@printf '%s' '$(GOLDFLAGS)'

test:
	go test $(GOTESTTAGS) ./...

test-short:
	go test $(GOTESTTAGS) -short ./...

# D1: the same suite with the vector extension absent. The daemon must start
# and serve from brute force on a machine that has no sqlite-vec, so that
# configuration is part of the green bar rather than a claim.
test-novec:
	go test $(GONOVECTAGS) ./...

# The embedder, enricher goroutine, IPC connections and sync sweeps share a
# daemon: the race detector is part of the green bar, not an extra.
test-race:
	go test $(GOTESTTAGS) -race ./...

# Short smoke of each fuzz target (CI runs this; leave -fuzztime higher for
# a real session: FUZZTIME=10m make fuzz).
FUZZTIME ?= 30s
fuzz:
	go test $(GOTESTTAGS) -run '^$$' -fuzz FuzzCanonicalRoundTrip -fuzztime $(FUZZTIME) ./internal/event/
	go test $(GOTESTTAGS) -run '^$$' -fuzz FuzzDecodeFrame -fuzztime $(FUZZTIME) ./internal/log/

vet:
	go vet $(GOTESTTAGS) ./...

# The evaluation harness (build/BUILD-PLAN.md §3) is a SEPARATE module, so the
# main targets above do not see it — `./...` does not cross a module
# boundary. Its own targets live here, and are deliberately NOT wired into
# `test`, `vet` or `verify`: the main suite gates every commit and its
# properties (offline, deterministic, free) must not be diluted by a harness
# that will eventually be networked and stochastic. `make eval` runs the
# harness's self-tests, which today are all still offline and free.
eval: eval-vet eval-test

# Cairn against grep and flat notes over one corpus, in one command. Prints no
# number until the operator has signed the criteria it bears on: see "The kill
# test" in eval/README.md. SPLIT and OUT are optional.
#
#   make killtest CORPUS=eval/corpora/<dir>
killtest:
	@test -n "$(CORPUS)" || { echo "usage: make killtest CORPUS=<corpus dir> [SPLIT=dev|holdout|all] [OUT=<dir>]" >&2; exit 2; }
	cd eval && go run ./cmd/cairn-eval killtest -corpus "$(abspath $(CORPUS))" $(if $(SPLIT),-split "$(SPLIT)") $(if $(OUT),-out "$(abspath $(OUT))")

eval-vet:
	cd eval && go vet ./...

eval-test:
	cd eval && go test ./...
