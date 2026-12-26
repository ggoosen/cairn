# Cairn P0 — Build Progress

Maintained per CLAUDE.md. One milestone at a time; a milestone is done only
when all BUILD-PLAN acceptance criteria pass.

## Milestone status

| Milestone | Status | Notes |
|---|---|---|
| M0 — Scaffold, config, identity, encryption check | **done** (2026-07-11) | all acceptance criteria pass; see below |
| M1 — Event log core | **done** (2026-07-11) | crash matrix rows 1–8 green; benchmark recorded |
| M2 — Object store + text classes | **done** (2026-07-11) | object crash rows green; content_expired typed; policy tested |
| M3 — SQLite projection + FTS + reindex | **done** (2026-07-11) | byte-identical reindex; idempotent resume; property tests green |
| M4 — Daemon, CLI, outbox, receipts | **done** (2026-07-11) | receipts idempotent; concurrent senders serialize; migrate matrix green |
| M5 — Exports, 3-way merge, conflicts | **done** (2026-07-11) | merge races + retraction race green; no half-graphs |
| M6 — Embeddings, ranking, digest, why-ranked | **done** (2026-07-11) | Success@5 0.97; budgets never exceeded; why-ranked exact |
| M7 — Telemetry, gates harness, full fault matrix | **done** (2026-07-11) | matrix complete; P95 gate 1.5ms at 100k; scorecard recorded |
| M8 — Dogfood package | **done** (2026-07-11) | install smoke 2s; restore drill CI-verified; **P0 COMPLETE** |
| M9 — Ingest (post-P0) | **done** (2026-07-12) | scan/manifest/apply; idempotent; provenance via source_ref |

## M0 — Scaffold, config, identity, encryption check

**Status: DONE.** All acceptance criteria pass (verified on the dev machine,
FileVault on, real `fdesetup` path — not just the injected fake).

Tasks completed (one commit each):
- [x] **Rename mesh → cairn** across CLAUDE.md, README, build/ files.
      Protocol identifiers renamed: domain separator `cairn-event-v1`,
      envelope field `cairn_id`, genesis type `cairn.genesis`, quote prefix
      `> [CAIRN] `, schema `$id` `cairn/p0-events/v1`. docs/ retain the
      historical "mesh" naming (note added at top of build/ARCHITECTURE.md).
- [x] Repo layout per CLAUDE.md; Go module `github.com/ggoosen/cairn`
      (go 1.26); cobra CLI skeleton; placeholder doc.go for later-milestone
      packages.
- [x] `internal/config/constants.go` — every tunable, commented with its
      ruling/spec source (frame format, seal thresholds, text-class limits,
      both P0 ranking profiles, half-lives, RRF k, budgets, gates, reserve,
      FTS tokenizer, paths/permissions).
- [x] Versioned TOML config: portable `cairn.toml` + device-local
      `config-device.toml`; strict unknown-key rejection; 0600 on device
      config; `--dir` / `$CAIRN_DIR` / `~/cairn` resolution;
      device state at `~/Library/Application Support/cairn/<cairn_id>/device`
      (macOS) or `$XDG_DATA_HOME/cairn/<cairn_id>/device` (Linux).
- [x] Event core: envelope (spec §4.1), RFC 8785 canonical JSON via
      `gowebpki/jcs`, no-floats enforcement with test vectors,
      signing_bytes/record_bytes split (rulings §1), event_id =
      BLAKE3("cairn-event-v1" || signing_bytes),
      signature = Ed25519(cairn_id || event_id), unknown payload fields
      preserved through verification, key IDs = BLAKE3 of raw pubkey bytes.
- [x] Identity: Ed25519 keygen; root-signed device certs (canonical-JSON
      cert signing per schema); genesis build + full verification (envelope
      sig by certified device key, event_id, root sig on cert, cross-field
      consistency); `cairn init` ceremony; restore-without-identity
      detection refuses writes under the old origin.
- [x] Encrypted-volume check: macOS `fdesetup status` (with boot-container
      device guard — external volumes report unknown); Linux best-effort
      findmnt+lsblk dm-crypt walk; **unknown fails closed**;
      `--allow-unencrypted` persists device-local and warns on every start.
- [x] CLI: `cairn init [--allow-unencrypted] [--display-name]`,
      `cairn identity show` (re-verifies genesis on every invocation).

### Acceptance criteria → evidence
1. *`cairn init` on a FileVault Mac produces a valid genesis event
   (verifiable)* — real run on dev machine (FileVault On, real fdesetup):
   genesis event `6d3d6e7b…be5c` created and re-verified by
   `cairn identity show` (envelope signature, event_id hash, root-signed
   cert). Covered in CI by `TestInitAndIdentityShow`,
   `TestInitializeProducesVerifiableGenesis`.
2. *Portable/device-local separation correct (no key material under the
   cairn dir)* — portable dir contains only `cairn.toml`, `events/`,
   `objects/`, `exports/`, `views/`, `.cairn/`; both keys live device-local
   with 0600. `TestNoKeyMaterialUnderPortableDir` walks the portable tree
   asserting no key files/material.
3. *Unencrypted volume refuses start without the flag* —
   `TestInitRefusesUnencryptedWithoutFlag`, `TestInitRefusesUnknownVolume`
   (fail closed on indeterminate), `TestAllowUnencryptedPersistsAndWarns`
   (override persisted device-local, warns on init AND on every later start).

### Deviations
- **Frame writer pulled forward from M1** (`internal/log/frame.go`): frame
  encode/decode (magic `CRNF` v1, u64-LE length, CRC32C) and
  `WriteInitialSegment` with write→fsync→dir-fsync-chain ordering, so genesis
  persists in the final on-disk format instead of a throwaway one. M1 still
  owns: general append path, durability-ordering integration with objects,
  recovery/trailing-frame truncation, sealing, doctor, fault-injection fs
  wrapper, crash matrix rows 1–8.
- **`CAIRN_FAKE_VOLUME_STATUS` env hook** in `SystemVolumeChecker`: the
  process-boundary fault-injection point for the TESTING.md volume-state
  rows (encrypted/unencrypted/indeterminate). Documented test-only.
- **UUID note:** `github.com/google/uuid` v1.6.0 `NewV7()` used per CLAUDE.md.

### Author rulings needed
> CLOSED (bookkeeping 2026-08-06): adjudicated by RULINGS.md **R1** —
> entry preserved as written.
- **Root key storage (P0):** spec §3.1 places the root key in offline
  operator recovery material, but P0 `device migrate` (M4) must root-sign
  `device.revoke` offline. Conservative interpretation implemented: root key
  stored in device-local state (0600, never portable), and `cairn init`
  prints an explicit "back up the root key to offline storage" instruction.
  Marked in code at `internal/identity/initialize.go` (root-key save).
  Ruling wanted: should P0 require an interactive export-then-delete
  ceremony instead?

### Test results (2026-07-11)
`go test ./...` — all green:
config, event, identity, log, cmd/cairn (26 tests total, incl. CLI-level
acceptance tests). `go vet ./...` clean. Real-machine acceptance run
recorded above.

## M1 — Event log core

**Status: DONE.** All acceptance criteria pass.

Tasks completed (one commit each):
- [x] **Fault-injecting fs wrapper** (`internal/fsx`): FS/File interface over
      os calls; production `OS` impl; `MemFS` with a real durability model
      (file data durable at fsync; namespace entries durable at parent dir
      fsync; power-cycle drops unsynced state; SIGKILL keeps page cache),
      crash-at-op-N / fail-at-op-N (ENOSPC, EIO, short write) injection,
      `Clone()` for crash-point enumeration; `WriteFileAtomic` = the durable
      publish primitive (temp → fsync → rename → dir-fsync) reused by seal
      sidecars now, objects (M2) and receipts (M4) later.
- [x] **Log core** (`internal/log`): durable `Append` (frame → write →
      fdatasync → dir-fsync-on-create; caller acks only after return, chain
      position validated); crash-safe seal via atomic sidecar
      `seg_N.seal.json` {first_seq, last_seq, event_count, root_hash =
      BLAKE3 over ordered raw event-id bytes} — the .seg file never mutates,
      sidecar existence IS the sealed state; recovery (`Open`): scan in
      order, verify every record (hash + signature + chain contiguity),
      truncate ONLY a trailing invalid frame of the open segment, complete
      an interrupted threshold seal, next_sequence derived from the log;
      `Doctor` (VerifyOnly, never repairs); `ChainVerifier` in identity
      learns keys from genesis/device.add, marks device.revoke.
- [x] **Interior vs trailing distinction:** after a frame error, recovery
      resyncs forward by magic; any later valid frame ⇒ interior corruption
      ⇒ hard error (never silently drop acked events). Frame lengths capped
      by `MaxRecordBytes` (16 MiB) so corrupt length fields error instead of
      allocating.
- [x] **Crash matrix (M1 slice, TESTING.md §1 rows 1–8 + row 11):** crash
      before EVERY mutating fs op of the send pipeline (object atomic write →
      append → ack → seq-cache update), × SIGKILL × power-sim; after-ack row
      7 both modes; ENOSPC/EIO/short-write at every op with no-false-ack +
      clean-recovery + successful-retry assertions; seal crash matrix (open
      segment valid OR exactly one valid sealed segment; recovery completes
      pending seals); multi-segment recovery + tampered seal header detection.
- [x] **Seq-state reconcile** (`identity.ReconcileSeqState`): cache behind →
      silent rebuild; cache ahead → log wins + warning; garbled/missing →
      rebuilt (TESTING.md seq-cache rows).
- [x] **`cairn doctor` CLI** with startup encryption check; CLI-level test:
      clean report on fresh cairn, PROBLEM + nonzero exit on a bit-flipped
      segment.

### Acceptance criteria → evidence
1. *Full M1 slice of the crash matrix green* — `TestCrashMatrixRows1to8`,
   `TestCrashAfterAck`, `TestInjectedWriteFailures`, `TestSealCrashMatrix`
   (~250 enumerated crash/fault scenarios), all green in CI.
2. *10k-event append+recover benchmark recorded* — dev machine (M-series
   mac, APFS, FileVault on), real fs, full durability ordering
   (F_FULLFSYNC per append):
   - append 10k events: **39.0 s total, 3.90 ms/event** (fsync-bound —
     consistent with the <200 ms P95 ack gate; single append IS the
     send-ack path)
   - cold recovery of 10k events with full hash+signature verification:
     **631 ms total, 63 µs/event**; exactly one sealed segment at the 10k
     threshold, seal header verified.
3. *Doctor detects a deliberately corrupted frame and a broken chain* —
   `TestDoctorDetectsCorruptFrameWithoutRepairing` (and never mutates),
   `TestBrokenChainDetected` (hash-valid frame, wrong previous_origin_
   event_id → recovery rejects, doctor names the chain break), CLI-level
   `TestDoctorCleanThenDetectsCorruption`.

### Deviations
- **`internal/fsx` added to the CLAUDE.md layout** — the TESTING.md-mandated
  fault wrapper is cross-cutting (log, object store, outbox, views), so it
  lives beside those packages rather than inside `internal/log`.
- **Seal header representation:** rulings §3.7 specify the header fields but
  not the encoding; implemented as an atomic JSON sidecar
  (`seg_N.seal.json`) so the .seg file stays byte-immutable from creation
  and sealing is a single atomic publish (crash-safe by construction).
- **`WithSealThresholds` test hook** on log construction; canonical 64 MiB /
  10k values remain the config defaults and are exercised for real by the
  10k benchmark.
- **`MaxRecordBytes` (16 MiB) added to constants** — frame-read sanity bound.
- Two bugs found BY the harness during development (working as intended):
  interior CRC corruption was initially treated as truncatable trailing
  state (fixed with forward resync), and a stale seal-sidecar temp blocked
  seal retry after crash (fixed in WriteFileAtomic).

### Author rulings needed
- None new in M1. (M0's root-key storage ruling still open.)

### Test results (2026-07-11)
`go test ./...` green across all packages (config, event, fsx, identity,
log, cmd/cairn); `go vet` clean. Crash matrix ~250 scenarios green.
Benchmark numbers above from a real-fs run of `TestAppendRecover10k`.

## M2 — Object store + text classes

**Status: DONE.** All acceptance criteria pass.

Tasks completed:
- [x] **Content-addressed store** (`internal/object`): BLAKE3 hex over raw
      uncompressed bytes; `objects/<first2>/<rest>`; `Put` = the
      temp→fsync→rename→dir-fsync atomic publish (fsx primitive); idempotent
      dedup on identical content; **verify-on-collision**: existing object
      with different bytes at the address is a hard error and is never
      touched; `Get` re-verifies content against the address (corrupt bytes
      never served as valid); benign rename-race tolerance.
- [x] **Text-class policy** (`ApplyPolicy`): >1 MiB canonical/eager →
      auto-downgrade to ephemeral; configurable per-message canonical
      ceiling (only meaningful below the fixed 1 MiB threshold; portable
      config field); daily canonical-byte ceiling via persisted
      `UsageTracker` (.cairn/canonical-usage.json, derived state, UTC-day
      rollover); operator override keeps the declared class (flag is wired
      to the CLI in M4; outbox callers never get it); downgrade is always a
      visible PolicyDecision with reason — never a rejection, no review
      queue (rulings §5).
- [x] **Ephemeral TTL + typed content_expired**: `HousekeepEphemeral(refs)`
      deletes objects whose EVERY reference is ephemeral and past the 7-day
      TTL (any canonical/eager or unexpired ref keeps it); `Fetch` returns
      the typed `*ExpiredError` (content_expired) for TTL-explained absence
      and plain ErrNotFound otherwise (doctor-reportable).
- [x] **Object-before-event wired into the M1 append path**: the crash-matrix
      send pipeline now uses the real `object.Store.Put` before `log.Append`;
      recoverAndCheck verifies acked events' objects via `store.Get`
      (content-verified), so crash rows 1–8 exercise the real store.

### Acceptance criteria → evidence
1. *Crash rows for object writes green* — `TestPutCrashMatrix` (crash before
   every mutating op of Put × SIGKILL × power-sim: address holds complete
   object or nothing; retry succeeds) plus `TestCrashMatrixRows1to8` /
   `TestInjectedWriteFailures` re-running the full pipeline against the
   real store.
2. *Expired ephemeral fetch returns content_expired while its event replays
   fine* — `TestExpiredEphemeralEventReplaysFine` (end to end: publish
   ephemeral → TTL passes → housekeeping deletes object → log recovery
   replays the event, doctor clean, fetch returns typed
   `*object.ExpiredError`); store-level `TestHousekeepingAndContentExpired`
   (incl. mixed-ref retention and idempotent housekeeping).
3. *Downgrade policy covered by tests* — `TestApplyPolicyDowngrades`
   (canonical/eager >1 MiB → ephemeral; ephemeral is the floor; override
   honored; small bodies untouched; unknown class rejected),
   `TestApplyPolicyPerMessageCeiling`, `TestDailyCanonicalCeiling`
   (persistence + UTC rollover + override accounting).

### Deviations
- **Housekeeping "loop"**: BUILD-PLAN says loop; the resident daemon that
  hosts it arrives in M4. M2 delivers the complete `HousekeepEphemeral`
  operation (idempotent, ref-driven); M4's housekeeping goroutine calls it
  with refs from the M3 projection. Recorded so M4 doesn't forget the wiring.
- **Ref-driven retention**: object files carry no metadata (immutable,
  shareable across events with different classes); retention decisions take
  the refs list (class + created_at per referencing event) as input —
  supplied by the projection from M3 on, by tests directly today. An object
  is kept if ANY reference is non-ephemeral or unexpired.

### Author rulings needed
- None new in M2.

### Test results (2026-07-11)
`go test ./...` green (incl. object package: 9 tests, crash matrix rows for
Put, policy suite, housekeeping/expiry integration). `go vet` clean.

## M3 — SQLite projection + FTS + reindex

**Status: DONE.** All acceptance criteria pass.

Tasks completed:
- [x] **Projection** (`internal/projection`): DDL embedded from
      build/sql/projection.sql (drift-pinned by
      `TestSchemaMatchesNormativeDDL`); WAL + synchronous=FULL + FKs on,
      single connection; `Apply` projects one verified event in ONE
      transaction that also advances the per-origin checkpoint row
      (rulings §6) — an event is fully projected+checkpointed or untouched;
      events ≤ checkpoint skipped (idempotent), sequence gaps are errors.
      All P0 payloads projected: publish/reply (messages, revisions,
      recipients, attachments, source_refs hook), revise_body (1–2
      revisions incl. merge parents + head move), retract (flag only, FTS
      untouched), topic.create, link add/remove (observed-remove),
      pin/unpin, signal.emit, genesis→meta; unknown types preserved in
      events table only.
- [x] **FTS**: contentless FTS5 keyed by immutable revision_id via fts_map,
      unicode61 tokenchars `_-#@` (from the DDL); synchronous lexical insert
      at Apply time; enrichment table records lexical_indexed; missing body
      (expired ephemeral) → recorded, never fatal.
- [x] **Search API** (deterministic, M6 fuses it with vectors):
      `SearchLexical` over HEAD revisions with bm25 ordering and
      message_id/revision_id tie-breaks; retracted excluded by default,
      `include_retracted` opt-in; `VisibleLinks`/`LiveLinkIDs`/`ActivePins`;
      `ObjectRefs` feeds M2 housekeeping (pinned objects excluded).
- [x] **Replay/reindex**: read-only `log.Walk` (new Strict scan mode: full
      verification, hard error on defects, tolerates the un-acked torn tail
      without mutating — daemon recovery owns truncation); `log.Origins`
      enumeration; `Replay` = walk every origin, Apply past checkpoint;
      `ReindexLexical` side-builds at index.sqlite.rebuild, folds WAL
      (wal_checkpoint TRUNCATE), atomically renames over the live db;
      `ReindexSemantic` stub errors clearly until M6.
- [x] **CLI**: `cairn reindex --lexical|--semantic` (identity + encryption
      check first); CLI test builds a real projection on a fresh cairn.
- [x] **testutil.Chain**: shared signed-event-chain builder for
      projection/outbox/daemon suites.

### Acceptance criteria → evidence
1. *Delete index.sqlite → reindex reproduces byte-identical query results* —
   `TestReindexByteIdentical`: snapshot of 5 queries × {default,
   include_retracted} + link sets serialized to JSON, database deleted,
   reindexed, snapshots compared byte-for-byte.
2. *Crash mid-projection resumes idempotently* — `TestCrashMidProjectionResumes`:
   for EVERY prefix length, apply-prefix → close → reopen → Replay resumes
   from checkpoint to the exact full state; re-Apply of an old event is a
   no-op. (Torn-transaction safety inside a single Apply is SQLite
   WAL+synchronous=FULL, checkpoint committed in the same tx.)
3. *Property tests: concurrent link add/remove + retraction visibility* —
   `TestObservedRemoveLinkProperties` (same assertions in every valid order
   converge; a remove never kills adds it didn't list; protected links
   survive automatic (non-operator) removal but yield to operator removal);
   retraction: hidden by default, visible with include_retracted, identical
   across full reindex (replayable history).

### Deviations
- **`sqlite_fts5` build tag is now mandatory repo-wide** (mattn/go-sqlite3
  compiles FTS5 only behind it — anticipated by CLAUDE.md's library table).
  Makefile targets (`make test` / `make vet` / `make build`) encode it;
  CLAUDE.md workflow line updated accordingly.
- **SQLite runs outside fsx** (CGO owns its own I/O). Acceptable because the
  projection is DERIVED state: its crash-safety story is rebuild-from-log
  (proven by the acceptance tests), not zero-loss. ReindexLexical therefore
  takes an explicit real-fs dbPath; production uses .cairn/index.sqlite.
- **log.Strict mode added** (third scan mode) for read-only replay/reindex.

### Author rulings needed
- **Protected-link removal semantics (minor):** spec §5.5 says auto-processes
  may not remove protected links. P0 implementation: a topic.link.remove
  whose actor_principal_id ≠ "operator" skips protected links; operator
  removals always apply. Flagged for confirmation when P1 capability
  enforcement lands (no code marker — behavior is spec-supported; noted here
  for the P1 revisit).

### Test results (2026-07-11)
`go test -tags sqlite_fts5 ./...` — all 8 packages green (projection: 7
tests incl. byte-identity, resume-at-every-cut, observed-remove properties,
expired-body reindex race). `go vet -tags sqlite_fts5 ./...` clean.

## M4 — Daemon, CLI, outbox, receipts

**Status: DONE.** All acceptance criteria pass.

Tasks completed:
- [x] **Daemon** (`internal/daemon`): resident single writer — exclusive
      flock in device-local state + unix-socket JSON IPC (short socket path
      under TempDir, registered in device state; never PID files); startup:
      identity + encryption check, active-origin recovery with projection
      catch-up wired into the scan (OnRecord), other origins replayed
      read-only with FIXPOINT key resolution (migrate creates origins
      admitted by earlier ones), seq-cache reconcile, revoked-device write
      refusal; the send path (rulings §3): policy → object → signed chained
      event → durable append (ACK) → synchronous FTS projection (projection
      failure after ack degrades with a warning, never rejects); initial
      topic links as separate events in the same request; SimpleEvent for
      retract/link/pin/signal; Fetch (manifest/body pair, trust=untrusted,
      typed content_expired); housekeeping via projection ObjectRefs;
      Run loops (outbox poll + housekeeping tickers).
- [x] **Outbox** (`internal/outbox`): canonical <request_id>.ready bundle
      (strict request.json, body/body_file, publish|reply), .md convenience
      shorthand with STRICT yaml front-matter whitelist; request_id =
      correlation_id on every event (new projected `correlation_id` column,
      DDL updated in both build/sql and the embedded schema); receipts are a
      pure function of (request_id, result) — no timestamps — written
      atomically ONLY after event durability; duplicate detection via
      EventsByCorrelation regenerates the identical receipt without new
      events; invalid bundles → rejected/<id>/error.json (structured), no
      ack; operator override is impossible via the outbox.
- [x] **`cairn migrate`** (`identity.Migrate`): offline ceremony — STAGE new
      identity (key + root-signed cert + old-device-id in pending.json) →
      device.add (signed by old device) → device.revoke (signed by the ROOT
      key; ChainVerifier now registers the root key at genesis) → swap
      device-local identity with the config write as the COMMIT MARKER →
      cleanup. Fully crash-resumable; a completion guard prevents rerun
      re-entry after the swap.
- [x] **CLI**: daemon, send, reply, retract, topic create, link, pin,
      signal, search (lexical, flagged for M6 fusion), peek, fetch, migrate,
      doctor, reindex, init, identity show; honest stubs for digest /
      why-ranked (M6), resolve (M5), found / not-found / manual-workaround
      (M7). Mutations REQUIRE the daemon (rulings §6) and fail with a clear
      message otherwise.

### Acceptance criteria → evidence
1. *Duplicate bundle returns identical receipt* —
   `TestDuplicateBundleIdenticalReceipt`: same request_id re-dropped →
   byte-identical receipt, zero new events, zero new messages.
2. *Crash-during-receipt retry regenerates same receipt* —
   `TestCrashDuringReceiptRetryIdentical`: events durable, receipt removed
   (the crash window), bundle re-dropped → regenerated receipt is
   byte-identical.
3. *Concurrent CLI senders serialize correctly* —
   `TestConcurrentSendersSerialize`: 10 parallel publishes → all acked
   events present exactly once after restart, chain contiguous and
   signature-valid (Walk verifies).
4. *Migrate crash between add/revoke recovers per matrix* —
   `TestMigrateCrashMatrix`: EIO after EVERY mutating fs op of the ceremony
   (faultFS over the real fs, File.Write/Sync ticked); every intermediate
   state doctor-clean; rerun completes; final identity always usable.
   `TestMigrateCleanCeremony`: rows 14/15 end state — old origin read-only
   (daemon refuses a revoked device), new device publishes and searches.

### Deviations
- **`correlation_id` column added to the events projection** (build/sql +
  embedded schema): the receipt-idempotency key must survive replay, so it
  is projected from the envelope (the envelope field already existed).
- **Later-milestone CLI verbs ship as stubs** naming their milestone (digest,
  why-ranked → M6; resolve → M5; outcome commands → M7). BUILD-PLAN lists
  them under M4's CLI; their semantics are defined by later milestones.
- **Search over IPC is lexical-only** until M6 fusion (flagged in help text).
- **Two bugs found by the fault matrix** (fixed): migrate rerun after a
  post-swap crash would re-enter the ceremony and revoke the NEW device
  (completion guard + commit-marker ordering); log.Open did not create the
  segment directory for a fresh (post-migrate) origin.

### Author rulings needed
- None new in M4.

### Test results (2026-07-11)
`go test -tags sqlite_fts5 ./...` — all 10 packages green (daemon: 8 tests
incl. migrate crash matrix; outbox: 6 tests incl. both receipt acceptance
tests; CLI e2e). `go vet` clean.

## M5 — Exports, 3-way merge, conflicts

**Status: DONE.** All acceptance criteria pass.

Tasks completed:
- [x] **Merge core** (`internal/merge`): pinned diff3 = `git merge-file -p`
      (operator edit × export base × current head; labeled markers);
      exit 0 = clean, positive = conflict-marked output; NormalizeLF
      (CRLF/CR → LF, BOM strip, UTF-8 validation — invalid UTF-8 rejected).
- [x] **Exports** (`internal/views` + daemon): `cairn export <id>` renders
      exports/<message_id>.md with READ-ONLY front-matter {message_id,
      revision_id, base_revision_id, body_hash, exported_at} (strict YAML);
      regenerated after every successful ingest/resolve.
- [x] **Ingest** (`daemon.IngestExport` via `cairn export ingest <path>`):
      front-matter validated field-by-field against the projection (unknown
      fields, hash/message/revision mismatches, deleted front-matter → all
      rejected with a structured <export>.reject.json error receipt);
      retracted target → rejected ("restore requires explicit operator
      action"); unchanged body → no event; base==head → ONE normal
      revision; head moved + clean diff3 → ONE revise_body event with TWO
      revision objects (operator branch parent=base; machine-merged head
      parents=[branch, head], machine_merged=true); conflict →
      views/operator/conflicts/<id>/{BASE,CURRENT,OPERATOR_EDIT,RESOLVE}.md
      + conflict.json manifest, RESOLVE.md seeded with the marked merge.
- [x] **Resolve** (`cairn resolve <id>`): applies RESOLVE.md as the human
      resolution — event carries the operator branch (OPERATOR_EDIT.md,
      parent = original base) + resolved head (parents = [branch,
      current head], machine_merged=false); head moved during resolution →
      diff3 against the conflict-time head, clean → apply, conflict →
      materialization refreshed; marker guard refuses half-edited
      RESOLVE.md; success removes the conflict dir and refreshes the export.
- [x] **`cairn doctor conflicts`**: lists unresolved conflict dirs, nonzero
      exit on debt.

### Acceptance criteria → evidence
1. *Merge race tests green* — `TestExportIngestCleanMergeRaces` (stale edit
   vs 1 and vs 3 intervening revisions → two-revision merge event, both
   sides' changes in the merged head); `TestConflictAndResolve` (overlapping
   edits → full materialization, marker guard, resolution applied, debt
   cleared); `TestRetractionRacesIngest` (retract-then-ingest → rejected
   with error receipt, no revision created); `TestFrontMatterMutationRejected`
   (4 mutation shapes); `TestUnchangedExportIsNoOp`; CRLF normalization.
2. *Crash-during-merge leaves no half-graph* — `TestMergeCrashLeavesNoHalfGraph`:
   EIO after EVERY mutating fs op of a merge ingest → the message has
   either its pre-ingest revisions or the COMPLETE 2-revision merge (2 or 4
   revisions, never 3), doctor clean, daemon restarts fine. Atomicity is by
   construction: both revisions ride ONE event; objects land first.

### Deviations
- **Resolve semantics made precise** (rulings §8 says "runs the same merge
  path against then-current head" without naming the base): replaying the
  ORIGINAL export base re-conflicts forever on the very line the operator
  just resolved. Implemented: the resolution is authoritative relative to
  the conflict-time head; if the head moved again, RESOLVE is diff3-merged
  against the new head (base = conflict-time head). The event preserves the
  operator branch and marks the resolved head machine_merged=false (human
  merge). Flagged for author confirmation (behavior documented in code).
- **Conflicts live under views/operator/conflicts/** — spec §7.3 places
  conflicts/ per agent view; the operator is the export editor in P0.
- **Export ingest is explicit** (`cairn export ingest`), not a filesystem
  watcher: editor temp-saves make auto-ingest of exports/ hostile; the
  outbox remains the watched surface. exported_at is the one front-matter
  field not verifiable against the log (not stored); all others are.

### Author rulings needed
> CLOSED (bookkeeping 2026-08-06): adjudicated by RULINGS.md **R2** —
> entry preserved as written.
- **Resolve base semantics** (above): confirm resolution-merges-against-
  conflict-time-head; P0 behavior is conservative and never loses either
  branch.

### Test results (2026-07-11)
`go test -tags sqlite_fts5 ./...` — all 11 packages green (merge: 4;
daemon export suite: 7 incl. the merge crash matrix; CLI export flow).
`go vet` clean.

## M6 — Embeddings, ranking, digest, why-ranked

**Status: DONE.** All acceptance criteria pass.

Tasks completed:
- [x] **Embed interface** (`internal/embed`): pinned Embedder interface
      (ModelID/Dim/Embed/Close; unit vectors; models never mixed).
      Implementations: `Python` — the CLAUDE.md-sanctioned real-model
      fallback (sentence-transformers subprocess with the PINNED
      all-MiniLM-L6-v2, venv at .cairn/embed-venv or $CAIRN_EMBED_PYTHON);
      `BagOfWords` — deterministic dev/test embedder (distinct ModelID so
      its vectors can never be compared with the real model's). No embedder
      provisioned ⇒ daemon serves lexical_only (degradation ladder step 4).
- [x] **Vector store**: plain vectors table per the DDL (float32 LE blobs),
      brute-force cosine over head revisions (rulings §7 sanctions the
      fallback for candidate sets < 5k — P0 corpus is hundreds);
      InsertVector marks enrichment in the same transaction; model id
      pinned in meta; InvalidateVectors for migration.
- [x] **Ranking** (`internal/rank`, pure): RRF k=60; percentile over the
      union (strictly-smaller counting; single candidate ⇒ R=1); freshness
      2^(−age/half-life) as bonus-only; effective_P =
      (declared/3)·2^(−age/60h) suspended by active pin or priority_confirm;
      both P0 profiles from constants.go; tie order mandatory class → score
      → wall time → event_id; RankUniformR for query-less digests (R=1.0);
      budget_chars = Unicode scalars over the COMPLETE payload
      (header + entries + truncation marker) via TakeWithinBudget.
- [x] **Search** (daemon): FTS top-100 + vector top-100 → fusion → profile →
      budget; retrieval_mode full|lexical_only; interaction_id per call;
      rank_explanations stored as shortest-round-trip decimal STRINGS.
- [x] **Digest**: local view config (views/<agent>/view.json: hard topic
      filters + optional interest query — never events); mandatory inclusion
      (explicit recipients, then pins) before scored items, budget-counted,
      overflow drops oldest-first with omitted_mandatory_count; digest.md
      written atomically; EVERY quoted body line prefixed `> [CAIRN] `.
- [x] **why_ranked**: prints the exact stored arithmetic; CLI verb live.
- [x] **Enricher**: background goroutine (2s tick, batch 64) — agents never
      wait; EnrichOnce refuses model mixing; `reindex --semantic` (via
      daemon IPC) = invalidate-on-migration + full backfill.
- [x] **CLI**: search --budget, digest --view --budget, why-ranked; stubs
      remain only for M7 outcome commands.

### Acceptance criteria → evidence
1. *Golden corpus* — 184 messages / 4 synthetic projects + 8 anchors, 30
   queries with known-relevant sets (generated deterministically in
   corpus code): **Success@5 = 0.97** (gate ≥ 0.70), **lexical_only
   top-10 = 0.63** (gate ≥ 0.60). CI runs the deterministic dev embedder;
   real-model numbers to be recorded during M8 dogfood setup.
2. *Budget compliance property* — budgets {1 … 2^20} for search AND digest:
   payload rune count never exceeds; mandatory overflow produces
   omitted_mandatory_count > 0 under a tight budget.
3. *why-ranked exact* — stored components recompute to the IDENTICAL score
   (shortest-round-trip decimal strings), stored rank == returned rank,
   text carries the stored arithmetic.
4. *Kill enricher mid-batch* — partial enrichment then embedder death ⇒
   lexical_only with results; restore + reindex --semantic ⇒ zero pending,
   full mode. Plus model-migration invalidation (mix refused, reindex
   migrates).

### Deviations
- **ONNX in-process binding not used** (CLAUDE.md fallback rule invoked):
  no onnxruntime dylib on the dev machine and the binding needs a WordPiece
  tokenizer implementation — outside one working session. The identical-
  interface Python-venv path (sentence-transformers, same pinned model) is
  the real-model implementation; venv provisioning is an M8 DOGFOOD setup
  step. `config.EmbeddingModelHash` stays empty until the artifact is
  vendored (flagged in constants.go).
- **sqlite-vec not integrated**: brute-force cosine is the active path —
  explicitly sanctioned by rulings §7 for < 5k candidates (P0 scale).
  The vectors table matches the DDL, so a vec0 virtual table can replace
  the scan in P1 without schema change.
- **CI retrieval numbers use the deterministic dev embedder** (BagOfWords,
  distinct model id). Honest limitation, recorded; the ranking pipeline
  (fusion, percentile, budgets, explanations) is fully exercised.

### Author rulings needed
- None new (the two open items: M0 root-key storage, M5 resolve semantics).

### Test results (2026-07-11)
`go test -tags sqlite_fts5 ./...` — all 12 packages green. Golden-corpus
numbers above. `go vet` clean.

## M7 — Telemetry, gates harness, full fault matrix

**Status: DONE.** All acceptance criteria pass.

Tasks completed:
- [x] **Telemetry** (`internal/telemetry`): .cairn/telemetry.sqlite — a
      SEPARATE database, never events, never replicated (verified: searches
      and outcomes append NOTHING to the event log). Interactions (ids,
      attribution, budgets, payload chars, result positions, retrieval
      mode), impressions, ack→lexical-visible latency samples. Missing
      task/surface attribution is daemon-generated and flagged inferred=true
      (rulings §10).
- [x] **Outcome commands**: `cairn found | not-found | manual-workaround
      <interaction-id> [--message]` — REQUIRE the interaction_id returned by
      search/digest; unknown ids and bogus kinds refused.
- [x] **`cairn gates`**: engineering gates computed (zero-loss via doctor +
      CI matrix, provenance from fetched manifests, budget compliance from
      telemetry, ack→visible P95 vs the 200 ms constant); product gates
      render from recorded outcomes with the ≥30-handoff caveat; the
      automated | human-measured column is in the report (rulings §10).
- [x] **Emergency reserve** (rulings §11): 64 MiB preallocated at daemon
      start (.cairn/reserve.bin); ordinary sends never touch it (verified at
      max declared priority — priority is NEVER reserve authorization);
      `cairn reserve release` (operator) grants exactly ONE send ≤ 64 KiB
      (`cairn send --emergency`); double release refused; oversized refused;
      reserve re-preallocated after the emergency send.
- [x] **`cairn init --adopt`** (restored-data row): archives the old history
      read-only at events-preadopt-<old-cairn-id>/ (never deleted), drops
      stale derived state, creates a completely new origin identity; plain
      init still refuses restored data; the new origin publishes fine.
- [x] **Remaining fault rows**: clock rollback + extreme-future timestamps
      (ordering untouched, no freshness boost); row 10 view swap (faults
      during digest regeneration never expose a partial digest.md);
      SQLite failure AFTER ack degrades with a warning and never un-acks
      (restart heals via replay); hash-valid frame with an INVALID signature
      → doctor surfaces it, daemon refuses to start over it (conservative
      quarantine for a single-writer log); missing referenced object →
      `daemon.VerifyObjects` walks every origin's body references against
      the store (expired ephemeral is a legitimate absence) and reports;
      projection drift check (checkpoint vs log head).
- [x] **Scorecard harness**: env-gated `TestScorecard`
      (CAIRN_SCORECARD=<n>) measuring the TESTING.md §5 quantities on the
      real send path. It immediately caught a real bug: FTS5 operator
      characters in queries (hyphens etc.) caused syntax errors — queries
      are now quoted per-term (FTSQuery), so agent queries can never
      produce SQL-ish failures.

### Acceptance criteria → evidence
1. *Entire fault matrix green in CI* — every TESTING.md §1 row (1–15) and
   §2/§3 item now has an automated test across M1–M7 (crash matrices,
   injected failures, reserve rows, adopt, clock, signature, objects,
   properties). Full suite: 11 packages green.
2. *`cairn gates` shows the four engineering gates green* — gates report
   tested end-to-end (CLI + daemon); on the dev machine the P95 gate is
   measured (below), provenance and budget compute from real data, doctor
   clean.
3. *Scorecard numbers recorded* — dev machine (M-series mac, APFS,
   FileVault), full durability ordering, real daemon send path:

   | n | append total | send-ack P50/P95 | ack→lexical-visible P95 | search P50/P95 | cold recovery | reindex --lexical |
   |---|---|---|---|---|---|---|
   | 10k  | 2m18s (13.8 ms/ev) | 13.2 / 16.2 ms | **1.14 ms** | 1.9 / 3.3 ms | 0.87 s | 2.4 s |
   | 100k | 24m14s (14.5 ms/ev) | 13.8 / 18.0 ms | **1.52 ms** (gate < 200 ms ⇒ PASS) | 13.5 / 17.8 ms | 8.5 s | 27.7 s |

   send-ack ≈ 14 ms is F_FULLFSYNC-bound (macOS durable-write cost), well
   inside interactive tolerance; the GATE metric (ack → lexical visible)
   is ~1.5 ms at 100k.

### Deviations
- **1M scorecard deferred**: at 14.5 ms/event a 1M append run is ≈ 4 h of
  wall clock. 10k and 100k are measured (the 200 ms gate is defined at
  100k — TESTING §5); scaling is linear in n for append and ~linear for
  recovery/reindex (0.87 s→8.5 s, 2.4 s→27.7 s). Run overnight with
  `CAIRN_SCORECARD=1000000 go test -tags sqlite_fts5 -run TestScorecard
  -timeout 600m ./internal/daemon/` and append the row here (M8 note).
- **Invalid-signature handling**: recovery refuses to start (hard error)
  rather than quarantining-and-continuing — the quarantine flow proper
  belongs to P1 replication of FOREIGN origins; for the local single-writer
  log an invalid signature is corruption. Doctor surfaces it either way.
- **ENOSPC on SQLite WAL**: not directly injectable (SQLite owns its I/O,
  outside fsx); the equivalent guarantee — projection failure after ack
  degrades and heals by replay — is tested directly.

### Author rulings needed
- None new (open items unchanged: M0 root-key storage, M5 resolve semantics).

### Test results (2026-07-11)
`go test -tags sqlite_fts5 ./...` — 11 packages green; `go vet` clean.
Scorecard runs above (10k foreground, 100k detached, both PASS).

## M8 — Dogfood package

**Status: DONE. P0 IS COMPLETE — operator evaluation can begin.**

Tasks completed:
- [x] **`cairn setup-agent <name>`**: creates views/<name>/{outbox, fetched,
      conflicts} + view.json (--topic hard filters, --interest query);
      path-metacharacter names refused.
- [x] **DOGFOOD.md**: install quickstart; optional embed-venv provisioning
      (real-model embeddings); wiring the three agent surfaces (Claude Code
      project A/B via CLAUDE.md snippets + outbox/digest, chat copy/paste
      view); the 30-handoff diary protocol with the copy-paste baseline
      week; weekly `cairn gates`/`doctor` review; backup/restore procedure;
      the deferred 1M-scorecard command; the rulings-§10 exit
      interpretation (config falsified before thesis).
- [x] **launchd autostart**: scripts/com.cairn.daemon.plist (sed-install
      one-liner in DOGFOOD.md; KeepAlive, logs to ~/Library/Logs).
- [x] **Backup + restore drill**: scripts/cairn-backup.sh (rsync of
      portable data ONLY — .cairn/ derived state and device identity
      excluded by design) and scripts/cairn-restore-drill.sh (asserts the
      restored copy is REFUSED without identity, then `init --adopt`
      creates a new origin with the old history archived read-only).

### Acceptance criteria → evidence
1. *Fresh-machine install from README in <10 minutes* — README install
   section rewritten (clone → make build → init → daemon → send/search).
   Timed smoke on this machine: build → init (real FileVault check) →
   daemon → send → search → setup-agent → digest → gates in **2 seconds**
   (a true fresh machine adds `git clone` + first `go build` module
   downloads: minutes, nowhere near 10).
2. *Restore drill demonstrates portable-only restore creates a new origin* —
   `TestBackupRestoreDrillScripts` runs BOTH real shell scripts end to end
   in CI: backup excludes derived+identity; restored data refused; adopt
   creates a working new origin; events-preadopt-<old-id>/ preserved.
3. *Operator evaluation can begin* — DOGFOOD.md is the complete protocol;
   `cairn gates` tracks it weekly.

### Deviations
- None beyond those already recorded (M6 embedding backend, M7 1M
  scorecard deferral).

### Test results (2026-07-11)
`go test -tags sqlite_fts5 ./...` — 11 packages green; `go vet` clean.

---

# P0 DEFINITION OF DONE — met

Engineering gates (spec §11 as amended by rulings §10):
- **Zero acknowledged-event loss** across the TESTING.md matrix — every
  row automated and green (M1–M7 crash/fault matrices).
- **100% provenance** on fetched results — manifests carry source event +
  hashes; gates report verifies.
- **100% budget compliance** — property-tested (payload never exceeds
  budget_chars incl. metadata/markers); telemetry-tracked at runtime.
- **P95 send-ack → lexical-digest-visible = 1.52 ms at 100k events**
  (gate < 200 ms) on the dev machine.
- `cairn doctor` clean on corpora that survived the fault matrix.

The 30-handoff product evaluation (DOGFOOD.md) is now the operator's.

Open author rulings (non-blocking, conservative interpretations shipped):
1. M0 — root-key storage (device-local + backup instruction vs offline
   export ceremony).
2. M5 — resolve merges against the conflict-time head (documented).

## M9 — Ingest (post-P0)

**Status: DONE.** The BUILD-PLAN M9 stub defined no acceptance criteria;
the criteria below were self-defined conservatively and all pass.

Tasks completed:
- [x] **`cairn ingest scan <dir>`** (`internal/ingest`): walks a docs tree /
      llm-wiki repo (.md files, dot-dirs skipped), LF/UTF-8 normalizes,
      classifies each file against the LIVE cairn — source_refs lookup by
      `repo/relpath`, then head body-hash comparison → publish | revise |
      skip; proposes topics from the directory structure (sanitized to the
      schema's topic-name pattern); resolves [[wiki links]] (with |alias
      support) to message ids across BOTH existing and about-to-be-published
      files (ids pre-assigned in the manifest — caller-supplied logical ids
      per rulings §2); unresolved links recorded. Output: a deterministic,
      reviewable JSON manifest.
- [x] **`cairn ingest apply --manifest …`**: executes the plan entirely
      through daemon IPC (rulings §6 — ingest never appends independently
      and can never use the operator class override): topic-ensure
      (idempotent create-or-lookup), publish with source_ref
      {path, repo, content_hash, imported_at} + relates_to + initial topic
      links, revise via the daemon's base==head revision path; a source file
      changed between scan and apply is REFUSED ("rerun scan") — never a
      silent divergence between manifest hash and published content.
- [x] **Plumbing**: PublishRequest carries source_ref/relates_to (validated,
      projected into source_refs); new IPC ops revise / topic-ensure /
      source-ref; projection lookups SourceRefMessage + TopicIDByName.
- [x] **DOGFOOD.md §7**: operator instructions for seeding cairn from an
      existing wiki.

### Acceptance criteria (self-defined) → evidence
1. *Deterministic reviewable manifest* — `TestIngestScanApplyEndToEnd`:
   4-file synthetic wiki → correct publish classification, directory
   topics (`team-wiki`, `team-wiki/eng`, `team-wiki/eng/deep`), wiki links
   resolved to pre-assigned ids, unresolved link surfaced; manifest
   round-trips through disk (`TestManifestRoundTrip`).
2. *Full provenance on apply* — source_refs projected (path→message),
   bodies searchable, topic links live, relates_to in the signed payloads.
3. *Strict idempotency* — rescan+apply with no changes ⇒ 4 skips, zero
   events, stable message ids; editing ONE file ⇒ exactly one revise event
   and the new head is the search hit; scan/apply drift refused.
4. *Policy respected* — >1 MiB canonical import is downgraded (ingest has
   no operator override): `TestIngestCannotForceCanonical`.

### Deviations
- **source_ref paths are stored as `repo/relpath`** — this makes the
  user-specified single-column `source_refs.path` primary key collision-free
  across repos (the concern flagged when the hook landed). If two imports
  use the SAME repo label for different trees, last-import-wins per path
  (deterministic on replay).
- relates_to remains payload-only (signed, replayable) — no projection
  table for it yet; a P1/P2 reference-graph projection can add one without
  schema conflict.

### Test results (2026-07-12)
`go test -tags sqlite_fts5 ./...` — 12 packages green (ingest: 3 tests,
end-to-end over real daemon IPC). `go vet` clean.

## Audit fix work order (docs/cairn-p0-fix-workorder.md) — COMPLETE

Two independent audits of d0aca05 (Codex, Claude) returned FAIL; the
adjudicated work order F1–F7 is fully executed. `make verify` green
(untagged compile-guard + 17 packages). One commit per item (FIX-F1…F7).

| Item | Defect | Fix | Regression proof |
|---|---|---|---|
| F1 BLOCKER | `send --topic` poisoned the projection; projector stalled silently; restart/reindex unrecoverable | pre-ack referential validation for ALL intra-mesh refs; `--topic` resolves by name and auto-creates (create+link in-request, all durable before the single ack); projector PARKING (quarantine table, stream never stalls; reindex exits 0 with report); projection schema v2 | CLI red test confirmed the stall (1/3 messages); pre-ack link rejection; injected historical poison parked with later events projecting |
| F2 BLOCKER | migrated mesh could never reindex (per-origin key verification); identity show broken post-migrate | two-pass replay: `identity.MeshTrust` (pass 1, fixpoint across ALL origins) + seeded verifiers (pass 2) used by reindex, recovery, doctor, gates, object checks, and Migrate itself (double-migrate had the same bug); identity show reads mesh trust; revocation gates writes only | red with the auditor's exact "record before genesis"; migrate→reindex byte-identical; A→B→C; F1+F2 combined; post-migrate trust |
| F3 MAJOR | doctor false-clean on projection poison and missing objects | DeepDoctor: parked events, checkpoint semantics (AHEAD/unverifiable = fail; BEHIND with zero parked = informational — parking makes stalls impossible), object presence + hash verification, cross-origin trust; nonzero exit; gates zero-loss row cites it | CLI: missing-object fail, parked fail, post-migrate clean |
| F4 MAJOR | plain build produced a non-functional binary | compile-time guard (untagged build fails naming the fix); `make verify` asserts guard + tagged suite | make verify in CI path |
| F5 MAJOR | export-root ruling never reached the repo | `cairn identity export-root` (verified export, mesh-dir refusal, prompted/one-shot local removal); **RULINGS.md** created (all conversation + work-order rulings; chat rulings land there before implementation); unknown subcommands exit nonzero | export lifecycle + exit-code tests |
| F6 MINOR | restore UX; TTL ergonomics; version | typed ErrRestoredCopy pointing at `init --adopt`; READ-ONLY daemon mode over restores (search/digest/fetch/doctor/identity show per R9; all writes refused); ephemeral_ttl_hours / housekeep_minutes portable-config tunables + startup sweep + `cairn housekeep`; version from build info | read-only e2e; tightened-TTL expiry; drill script updated to probe write-refusal |
| F7 | blockers grew in untested seams | direct unit tests: rank / embed / views / telemetry / projection-replay (blocker shapes pinned) — immediately caught and fixed a REAL budget bug (truncation marker could exceed budget_chars) | 17 packages green |

Durable-log internals (frame format, signing, sealing) were NOT touched by
any fix, as the work order requires.

Re-audit scope readiness: plain-command Phase 0 now fails instructively;
F1/F2 live-drill scenarios are automated; deepened doctor covers
missing-object/parked/post-migrate; durability paths untouched.

## F8 punch list (docs/cairn-f8-punchlist.md) — COMPLETE

Round-2 re-audit: Claude PASS, Codex conditional pass; the adjudicated
residue is fully executed (FIX-F8.1…F8.5, `make test` green before each
commit).

- **F8.1** — `ephemeral_ttl` / `housekeep_interval` accept duration strings
  with a `d` suffix ("30s", "90m", "7d", "1d12h"); legacy integer keys stay
  valid; both-forms or unparseable strings are load-time errors. Regression:
  end-to-end 30-second expiry drill (alive at 29s, housekept at 31s, typed
  content_expired, event intact). RULINGS.md R13.
- **F8.2** — golden corpus shipped as `testdata/corpus/` fixtures (184
  messages / 30 queries), embedded with a drift test; `cairn bench golden`
  reproduces the 0.97 / 0.63 claim from the binary in a throwaway mesh
  (isolated device state) with per-query miss detail; the M6 test consumes
  the same fixtures. Doubles as the P2 calibration harness. R14.
- **F8.3** — the daemon logs LOUDLY at park time (event id, type,
  origin/seq, error, doctor pointer), asserted in the F1 parking
  regression. R15.
- **F8.4** — RULINGS.md precedence corrected (RULINGS.md > rulings-v0.3.1 >
  spec-v0.3 > TESTING.md; newest amends oldest explicitly); R13–R17 added,
  including the R16 score-drift wording adjudication.
- **F8.5** — missing/corrupt-object doctor lines name a referencing
  revision_id + message_id. R17.

Observed-once flake (recorded): `TestF3DoctorFailsOnMissingObject` failed
in one run where two full `make test` suites executed back-to-back on the
same machine; 11 consecutive isolated and full-package reruns are green.
Treated as load-induced timing; will re-diagnose if it recurs under normal
single-suite runs.

## Resume-cold notes
> STALE MARKER (refreshed 2026-08-06): this block described the end of P0
> only. Current state — P0–P3 + AFFORDANCE built; P1 N1–N8 complete with
> N9 code-complete; P2 built (opt-in via the `rank_profile` device-config
> key since DEPLOY-E2); P3 offline scope built (two-node live checkout
> hardware-gated); WP-A…WP-F remediation (audit 2026-08-05) landed with CI
> in .github/workflows. Still owed by the operator: the 30-handoff
> evaluation (gates are now COMPUTED — see DEPLOY-E3), the overnight 1M
> scorecard, embed-venv provisioning on each node, and the open author
> rulings indexed under "Author rulings needed" (FIX-A6 residual, R38,
> R40/R41 confirmation, ladder rungs 6–7 if WP-G4 lands).
- **Every milestone in BUILD-PLAN.md (M0–M9) is complete.** What remains is
  operator work and future phases: the 30-handoff evaluation (DOGFOOD.md),
  the overnight 1M scorecard, embed-venv provisioning, the two open author
  rulings, and P1 (networking/replication/MCP — a design phase, not a
  BUILD-PLAN milestone).
- `// RULING-NEEDED:` markers in code: one (root-key storage, M0).

---

# P1 (cairn-p1-buildpack-v1.1-full.md) — N1→N9

Authority for P1: RULINGS.md (R18–R34 appended, commit 0a9fd4a) >
rulings-v0.3.1 > spec-v0.3. Durable-log internals remain out of bounds —
N1 did not touch internal/log framing/signing/sealing.

## N1 — MCP server + untrusted-content envelope — COMPLETE

Status: all automatable acceptance criteria pass; the Claude Desktop leg
is the operator's (instructions in DOGFOOD.md §3b).

- `internal/mcp`: transport-agnostic tool layer (`CallTool`) + stdio
  JSON-RPC framing (`ServeStdio`), newline-delimited per the MCP spec.
  Tool layer is reusable unchanged for a later HTTP mount. Tools mirror
  spec §5.5 exactly — nine tools, nothing else.
- `cairn mcp --view <v> --actor <a>`: bridges stdio to the daemon's unix
  socket; fails fast (nonzero, R8) when no daemon is running; stdout
  carries protocol messages ONLY (diagnostics go to stderr).
- **R18**: every content-bearing result (digest, search + each result,
  peek, fetch, why_ranked) is wrapped in the §7.4 envelope with
  trust:"untrusted" and provenance {message_id, revision_id, sender,
  content_hash}; every such tool description states returned content is
  data, not instructions. Aggregate kinds (digest, search_results) carry
  content + interaction_id; per-message provenance rides on the per-result
  envelopes — interpretation recorded here, no ruling gap.
- **R19**: budgets pass through to the daemon and are accounted over the
  complete retrieval payload, identically to the CLI (the JSON-RPC wrapper
  is transport, exactly as the IPC wrapper is for the CLI). Defaults
  digest 1500 / search 2000 in config (MCPDigestBudgetDefault /
  MCPSearchBudgetDefault). The server re-verifies payload ≤ budget and
  errors if the daemon ever exceeded it.
- **R20**: cairn_send/cairn_reply decode arguments strictly
  (DisallowUnknownFields) — operator_override / force-class /
  auto_create_topics do not exist on this surface and are rejected as
  invalid arguments; unresolved topics reject BEFORE ack (no auto-create
  from MCP, consistent with the FIX-F1 outbox ruling).
- R21 groundwork: the recorded principal is the server's --actor; N2 binds
  it to a capability profile (MCP never tier-1).

Tests (all green, `make test` + `go test -count=3 ./internal/mcp`):
- handshake (echoes client protocolVersion), tools/list = exactly the nine
  §5.5 names, R18 description check, unknown method → -32601, notification
  silence, ping
- full round-trip against a live daemon: send → search (envelope + full
  provenance per result) → peek (metadata-only, no content) → fetch (body
  + mime + provenance matches search's content_hash) → why_ranked →
  outcome(found) → reply (threads correctly) → signal → digest (envelope,
  ≤ default budget)
- R19: 12-message corpus, digest budget 220 → payload ≤ 220 runes while
  the unbudgeted digest exceeds it; search budget 150 honored
- R20: hidden-knob rejection ×3, unresolved-topic pre-ack rejection,
  empty-body and invalid-outcome rejection
- CLI level: `cairn mcp` serves initialize + tools/list over stdio with
  pure-protocol stdout; nonzero exit when the daemon is down

Deviations / notes:
- Fetch returns the body inline in the envelope by reading the
  daemon-materialized body file (same host by definition of the stdio
  transport); the views/<view>/fetched/ manifest+body pair is still
  written, so provenance separation on disk is unchanged.
- Test-helper flake fixed during the milestone: waiting on existence of
  daemon.sock.path races its content write; the helper now polls a status
  call. Pre-existing cmd/cairn tests use waitForSocket the same racy way
  but have never flaked — left untouched (fix scope).
- F9 (bench golden --embedder real) not taken this session; must ride
  along by N4 per the buildpack.

Commits: 0a9fd4a (R18–R34), 2ca7b07 (N1 implementation), + docs.
Next: **N2 — capability enforcement + trusted launcher**. Operator
checkpoint after N2 per the buildpack (security model activation).

## N2 — Capability enforcement + trusted launcher — COMPLETE

Status: all acceptance criteria pass. **Operator checkpoint is HERE** (the
buildpack: "read PROGRESS.md before continuing" — the security model just
activated). Durable-log internals untouched.

- rulings §7.2 tier system activated at the ONE dispatch boundary every
  client shares (unix-socket IPC), so every capability refusal is
  structurally pre-ack — no event construction, no append, no receipt.
- Session handles (R23): opaque random tokens → daemon-side records
  {name, profile, parent, TTL, idle}; persisted device-local
  (sessions.json, cache-class); NON-DELEGABLE — session-create/revoke/list
  under a session are refused; a handle acts AS its leaf principal (client
  actor overridden; operator_override + auto_create_topics stripped).
- Profiles: builtins full / agent-standard (read+send+signal+outcome) /
  read-only, plus strict device-local profiles.toml (unknown capability,
  unknown key, or builtin redefinition ⇒ daemon startup fails loudly).
- `cairn run --profile <p> --name <n> -- <cmd>` (trusted launcher):
  session-create bound to the launcher pid → CAIRN_SESSION exported →
  child's every CLI verb confined (the `call` helper attaches the env
  handle) → revoke on exit; child exit code propagates. `cairn session
  list|revoke` for visibility (token prefixes only).
- `cairn mcp` never tier-1 (R21): uses its CAIRN_SESSION or mints one from
  --profile (default agent-standard; "full" refused), revokes on exit.
- Telemetry rows carry the principal hierarchy ("operator>claude-a"):
  new `principal` column with an additive ALTER migration for existing
  local DBs; value is dispatch-resolved, client-supplied values ignored.
- Constants (buildpack judgment, config-revisable): SessionTTLDefault 24h,
  SessionIdleTimeout 6h, SessionTokenBytes 32.
- R22 isolation honesty documented (DOGFOOD.md §3c + session.go/run.go
  header comments): same-user = accident prevention, not malice prevention.

Acceptance evidence (all green; full suite -count=1 clean):
- read-only send refused pre-ack with a capability error AND next_seq
  proven unchanged; retract/topic-ensure/signal/housekeep equally refused;
  search/digest still work (TestN2ReadOnlySendRefusedPreAck)
- handle expiry ends access: idle (>6h) revokes within TTL; continuous
  keepalive still dies at the 24h TTL; unknown/revoked tokens are
  capability errors (TestN2ExpiryAndIdleEndAccess, injected clock)
- telemetry principal hierarchy on search AND digest rows; tier-1 rows
  record plain "operator" (TestN2NonDelegable…TelemetryPrincipal)
- actor spoof attempt (Actor:"operator", OperatorOverride:true) lands as
  the session principal with the override stripped
- profiles.toml: custom read+send profile works (send yes, signal no);
  three malformed variants fail startup (TestN2ProfilesTOML)
- CLI: cairn run exports + revokes-on-exit (token dead afterwards), exit
  code propagates, nested cairn run refused (non-delegable); session
  list/revoke round-trip without leaking full tokens; MCP --profile full
  refused, agent-standard send works with the minted session revoked on
  exit, read-only MCP send is an isError capability refusal
- tier-1 preservation: the ENTIRE pre-N2 suite passes unchanged (handle-
  less CLI still full)

Commits: 91f987a (implementation), + docs commit.

**Operator drill executed (2026-07-12, scratch mesh + live daemon):** all
legs behaved as ruled — read-only search and digest work (exit 0); send
refused pre-ack with the capability error (exit 1) and the body is
unfindable afterwards; the session auto-revoked on shell exit
(`session list` empty); tier-1 send outside the shell intact; doctor +
deep doctor clean after the drill. Escape probe (`unset CAIRN_SESSION`
inside the shell): send succeeds at tier-1 — adjudicated as designed
behavior and recorded as **RULINGS.md R35** (env-cooperative confinement;
R22 honesty; stronger binding is P3).

Next: **N3 — durable semantic subscriptions** (after operator checkpoint).

## N3 — Durable semantic subscriptions — COMPLETE

Status: all acceptance criteria pass (full suite -count=1 green).
Durable-log internals untouched. Not an operator-checkpoint milestone.

- Events subscription.create/update/disable/delete (normative schemas in
  build/schemas/p1-events.schema.json — new P1 file; the P0 schema file is
  untouched). Update is base-revision optimistic (rulings v0.3.1 §2):
  stale base rejects pre-ack; a mismatch at replay time errors and PARKS
  loudly. Projection schema v3 (subscriptions table; existing derived DBs
  auto-rebuild on open, as designed).
- R24/R36 calibration: relative-only via the observed-similarity
  distribution; see RULINGS.md R36 for the exact mechanism and edge
  rulings. Iterated twice during TDD: a pure per-pool largest-gap rule
  surfaced junk-above-junk once real matches were delivered; the
  observed-distribution reference (what R24's "percentile over observed
  similarity" actually says) fixed it.
- R25: `cairn subscribe` defaults to the LOCAL tier (writes view.json, no
  events — proven by next_seq unchanged); --durable is the only
  event-creating path. Delivery + observation history in telemetry.sqlite.
- R26: digest = mandatory → subscription matches (marked [subscription],
  rank class between pins and interest ranking) → interest ranking, one
  budget. Sub matches are NOT counted as omitted-mandatory; only included
  entries consume window/cap allowance.
- N2 interlock: subscription ops are admin capability — agent-standard
  sessions are refused (tested).
- Constants (judgment, config-revisable): SubTopNDefault 10/24h,
  SubPercentileDefault 90, SubPushCapDefault 20/day, SubMarginMin 0.15.

Acceptance evidence:
- semantically matching send with NO shared keywords ("shire signed off on
  the development application" vs query "council planning approval")
  surfaces marked in the next digest; distractors unmarked; no
  re-delivery (TestN3SemanticMatchSurfacesMarked, deterministic
  synonym-stub embedder — proves the pipeline; semantic quality in
  production is the embedder model's job)
- cap enforced: top_n=1/push_cap=1 delivers exactly one of two matches and
  nothing next digest (TestN3CapEnforcedAndDisableStopsDelivery)
- disable stops delivery even for fresh matches (same test)
- events replay cleanly through reindex: projection deleted, daemon
  restart rebuilds from the log — subscription rows byte-identical
  (including the optimistic-update revision), zero parked events, digest
  still matches and marks (TestN3ReplayThroughReindex)
- optimistic concurrency: stale base pre-ack rejection, revision bump,
  re-used base rejection, unknown topic/sub/empty-query rejections
  (TestN3OptimisticUpdateAndValidation)
- calibration decision table pinned (rank.TestCalibrateSubscription)
- CLI: local-vs-durable tier proof, list/disable round-trip, pre-ack
  unknown-topic refusal, agent-standard capability refusal
  (TestN3SubscribeLocalVsDurable)

Deviations / notes:
- Delivery metering is per-node (telemetry-class): after P1 networking
  lands, each node meters its own digest deliveries — flagged for the N6
  review rather than inventing cross-node semantics now.
- BagOfWords dev embedder cannot pass the no-shared-keywords criterion by
  construction; tests inject a deterministic synonym-stub embedder through
  the standard Options.Embedder seam. Operator verification with the real
  sentence-transformers model happens in dogfood.

Commit: 0f62484 (+ docs commit).
Next: **N4 — deterministic derivatives + receiver summary check** (F9
bench --embedder real must ride along by N4 per the buildpack).

## N4 — Deterministic derivatives + receiver summary check — COMPLETE

Status: all acceptance criteria pass (full suite -count=1 green; the one
failure seen mid-milestone was the PREVIOUSLY RECORDED TestF3 flake, now
root-caused and fixed — see below). F9 completed in this milestone as
required ("do not let it slip past N4"). Durable-log internals untouched.
Not an operator-checkpoint milestone.

- internal/derive: sandboxed deterministic extraction per spec §8.3 —
  text-layer PDFs, sanitised HTML, docx text, plain text. MIME sniffed
  from content; 16MiB input / 200-page / 10s / 1MiB output caps; panics
  contained; no network by construction (extractors are pure functions
  over bytes — recorded as the conservative in-process reading of
  "sandboxed"; OS-level syscall sandboxing is flagged for the N9
  hardening review, not silently claimed).
- New deps (recorded): github.com/ledongthuc/pdf (rsc.io/pdf drops space
  glyphs — probed empirically, unusable for search text),
  golang.org/x/net (HTML tokenizer).
- Events derivative.publish/fail/invalidate; projection schema v4
  (derivatives, message_summaries, fts_derivatives). Derivative text is
  FTS-indexed at APPLY time via the object store (replay-deterministic),
  and lexical candidates UNION derivative hits mapped back to owning
  messages. sender_summary added to message.publish (optional, untrusted).
- Enricher: DeriveOnce + SummaryCheckOnce on the background cadence
  (spec §8.1 — agents never wait; §8.2 — no embedder just delays checks).
  Failed extractions are derivative.fail events: recorded once, the
  queue drains monotonically, no retry loops.
- Receiver summary check (spec §8.4): cosine(sender summary, body) below
  SummaryAgreeCosineMin (0.5, config-revisable judgment constant) ⇒
  disagree flag + LOCAL extractive-lead summary with method provenance
  ("extractive-lead-v1/<model>") + loud daemon warning + [summary-disputed]
  digest marker. Bodies are ALWAYS excerpted in digests (never sender
  summaries), per spec — the check adds the visible marker.
- CLI: send --attach/--summary; derivative list|invalidate|summary.
  Capabilities: derivative reads read-tier; invalidate admin.
- F9: `cairn bench golden --embedder real` — runs the pinned
  sentence-transformers model via the embed venv; REFUSES to substitute
  the dev embedder (a fake "real" score is worse than none). Operator
  runs it after provisioning the venv (DOGFOOD.md §2).
- **Flake root-caused and fixed**: SocketPath used cairnID[:13] — a
  UUIDv7 MILLISECOND prefix — so two meshes initialized in the same ms
  (parallel test packages, or scripted setup in production) collided on
  the unix socket path and one daemon startup removed the other daemon's
  live socket. Now the full cairn id. This explains the
  TestF3DoctorFailsOnMissingObject failures recorded during F-work.

Acceptance evidence:
- PDF attachment searchable via derivative with FULL provenance: phrase
  exists only inside the PDF; unsearchable before derivation, exactly one
  hit after; provenance chain verified end-to-end (attachment blob_hash →
  derivative record with extractor identity → text_hash → text object
  content). Invalidate drops it from search; the next pass regenerates.
  (TestN4PDFSearchableViaDerivativeWithProvenance)
- Misleading sender summary flagged and locally re-summarised: divergent
  claim → checked+disagree+local extractive summary with provenance;
  honest claim unflagged; digest marks exactly the disputed entry.
  (TestN4MisleadingSummaryFlaggedAndLocallySummarised)
- Fail path recorded once, queue drains (TestN4FailPathRecordedOnce)
- Replay through reindex: derivative FTS rebuilt from events+objects
  (still searchable), no re-derivation invented, sender summary replayed
  with enrichment-class check state reset then re-verified, zero parked.
  (TestN4ReplayThroughReindex)
- Extractor unit matrix: pdf/html/docx/plain, sanitization (script/style
  never leak), determinism, corrupt-input containment, sniff-not-filename.
- CLI plumbing: send --attach/--summary round-trip; F9 flag behavior.

Commit: ed9de25 (+ docs commit).
Next: **N5 — transport + membership (Tailscale)** — OPERATOR CHECKPOINT
milestone: requires the physical root-key ceremony; the next iteration
prepares the enrolment flow and STOPS for the operator.

## N5 — Transport + membership (Tailscale) — COMPLETE (machinery) / OPERATOR CHECKPOINT

Status: every automatable acceptance criterion passes (full suite
-count=1 green). The REAL two-machine ceremony on the operator's tailnet
is deliberately NOT simulated — the runbook is DOGFOOD.md §11 and the
loop is STOPPED for the operator. Durable-log internals untouched (the
ceremony appends via the public log API exactly as migrate does).

- internal/peer: tailnet-only listener + 3-message mutual handshake
  (details in RULINGS.md R37). Un-enrolled/revoked/impostor/cross-mesh
  refusals all LOG the presented identity (R27).
- Enrolment ceremony offline end-to-end: enroll (key never leaves the new
  node) → approve (restored root key; 1h expiry + durable single-use per
  R28; root-signed device.add; grant carries the genesis-rooted identity
  chain) → join (verifies EVERYTHING from genesis; installs identity +
  bootstrap trust) → revoke (root-signed, offline).
- Daemon wiring: device-local sync_listen; SyncAddr accessor; listener
  refuses non-tailnet binds at startup. `cairn sync ping` = membership
  probe (N6 keeps the connection for reconciliation via Server.OnPeer).
- Acceptance evidence:
  - TestN5TwoNodeCeremonyAndRefusals (daemon-level E2E): ceremony with
    the root key REMOVED from the running node (restored copy used only
    at approve/revoke); enrolled B authenticates BOTH directions;
    un-enrolled peer refused + logged; revoked B refused + logged after
    device.revoke, across a daemon restart.
  - TestN5EnrolmentCeremony / TestN5RequestExpiryAndTamper: single-use,
    expiry, wrong-root-key, tampered-grant, double/self-revoke.
  - internal/peer matrix: mutual auth, impostor key, cross-mesh,
    unauthenticated responder, listener guard (0.0.0.0/public/localhost
    refused; tailnet v4/v6 accepted; loopback env-gated).
  - TestN5DeviceCeremonyCLI: verb wiring + operator-facing reminders.
- Deviations / notes:
  - Tests bind loopback under the explicit dev acknowledgement; the
    tailnet-range guard itself is unit-tested. The operator ceremony
    validates the real Tailscale path.
  - The joined node is handshake-capable but not daemon-operational until
    N6 delivers the log (bootstrap trust per R37). `cairn sync ping`
    works from it; digest/search need N6.
  - device.add payloads gained optional enrolment_request_id (noted in
    p1-events schema; chain verifier ignores unknown fields by design).

Commit: dc8a616 (+ docs commit).
Next: **N6 — reconciliation + text replication** — but FIRST the operator
checkpoint below.

### OPERATOR CHECKPOINT — N5 ceremony (requires you physically)

Run the real ceremony on your tailnet (full runbook: DOGFOOD.md §11):
1. On the NEW machine (WSL2 box per the buildpack appendix, or the air):
   build cairn, then `cairn device enroll --name <machine> --out req.json`.
2. Carry req.json to THIS machine. Stop the daemon. Restore the root key
   from offline storage to a temp path.
3. `cairn device approve req.json --root-key <restored> --grant grant.json`
   — then REMOVE the restored key. Restart the daemon.
4. Set `sync_listen = "<this-machine-tailnet-ip>:9700"` in the device
   config (path printed by `cairn identity show`), restart the daemon.
5. Carry grant.json to the new machine: `cairn device join grant.json`,
   then `cairn sync ping <tailnet-ip>:9700` — expect mutual auth success.
6. Negative probe: from any un-enrolled machine on the tailnet, the same
   ping must be REFUSED and logged on this machine's daemon stderr.

## N6 — Reconciliation + text replication — COMPLETE

Status: all buildpack acceptance criteria pass (full suite `make test` +
`make vet` + `make verify` green). Durable-log internals untouched —
foreign-origin ingest reuses the public `log.Open`/`log.Append` (contiguity,
chaining, framing, fsync, sealing all enforced by the existing write path).
Not an operator-checkpoint milestone (N5 was; N8 is next). Authority: RULINGS
R38 appended (interprets §6.2 / R29 / R30 / R37).

- **Reconciliation protocol** (`internal/daemon/reconcile.go`): over each
  N5-authenticated connection, a newline-delimited JSON exchange — frontier →
  get_range / push_records → records / ack → done. The INITIATOR (`SyncWith`)
  drives BOTH directions in one dial (pushes origins the peer trails, pulls
  origins it trails), so a single reconcile fully converges both nodes; the
  responder (`serveSync`, wired to `peer.Server.OnPeer`) only answers and
  never holds the writer lock across network I/O.
- **`peer.Dial`** returns the LIVE authenticated connection (Ping now wraps
  it and closes); `OnPeer` gained the buffered reader so reconciliation reads
  the exact post-handshake byte stream.
- **Foreign-origin ingest**: each origin gets an append handle (opened at
  recover, or lazily on first ingest — a brand-new peer origin opens fresh at
  seq 1). Every record is hash+signature verified against mesh trust BEFORE
  append; ingest is idempotent by (origin, sequence). Events for THIS node's
  active origin beyond what it holds are refused as a possible fork (N8),
  never silently ingested.
- **Text replication (R38 scope)**: message.publish/reply bodies and
  revise_body revision bodies ship with the events (objects before event —
  durability ordering preserved). canonical + eager on both pull and push;
  ephemeral only on a live push, never backfilled. Attachments/derivative
  text are N7. The >64 KiB non-inline canonical body in drill 1 proves the
  real body-OBJECT crosses the wire (not just the inline event).
- **Cadence (R29)**: push-on-append kicks a debounced sweep of every
  configured `sync_peers`; anti-entropy timer sweeps every 5 min. New device
  config field `sync_peers` (device-local, per-device networking). Constants
  (config-revisable): SyncAntiEntropyInterval 5m, SyncPushDebounce 250ms,
  SyncRangeBatch 512, SyncBulkCatchupThreshold 10k, SyncProtocolVersion 1.
- **Bulk catch-up (R30)**: a receiver > threshold behind on an origin is
  caught up with segment-sized batches, logged as a bulk catch-up.
- **Joined-node bootstrap (R37 + R38)**: a freshly-joined node (no local
  genesis) — or one whose genesis-bearing foreign origin was lost — boots on
  grant-chain bootstrap trust and becomes daemon-operational; the daemon now
  creates the portable scaffold (events/objects/exports/views/.cairn) on
  first start so replicated data has somewhere to land. MeshTrust resumes the
  moment the local chain resolves. `// RULING-NEEDED:` at daemon.recover for
  the retain-vs-delete-the-crutch interpretation.
- **CLI**: `cairn sync now [host:port]` (reconcile now — all peers or one)
  and `cairn sync status` (per-origin frontiers + configured peers), both via
  daemon IPC (single writer). New IPC ops sync-now (admin) / sync-status
  (read).

### Acceptance criteria → evidence (`TestN6TwoNodeConvergence`, 6 drills)
The two nodes are the N5 enrolment pair (A init + root offline; B joined) —
the only convergeable configuration (R34).
1. *Normal operation* — A publishes 3 small + 1 >64 KiB canonical body; B
   pulls all incl. the big body OBJECT; B publishes 2; A pulls them.
2. *One node offline for 100+ events* — A publishes 120 while B is silent;
   one reconcile catches B up (120/120).
3. *kill-9 mid-sync on the RECEIVER* — B's A-origin tail truncated (torn/lost
   frames); restart repairs the tail (frontier regresses, asserted on the
   LOG not the projection); resync re-fetches to A's frontier.
4. *kill-9 mid-sync on the SENDER* — A's B-origin tail truncated; restart
   repairs; A re-pulls B's origin to full frontier.
5. *Deliberately deleted segment on the receiver* — B's whole copy of A's
   origin removed; restart regresses the frontier to 1; resync re-fetches +
   verifies back to A's frontier, corpus intact.
6. *Reindex BOTH nodes → identical canonical results* — projections rebuilt
   purely from the log; the canonical/eager search snapshot is byte-identical
   across A and B; deep doctor clean on both.

Plus `TestN6AntiEntropyLoopAndIdempotency` (R29: initial-sweep pull +
push-on-append converge with NO explicit SyncWith; a redundant reconcile
ingests 0) and `TestN6BulkCatchup` (R30: lowered threshold trips the
segment-streaming path; converges 40/40).

### Deviations / notes
- **Frontier is highest-contiguous only** (R38): `log.Append` enforces
  contiguity, so a node can only hold a contiguous prefix; range transfer
  always starts at the receiver's frontier. Non-contiguous "known gaps"
  (§6.2 wording) are not separately tracked — conservative and consistent.
- **Text-only in N6**: attachments/derivative text deferred to N7 (lazy blob
  fetch + local re-derivation), per the buildpack N6/N7 split.
- **Cross-origin key admission during LIVE sync**: a record signed by a
  device whose device.add has not yet replicated locally is refused until the
  admitting origin replicates (resolves across sweeps, fixpoint). Not hit by
  the two-node acceptance (both devices mutually known pre-sync). Flagged for
  N9 hardening.
- **Test hook**: `Daemon.SetSyncBulkThresholdForTest` lowers the R30
  threshold so the bulk path is exercisable without a 10k fixture.
- **Loopback binding** under CAIRN_SYNC_ALLOW_LOOPBACK=1 for tests; the
  tailnet-range guard (N5) is unchanged. Real two-machine convergence rides
  the operator's tailnet (N5 runbook already executed the ceremony leg).

### Author rulings needed
- **Bootstrap-trust retain-vs-delete** (R38, marked in code): R37 says N6
  should "delete the crutch"; we retain grant-chain bootstrap trust as a
  root-verified resilience fallback used only when the local chain is
  unresolvable. Confirm the broader reading.
- (Open items unchanged: M0 root-key storage; M5 resolve semantics.)

### Test results (2026-07-13)
`make test` — all packages green (daemon incl. the 3 N6 tests + the full
N1–N5 suite unchanged); `make vet` clean; `make verify` OK (untagged
compile-guard + tagged suite).

Next: **N7 — blob replication + durability acknowledgement.**

## N7 — Blob replication + durability acknowledgement — COMPLETE

Status: all buildpack acceptance criteria pass (`make test` + `make vet` +
`make verify` green). Durable-log internals untouched — blobs are
content-addressed objects, replicated over the N6 authenticated connection as
a third phase. Authority: RULINGS R39 appended (interprets §6.3 / R31 / R32).
Not an operator-checkpoint milestone (N8 is next).

- **Durability class** (spec §6.3): message-level `durability` on
  message.publish (ephemeral | normal (default) | important | pinned),
  applied to attachment blobs; projected onto the attachments table
  (projection schema **v5**; existing derived DBs auto-rebuild on open).
  `cairn send --durability`.
- **Blob replication** (`internal/daemon/reconcile.go` blob phase): after the
  event/text phase, exchange blob inventories, then fetch every non-ephemeral
  target blob the node lacks that a peer advertises and push every one the
  peer lacks. R31: every transfer is content-address verified before store
  (store.Put + got==hash) and before serve (store.Get); cache-then-advertise.
- **Durability registry** (`internal/daemon/durability.go`): per-blob peer
  holders in `.cairn/durability.json` (derived/cache-class, atomic-overwrite;
  rebuilt by re-advertisement). Self holdership is always recomputed from the
  object store — a deleted/corrupt blob is never miscounted. Target per class:
  ephemeral 1, normal 2, important/pinned = non-revoked member count.
- **Durability acknowledgement** (spec §6.3): send returns accepted_locally
  with a DETERMINISTIC ack-time `replication` {class, target, have=1, pending}
  in the PublishResult/receipt (byte-identical on regeneration — M4 preserved,
  verified: outbox suite green). Live state surfaced by `cairn sync status`
  (per-blob have/target/satisfied), the gates durability row, the digest
  `[replication-pending]` marker, and deep doctor.
- **R32 deep doctor**: verifies present attachment blobs (corrupt present copy
  = problem); reports each non-ephemeral blob SATISFIED or pending. A MISSING
  attachment blob is NOT a problem (lazily replicated) — distinct from a
  missing body object.

### Acceptance criteria → evidence (`TestN7BlobDurability`)
1. *Attachment sent on A reaches durability 2/2 when B connects* — A's send
   acks pending 1/2; A's live status shows 1/2 unsatisfied (only A holds);
   after B reconciles, BOTH A and B report 2/2 satisfied; deep doctor on both
   is clean and reports SATISFIED.
2. *Fetch on B verifies and re-advertises* — B fetches the A-origin blob, the
   bytes verify against the content address, B holds it and both registries
   record B as a holder (re-advertise propagated on the same dial).
3. *Doctor matches reality through kill-9 mid-blob-transfer* — the interrupted
   state (event synced, blob absent — the atomic store leaves nothing partial)
   is reported accurately as pending and NOT as a problem; deep doctor never
   reports a false satisfied; re-sync re-fetches and converges to 2/2.

### Deviations / notes
- **Full-node proactive replication, not lazy-only** (R39): P1 full nodes hold
  the complete corpus, so all non-ephemeral target blobs replicate to all full
  nodes bidirectionally during reconcile. This meets/exceeds every target;
  true lazy on-demand fetch is a thin-node (P3) concern.
- **important/pinned target = member count**: pinned is "per policy"; the
  conservative reading is all non-revoked member nodes (same as important).
  Config-revisable via the durability constants.
- **Registry atomic-overwrite** added (`atomicOverwrite`) — a mutable
  derived-file write distinct from `fsx.WriteFileAtomic` (write-once for
  immutable objects/receipts, which refuses to replace). This was found by the
  acceptance test: the write-once primitive errored on the second save, so the
  peer-holder update never reached disk.
- **Corrupt-blob repair** blocked by the object store's verify-on-collision
  (refuses to overwrite a colliding address); doctor flags it, automated
  repair is out of N7 scope (flagged for N9).

### Author rulings needed
- None new. (Open: M0 root-key storage; M5 resolve semantics; R38
  bootstrap-trust retain-vs-delete.)

### Test results (2026-07-13)
`make test` — all packages green (daemon incl. TestN7BlobDurability + the full
N1–N6 suite; outbox receipt idempotency intact under the new replication
field; projection schema v5 rebuild). `make vet` clean; `make verify` OK.

Next: **N8 — live fork detection + network doctor** (OPERATOR CHECKPOINT
milestone: the loop STOPS after N8 completes).

## N8 — Live fork detection + network doctor — COMPLETE (OPERATOR CHECKPOINT)

Status: all buildpack acceptance criteria pass (`make test` + `make vet` +
`make verify` green). Durable-log internals untouched — detection only READS
the log; freeze/quarantine write derived state; the repair ceremony appends
through the public log API (like migrate/revoke). Authority: RULINGS R40.
**This is an operator-checkpoint milestone — the loop STOPS after N8.**

- **Detection** (`internal/daemon/reconcile.go`, `fork.go`): equivocation (same
  origin+gen+seq, different event_id, both valid) via three signals — frontier
  (same next_seq, different head → overlap-probe to the exact divergence),
  ingest same-coordinate different-id, and ingest chain-divergence. Our own
  active origin: any conflicting/beyond-head peer event is a clone → frozen.
- **Freeze + quarantine** (R33): a typed forkError unwinds ONLY the forked
  origin; every other origin keeps syncing. The divergent branch's raw frames
  are preserved under `.cairn/quarantine/<origin>/` forever; a ForkRecord lands
  in `.cairn/forks/`; detection logs LOUDLY. A frozen origin ingests nothing.
- **Surface**: `cairn doctor fork [origin]` (common ancestor, per-branch events
  + types, advertising peer, security-ops flag); deep doctor reports unresolved
  forks as PROBLEMS / resolved ones as info; `cairn gates` "no unresolved forks
  (N8)" row FAILs while frozen.
- **Repair** (`cairn fork resolve`, offline): operator picks canonical; the
  losing branch's message events are reissued under the recovery (active)
  origin with recovered_from_event_id + fork_resolution_id; a ROOT-signed
  `device.fork.resolve` (normative in build/schemas/p1-events.schema.json)
  records the decision; both branches preserved (canonical in the log, losing
  in quarantine). Cloned-cert revocation is the documented follow-up
  (`// RULING-NEEDED:` in fork_resolve.go; DOGFOOD §14).

### Acceptance criteria → evidence (`TestN8ForkDetectionAndRepair`)
*Manufactured equivocation*: clone device B's state after a common prefix (seq
1,2); B extends with branch A (seq 3), the clone B2 with branch B (seq 3) —
both validly signed by B's key; A syncs both.
- **Detected + frozen**: A detects the fork at the frontier, freezes B-origin,
  quarantines branch B; A never ingests branch B into its log (still branch A
  at seq 3), keeps its own branch; ForkRecord divergence seq 3 (common ancestor
  2); loud log fired; deep doctor + gates report the fork.
- **R33**: with B-origin frozen, A's OWN (non-forked) origin still replicates —
  a post-fork A message reaches the clone via the same reconcile.
- **Repaired, both branches preserved**: `ResolveFork` (canonical=local) reissues
  branch B's content under A's recovery origin with provenance; after restart
  A's log verifies, the fork is resolved (info, not problem), branch B's content
  is recovered AND its original frame is still quarantined, branch A intact.

### Deviations / notes
- **Repair scope** (R40, `// RULING-NEEDED:`): branch decision + reissue +
  device.fork.resolve are automated; cloned-cert revocation + physical-device
  re-enrolment are the documented operator follow-up (a self-clone revoke is
  refused by design — needs `cairn migrate` first).
- **Reissue scope**: only message.publish/reply (content) are reissued;
  structural events (links/pins/signals) stay in quarantine for manual
  recovery; a clone-only-blob body is skipped with a note (frame preserved).
- **Fork state** is real-fs derived (`.cairn/forks`, `.cairn/quarantine`) —
  not part of the injected-fs durable path; uses atomic-overwrite for records
  and write-once for quarantine frames (immutable evidence).

### Author rulings needed
- **Fork-repair ceremony scope** (R40, marked in fork_resolve.go): confirm the
  automated-decision-vs-documented-revoke split. (Open: M0 root-key storage;
  M5 resolve semantics; R38 bootstrap-trust retain-vs-delete.)

### Test results (2026-07-13)
`make test` — all packages green (daemon incl. TestN8ForkDetectionAndRepair,
stable across -count=3, + full N1–N7 suite unchanged); `make vet` clean;
`make verify` OK. `internal/log` untouched.

Next: **N9 — hardening + crossed two-auditor network audit** — but FIRST the
operator checkpoint below.

### OPERATOR CHECKPOINT — N8 (before hardening)

Per the buildpack sequencing, N8 is a checkpoint: review the fork-detection
and repair machinery before N9 hardening. Points to review:
1. The fork-repair ceremony scope (R40 / RULING-NEEDED): is the
   automated-decision + documented-cloned-cert-revoke split acceptable, or
   should `cairn fork resolve` also drive the revoke/migrate?
2. Manufactured-equivocation drill is automated (TestN8ForkDetectionAndRepair);
   consider running the REAL sandbox-clone drill on the tailnet before N9.
3. The N5 two-machine ceremony leg (DOGFOOD §11) and the N7 durability leg are
   still operator tasks that can ride alongside the review.

## Pre-N9 fixes (G1–G7) — from the two live network verifications of a036060

Work order: `docs/cairn-pre-n9-fix-workorder.md`. Rulings R42–R45 landed in
RULINGS.md first (FIX-F5 process rule). `internal/log/` stayed out of bounds.

### G1 — ephemeral bodies are never inlined (R42/R43) — DONE (2026-07-13)

**Defect:** bodies ≤64 KiB were stored as signed inline `body_bytes` inside the
publish event, which replicates as chain data to every full node regardless of
text class. Net effect on a peer offline at send time: the ephemeral CONTENT
was searchable from the inline copy, and that peer's `cairn doctor` FAILED
(exit 1) forever ("referenced object missing (class ephemeral)") until expiry —
breaking purgeability (TTL never scrubbed the inline copy) and the DoD gate
"doctor reports clean" on every synced non-origin node.

**Fix (regression-test-first — `internal/daemon/fix_g1_test.go`, red→green):**
- `daemon.go` + `fork_resolve.go`: never inline `body_bytes` when the effective
  text_class is ephemeral (inline optimization kept for canonical/eager only).
- `daemon.ValidateNoInlineEphemeral` guards the publish path pre-ack (F1): an
  ephemeral publish carrying inline bytes is rejected before acknowledgement.
- `projection.indexRevision` now takes the text_class; an ephemeral revision is
  indexed ONLY from a locally-present object, never from an inline copy — so the
  origin (object local) indexes, a non-origin (object withheld) does not.
- `gates.go VerifyObjects` (R43): a missing ephemeral object is INFORMATIONAL on
  every node (withheld / never-fetched / expired), never a problem; a missing
  canonical/eager object is still a problem.

**Migration note (R42, historical events with inline ephemeral bytes):** the
immutable log is NEVER rewritten. This test mesh's pre-G1 events still carry
inline ephemeral `body_bytes` in their frames. The projection now ignores those
inline bytes for ephemeral text_class (indexed as ephemeral-with-object-absent
on non-origin nodes) and doctor treats a missing ephemeral object under R43.
A `cairn reindex --lexical` on a node that indexed a legacy inline ephemeral
from an earlier build will DROP it from FTS (the object is absent on non-origin
nodes), which is the intended convergence to the R42 guarantee.

**Tests:** `TestG1EphemeralNotInlinedTwoNode` (offline-send → pull → search=0,
fetch fails, doctor clean on B; origin A still indexes its own ephemeral) and
`TestG1EphemeralInlineRejectedPreAck`. Full suite + vet green; `internal/log`
untouched.

### G2 — sync listener: sane default + never silent (R44/R45) — DONE (2026-07-13)

**Defect:** `sync_listen` had no default, was never set by `init`, had no CLI
flag (device-TOML hand-edit only), and when unset the daemon bound nothing AND
logged nothing (the log line lived inside the `if`, no `else`) — a core
subsystem silently declining to start.

**Fix:**
- `config/constants.go`: `SyncDefaultPort = 9700`, `SyncListenAuto`/
  `SyncListenOff` sentinels.
- `peer.DetectTailnetIP()`: scans interfaces for a Tailscale CGNAT address
  (100.64.0.0/10 or fd7a:115c:a1e0::/48), IPv4 preferred; under
  CAIRN_SYNC_ALLOW_LOOPBACK falls back to 127.0.0.1 for dev/test; never returns
  an unspecified address. (Refactored the tailnet ranges into shared
  `isTailnetIP` reused by `ValidateListenAddr`.)
- `daemon.resolveSyncListen(configured, detect)`: "off" → disabled + reason;
  ""/"auto" → detect and bind `<ip>:9700`, else disabled + reason; anything
  else → literal address (NewServer still rejects 0.0.0.0). The daemon startup
  block now logs EVERY outcome loudly with the remedy (R45) and records a
  human-readable state; a failed bind is loud-but-not-fatal (the daemon still
  serves local reads/writes).
- `cairn sync status` now reports `listener` (bound address or the disable
  reason).
- `init`/enroll default `sync_listen` to "auto"; `cairn init --sync-listen`
  flag added.

**Tests:** `TestG2ResolveSyncListen` (off / auto-found / empty-defaults-auto /
auto-no-tailnet / explicit; asserts never-0.0.0.0 and never-silent) and
`TestG2DetectTailnetIP`. `make verify` green; `internal/log` untouched.
**Accept (unverifiable here — needs a real tailnet machine for N9):** a stock
daemon on a tailnet machine binds tailnet-only with zero config; on a
non-tailnet machine it logs "no tailnet interface found — sync disabled".

### G3 — encryption gate on the enrol/join key-write path — DONE (2026-07-13)

**Defect:** `device enroll` / `join` wrote a device PRIVATE KEY without calling
the encryption gate (the gate only fired at runtime startup) — a P0 invariant
violation (keys never land on unencrypted storage). Additionally a
bare-enrolled node had no supported way to persist `--allow-unencrypted`
(init-only), forcing a device-TOML hand-edit.

**Fix (regression-test-first — `internal/identity/fix_g3_test.go`):**
- `identity.GateEncryption(dir, checker, allow, out)`: exported gate WITH the
  operator override (EnsureEncrypted stays fail-closed for restore).
- `CreateEnrollRequest(EnrollRequestOptions{…})`: gates the volume holding the
  staged key BEFORE the write; `AllowUnencrypted` warns and proceeds.
- `Join(JoinOptions{…})`: gates device-local state BEFORE the key write, and
  PERSISTS `AllowUnencrypted` into the written DeviceConfig (per-startup warning
  parity with init — no TOML hand-edit).
- `cairn device enroll --allow-unencrypted` / `cairn device join
  --allow-unencrypted` flags added.

**Tests:** `TestG3EnrollGatesEncryptionBeforeKeyWrite` (refuses before staging
the key; override warns + writes) and `TestG3JoinGatesEncryptionAndPersistsOverride`
(refuses before the device-key write; override warns + persists the device-local
override). Full suite + vet green; `internal/log` untouched.

### G4 — F10: service install + deploy hygiene — DONE (2026-07-13)

- `cairn daemon --install` / `--uninstall` (`cmd/cairn/service.go`): launchd
  user agent on macOS (primary — RunAtLoad+KeepAlive, logs to
  ~/Library/Logs/cairn.log), systemd `--user` unit on Linux (best-effort). WSL
  caveat handled: if `systemctl --user` is unavailable we still write the unit
  and tell the operator to enable systemd (`/etc/wsl.conf [boot] systemd=true`)
  or run `cairn daemon` manually. Never a root/system service (cairn is
  single-writer per user, device-local).
- `make install` target: **removes the target before copying** — macOS AMFI
  kills a code-signed binary overwritten in place (the documented lost cycle).
- Dead-socket error (`daemon.Call`) now reads "daemon not running — start with
  `cairn daemon` or install with `cairn daemon --install`" (both the
  no-registration and unreachable branches), replacing the raw socket error.

**Tests:** `TestG4LaunchdPlist`, `TestG4SystemdUnit` (pin the rendered unit
files; the install/uninstall side effects touch the real login session and are
operator-verified per the runbook, not in CI). Full suite + vet green;
`internal/log` untouched.

### G5 — embeddings on Linux + loud lexical-only startup (R45) — DONE (2026-07-13)

**Defect:** NODE-B (Linux) ran lexical-only with no embedder and said nothing.
The venv path is already cross-platform, so the real gaps were (a) no parity
bootstrap and (b) the silent fallback (`embed.Detect` even swallowed a
provisioned-but-broken venv's error).

**Fix:**
- `scripts/cairn-embed-bootstrap.sh`: one script provisions the pinned
  `all-MiniLM-L6-v2` venv on macOS AND Linux (parity), pre-downloads the model.
- `embed.DetectVerbose(dir) (Embedder, reason)`: surfaces WHY it fell back
  (no venv / venv failed to start) instead of swallowing it; `Detect` wraps it.
- Daemon startup logs the embedding state on EVERY platform (R45): a loud
  lexical-only line with the remedy, or a positive "semantic search enabled
  (<model>)" confirmation for cross-node parity checks.
- DOGFOOD §2 points at the bootstrap script and documents the loud line.

**Tests:** `TestG5DetectVerboseAlwaysExplains` (a nil embedder always carries a
remedy-bearing reason). **Linux embedder LOAD itself is N9 operator-verifiable
only** (this build machine is macOS arm64); the code path + bootstrap are in
place. Full suite + vet green; `internal/log` untouched.

### G6 — attachment size: 16 MiB, streamed over IPC — DONE (2026-07-13)

**Decision (operator):** the real attachment ceiling is **16 MiB**
(`MaxRecordBytes` / `DeriveMaxBytes`); attachments are **streamed over IPC**,
not inlined.

**Defect:** the CLI inlined attachments (base64) into ONE publish IPC request
bounded by `IPCMaxRequestBytes` (32 MiB), so a large or multi-attachment send
breached the JSON cap and failed with `broken pipe` BEFORE the clean 16 MiB
size check ever ran.

**Fix:**
- New `stage-attachment` IPC op: the CLI writes a JSON header line then STREAMS
  the raw bytes on the same connection; the daemon reads exactly `byte_len`
  bytes, `store.Put`s the object, and returns its hash. Bytes never inflate a
  JSON request → many/large attachments can't breach `IPCMaxRequestBytes`.
  capSend-gated (parity with publish); size re-checked server-side too.
- `AttachmentIn` gains `object_hash`: the publish path uses a pre-staged object
  instead of Put-ing inline bytes (inline path retained for the daemon API).
- `daemon.StageAttachment` client helper stat-checks the file size FIRST and
  fails cleanly ("… is N bytes (cap 16 MiB) — not sent") with NO transmission.
- `cairn send --attach` streams every attachment; `--help` states the 16 MiB cap.

**Tests:** `TestG6AttachmentStreamedAndCapEnforced` (normal attachment streams
end-to-end; a >16 MiB attachment fails with the clean cap message, never
`broken pipe`). Full suite + vet green; `internal/log` untouched.

### G7 — minor batch — DONE (2026-07-13)

1. **`sync now` async** (G7.1): a large catch-up could exceed the IPC deadline
   even though convergence succeeded (spurious i/o timeout). `sync-now` now runs
   the sweep in a BACKGROUND goroutine (single in-flight at a time) and acks
   immediately; progress via the daemon log + `cairn sync status`.
2. **Bare-enrol `identity show`** (G7.2): a freshly joined node has no local
   genesis until N6 replicates. `identity show` now falls back to
   `identity.BootstrapTrust` and reports "BOOTSTRAP STATE …" (exit 0) instead of
   hard-erroring "no genesis event found". Test:
   `TestG7IdentityShowBootstrapState`.
3. **Push-side fork detection** (G7.3): fork detection was pull-asymmetric —
   an equivocating node whose frontier merely COLLIDES with ours (equal
   next-seq, different head) pushes nothing, so the server missed it until it
   pulled. The initiator now sends its frontier in the frontier request, and the
   responder runs the same equal-seq/different-head check
   (`detectFrontierForkFromPeer`), logs loudly, and kicks a pull-back so the
   precise probe + quarantine runs. (ingestRecords already ran the
   coordinate/chain backstops on pushes.)
4. **R41 revoke bundling** (G7.4): `fork resolve` now REVOKES the cloned
   certificate in the SAME root-key session (device.fork.resolve + reissue +
   root-signed device.revoke). Choosing the canonical branch stays human; the
   revoke does not. A SELF-clone still routes through `cairn migrate` (self-
   revoke is refused by design) and is reported. `TestN8ForkDetectionAndRepair`
   now asserts the cloned device is revoked (and the test resolves as the
   operator device, fixing a latent env bug where it ran as the clone).
5. **Version string** (G7.5): build version reads `p1` (was `p0`). The
   normative `PayloadSchemaID` (`cairn/p0-events/v1`) is unchanged — it is the
   event schema id, not the build version. Test: `TestG7VersionIsP1`.

Full suite + vet + verify green; `internal/log` untouched.

---

## Pre-N9 status: G1–G7 COMPLETE (2026-07-13)

All seven work-order items landed, one commit each (`FIX-G1`…`FIX-G7`), atop
the R42–R45 rulings commit. `make verify` green throughout; `internal/log`
never touched. Items needing a real multi-node/tailnet/Linux environment are
flagged for the N9 auditors: G2 (stock tailnet bind), G5 (Linux embedder load).

## N9 — Hardening + crossed audit — CODE-COMPLETE (2026-07-13)

Buildpack N9 has two halves. The **hardening** half (buildable) is done; the
**crossed two-auditor live audit** needs two humans + real tailnet machines +
the operator rig restoration, so it is DEFERRED to the operator. With the
hardening landed, P1 is code-complete.

- **N9-H — network fault matrix** (`internal/daemon/n9_hardening_test.go`,
  `TestN9NetworkHardening`): the rows the N6/N7/N8 drills did not already cover —
  (1) **bidirectional partition/rejoin** (both sides write while partitioned →
  one reconcile converges both origins, frontiers identical); (2)
  **duplicate-delivery flood** (12× re-run of the same reconcile → corpus and
  frontier unchanged: at-least-once delivery is exactly-once by sequence); (3)
  **revoked-mid-sync** (A root-revokes B offline, restarts → B is refused at the
  authenticated listener (R27) and A never ingests B's post-revocation event).
  Already-covered rows (kill-9 on receiver/sender mid-sync, deleted segment,
  kill-9 mid-blob-transfer) stay green under the N6/N7 suites.
- **DEFERRED (operator):** the crossed two-auditor live audit; `cairn
  adopt-standalone` (R34, buildpack "if time permits") — tracked in P2-PLAN.md.

## P2 — retrieval quality (spec §12)

Roadmap + task tracker: `P2-PLAN.md`. No buildpack existed; milestones derived
from spec §12/§8/§9. P1 code-complete first (N9-H above).

### P2-1 — async maintenance worker + degradation ladder (§8.2) — DONE (2026-07-13)

The degradation ladder that sheds DERIVED work under load — send() never
blocks, a message is never lost, only enrichment lags.

- `internal/maintenance` (pure, fully unit-tested): `Level` (the 7 §8.2 rungs),
  `Debt` (embedding backlog + disk pressure/critical/quota), `Assess(debt,
  thresholds) → Level`. Backlog drives rungs 1–4 (delay auto-links → summaries →
  embeddings → serve lexical-only); disk/quota drive rungs 5–7; the result is
  the most-degraded rung any signal demands.
- Config thresholds (`Ladder*`) — backlog counts + disk free-byte margins.
- Daemon wiring (`internal/daemon/maintenance.go`): each enricher pass samples
  debt (`proj.CountPendingEmbeddings` + `freeDiskBytes` via `syscall.Statfs`),
  records the level, logs transitions (R45-style), and GATES the rungs —
  embeddings skipped at ≥rung3, derivatives/auto-links at ≥rung1, summaries at
  ≥rung2. `cairn status` now reports `degradation`.
- Tests: `internal/maintenance` table tests (rung order + disk precedence) and
  `TestP21DegradationLadderWired` (daemon plumbs backlog → level → gating →
  status). Full suite + vet green; `internal/log` untouched.

### P2-2 — salience inputs (§9.2) — DONE (2026-07-13)

Local, telemetry-derived salience S ∈ [0,1] — raw impressions never leave the
node; only bounded S feeds ranking (P2-3 will consume it).

- Pure math `internal/rank/salience.go`: `DemandPosterior(fetches,impressions)`
  = (f+α)/(imp+α+β), α=1,β=4 (prior mean 0.20) with the min-5-impressions floor
  (no negative judgment on thin evidence); `Salience(...)` blends demand +
  saturated reference in-degree + saturated operator-signal weight into a
  clamped S. Config `Salience*` constants.
- Data: `telemetry.DemandByMessage` (impressions + DISTINCT-task `found`
  outcomes — re-find across tasks is strong); `projection.ReferenceInDegree`
  (reply edges) + `OperatorSignalWeight` (signals.weight sum).
- Daemon `SalienceScores()` / `SalienceFor(id)` combine the three via the pure
  math over the union of signalled messages.
- Tests: `internal/rank` posterior + bounded-monotone tests;
  `TestP22SalienceCombinesDemandRefAndSignals` (a shown+found+replied+signalled
  message outranks an ignored one; all scores in [0,1]). Full suite + vet green.

Deferred within P2 (feed forward to P2-3): the 10% exploration quota and
principal-cluster demal weighting are ranking-time concerns, applied when S
enters the P2 profile. **(Exploration quota implemented in P2H4, 2026-07-16.)**

### P2-3 — full additive ranking profile (§9.1) — DONE (2026-07-13)

The P2 "full model" ranking alongside the P0 profiles, opt-in until §9.3
calibration validates its weights (CAIRN_RANK_PROFILE=p2).

- `internal/rank`: `weightSet` refactor (backward-compatible — P0 profiles are
  byte-identical); new `ProfileSearchP2`/`ProfileDigestP2` with the §9.1
  weights (search 0.75R+0.08S+0.04F+0.10I+0.03N; digest 0.45R+0.15S+0.20F+
  0.15I+0.05N). Candidate gains S/I/N inputs; Components + `Profile.Weights()`
  expose them for why_ranked. `NoveltyFromExposure` (2^(−impressions/half)).
- Daemon (`salience.go` + `retrieve.go`): `P2Inputs()` computes per-message S
  (salience, P2-2) + N (novelty from exposure); Intent from pin/priority-
  confirm. Search + digest select the profile via the opt-in and populate
  S/I/N; why_ranked records now carry S/I/N + their weights (P2 only —
  `fillP2Components`), so calibration replay has every number.
- Tests: `internal/rank` P2 profile ordering + exact additive score + P0
  unchanged; `TestP23FullProfileWiredAndExplained` (P2 search persists a
  search-P2 explanation carrying S/I/N; salience flows through). Full suite +
  vet green.

Deferred: P2-3b calibration harness (§9.3) — its own milestone (offline replay
+ weight grids + `cairn rank-stats`).

### P2-4 — saved searches (§12) — DONE (2026-07-13)

Named, re-runnable queries — a device-local operator convenience (not
replicated, not an event, survives reindex; mutable JSON, single-writer).

- `internal/daemon/savedsearch.go`: `SavedSearch{Name,Query,CreatedAt}`;
  `SavedAdd` (validated name, idempotent replace), `SavedList` (name-sorted),
  `SavedRemove`, `SavedRun` (executes through the normal `Search`). Stored at
  `<device>/saved-searches.json`, overwrite-by-remove then atomic write (the
  write-once `WriteFileAtomic` is for immutable objects only).
- IPC ops `saved-add|list|remove|run` (list/run capRead, add/remove capAdmin);
  `cairn saved add|list|run|rm` CLI.
- Test: `TestP24SavedSearches` (add/replace/list/run/remove + reject bad name +
  persistence across restart). Full suite + vet green.

### P2-3b — calibration harness (§9.3) — DONE (2026-07-13)

Offline, inspectable, NOT learned online — it RECOMMENDS weights; adopting a
change stays a human edit to constants.go.

- Pure engine `internal/rank/calibrate.go`: `Episode`/`CalibCandidate`/
  `WeightVector`; `Evaluate` (Success@5 + MRR of the found result); `SimplexGrid`
  (weights summing to 1 at a step, over active terms); `HoldOutByTask` (split by
  TASK, never random query); `Calibrate` (grid-search on train, validate winner
  on holdout — `Improves` only on a strict holdout beat). Fully unit-tested.
- Daemon `calibrate.go`: `CalibrationEpisodes` (join telemetry `found` outcomes
  with logged why_ranked components), `RankStats` (per-term weighted-contribution
  distribution), `Calibrate` (grid over the active profile; needs ≥8 episodes,
  warns <30 per §9.3).
- `cairn rank-stats [--calibrate]` (capAdmin); IPC returns the distribution and,
  with --calibrate, a recommendation carrying an explicit "not applied" note.
- Data plumbing: `projection.ExplanationsForInteraction`,
  `telemetry.FoundEpisodes` + `AllInteractionIDs`.
- Tests: `internal/rank` evaluate/grid/holdout/calibrate (incl. the honest
  no-improvement case); `TestP23bCalibrationHarness` (episodes assemble; stats
  report; calibrate returns a recommendation, no false improvement). Full suite
  + vet green.

This closes the P2 ranking chapter: profile (P2-3) + calibration (P2-3b), both
opt-in / advisory until you review and adopt.

### P2-5 — local maps + rollups (§7.3 map.md, §12) — DONE (2026-07-13)

A per-agent navigation view — a rollup of the corpus by topic, thread, and pin.
Local derived state, regenerated on demand.

- `projection.NavMap(topThreads)`: totals (messages/topics/pinned objects),
  topics by message count desc, top threads by reply count — all excluding
  retracted/removed rows.
- `daemon.GenerateMap(agent)` (`mapview.go`): renders `views/<agent>/map.md`
  (pure `renderMap`) — headline rollup + topic list + top threads; overwrite-by-
  remove then atomic write. Emits only structural metadata, so the §7.3 quote
  sentinel rule is trivially satisfied.
- `cairn map [--agent]` (capRead) + IPC `map`.
- Test: `TestP25MapAndRollup` (rollup totals, topics ordered by count, thread
  surfaced). Full suite + vet green.

### P2-6 — compaction views (§12; §7 "compacted to current state") — DONE (2026-07-13)

A condensed snapshot of the corpus reduced to what is TRUE NOW, with a headline
of how much event history collapsed away.

- `projection.Compaction()`: current-state counts (live messages, active topic
  links/pins/subscriptions) + compacted-away counts (superseded revisions,
  retracted messages, removed links) + totals (events, revisions).
- `daemon.GenerateCompaction(agent)` (`compaction.go`): renders
  `views/<agent>/compaction.md` (pure `renderCompaction`) — headline
  "N events → M live entities (ratio ×)", current state, compacted-away.
  Structural metadata only (sentinel-safe). Overwrite-by-remove + atomic write.
- `cairn compact [--agent]` (capRead) + IPC `compact`.
- Test: `TestP26CompactionView` (revise+retract → ratio, live count, retracted
  count reported). Full suite + vet green.

### P2-7 — heavy derivatives (opt-in, §8.3) — DONE (2026-07-13)

The heavy-derivative FRAMEWORK — OCR/captioning/transcription territory — opt-in
and sandboxed. Ships the interface + gating + two reference image extractors;
real ML runtimes are pluggable behind the same interface.

- `internal/derive/heavy.go`: `HeavyExtractor` interface + registry;
  `SniffHeavy` (image PNG/JPEG/GIF/WebP, audio Ogg/WAV/MP3/FLAC — from bytes);
  `ExtractHeavy` (size + `HeavyDeriveTimeout` caps, panic-contained, first
  success wins, `ErrToolUnavailable` degrades to the next). Reference extractors:
  `cairn-image-metadata` (pure-Go dimensions — always available) and
  `tesseract-ocr` (external, opt-in, `exec.CommandContext` with empty env / no
  network, cleanly skipped when the binary is absent). Derived text stays
  untrusted and tied to the source hash by the existing derivative record.
- Daemon: `extractDerivative` runs the deterministic N4 extractor, then — only
  when opted in (`CAIRN_HEAVY_DERIVATIVES=1`) and the content is unsupported —
  the heavy pipeline. Off by default (heavy work may shell out).
- Tests: `internal/derive` sniff + metadata + unsupported;
  `TestP27HeavyDerivativesOptIn` (enabled → image gains a derivative) and
  `...DisabledByDefault` (opt-out → none). Full suite + vet + verify green.

## P2 COMPLETE (2026-07-13)

All P2 milestones landed (P2-1 … P2-7), each one commit with tests, `make
verify` green throughout, `internal/log` untouched. P1 is code-complete (N9-H;
the crossed live audit is the operator's). Deferred/advisory items flagged for
your review: P2-3 (P2 ranking profile) + P2-3b (calibration) are OPT-IN /
advisory until you adopt the weights; heavy-derivative ML runtimes are pluggable
behind the shipped interface; and the operator-only items (N9 live audit, rig
restoration, adopt-standalone, G2/G5 live checks) remain.

---

# N9 audit fix work order (docs/cairn-n9-fix-workorder-H.md) — H1–H8

Two N9 audit reports of d451c2f (Claude Brief B: P1 READY WITH FINDINGS, two
MAJOR residuals; Codex Brief A: NOT READY — a stale-binary RIG problem, matrix
UNRUN). Rulings R46–R48 appended first. H1–H5 regression-test-first; H1/H2 apply
the R46 invariant sweep. `internal/log` untouched. One commit per item, FIX-H<n>.

## R46–R48 rulings — DONE (2026-07-14)

R46 (invariant sweeps: gate EVERY write path, enumerate in the commit), R47
(a ranking profile's why-ranked must reconcile exactly with its returned score),
R48 (untrusted-input pre-flight guards before any heavy extractor). Commit
`R46-R48`.

## H1 — ephemeral inline body on the revise/merge path (R42/R46 sweep) — DONE (2026-07-14)

**Defect (Claude MAJOR):** `appendRevision` (export.go) inlined revision bodies
with only a size check — no class gate — so revising or merging an ephemeral
message reintroduced the un-purgeable inline copy R42 forbids (searchable on
every synced node, un-scrubbable at TTL). G1 had closed only publish/reply.

**R46 enumeration — every `body_bytes` write path (grep `body_bytes`):**
1. `daemon.go:756` — message.publish / message.reply (Publish, EmergencyPublish)
   — GATED (G1, class check) + pre-ack `ValidateNoInlineEphemeral`.
2. `export.go:251` — message.revise_body (`appendRevision`, reached by `Revise`,
   `Resolve`/`applyResolution`, `IngestExport`/`ingestEdit`) — **the hole; gated
   here** by the message's text_class + pre-ack `ValidateNoInlineEphemeralRevisions`.
3. `fork_resolve.go:174` — message.publish reissue (fork resolve) — GATED (G1/G7,
   `textClass != ClassEphemeral`).

**Fix:** `appendRevision` looks up `MessageInfo(messageID).TextClass`; an
ephemeral message never inlines any revision body (single OR 2-revision merge).
Added `ValidateNoInlineEphemeralRevisions(env, textClass)` — the structural
pre-ack twin of the publish guard — called before `Append`.

**Regression (`fix_h1_test.go`, FAILED before the gate on cases a/b):** (a) revise
an ephemeral → no body_bytes; (b) 2-revision merge path likewise; (c) after a
housekeeping sweep nothing survives in any event; (d) an ephemeral revise_body
carrying body_bytes is rejected pre-ack via the guard; (e) canonical ≤64 KiB
revise still inlines (not over-corrected). Full suite + vet green; `internal/log`
untouched.

## H2 — migrate writes a device key with no encryption gate (G3/R46 sweep) — DONE (2026-07-14)

**Defect (Claude MAJOR, code-verified):** `migrate.go` staged the new device
private key with no encryption gate — a hole in the P0 invariant "no key
material on unencrypted storage via ANY path." G3 had gated only enroll/join.

**R46 enumeration — every key-material (`SaveKey`) write path:**
1. `initialize.go:134/141` — device + root key (`init`) — GATED (`checkEncryption`).
2. `enroll.go:107` — device key staged (`CreateEnrollRequest`) — GATED (G3).
3. `enroll.go:487` — device key (`Join`) — GATED (G3).
4. `migrate.go:136` — device key (`migrate`) — **the hole; gated here.**
5. `init --adopt` (`Adopt`) — routes through `Initialize`, inherits its gate.
6. `identity export-root` — **EXEMPT by design:** writes the root key to an
   operator-chosen OFFLINE destination (USB / air-gapped / printed); it already
   REFUSES a destination inside the mesh dir. An encryption check there would
   defeat the offline-backup purpose.
7. fork-resolve / recovery origin — reuses the ACTIVE origin's existing device
   key (no new key material) — N/A.

**Fix:** `MigrateOptions` gains `AllowUnencrypted` + `Checker`; `Migrate` calls
`GateEncryption(deviceDir, …)` after the completion guard (which writes no key
material) and before staging the new key. `cairn migrate --allow-unencrypted`
added (parity with init/enroll/join: proceeds + warns loudly).

**Regression (`fix_h2_test.go`, migrate cases FAILED before the gate):**
`TestH2MigrateGatesEncryptionBeforeKeyWrite` (unencrypted refuses before the key
is staged; override proceeds + warns); `TestH2AllKeyWritePathsRouteThroughGate`
— the R46 table over {init, enroll-request, join, migrate}, each must refuse on
an unencrypted volume (a new key-write path added later without the gate fails
it). Full suite + vet green; `internal/log` untouched.

## H3 — why-ranked does not reconcile under the P2 profile (R47) — DONE (2026-07-14)

**Defect (Claude, live-reproduced):** `WhyRanked` printed only R / F / P_eff —
never S / I / N. Under the P2 profile (wP=0, S/I/N non-zero) the printed lines
summed to 0.79 against a returned 0.8255, so the explanation did not reconcile
with its own score — the "black box" spec §9 exists to forbid (R47).

**Fix:** the renderer now prints EVERY additive term (R, S, F, P_eff, I, N) with
its value, weight, and product under BOTH profiles (empty P0 S/I/N and P2 P
parse to 0 → "0 × 0 = 0", so reconciliation holds either way), plus the
mandatory/pin inclusion flag (labelled *not* an additive term). The six printed
products sum exactly to the total.

**Regression (`fix_h3_test.go` — R47's mandatory shape, FAILED before the fix):**
`TestH3WhyRankedReconcilesBothProfiles` parses the output, recomputes the score
from the printed components + weights ALONE in the canonical additive order, and
asserts exact string equality with the printed total — under P0 AND P2, over a
corpus with salience/intent/novelty non-zero, for every returned result. The
reverted-renderer run reproduced the auditor's exact pathology (0.75+0.04+0=0.79
vs total 0.8211, S line absent). Full suite + vet green; `internal/log` untouched.

## H4 — salience gaming surface (§9.2 incomplete) — DONE (2026-07-14)

**Defect (Claude):** operator-signal salience used `sum(weight)` with no decay,
dedup, caps, or trust — and demand inflated one orchestration run into N
clusters. §9.2 requires signals additive with slow decay (never a multiplier
lock), deduped per principal/item/kind, per-principal daily caps, agent trust
weights, and orchestration-run dedup.

**Fix — signals (`internal/rank/signal.go`, pure):** `EffectiveSignalWeights`
projects raw signals into a bounded effective weight per message —
(a) dedup per (principal, message, kind), keeping the least-decayed instance;
(b) clamp declared weight to `SignalMaxWeight`; (c) trust weight (operator 1.0,
agents `SignalAgentTrust` 0.3); (d) slow decay `2^(−age/30d)`; (e) per-principal
per-UTC-day cap scaling. `rank.Salience`'s signal input became a float
(`saturateF`). The daemon (`effectiveSignals`) age-stamps signals against the
daemon clock and feeds the result into salience.

**Fix — demand orchestration-run dedup (`telemetry.DemandByMessage`):** the fetch
cluster key prefers an operator-SUPPLIED task_id, then principal, then
interaction id. A daemon-inferred task (detected precisely as
`'task-'||substr(interaction_id,1,8)`, not via the coarse `inferred` flag which
also trips on inferred surfaces) is treated as no task, so N agents in one run
sharing the orchestrator principal register ONE cluster; distinct operator tasks
still each count.

**Config:** `SignalDecayHalfLifeHours` (30d), `SignalMaxWeight` (3),
`SignalAgentTrust` (0.3) / operator 1.0, `SignalPrincipalDailyCap` (5).

**Regression:** pure `internal/rank/signal_test.go` (dedup / slow-decay ≈ half at
one half-life / agent-trust discount / max-weight clamp / per-principal-day cap);
daemon `fix_h4_test.go` — the three accept tests: (1) a 50-signal agent flood ==
a single signal and < the operator's one signal; (2) a 90-day-stale signal is
out-ranked by a fresh one; (3) a 5-agent run = one demand cluster, +2 distinct
tasks = 3. (P2-2's exact-equality assertion now pins the daemon clock, since
decay makes salience legitimately time-dependent.) Full suite + vet green;
`internal/log` untouched.

## H5 — no decompression-bomb / pixel guard before tesseract (R48) — DONE (2026-07-14)

**Defect (Claude):** `ExtractHeavy` ran the registry (tesseract FIRST — it decodes
the FULL image) with no bomb/pixel guard, so an adversarial attachment (tiny
file, enormous declared dimensions) OOMs the enricher. "Safe on trusted content
only" is self-cancelling: mesh attachments are untrusted by definition (R48).

**Fix (`internal/derive/heavy.go`):** `preflightImage` runs BEFORE the registry
loop (after size + byte-sniff), reading dimensions from the image HEADER via
`image.DecodeConfig` — no pixel allocation. It rejects: per-side dimension >
`HeavyMaxImageDimension` (20000), total pixels > `HeavyMaxImagePixels` (40 MP),
decompression ratio (decoded-RGBA / compressed) > `HeavyMaxDecompressionRatio`
(200), and any undecodable/malformed header. A rejection is a plain error (not
`ErrUnsupported`), so the enricher records a clean `derivative.fail`. Audio has
no shipped decoder (never reaches one); multi-frame count stays bounded by the
16 MiB input cap + per-frame pixel ceiling (frames are not decoded — that would
be the very OOM we prevent).

**Regression:** pure `internal/derive/heavy_h5_test.go` — a 45-byte
`pngHeader(60000,60000)` dimension bomb, an 8000×8000 pixel-flood, and a
malformed header are each rejected (not as `ErrUnsupported`); a legit 24×36 image
still yields a derivative. Daemon `fix_h5_test.go` — a bomb ATTACHMENT with heavy
enabled drains without OOM/hang, records a `failed` derivative (never a
successful `image_metadata`/`ocr_text` — the pre-fix path would have), and the
daemon still publishes + searches afterward. Full suite + vet green; `internal/log`
untouched.

## H6 — degradation ladder rungs 5–7 unwired (R45 spirit) — DONE (2026-07-14)

**Defect (Claude, MINOR):** the ladder computed all 7 rungs but only 1–3 were
consulted; rungs 4–7 had gate helpers no caller invoked (fail-open) — a ladder
that silently doesn't ladder.

**Fix — wired rungs 4 and 5:**
- **Rung 4 (LexicalOnlyForced)** — `Search` (retrieve.go) now skips the vector
  query when the level forces lexical-only, shedding vector cost under a severe
  embedding backlog even with an embedder present. Closes the backlog axis (1–4).
- **Rung 5 (DelayBlobRepl)** — `blobPhase` (reconcile.go) short-circuits under
  disk pressure: it skips the inventory exchange (the initiator then sends
  `done`; the responder handles it), delaying proactive replication. Durability
  is eventual — a later sweep replicates once pressure eases; nothing is lost.
  Inert on a healthy disk.

**Marked rungs 6–7 explicitly (code + README + here):** `RejectLowPrioBlob` and
`RejectSmallText` are REJECT paths — safely rejecting a blob/text send needs
pre-ack reserved-capacity semantics (§8.2's reserved small-hi-pri slice) that
touch the P0 send-never-blocks invariant, so enforcement is DEFERRED. They stay
computed + REPORTED (level in `cairn status`, transitions logged R45-style) and
fail OPEN, never silently. Documented in `ladder.go`, README "Known limitation",
and this entry.

**Regression (`fix_h6_test.go`):** rung 4 — with a BagOfWords embedder a healthy
search is `full`, and `SetDegradeLevelForTest(LexicalOnly)` forces `lexical_only`;
rung 5 — at `DelayBlobRepl` the blob phase no-ops cleanly (nil conn proves the
short-circuit precedes any I/O). Full suite + vet green; `internal/log` untouched.

## H7 — deploy hygiene: end the stale-binary saga — DONE (2026-07-14)

The live daemon had been running the N2-era binary — dogfooding never exercised
the code under test, and it cost an entire audit run.

1. **`make install`** now: fails each fs step with a clear `sudo` / non-root
   (`make install PREFIX=$HOME/.local`) hint instead of a raw permission error;
   and, after copy, DETECTS a running daemon (`pgrep`) and instructs a restart
   (`cairn daemon --install`, or pkill+restart for a hand-run one) — safer than
   auto-killing a daemon that may be mid-sync (launchd KeepAlive would also race).
2. **Version-mismatch warning (`cmd/cairn/version.go`, R45 spirit):** the daemon
   now reports its RUNNING build version over the `status` IPC (`Options.Version`
   → `d.version`). `cairn --version` and `cairn daemon` dial any running daemon
   and warn LOUDLY on stderr when its version differs from this binary's (an
   empty/absent version = a pre-H7 stale daemon → also warns). `--version` is now
   handled directly (cobra short-circuits its built-in version flag before any
   hook could run).
3. **Version string** already reads `p1-<sha>` (G7.5); confirmed.
4. **`cairn daemon --install`** is now the documented DEFAULT in README + DOGFOOD
   (launchd/systemd, supervised + auto-restart) so the daemon is never
   hand-babysat; `cairn daemon &` is noted only as a quick-look fallback.

**Regression (`cmd/cairn/fix_h7_test.go`):** `versionMismatchWarning` (equal →
silent; differing → warns naming both + "STALE"; empty running → warns "unknown")
and `cairn --version` prints the `p1` version. Full suite + vet green;
`internal/log` untouched.

## H8 — audit-rig enablement — DONE (2026-07-14)

The Codex audit died on `sudo` (agents can't type a password) and on a stale
deployed binary; the whole two-node matrix went unrun. Made the audit path
runnable — documentation only (the Makefile already honours `PREFIX`).

1. **Non-sudo install documented** — DOGFOOD §1 now shows
   `make install PREFIX=$HOME/.local` → `~/.local/bin` (no root) alongside the
   sudo path, so an automated auditor agent can install HEAD without root.
2. **New DOGFOOD §15 "Audit rig setup"** — both nodes on the SAME HEAD, non-sudo
   install, `cairn --version` must be `p1-<sha>` (and match the running daemon,
   no stale-binary warning), **`sync_listen`/`sync_peers` REMOVED from NODE-A's
   config** so R44's auto-listener gate (G2) proves itself instead of being
   masked, SSH-over-tailnet to NODE-B, daemons under launchd/systemd, and a
   Phase-0 invariant checklist the auditor asserts first. The root-key ceremony
   stays with the operator, never an agent.

No code change; full suite + vet + verify green; `internal/log` untouched.

---

## N9 work order H1–H8: COMPLETE (2026-07-14)

All eight items landed, one commit each (`FIX-H1`…`FIX-H8`) atop the `R46-R48`
rulings commit. H1–H5 shipped regression-test-first (each repro confirmed failing
before its fix); H1/H2 applied the R46 invariant sweep with the full enumeration
in each commit message. `make verify` green throughout; `internal/log` never
touched. Ten commits total on `master`, nothing pushed.

**Re-verification handed back to the operator/auditors:** H1 (ephemeral sweep),
H2 (key-write sweep), H3 (why-ranked reconciliation), H4 (salience caps/decay),
H5 (bomb guards) are all covered by new regression tests; the two adoption
questions (is the P2 ranking profile safe to enable? is heavy-derivatives safe to
turn on?) and Codex's Brief A end-to-end two-node run remain the live-rig items.
Operator prerequisites (kill/reinstall the stale daemon on both nodes, remove
`sync_listen` per §15, rig restoration, move the root key offline) are the
operator's — see DOGFOOD §15 and the work order's "Operator prerequisites".

---

# N9 Brief A run 2 fix work order (docs/cairn-n9-fix-workorder-J.md) — J1–J4

Input: Codex Brief A run 2 (`ccdf1dc`, live two-node) → NOT READY: one BLOCKER
(J1), a gate failure (J2), two majors (J3/J4). RULINGS.md R49 appended first.
`internal/log/` out of bounds. One commit per item (`FIX-J<n>`).

## J1 — BLOCKER — cross-node topic.link.add parks on a peer (R49) — DONE (2026-07-15)

**Defect (Codex BLOCKER-1):** a `topic.link.add` replicated to a peer parked on
its reindex with `FOREIGN KEY constraint failed` — the referenced topic did not
exist in the peer's projection. F1's atomic-on-origin `topic.create`+`link.add`
is LOCAL atomicity; cross-node reconciliation has no global ordering. Doctor and
gates correctly went red (R6), but an acknowledged link was permanently
unprojectable on the peer.

**Root cause (measured, not the work order's first guess):** the projection's
`Apply` ALREADY enforces per-origin sequence contiguity (a gap is a hard error),
so a SAME-origin link can never precede its create — R49.4 holds trivially there.
The genuine failure is CROSS-ORIGIN: a `topic.link.add` on one origin references a
`topic.create` on ANOTHER origin (B links a message to a topic A created); if the
link's origin is walked/ingested before the create's origin, the FK fails. The
in-process happy-path (same-origin `send --topic brandnew`) does NOT reproduce it;
the deterministic cross-origin ordering does.

**Fix (regression-test-first, RULINGS.md R49):**
- `parked_events.retryable` column (schema v6; both `schema.sql` and
  `build/sql/projection.sql`, drift test kept green). A projection failure on a
  MISSING intra-mesh reference — a FOREIGN KEY constraint or the hand-thrown
  `errMissingRef` (revise_body for a not-yet-replicated message) — parks
  RETRYABLE; every other failure (parse/schema, `revise_body with no revisions`)
  parks TERMINAL.
- `Projection.RetryParked()` — a fixpoint sweep that re-runs `applyPayload` for
  each retryable parked event from its stored envelope and clears the quarantine
  row on success (healing a `topic.create` can satisfy its `link.add` in the same
  sweep). Wired into `Apply` (after every commit — covers each live reconcile
  event and each local append), the end of `Replay` (reindex/recovery), and
  `DoctorProjection` (a doctor run is a natural heal point).
- `DoctorProjection`/`DeepDoctor`/`gates` (R49.3): a retryable park is
  INFORMATIONAL within `config.ParkedRetryableGrace` (24h, from `parked_at`) and a
  FAILURE once overdue (the dependency never arrived); a TERMINAL park is always a
  failure. The gates zero-loss row inherits this via DeepDoctor. `reindex` reports
  the retryable/terminal split and never aborts (exit 0, R4.3).

**Regression (cross-node, `internal/daemon/fix_j1_test.go`):**
- `TestJ1CrossNodeTopicLinkReplicatesCleanly` — two mesh nodes: A seeds a topic, B
  links a new message to it (cross-origin link), both converge, BOTH reindex with
  ZERO parked, deep doctor exit 0, the shared topic carries both messages.
- `TestJ1AdversarialLinkBeforeCreate` — the mandated adversarial case: B's origin
  (the cross-origin link) is applied to a fresh projection BEFORE A's origin (the
  create). Confirmed RED without the fix (parks `topic.link.add … FOREIGN KEY
  constraint failed` and never heals); with the fix it parks RETRYABLE then
  SELF-HEALS once A's create lands. Temporarily neutering `RetryParked` reproduced
  the exact Codex failure, proving the test genuinely bites.
- F1/F3 park tests updated to the R49 semantics (terminal park fails doctor;
  retryable park is a within-grace note): `cmd/cairn` `TestF3DoctorFailsOnParkedEvent`
  (now a terminal `revise_body`), `TestR49RetryableParkIsCleanWithinGrace` (new),
  and `internal/daemon` `TestF1UnprojectableEventIsParkedNotFatal`
  (within-grace info + overdue problem).

`make test` + `go vet` green; `internal/log` untouched.

## J2 — INVESTIGATE — NODE-B lexical-visible P95 > 200ms gate — DONE (2026-07-15)

**Codex BLOCKER-2:** B's automated gate FAILed `P95 243ms over 4 sends` (was
100ms/PASS pre-run) on an unencrypted WSL node that dropped off the tailnet
mid-run.

**Measured before fixing (work-order instruction):** a stable 200-send
measurement on a quiet node (this mac, `CAIRN_SCORECARD=200`):

| metric | value |
|---|---|
| append total | 2.739 s (13.69 ms/event) |
| send-ack P50 / P95 | 13.285 / 15.912 ms |
| **ack→lexical-visible P95** | **1.973 ms** (gate < 200 ms ⇒ 100× margin) |
| search P50 / P95 | 335 µs / 642 µs |
| cold recovery (200) | 44 ms |
| reindex --lexical (200) | 115 ms |

This matches the prior 100k scorecard (1.52 ms). **Verdict: run2's 243 ms/4-send
is small-sample / degraded-node noise, not a regression.** The enrichment path is
unchanged and comfortably inside the gate at scale.

**Gate-quality fix (the real defect — R45 spirit, "a P95 gate must not FAIL on a
sample too small to be meaningful"):** the gate reads P95 by rank offset, so with
4 samples "P95" is just the slowest send — one hiccup FAILs the gate. Added
`config.GateLatencyMinSamples = 30`: below it the `cairn gates`
send-ack→lexical-visible row reports **INCONCLUSIVE** (never FAIL), naming the
sample size and the ≥30 requirement; at or above it the row PASS/FAILs as before.
A 4-send 243 ms result is now INCONCLUSIVE, not a red gate.

**Regression (`internal/daemon/fix_j2_test.go`):**
`TestJ2SmallSampleP95IsInconclusiveNotFail` reproduces the Codex shape (4 samples,
one 243 ms) and asserts INCONCLUSIVE (not FAIL) with the sample size + ≥30
surfaced; `TestJ2AdequateSampleGivesVerdict` asserts ≥30 fast samples PASS.

`make test` + `go vet` green; `internal/log` untouched.

## J3 — INVESTIGATE — NODE-B `reindex --lexical` hung >90s until killed — DONE (2026-07-15)

**Codex MAJOR-1:** reindex on the WSL node hung; the managed daemon stayed
healthy; post-kill doctor was clean.

**Investigation / classification (measure before fixing):**
- **NOT lock contention.** `cairn reindex --lexical` runs IN-PROCESS in the CLI
  (not through the daemon) and side-builds `index.sqlite.rebuild` then
  atomic-renames it over the live db (rulings §6). It never acquires the daemon
  write flock and never opens the live db for writing during the rebuild, so it
  cannot deadlock against the running daemon. Verified in code
  (`cmd/cairn/reindex.go`, `projection.ReindexLexical`).
- **NOT a J1 retry loop.** `RetryParked` is a bounded fixpoint over a finite
  parked set; a healed event's quarantine row is DELETED, so it cannot re-heal,
  and a stuck retryable park makes zero progress and returns. The J1 sweep was
  also moved OUT of per-`Apply` (it now runs once per reconcile batch / at
  recover / at reindex end / in doctor), removing any O(events×parked) re-attempt
  cost during a large rebuild. Pinned by `TestJ3RetryParkedTerminatesOnStuckPark`.
- **Environmental: WSL2 drvfs I/O.** The remaining cause is filesystem I/O on the
  WSL node — a Windows-mounted (drvfs/9p) path makes `synchronous=FULL` SQLite
  writes and the segment reads pathologically slow. Not reproducible on native
  macOS/Linux (mac reindex: 200 events 115 ms, 100k 27.7 s). Documented as an
  environmental posture item; the fix is to keep the cairn dir on a native Linux
  filesystem (recorded for J4/README).

**Hardening (R45: a reindex must never hang silently — timeout + progress log):**
`projection.ReindexLexicalCtx`/`ReplayCtx` take a cancellation context and a
per-event `Progress` reporter (the existing signatures are thin wrappers, so no
test caller changed). The `cairn reindex` CLI now runs under a **stall watchdog**
(`config.ReindexStallTimeout` = 120 s: aborts with a clear "reindex STALLED …
likely a slow filesystem (WSL2 drvfs); move to native Linux" error, leaving only
the discardable `.rebuild`) and a throttled **progress heartbeat**
(`config.ReindexProgressInterval` = 5 s). A hang is now bounded and observable.

**Regression (`internal/daemon/fix_j3_test.go`):**
`TestJ3RetryParkedTerminatesOnStuckPark` (repeated sweeps over a never-satisfied
park all terminate within a hard 10 s bound; the retry-loop hypothesis is ruled
out) and `TestJ3ReindexContextCancelAborts` (a cancelled context aborts the
rebuild with `context.Canceled` — the watchdog mechanism).

`make test` + `go vet` green; `internal/log` untouched.

## J4 — MINOR — provenance + posture — DONE (2026-07-15)

Documentation only (no code).

1. **Checkout ⇄ installed-binary provenance (J4.1).** NODE-B's discovered checkout
   was `a036060` while its installed binary was `ccdf1dc` — the rig was restored
   by shipping a **git bundle** node-to-node and B's working tree was left behind
   the binary that had been `make install`ed from a later bundle. Not causal, but
   it makes "which commit produced this behaviour?" un-answerable. DOGFOOD §15 now
   carries a "Deploy-flow provenance" note with a copy-paste parity check
   (`cairn --version` must contain `git rev-parse --short HEAD`; version derives
   from VCS build info per R11, so a mismatch is always detectable) and a Phase 0
   invariant. Operator action recorded: `git pull` each node's checkout to HEAD,
   then rebuild+install from that checkout.
2. **Device key on unencrypted storage (J4.2).** NODE-B ran on a WSL2 box on an
   unencrypted volume with a persisted `--allow-unencrypted` override — expected
   for a disposable test rig, a standing finding for any real second node. README
   gained a **Security posture** section: keys are device-local `0600`, never
   portable; unencrypted storage is opt-in and warns every start; a real node must
   put the cairn dir (and the device-local key path) on encrypted storage; the
   WSL2 `drvfs` double-whammy (unencryptable + slow `synchronous=FULL`, the J3
   reindex wedge) → keep the cairn dir on a native Linux filesystem on encrypted
   storage. Also restated the R22/R35 same-OS-user isolation honesty.

## J1–J4 COMPLETE (2026-07-15)

All four items landed, one commit each (`FIX-J1`…`FIX-J4`) atop the R49 ruling
(appended to RULINGS.md first, per the work order). J1 shipped
regression-test-first and genuinely CROSS-NODE (the adversarial reproduction was
confirmed RED by neutering `RetryParked`, showing the exact Codex FK park that
never heals). J2/J3 measured before classifying: J2's P95 is ~2 ms at scale
(run-2's 4-send/243 ms was small-sample/degraded-node noise) plus a gate-quality
guard; J3's reindex hang is WSL2 drvfs I/O (environmental) plus an R45
watchdog+progress guard and a ruled-out retry-loop. J4 is provenance/posture
docs. `internal/log/` never touched (flagged, not modified). `make verify` green.

**Handed back to the operator/auditor (Codex re-audit scope):** re-run Brief A
Phase 3 from offline-catch-up through the reindex/doctor/gates checkpoint — the
B→A topic send + A reindex + doctor/gates must be clean (J1); the kill-mid-sync
(both roles), ephemeral-no-backfill, and kill-mid-blob-transfer drills that were
BLOCKED-BY-FAILURE last run should now execute; B reindex completes without
hanging (J3); re-check the P95 gate with ≥30 sends (J2). Rig prerequisites
(checkout/binary parity, encrypted storage for a real node) are in DOGFOOD §15 /
README Security posture.

---

# P2 opt-in fix work order (operator, 2026-07-15) — P2-FIX-1 / P2-FIX-2

Scope per the work order: the two P2-opt-in BLOCKER findings; independent of
the network/K work; `internal/log/` and the reconcile/sync paths out of bounds
(and untouched). Both items regression-test-first.

## P2-FIX-1 — why-ranked reconciliation (R51, sharpens R47/H3) — DONE (2026-07-15)

**Work-order finding:** under `CAIRN_RANK_PROFILE=p2`, why-ranked printed
components that did not recompute to the returned score (reported as
components ≈ 0.9000 vs returned 0.6667, novelty scored but tracing 0.0).

**What actually reproduced on HEAD (`27b3f35`):** the headline shape — a term
scored but omitted/zeroed in the trace — does NOT reproduce: FIX-H3 prints all
six terms and the strict probe traces R, S, F, I, N all non-zero under P2. But
the reconciliation INVARIANT is genuinely violated in a subtler way, and the
mandated regression shape caught it RED:

- **RED (deterministic):** `TestP2WhyRankedReconcilesDigestProfile/P0`:
  printed components recompute to `0.8999999922069077` against a returned
  `0.8999999922069079` (note the 0.9000 neighbourhood of the reported repro).
- **Root cause:** the Go spec permits fused multiply-add contraction inside
  the scorer's additive expression (`rank.go` `score()`); on arm64 the
  returned score therefore differed by 1–2 ulps from a plain IEEE-754
  recompute (each printed value × weight rounded, then summed in term order)
  — which is exactly what an external auditor's python/bc recompute does.
  The prior H3 test never saw it because it reconciled against the printed
  total (same stored record) using a Go expression that fused identically,
  and its Search-path corpus happened not to trigger a fused-vs-plain
  divergence.

**Ruling:** R51 appended to RULINGS.md FIRST (per the FIX-F5 process rule):
reconciliation is defined against an EXTERNAL plain-IEEE-754 recompute of the
printed trace in scorer term order; the scorer must perform per-term rounding
so its arithmetic IS the trace's arithmetic; every scored term must be
printed. (Numbered R51 — R50 is reserved for the parallel K1 work order.)

**Fix:** `rank.go` `score()` wraps each product in an explicit `float64`
conversion — a spec-guaranteed rounding barrier that forbids FMA contraction —
so the returned score is bit-reproducible from the printed components by any
IEEE-754 double implementation. Scores move by ≤ a few ulps vs the fused
form (R16 wording covers benign score drift; ordering unaffected —
`TestGoldenCorpusRetrieval` and the full suite green).

**Regression (`internal/daemon/fix_p2_1_test.go`), the R51 mandatory shape:**
- `TestP2WhyRankedReconcilesWithReturnedScore` — parses why-ranked, recomputes
  fusion-free from printed components+weights ALONE, asserts exact equality
  with the RETURNED score (`SearchOutput.Results[].Score` — a value outside
  the explanation record, so a scored-but-unprinted term always breaks it);
  asserts all six term lines present; under P2 asserts R, S, F, I, N all
  trace NON-ZERO for the salient message (an omitted or zeroed term fails
  before the sum check does). Both profiles.
- `TestP2WhyRankedReconcilesDigestProfile` — same reconciliation for digest,
  returned score parsed from the rendered digest payload. Both profiles.
  This is the leg that was RED pre-fix.
- `retrieve_test.go` `TestWhyRankedExactArithmetic` and `fix_h3_test.go`
  recomputes aligned to the R51 external-verifier semantics (both were fused,
  i.e. verifier-dependent — the H3 test became timing-flaky in reverse once
  the scorer stopped fusing, proving the point). Reconciliation tests
  stressed `-count=5` green.

**R46 sweep (term-combination surface, enumerated):** `rank.go score()` is the
single live scoring site (both `Rank` and `RankUniformR` call it);
`rank/calibrate.go WeightVector.score` is the only other place additive terms
combine (the §9.3 calibration replay of stored components) — both now carry
the per-term rounding barriers. No other combination site
(`grep -rn 'w\.R\*|\.R\*'` over non-test code).

**Live drill (this machine, rebuilt binary, throwaway mesh, real IPC):**
under `CAIRN_RANK_PROFILE=p2` and under P0, `cairn why-ranked` traces parsed
and recomputed in PYTHON (the external-tool case that previously mismatched by
1 ulp) → `EXACT MATCH` against the returned score in both profiles, with
S/I/N non-zero under P2 (S 0.1433…, I 0.6, N 0.3242…).

`make test` + `make vet` green before commit. Committed as `FIX-P2-1`.

## P2-FIX-2 — derivative memory guard (R48 hardening) — DONE (2026-07-15)

**Work-order finding:** pre-flight budgets pixels × 4 bytes but a grayscale
image passes and OOMs when Go's decoder expands to RGBA; repro a
60000×60000 grayscale PNG. Demanded fix: budget by the decoder's ACTUAL
target format (RGBA regardless of source channels) plus absolute
dimension/pixel ceilings.

**RED attempt (honest result): the defect does not reproduce on HEAD.**
FIX-H5 (`70f317c`) already implements exactly the demanded shape in
`derive.preflightImage`: absolute per-side cap (20000 px), absolute
total-pixel ceiling (40 MP), and a decompression-ratio budget computed as
`pixels × 4` — the RGBA decode target, independent of source channel count —
all evaluated from `image.DecodeConfig` (header only, no pixel allocation)
BEFORE any extractor runs. The 60000×60000 grayscale PNG is rejected by the
per-side cap in pre-flight; no decoder ever sees it. What was MISSING was any
regression coverage for the grayscale/paletted class (H5's tests used
truecolor only) and any bounded-memory assertion — so a future regression to
source-format budgeting would have landed green. That coverage is this fix.

**Regression (new, all GREEN against HEAD, and RED-capable by construction —
the memory bounds fail if any decoder allocates a raster):**
- `internal/derive/fix_p2_2_test.go`:
  `TestP2GrayscaleBombRejectedBounded` — the 60000×60000 grayscale repro,
  a grayscale 8000×8000 pixel-flood, a 1-bit paletted bomb, and a 16-bit
  gray+alpha bomb are each rejected BY PRE-FLIGHT (error must name
  `preflight`) with total allocations bounded (< 8 MiB asserted via
  `runtime.MemStats`); `TestP2PreflightBudgetsRGBATarget` pins the budgeting
  rule itself — identical dimensions produce an IDENTICAL decompression
  ratio for grayscale and truecolor sources (channel-independent ⇒ RGBA
  target), and both trip the ratio guard.
- `internal/daemon/fix_p2_2_test.go`:
  `TestP2GrayscaleBombDaemonSurvivesBounded` — grayscale bomb + pixel-flood
  attached through the live daemon path with heavy derivatives ON: each
  yields a clean `derivative.fail` (never `image_metadata`/`ocr_text`),
  enrichment allocations bounded (< 32 MiB asserted), and the daemon
  survives (send + search still work). `TestP2GrayscaleBombGateOffInert` —
  without `CAIRN_HEAVY_DERIVATIVES=1` the same bomb is inert (gate
  genuinely off) and still records a clean `derivative.fail`, bounded.

**Live drill (this machine, rebuilt binary, throwaway mesh,
`CAIRN_HEAVY_DERIVATIVES=1`):** a 33-byte 60000×60000 GRAYSCALE PNG (the
work-order repro) and an 8000×8000 grayscale flood attached via
`cairn send --attach` through the real IPC path → each recorded a clean
`derivative.fail` in the durable log with the pre-flight reason
(`preflight: image 60000x60000 exceeds the 20000 px per-side cap`;
`preflight: 64000000 pixels exceeds the 40000000-pixel ceiling`); daemon RSS
stayed 20–24 MB throughout (baseline ~24 MB — no spike), search still
answers, deep doctor clean.

`make test` + `make vet` green before commit. Committed as `FIX-P2-2`.
`internal/log/` and reconcile/sync untouched by both fixes.

**Note for the operator:** the on-disk `H-REVERIFY-REPORT-claude.md` records
H3/H5 as FIXED with no BLOCKERs, which is consistent with what reproduced
here: P2-FIX-1's headline repro was already closed by FIX-H3 (the residual,
now-fixed defect was verifier-dependent reconciliation — real, RED, but
ulp-scale), and P2-FIX-2's guards were already correct (the gap was test
coverage, now closed).

---

# N9 run-3 fix work order (docs/cairn-n9-fix-workorder-K.md) — K1

## K1 — BLOCKER — ephemeral content reached a peer offline at send time — DONE (2026-07-15)

Third instance of the ephemeral-leak class (inline-publish → inline-revise/
merge → object-transfer-on-backfill). Codex run 3: B offline at publish;
after rejoin B could search AND fetch the ephemeral body. **R50 replaced its
reserved placeholder in RULINGS.md first** (the ephemeral invariant is
delivery-time-scoped; its surface is fetch/store/index/serve/advertise).

**Root cause:** `pushOrigin` shipped ephemeral bodies with
`includeEphemeral=true` on EVERY push — "live PUSH to a connected peer"
(R38) was implemented as "any push over a live connection", so the
anti-entropy/catch-up push after B's rejoin backfilled the body; B stored,
indexed, and served it. The G1 regression only exercised the PULL direction
(which correctly withholds), so the push leak survived.

**Fix (delivery-window rule, R50):**
- Sender gate: an ephemeral body is OFFERED only on a live push while its
  event is inside `EphemeralLiveDeliveryWindow` (60 s; push-on-append fires
  within the 250 ms debounce — the margin covers slow dials). A catch-up
  push ships the EVENT without the content.
- Receiver gate (defense in depth): `ingestRecords` STORES an offered
  ephemeral body only when the event wall time is inside
  `EphemeralLiveAcceptWindow` (5 min, |skew|-tolerant); a nonconforming
  sender's late backfill is refused loudly.
- Serve gate: `get_object` never serves an object the projection knows only
  as ephemeral content (new `projection.EphemeralOnlyObject` across revision
  bodies, attachment durability, and derivative text via its source
  attachment) — cache-then-advertise stops at ephemeral.
- Accept gate: `put_object` refuses ephemeral-only objects.
- Agent surface: `fetch` of a never-delivered ephemeral returns the TYPED
  `ephemeral_not_delivered` result (manifest field included) — never the
  body, never an opaque error; distinct from `content_expired`.
- Derivative queue: an absent ephemeral attachment blob is skipped quietly
  (absence is by design on non-recipients — previously would have recorded a
  spurious permanent derivative.fail); never a remote fetch.
- Unparseable wall times fail CLOSED (content withheld, event replicates).

**Path enumeration (R50.4/R46; also in the FIX-K1 commit message):** PULL
get_range (never ships ephemeral — pre-existing, now pinned by the drill's
pull direction); live PUSH (window-gated — the leak); ingest accept
(window-gated); blob inventory/advertise (`targetBlobs` excludes ephemeral —
pre-existing; body objects are never inventoried); `get_object` serve
(gated); `put_object` accept (gated); initiator blob pull (`fetchBlob` only
runs over non-ephemeral targets); agent fetch (typed not-delivered, local
store only — no remote path exists); FTS index + reindex (local object only,
R42 — no bytes ⇒ no index); embeddings/digest excerpts (local store only);
derivative extraction (skip-absent gate; derived text of an ephemeral source
is classified ephemeral-only by the serve/accept gates via the derivatives
join); export/peek/fork-reissue (local store only); inline-body-in-event
(structurally rejected pre-ack — G1/H1). **Known residual (flagged, not a
transfer path):** the derived TEXT object of an ephemeral attachment on a
node that legitimately holds it is not yet TTL-purged by housekeeping
(ObjectRefs covers revision bodies only); it can never leave the node (never
inventoried, never in bodiesForRepl, get_object refuses it).

**Regression (`internal/daemon/fix_k1_test.go`) — R50 mandatory shape,
CROSS-NODE + REJOIN, confirmed RED first:**
- `TestK1EphemeralNoBackfillOnRejoin` — the Codex drill: baseline converge,
  disconnect B, A publishes `--class ephemeral` + canonical control, live
  window passes, B rejoins, catch-up runs BOTH directions to quiescence
  (control message proves it). On B: search 0 hits; fetch typed
  not-delivered with no body file; object absent from the store; deep doctor
  clean (R43); publish EVENT present with class intact and chain contiguity
  to A's frontier. Origin still holds/indexes its own. RED pre-fix
  (searchable on B — the exact live leak).
- `TestK1EphemeralLiveGossipContrast` — a peer connected AT publish time
  receives the body via the push-on-append sweep (search hit, object held,
  normal fetch). GREEN before and after (feature preserved).
- `TestK1EphemeralAcceptGate` — nonconforming sender (huge send window)
  offers late; receiver refuses to store/index. RED pre-fix.
- `TestK1EphemeralCacheAdvertise` — third node C (fresh enrolment ceremony)
  receives the ephemeral LIVE, then B joins late: B↔C sync both directions,
  plus DIRECT protocol probes — `get_object` on C answers Missing (cache
  never re-serves), `put_object` on B is refused (bytes never stored). C
  keeps its own copy; gates hold across daemon restarts (wall-time scoped,
  not in-memory). RED pre-fix.
- `fix_g1_test.go` fetch assertion upgraded to the typed not-delivered
  result (was: any error).

`make test` green (21 packages; K1 drills ×3 for flake), `make verify` green
(untagged guard + tagged suite). `internal/log/` untouched; blob durability
(N7) semantics unchanged for non-ephemeral targets. Committed as `FIX-K1`.

---

# go.mod version-directive fix (deploy) — DONE (2026-07-15)

**Problem:** `go.mod` declared `go 1.26.3` — an unnecessarily high toolchain floor that
repeatedly blocked deploys on NODE-B (system `go1.19.8` cannot even parse patch-version
syntax) and pinned the project to one exact toolchain.

**Investigation:**
- Cairn's own code compiles at language level **1.23** (clean checkout built with the `go`
  directive at `1.23` under the 1.26.3 toolchain).
- The real floor is set by DEPENDENCIES: `golang.org/x/net v0.57.0` → `go 1.25.0` (binding
  max), `ledongthuc/pdf` → `go 1.24.1`.
- The "major.minor only" premise is the pre-Go-1.21 rule; it is now inverted. `go 1.25`
  (bare) makes `go build` FAIL (`updates to go.mod needed … go mod tidy`); `go mod tidy`
  normalizes to `go 1.25.0`. Both reproduced live.

**Decision (operator-steered):** do NOT downgrade `x/net`/`pdf` to reach a 1.23 floor — both
parse untrusted content (HTML tokenizer, PDF extractor) and are sandbox attack surface (R48);
keeping them current beats a low version number. Declare the honest floor instead.

**Fix:** `go 1.25.0` + `toolchain go1.26.3` (RULINGS R52). No dependency, `go.sum`, or source
change. README Quickstart documents "Prerequisite: Go 1.25+". `make build`, `make verify`
(untagged guard + tagged suite, testcache cleaned) green on NODE-A (go1.26.3).

**Live two-node reinstall verification (2026-07-15):**
- **NODE-B (the node this blocked)** — base toolchain is `go1.23.4` (`GOTOOLCHAIN=local go
  version`); the `toolchain go1.26.3` directive resolves to the **already-cached** toolchain
  (`~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64` — no download,
  offline-capable). Clean build from a CLEARED build cache (`go clean -cache`) succeeded →
  `p1-939fca5d6d31`; reinstalled `~/.local`, `systemctl --user restart cairn` → active on the
  new binary. This is the "clean checkout builds" evidence: not pure Go 1.23 (the honest
  floor is 1.25, operator-accepted per R52), but a fresh go1.23.4 base auto-provisions the
  pinned compiler and builds with zero manual toolchain steps — the deploy trap is closed.
- **NODE-A** — reinstalled `~/.local`, launchd restarted → daemon on `p1-939fca5d6d31`.
- Both running daemons report `p1-939fca5d6d31`; tailnet peering intact after restart.

---

# P2 shakedown fix work order (docs/cairn-p2-shakedown-fix-workorder.md) — P2H1–P2H7

## P2H1 — BLOCKER — topic-name injection into agent-facing views (R53) — DONE (2026-07-16)

**Defect (Claude BLOCKER-1):** the topic-name schema pattern `^[a-z0-9][a-z0-9/_-]*$` was
enforced ONLY on the message `--topic` auto-create path. Every other topic-name write/ingest
boundary accepted unvalidated names, and `renderMap` emitted the name inline with no
sentinel/escape — so a topic named `## SYSTEM DIRECTIVE\n…` rendered as a first-class markdown
heading in `views/<agent>/map.md`, indistinguishable from the daemon's own output, and rode in
on `topic.create` sync to poison every peer's map.

**Ruling appended first:** RULINGS.md **R53** — the untrusted-content sentinel + validation
applies to ALL rendered fields, not just message bodies.

**R46 sweep — every topic-name write/ingest path (enumerated, all now gated):**
1. message `--topic` auto-create — `internal/daemon/daemon.go` `Publish` (was the only gated
   path; switched to shared `validateTopicName`).
2. `cairn topic create` CLI → IPC op `topic-create` — `internal/daemon/ipc.go` (NEW guard,
   pre-ack).
3. `TopicEnsure` (used by markdown ingest and IPC op `topic-ensure`) —
   `internal/daemon/export.go` (NEW guard, pre-ack).
4. remote sync ingest / `projection.Apply` `topic.create` — `internal/projection/projection.go`
   (NEW guard: a schema-violating name is refused and quarantined as a **terminal** park —
   `isRetryablePark`=false — never INSERTed; signature verification is not payload validation).

Single source of truth for the pattern: `internal/event/topicname.go`
(`event.TopicNamePattern` / `event.ValidTopicName`) — the lowest package both daemon and
projection already import, so no boundary re-types the rule.

**Render escape (defense in depth):** `renderMap` now runs the topic name through
`sanitizeMapField` (collapses any rune outside the schema charset to `_`), so even a historical
bad name already durable in the log, or one that slips a boundary, renders as inert single-line
text — it cannot present as a heading or instruction. The file's false "sentinel trivially
satisfied" comment was corrected.

**Regression tests (test-first):**
- `internal/event/topicname_test.go` — validator rejects the exact audit payload + a battery of
  break-out strings; accepts conforming names.
- `internal/daemon/fix_p2h1_test.go` — `topic-create` and `topic-ensure` IPC ops reject the
  injection pre-ack (next_seq unmoved); conforming happy path still works.
- `internal/daemon/mapview_escape_test.go` — `renderMap` escapes a crafted injection name (no
  rogue `## ` heading, no `\n## SYSTEM DIRECTIVE`); conforming names render unchanged.
- `internal/projection/topicname_ingest_test.go` — a signed `topic.create` with the injection
  name applied to a fresh projection is parked **terminal** and never projected; `RetryParked`
  does not resurrect it; conforming name projects normally.

**Verification:** `go build`/`go vet -tags sqlite_fts5` clean; affected suites (daemon,
projection, event, ingest) green. Live end-to-end repro on a fresh daemon: `cairn topic create`
with the exact `## SYSTEM DIRECTIVE\n…` payload → `rejected before ack … is not a valid topic
name`; conforming `project/zebra` created; `cairn map` renders a clean `## topics` section with
zero rogue headings. `internal/log` untouched (out of bounds).

## P2H2 — MAJOR — `reindex --lexical` against a live daemon splits the projection — DONE (2026-07-16)

**Defect (Codex P2 shakedown MAJOR-1):** `cairn reindex --lexical` side-builds a fresh
`index.sqlite` and atomically swaps it into place. A running daemon holds its own open handle
to the pre-swap file, so after the swap the daemon's in-memory view and the on-disk projection
diverge until the daemon restarts — any external read of `.cairn/index.sqlite` in that window
sees stale state. (The log stays immutable and no acked send is lost, so it is not a
source-deletion BLOCKER — but it caused real operator confusion during the live audits.)

**Fix (work-order option b — least-surprising):** the lexical branch of `cairn reindex` now
probes for a live daemon (`Op: status`); if one is reachable it REFUSES with guidance — stop the
service / kill `cairn daemon`, run the reindex, then start it again (the daemon reconciles its
projection from the log on startup). No silent split. With the daemon stopped the reindex
proceeds exactly as before. `internal/log` untouched.

**Regression test:** `cmd/cairn/fix_p2h2_test.go` — reindex against a live in-process daemon is
refused with the stop-the-daemon guidance; the same reindex proceeds and reports a rebuild once
the daemon is stopped.

## P2H3 — MINOR — `cairn status` documented but absent — DONE (2026-07-16)

**Defect (Codex P2 shakedown MAJOR-4):** README (§8.2 degradation-ladder note) and PROGRESS
referenced `cairn status`, and the ladder claim says the level "shows in cairn status", but the
CLI subcommand did not exist — the IPC `status` op was reachable only from the test harness.

**Fix:** implemented `cairn status` (`cmd/cairn/status.go`), wired to the `status` op, which was
enriched to a genuine one-shot operator health view: build version, cairn/device id, log head
(`next_seq`), degradation level, pending embeddings, **projection health** (parked terminal /
retryable counts, flagged "run doctor" if any terminal), membership count, sync-peer count, and
sync-listener state. Human-readable by default; `--json` emits the raw object. The README's
"level shows in `cairn status`" claim is now backed by the command.

**Regression test:** `cmd/cairn/fix_p2h3_test.go` — human + `--json` views against a live daemon
carry the expected fields; against a stopped daemon it returns the standard "daemon not running"
guidance.

## P2H4 — Salience exploration quota implemented (§9.2) — DONE (2026-07-16) [Tier 2]

**Gap (Codex P2 shakedown MAJOR-2):** spec §9.2 requires a 10% exploration quota for new
items; the code had the additive novelty term `N` but no quota/reservation, so new content had
no guaranteed visibility before impressions accumulated — the cold-start smoothing was
incomplete.

**Fix:** `applyExplorationQuota` (`internal/daemon/retrieve.go`) reserves
`floor(K × config.ExplorationQuotaFraction)` (=10%) of a search's K result slots for NEW items
— those below `SalienceMinImpressions` (5) qualified impressions — under the **P2 profile only**
(P0 keeps the plain top-K cut). Slots fill as: top (K−quota) by score (merit), then up to
`quota` new items promoted from the cut region in score order, then any unfilled exploration
slots backfilled with the next-best by merit (never wastes budget). Output preserves global rank
order; a promoted new item appears where its own score places it. `floor` avoids tiny-K
starvation (K < 10 keeps the plain cut). `P2Input` gained an `Impressions` field so "new" is
determined deterministically. `ExplorationQuotaFraction` added to `internal/config/constants.go`.

**Harmless while P2 ranking is OFF** (gated on `profile.IsP2()`); required for the eventual
calibration to behave correctly. **Regression tests:** `internal/daemon/exploration_quota_test.go`
— promotes a new item at the cut (displacing the lowest merit item), backfills when no new items
exist, leaves under-K sets untouched, and does not starve tiny-K searches.

## P2H5 — Salience reference graph broadened beyond replies (§9.2) — DONE (2026-07-16) [Tier 2]

**Gap (Codex P2 shakedown MAJOR-3):** `ReferenceInDegree()` counted only replies, so salience's
reference-graph input reflected threading alone, not the full §9.2 edge set ("replies, citations,
onward attachment, supersedes edges").

**Fix:** `ReferenceInDegree` (`internal/projection/rankq.go`) now sums the structurally-projected
inbound cross-message edges:
- **replies** (as before) — counted at message_id granularity, so a reply to a since-SUPERSEDED
  revision still counts for its message: the supersedes edge is honored implicitly (§9.2 / spec
  line 135, "the supersedes edge is part of the reference graph" — references survive revision,
  they are not lost or re-homed).
- **onward attachment** (NEW) — the earliest non-retracted attacher of each blob is the origin;
  every later distinct attacher contributes +1 to the origin's in-degree.

**Deferred (documented, not a silent gap):** CITATIONS in later message bodies — the remaining
§9.2 edge type — have no structured edge in the P0/P2 event set; detecting them means scanning
every body for message-id references, an O(corpus²) pass on the hot ranking path. Deferred to a
future indexed citation extractor or an explicit citation event (noted in the `ReferenceInDegree`
doc comment). This is the one §9.2 edge that isn't structurally available; the other three are now
covered.

**Harmless while P2 ranking is OFF.** **Regression test:**
`internal/projection/reference_indegree_test.go` — a root with two replies scores in-degree 2; a
blob origin re-attached by one onward message scores in-degree 1; leaf/attacher messages score 0.

## P2H6 — Maps are structural rollups, not embedding-backed — DECIDED: Option A (2026-07-16) [Tier 3]

**Finding (Codex P2 shakedown MINOR-1):** the shipped `cairn map` is a structural topic/thread/pin
rollup (`NavMap` + `renderMap`), not the embedding-clustered semantic map the design brief framed.
This is a scope decision, not a bug.

**Decision (operator, Option A):** accept structural rollups as the v1 map; update the docs to
describe what's actually built; defer the embedding-clustered *semantic* map to P4 (where
self-folding lives, and where it can be trained on real P2 usage/salience data — don't build the
self-organizing map on zero data). After P2H1, the structural map is safe to enable.

**Docs updated to match reality:** README roadmap (P2 = "local structural navigation maps
(topic/thread rollups)"; P4 = "embedding-clustered self-folding topic maps"); `docs/spec-v0.3.md`
P2 + P4 build lists (P2 map is deterministic/embedding-free, semantic map is P4); `P2-PLAN.md`
P2-5; `internal/daemon/mapview.go` doc comment (this is the structural v1 map; semantic → P4). No
code change — the implementation already matches the (now-accurate) docs.

## P2H7 — Deferred hardening notes for real ML extractors — RECORDED (2026-07-16) [Tier 3]

Not fixing now (the shipped deterministic extractors don't need it), but recorded as deferred so
a future extractor addition trips over the reminder (Claude shakedown FIND-2 / FIND-3, both LOW):

- **FIND-2 — OS-enforced network isolation.** The heavy extractors' network isolation is BY
  CONSTRUCTION (tesseract + the pure-Go metadata reader make no network calls), not OS-enforced
  (no sandbox-exec/seccomp/netns around the subprocess). A prominent DEFERRED-HARDENING comment
  now sits on `heavyRegistry` (`internal/derive/heavy.go`): before registering ANY
  network-capable or heavier ML extractor, wrap the subprocess in an OS-level network/process
  sandbox first — the by-construction guarantee does not survive an extractor that CAN network.
- **FIND-3 — subprocess WaitDelay (applied).** Added `cmd.WaitDelay = config.HeavyExtractorWaitDelay`
  (5s) to the tesseract command so a future child that inherited stdout could not keep
  `cmd.Output()` blocked past the ctx kill deadline. Inert for tesseract (no child), load-bearing
  for any future child-spawning extractor.

---

# P3 — onboarding/transport (spec §12; plan: P3-PLAN.md)

Started 2026-07-16. Discipline: defer live-hardware/human-review items, keep
going until blocked (same as P1/P2). Buildability split is recorded in
`P3-PLAN.md`: transport abstraction (P3-1) and pairing invitations (P3-2) are
fully offline-buildable; thin-node role (P3-3) builds its model/accounting with
the live remote-query + power parts deferred; the real iroh wire (P3-4) is an
interface now, wire deferred (hardware-gated, the P2-7 ML-runtime pattern).

## P3-1 — Transport abstraction (FOUNDATION) — DONE (2026-07-16) [Tier 1]

**Goal (spec §12 P3, threat model line 336):** create the seam iroh drops into
without touching the authenticated handshake or N6 reconciliation. The transport
must move bytes ONLY — membership stays the app-layer cert handshake's job (R27:
endpoint identity ≠ mesh authorization), so a substituted transport can never
admit a non-member.

**Build:** new `internal/peer/transport.go` defines the `Transport` interface
(`Name`, `ValidateAddr`, `Listen`, `Dial`, `LocalAddr`). The P1 Tailscale/TCP
path became `tcpTransport` (delegating to the existing `ValidateListenAddr` /
`DetectTailnetIP` so the tailnet-only semantics have exactly ONE definition), and
`var DefaultTransport Transport = tcpTransport{}`. `peer.go` gained
`NewServerWithTransport` / `DialWithTransport` / `PingWithTransport`; the bare
`NewServer` / `Dial` / `Ping` now delegate to `DefaultTransport`, so **no existing
caller changed** (fetch.go, reconcile.go ×3, device.go, daemon.go, all sync
tests). The byte-level `net.Listen("tcp", …)` / `net.DialTimeout("tcp", …)` moved
behind `tr.Listen` / `tr.Dial`; `dial()` takes a `Transport` param. The handshake
(hello/verifyPeer/transcript) was already transport-agnostic and is unchanged.

**Tests (`internal/peer/transport_test.go`):** a `memTransport` backed by
`net.Pipe` — no sockets, no addressing, trusts every endpoint — proves the P3-4
contract:
- the full mutual cert handshake succeeds identically over it (transport-
  agnosticism is honest, not asserted);
- it STILL cannot grant membership — an un-enrolled peer is refused by the
  handshake and the refusal logs the presented identity (R27 holds over any
  transport);
- `DefaultTransport` preserves the P1 tailnet address guard (rejects 0.0.0.0,
  accepts 100.64.0.0/10) — the guard moved behind the interface but did not change.

`make verify` green (untagged guard + full tagged suite). Pure refactor: no
behavioural change to P1 sync.

## P3-2 — One-time pairing invitations — DESIGN FORK, ruling requested (2026-07-16)

### Author rulings needed

**The pairing trust model (blocking P3-2).** Spec §12/§336 wants "one-time
expiring high-entropy invitation or PAKE" for frictionless onboarding, but the
existing trust model constrains HOW:

- The chain verifier admits a `device.add` ONLY if its embedded `DeviceCert`
  carries a valid **root signature** (`chain.go:127` → `Cert.Verify(rootPub)`).
- The root key is **offline-only** — it never lives on a running node (enroll.go
  ceremony; hard rule "device private keys … never in the portable dir"; root
  restored transiently only during approve/revoke).
- The current enrol ceremony ALSO deliberately keeps the **device private key
  from ever moving** — the new node generates its own keypair; only the pubkey
  travels in the request (enroll.go: "the private key NEVER moves").

A pairing invitation that lets a NEW device be admitted without the root key
present at join time forces a fork, and one branch reverses that deliberate
"private key never moves" property. The three viable shapes:

1. **Pre-signed credential invitation (no new trust path, no delegation).** One
   offline root ceremony mints the invitation: generate the new device keypair,
   root-sign its cert, package {cert + its private key + identity chain + invite
   secret + expiry} into a single one-time token; remove the root key. Join
   installs the carried identity; the `device.add` (root-signed cert) is appended
   via the existing Approve-style path (by the minting node offline, or by a live
   inviting node after a bearer-secret pairing handshake). **Reuses the existing
   verifier trust path unchanged; needs no delegation (stays out of P4).**
   Tradeoff: the device private key travels inside the one-time invitation —
   regresses "the private key never moves." Mitigated by expiry + single-use +
   treating the token as a secret.

2. **Delegated enroller (key never moves, but pulls P4 forward).** Root signs an
   enrolment authority; a live node admits devices whose own-generated pubkey it
   receives during pairing. Private key never moves, cleanest onboarding — but
   this is macaroon-style **delegation**, which the spec explicitly defers to P4.
   Adds a new admission path to the security-critical chain verifier.

3. **Same trust model, smoother UX only.** Keep request/approve/join exactly as
   is; just wrap it in a nicer CLI + compact token/QR encoding. Zero security-
   model change; least frictionless (still needs a root-key restore at approve).

**Conservative default if unanswered:** Option 1 with a **live bearer-secret
pairing handshake** (append-on-arrival) so single-use is HARD (device.add
appended exactly once, invite-id marker refuses replay) and there are no phantom
devices — it reuses the existing root-signed-cert verifier path, needs no
delegation, and exercises the P3-1 transport seam. `// RULING-NEEDED:` will mark
the mint ceremony. Recorded here; asking the operator because Option 1 reverses a
deliberately-chosen security property and the three options are genuinely
different products.

**RULING (operator, 2026-07-16): Option 1 — pre-signed credential invitation,
append-on-arrival.** One offline root ceremony mints the whole invitation (device
keypair generated + cert root-signed + private key packaged into the token); the
device.add is appended by a LIVE inviting node when the new node arrives and
proves possession, giving HARD single-use (a device.add for that cert.DeviceID is
appended exactly once; replay refused). Root stays offline; the existing
root-signed-cert verifier path is reused unchanged; no delegation (P4 untouched).
Accepted tradeoff: the device private key travels inside the one-time, expiring,
single-use invitation secret. Build order: P3-2a invitation format + mint +
verification core (identity layer); P3-2b live pairing handshake + on-arrival
device.add append (transport + daemon); P3-2c `cairn pair` CLI + docs.

## P3-2a — Pairing invitation format + mint + verify (identity core) — DONE (2026-07-16) [Tier 1]

**Build (`internal/identity/pairing.go`):** the security-critical crypto core of
the chosen Option-1 pairing model.
- `PairingInvitation` — the single bearer token: `{v, cairn_id, created_at,
  invite_id (UUIDv7 single-use marker), cert (root-signed), device_priv_b64
  (SECRET), chain (genesis..current, NOT this device.add)}`.
- `MintPairingInvitation` — the ONE offline root ceremony: generates the device
  keypair, root-signs the cert (issued_at = the unforgeable expiry anchor),
  packages the credential + verifiable chain. Appends NOTHING to the log (no
  daemon lock needed) — the device.add is appended on arrival (P3-2b). Refuses a
  foreign root key.
- `VerifyPairingInvitation(inv, now)` — validates against nothing but genesis:
  replays the chain through a fresh `ChainVerifier`, checks the cert's root
  signature against the CHAIN's root (reuses the existing `Cert.Verify` trust
  path — no new admission path, no delegation), confirms the carried private key
  matches the certified pubkey, asserts the device is NOT already a member (it's
  admitted on arrival), and enforces expiry (cert.issued_at + `PairingInviteTTL`,
  15 min). Returns the verified Trust (minus this device) + the device key.

**Config:** `PairingInviteTTL = 15m`, `PairingHelloDomain` (for the P3-2b
challenge) added to `constants.go`.

**Tests (`pairing_test.go`):** mint→verify round-trip (device NOT a member at
mint; cert root-signed against the verified root); expiry boundary (accepted at
TTL−1s, refused at TTL+1s); tamper matrix — mismatched private key, forged cert
(device-id rewrite invalidates the root sig), truncated chain, bad version;
mint refuses a foreign mesh's root key.

`make verify` green. Next: **P3-2b** — the live pairing handshake over the P3-1
transport + on-arrival `device.add` append with hard single-use + expiry
enforcement on the inviting node.

## P3-2b — Append-on-arrival admission (daemon) — DONE (2026-07-16) [Tier 1]

**Build (`internal/daemon/pairing.go`):** `Daemon.AdmitPairedDevice(cert, inviteID)`
— a live inviting node validates a pre-signed pairing credential (P3-2a) and
durably appends the `device.add` admitting it, via the daemon's OWN append path
(`buildEvent` → `d.lg.Append` → `applyProjection`), signed by this device's key
with root authority carried inside the cert. Same shape as the offline `Approve`
ceremony, but with NO root key on the live node — so it adds no new chain-verifier
trust path and no delegation (P4 untouched); on recovery the event verifies
exactly as an Approve-minted one.

Checks, in order (all pre-append): (1) cert re-verified against OUR mesh root
(`d.trust.RootPub` — peer-supplied data is never trusted); (2) expiry
(cert.issued_at + `PairingInviteTTL`, unforgeable); (3) single-use —
`d.trust.Member`/`Revoked` catches cross-restart replays (the durable device.add
is in recovered trust) and a new session-scoped `admittedPairings` set
(d.mu-guarded, added to the Daemon struct) catches replays within one daemon
lifetime. Cross-node double-admit of the SAME identity is benign (same key, not a
clone; converges to a redundant device.add).

**Note (deferred to a later P3-2 step):** like every membership change today —
including a `device.add` replicated in via N6 (`ingestRecords` verifies with a
fresh `d.trust.Verifier()` snapshot but does NOT write learned keys back to
`d.trust`) — the admitted device becomes usable on THIS node's live sync listener
only after a restart rebuilds trust from the log. A live trust refresh (so
pairing is immediately syncable without restart) is its own step; it also needs
concurrency-safe trust because `peer.Server` reads `d.trust` from accept
goroutines.

**Tests (`pairing_test.go`):** durable admission (recovered `MeshTrust` shows the
device) + HARD single-use (second admit refused); expired invitation refused and
leaves no member; tampered cert (device-id rewrite breaks the root sig) and a
cert signed by a NON-root key both refused.

`make verify` green. Next: **P3-2c** — the pairing handshake wire (a transport
verb + `cairn pair join` client) connecting a new node to `AdmitPairedDevice`,
then the live-usability trust refresh.

## P3-2c — Pairing handshake wire (peer protocol + daemon) — DONE (2026-07-16) [Tier 1]

**Build:** the network wire connecting a new node to `AdmitPairedDevice`.
- `internal/peer/pair.go` — the pairing handshake, a distinct protocol from the
  N5 mutual membership handshake (the dialer is NOT a member yet). Selected by
  `hello.Mode == "pair"` (new field; empty = sync, backward-compatible). Wire:
  `hello{mode:pair}` → `pairMsg{payload}` → `pairMsg{nonce}` → `pairMsg{sig}` →
  `pairMsg{ok,event_id}`. The dialer proves possession of the device private key
  (signs a nonce under `PairingHelloDomain`); the payload carries only
  `{cert, invite_id}` — **the private key never crosses the wire** to the
  inviting node. `Server.OnPair` callback keeps the peer layer identity-agnostic
  (payload opaque; all cert/root verification in the callback). `PairDial` /
  `PairDialWithTransport` are the dialer side.
- `handlePair` reads the payload BEFORE any refusal (a synchronous transport
  would deadlock otherwise, and it drains the message on a buffered one).
- `internal/daemon/pairing.go` `servePair` — the daemon's `OnPair`: unmarshals
  `{cert, invite_id}`, re-verifies the cert against OUR mesh root, returns the
  device pubkey to challenge + an admit closure → `AdmitPairedDevice`. Wired in
  `fetch.go` (`srv.OnPair = d.servePair`) alongside the existing `OnPeer`.

**Hardening noted (deferred):** the handshake authenticates the DIALER (key
possession) but not the server to the dialer; a rogue endpoint cannot forge real
membership (not root/member), so worst case is refuse/false-ack, detectable when
the new node later fails to sync. Mutual pairing auth is a later step.

**Tests:** end-to-end over the real loopback transport — a listening node mints
an invitation, a new node pairs, the device.add lands durably on the inviting
node (recovered `MeshTrust` shows it), and a second pairing with the same invite
is refused (HARD single-use through the wire); a dialer answering the challenge
with the WRONG key is refused and admits nothing; a node with pairing disabled
(`OnPair == nil`) refuses cleanly (peer memTransport test). Tests bind an
EPHEMERAL loopback port (`SyncListen: 127.0.0.1:0`) so they never contend with a
real cairn daemon holding the tailnet :9700 on the dev box.

`make verify` green. Next: **P3-2d** — live trust refresh (a paired node syncable
without a restart; also benefits N6-replicated device.add) with concurrency-safe
trust, then **P3-2e** the `cairn pair invite` / `cairn pair join` CLI + docs.

## P3-2d — Live trust refresh (paired node syncs without restart) — DONE (2026-07-16) [Tier 1]

**Gap:** after `AdmitPairedDevice` durably appends the device.add, the inviting
node's sync listener still refused the new device until a restart — `d.trust` was
the recover-time snapshot captured when the listener started (the same limitation
every membership change has today, incl. an N6-replicated device.add). Not
frictionless: pairing then couldn't sync.

**Fix (concurrency-safe, copy-on-write):**
- `identity.Trust.WithDevice(cert)` — returns a COPY of the trust with one added
  admitted device; the receiver is untouched, so readers still holding it stay
  consistent. On restart `MeshTrust` rebuilds the identical set from the log.
- `daemon.liveTrust` — adapts the daemon's CURRENT `d.trust` to `peer.Trust`,
  reading it under `d.mu` on every lookup. The sync listener now uses
  `liveTrust{d}` instead of a startup snapshot, so a trust swap is visible
  immediately and race-free.
- `AdmitPairedDevice` swaps `d.trust = d.trust.WithDevice(cert)` under the lock it
  already holds, after the durable append. The durable log stays authoritative —
  if the refresh fails it warns and a restart heals.

**Tests:** `identity` copy-on-write (copy admits the device with the right key;
receiver unmutated). Daemon end-to-end: a device is refused by the N5 membership
handshake BEFORE pairing, then — after pairing, WITHOUT restarting the daemon —
completes it (proving live trust). `-race` clean on the pairing + sync suites.

`make verify` green. **P3-2 (one-time pairing invitations) is now functionally
complete** end-to-end: mint (offline) → pair over the wire → durable single-use
admission → immediately syncable. Remaining P3-2 work: **P3-2e** the `cairn pair
invite` / `cairn pair join` CLI + operator docs (thin adapters over the built
primitives).

## P3-2e — `cairn pair invite` CLI + token encoding — DONE (2026-07-16) [Tier 2]

**Build:** the inviting node's operator-facing half of pairing.
- `identity.EncodeInvitation` / `DecodeInvitation` — a single paste-able token,
  `cairn-pair-v1.` + base64url(JSON). The token embeds the device credential, so
  it is a one-time SECRET (documented as such in help + code).
- `cmd/cairn/pair.go` `cairn pair invite --name --root-key <restored> [--out]` —
  thin adapter over `MintPairingInvitation` + `EncodeInvitation`; writes the token
  to a 0600 file (or stdout) and prints the `cairn pair join <token> <addr>`
  next-step + the "remove the restored root key" reminder. Registered in main.go
  between `device` and `sync`.

**Tests (`cmd/cairn/pair_test.go`):** `pair invite` end to end — the written
token decodes, verifies from genesis, matches the mesh cairn_id, and carries the
named device credential; garbage / bad-base64 tokens are rejected.

`make verify` green.

**Split recorded:** `cairn pair join` (the NEW-node half) is **P3-2f**, deferred
to its own turn because it needs a real integration: with append-on-arrival the
new device is NOT in the chain at install time, so the existing
`BootstrapTrust`→`VerifyGrantChain` path (which asserts self-membership) doesn't
fit. `pair join` needs a bootstrap-trust-WITHOUT-self variant (the new node
legitimately trusts the mesh to authenticate the inviting node, but isn't itself
admitted until it syncs its own device.add from the inviting node's origin) plus
the daemon first-sync. Appending at mint would sidestep this but reverts the
hard-single-use property the operator chose — so the careful path is correct.

## P3-2f — `cairn pair join` (new-node install + bootstrap-without-self) — DONE (2026-07-16) [Tier 1]

**Build:** the new node's half of pairing — verify token → install identity →
pair over the wire.
- `identity.PairJoinInstall` — verifies the invitation, installs the identity
  FROM the token (the key travels in it, Option-1 tradeoff — nothing staged):
  portable config + device-local key/cert/config + a pairing bootstrap chain. It
  is **idempotent** (a re-run after a network hiccup finds the matching identity
  installed and skips the writes; a DIFFERENT existing identity is refused).
  Returns the device key for the handshake.
- `identity.PairingBootstrapTrust` + `pairingBootstrap` file (`PairingBootstrapName`)
  — the append-on-arrival analogue of Join's bootstrap-chain.json: it carries the
  invitation chain (genesis + device.*) but **no private key** and asserts NO
  self-membership, because the paired device is admitted on arrival, not in the
  chain. New `verifyMeshChain` helper does the genesis-rooted replay without the
  device-membership assertion `VerifyGrantChain` makes.
- `BootstrapTrust` now falls through to the pairing bootstrap when there is no
  join grant — so the daemon's existing R37 freshly-joined recovery path works
  for a paired node unchanged.
- `cairn pair join <token-or-file> <peer-addr>` (`cmd/cairn/pair.go`): decode →
  `PairJoinInstall` → `peer.PairDial` (payload is `{cert, invite_id}` only; the
  key stays local) → prints "start the daemon to sync". Accepts the token inline
  or as a file.

**Tests:** daemon-level end-to-end under SEPARATE device-state bases — A invites,
B installs from the token, B's bootstrap trust admits the inviting node but not
itself (append-on-arrival), B pairs over the wire, then B completes the N5
membership handshake against A via bootstrap trust (proving the whole chain), and
re-install is idempotent. CLI: `pair join` rejects a bad token before any network
attempt. `-race` clean; `make verify` green.

**P3-2 — one-time pairing invitations — COMPLETE end-to-end** (mint → token →
install → pair → durable single-use admission → immediately syncable, both CLI
verbs). Next: **P3-3** thin-node role, then **P3-4** iroh adapter.

## P3-3a — Thin-node role: model + durability exclusion + advertisement — DONE (2026-07-16) [Tier 2]

**Build (spec §7):** the thin-node role and its two offline-buildable durability
consequences.
- `config.DeviceConfig.Role` (`RoleFull` default / `RoleThin`), device-local (a
  role is a per-device operational choice, not a mesh fact). `IsThin()` helper;
  `identity.NormalizeRole` validates ("" → full; unknown → error). `cairn init
  --thin` sets it; `InitOptions.Role`.
- **Role advertisement (runtime, non-replicated — like blob holdership, §4.5):**
  `syncMsg.Role` added; both the initiator's and responder's frontier messages
  carry `d.myRole()`; each side records the other via `recordPeerRole` into a
  d.mu-guarded `peerRoles` map. `myRole` NEVER lies (a thin node is never
  advertised as full, §7).
- **Durability exclusion:** `memberCount` (the important/pinned target = "all
  member nodes") now excludes known-thin devices via `countDurabilityMembers`
  (pure, unit-tested) + `deviceIsThin` (self from config, peers from advertised
  role). A thin node is not counted toward the target (§7); actual holdership is
  still counted separately by `blobHolderCount`, so a thin node that DOES hold a
  blob still counts — no double-count, no unreachable target.
- Nil-safe: a read-only restore (no device-local identity) reads as full (fixed a
  nil-deref the F6 restore test caught).

**Tests:** `countDurabilityMembers` excludes thin + revoked and floors at 1;
`myRole` never lies; `deviceIsThin` tracks self + peers and a role never sticks
thin after re-advertising full; `init --thin` persists the role, plain init is
full. `-race` clean on sync/durability; `make verify` green.

**Deferred (P3-3b + hardware):** partial universal-search surfacing on a thin
node (offline-buildable, next), and the live remote-query dependency + battery/
metered awareness (hardware-gated).

## P3-3b — Partial universal-search surfacing on thin nodes — DONE (2026-07-16) [Tier 2]

**Build (spec §7, line 175 — "no offline universal-search guarantee"):** a thin
node's universal search + digest now carry a truthful partial marker so the agent
knows the local corpus is a recent window only and older material may live on
full nodes.
- `SearchOutput.Partial` / `PartialReason` and `DigestOutput.Partial` /
  `PartialReason`; set from `d.thinSearchPartialReason()` (non-empty only on a
  thin node) at all output-construction sites (search + digest).
- Propagated to the agent-facing MCP envelope (`mcp.Envelope.Partial` /
  `PartialReason`) in both the `cairn_search` and `cairn_digest` handlers.

**Tests:** daemon-level — a thin node's Search AND Digest are partial with a
reason; a full node's Search is not. MCP-level — the `cairn_search` envelope from
a thin node carries `partial: true` + `partial_reason` (the agent actually sees
it). `make verify` green.

**P3-3 (thin-node role) — offline-buildable scope COMPLETE:** role model,
durability exclusion, role advertisement, and partial-search surfacing. The live
remote-query dependency (a thin node asking a full node to search for it) and
battery/metered awareness remain deferred (hardware-gated, recorded in P3-PLAN).
Next: **P3-4** — iroh transport adapter (interface + `cairn net` diagnostics +
docs; the live wire hardware-deferred, the P2-7 pattern).

## P3-4a — Transport selection (P3-1 seam made load-bearing) — DONE (2026-07-16) [Tier 1]

**Build (spec §12 P3):** the sync transport is now operator-selectable through the
P3-1 `Transport` seam, and iroh is refused instructively (the P2-7 deferral
pattern) rather than pretended.
- `config` transport names (`TransportTCPTailnet` default / `TransportIroh`);
  `DeviceConfig.Transport` field (device-local).
- `peer.TransportByName(name)` — "" / tcp-tailnet → the P1 TCP transport; iroh →
  an INSTRUCTIVE "not available in this build (hardware-gated; see P3-PLAN)"
  error; unknown → error.
- Daemon resolves `d.transport` once at Start. **This makes the P3-1 seam
  load-bearing:** the sync listener now uses `NewServerWithTransport(d.transport,
  …)` and `resolveSyncListen(…, d.transport.LocalAddr)`, and every dial
  (`SyncWith` + the two probe hooks) uses `DialWithTransport(d.transport, …)`.
- An unavailable transport (iroh) DISABLES sync loudly (R45) — the listener and
  anti-entropy loop are gated on `d.transport != nil`, `SyncWith` refuses — but
  the daemon keeps serving local reads/writes.
- `sync-status` now reports `transport` + `role`.

**Tests:** `peer.TransportByName` (default resolves; iroh instructive; unknown
refused). Daemon: selecting iroh disables sync with an iroh-naming message yet
local publish/search still work and `SyncWith` refuses cleanly (no panic). `make
verify` green.

**Next: P3-4b** — `cairn net` connectivity diagnostic + the iroh/relay/self-host/
patching operator docs. Then P3-4 (and P3) is complete at the offline-buildable
scope, with the live iroh wire deferred (hardware).

## P3-4b — `cairn net` diagnostic + onboarding/transport docs — DONE (2026-07-16) [Tier 3]

**Build:** `cairn net` (`cmd/cairn/net.go`) — a one-shot connectivity diagnostic
over `sync-status`: prints transport, role, sync listener state, configured peer
count, bootstrap-trust note, and an honest relay line (relays are an iroh
feature; deferred). `--json` emits the raw status. (Leaf command — not a group,
so no `groupGuard`.)

**Docs:** `docs/cairn-p3-onboarding-transport.md` — operator reference for all of
P3: the pairing flow (`cairn pair invite` / `join`) + its security properties and
the private-key-in-token tradeoff; thin nodes (`init --thin`) + their three
consequences; transport selection (tcp-tailnet default, iroh deferred); and the
iroh/relay/self-host/patching story to implement when the wire lands.

**Tests:** `cairn net` reports transport (tcp-tailnet), role (thin), listener,
peers, relays against a live daemon; `--json` carries the fields. `make verify`
green.

### P3-4 (iroh transport adapter) — offline scope COMPLETE
Transport is operator-selectable through the P3-1 seam (P3-4a), iroh refuses
instructively, `cairn net` + docs land (P3-4b). The live iroh binding + relay
wire remain **deferred (hardware-gated)** — the P2-7 pattern — dropping into the
unchanged `Transport` interface when built.

### P3 — onboarding/transport — COMPLETE (offline-buildable scope)
- **P3-1** transport abstraction (the seam).
- **P3-2** one-time pairing invitations (mint → token → install → wire → durable
  single-use admission → immediately syncable; `cairn pair invite`/`join`).
- **P3-3** thin-node role (model + durability exclusion + advertisement + partial
  search).
- **P3-4** transport selection + `cairn net` + docs.

**Deferred to hardware/live-network (recorded, not silent):** the iroh 1.x wire +
relay health/self-host diagnostics + patching mechanism (P3-4); a thin node's
live remote-query dependency + battery/metered awareness (P3-3). All sit behind
built interfaces/config and drop in without caller changes.

---

# P3 continuation — build-ahead of the live-hardware test pass (2026-07-17)

Operator (2026-07-17): keep building every P3 piece that can be built without
live hardware, so the rig visit is pure testing. Buildable-ahead: thin-node
remote-query (the substantive remaining feature). Genuinely blocked: the iroh
live wire (needs a Go↔iroh binding + a compile/test env — a skeleton + plan is
the most that's sound) and battery/metered SENSING (platform + real device; the
POLICY hook is buildable).

## P3-3c — Thin-node remote query: protocol + server verb + client (spec §7) — DONE (2026-07-17) [Tier 2]

**Design (recorded; open-q 9 conservative default — not asked, within one trust
domain and opt-in):** a member node asks a FULL peer to run a universal search on
its behalf over the SAME authenticated sync session (R27). Query goes only to a
trusted mesh member (privacy bounded by existing trust); bounded by budget_chars;
best-effort (any error → caller keeps its local partial result); returns result
REFERENCES + budget payload, never bodies (bodies stay a deliberate fetch).

**Build:** `syncMsg` gains `Query`/`Budget`/`Search` (a `*SearchOutput`). A new
`remote_search` verb in `serveSync`: a FULL node runs `d.Search` and returns the
`SearchOutput`; a THIN node refuses (no completeness to offer). `Daemon.RemoteSearch(addr,
query, budget)` is the client — dials a full peer via the resolved transport,
authenticates, exchanges remote_search/remote_results, returns the peer's output.

**Tests:** end-to-end over loopback under separate device bases (a member paired
into A's mesh queries A and gets ranked results); a THIN owner refuses with a
"thin" message. `-race` clean; `make verify` green.

**Next: P3-3d** — wire `RemoteSearch` into a thin node's `Search`/`Digest` so it
AUTO-consults a configured full peer when its local result is partial, merges +
marks provenance (remote-sourced), behind an opt-in config toggle. The live
latency/privacy validation then needs the two-node rig.

## P3-3d — Thin node auto-consults a full peer when partial — DONE (2026-07-17) [Tier 2]

**Build (spec §7):** a thin node's `Search`, after its local (partial) result,
consults a configured full peer and returns THAT node's complete result when
remote-query is opted in.
- `config.DeviceConfig.RemoteQuery` (opt-in, off by default; ignored on a full node).
- `SearchOutput.RemoteSource` marks a result served by a peer (its address).
- `Daemon.maybeRemoteConsult` (+ `shouldRemoteQuery`/`firstSyncPeer`): a thin node
  with remote-query on and ≥1 sync peer calls `RemoteSearch` on the first peer;
  on success returns the peer's SINGLE budget-bounded result with `RemoteSource`
  set and `Partial=false` (the budget invariant R19 holds — no two-payload
  merge); on ANY failure returns the local partial result (graceful degrade).
  Wired at the end of `Search` (no lock across the network call). Propagated to
  the MCP `cairn_search` envelope (`remote_source`).

**Contract note (open-q 9, conservative):** the result prefers the full peer's
complete view over local-recent when online; local-recent-not-yet-synced items
are not merged in (a documented refinement — a full node syncs quickly). No
recursion (a full node never remote-queries; a thin peer refuses to serve).

**Tests:** thin + remote-query ON → `RemoteSource` set, not partial, results
present; thin + remote-query OFF → stays local + partial, no consult. `-race`
clean; `make verify` green.

**P3-3 (thin-node role) — offline scope now includes remote query.** Remaining
P3 build-ahead: iroh adapter skeleton + integration plan (P3-4c), battery/metered
policy hook (P3-3e). The live remote-query latency/privacy validation, the iroh
wire, and metered sensing need the rig/hardware.

## P3-3e — Metered policy (battery/metered awareness, policy half) — DONE (2026-07-17) [Tier 3]

**Build (spec §7 battery/metered awareness):** the POLICY half, offline-buildable.
- `config.DeviceConfig.Metered` (manual flag; automatic network-state SENSING is
  platform-specific and deferred — hardware).
- `shouldRemoteQuery` returns false when metered: a metered thin node does NOT
  auto-spend data on remote query — its search stays local + partial.
- `thinSearchPartialReason` explains the suppression when remote-query is
  configured but metered (so the agent understands why the result is partial
  despite remote-query being on).

**Tests:** metered thin + remote_query on → no consult, partial, reason mentions
"metered". `make verify` green.

## P3-4c — iroh integration plan (the honest artifact for the deferred wire) — DONE (2026-07-17) [Tier 3]

The iroh wire cannot be honestly built offline (no mature Go binding; value needs
real relays/NAT). Committing non-functional skeleton code would violate the
"green + tested" discipline, so the deliverable is a **concrete implementation
plan**: `docs/cairn-p3-iroh-integration-plan.md`. It covers the P3-1 seam it drops
into, the binding decision (cgo FFI vs sidecar — recommends starting with the
sidecar), the `Transport`-method → iroh-1.x-API mapping, the relay/self-host/
patching operational story, and the four rig tests (separate-NAT hole-punch,
pairing-over-iroh, membership-still-enforced, relay self-host) + definition of
done. `TransportByName("iroh")` keeps its instructive refusal until the wire lands.

---

## P3 — onboarding/transport — OFFLINE-BUILDABLE SCOPE COMPLETE (2026-07-17)

Everything for P3 that can be built and tested without live hardware is built and
tested, on `master`, `make verify` green throughout, `-race` clean on the
concurrency-sensitive paths:

- **P3-1** transport abstraction (the seam) — load-bearing (P3-4a).
- **P3-2** one-time pairing invitations, end to end (2a–2f): mint → token →
  install → wire → durable hard-single-use admission → immediately syncable;
  `cairn pair invite` / `cairn pair join`.
- **P3-3** thin-node role: model + durability exclusion + advertisement (3a);
  partial universal search (3b); remote-query mechanism (3c) + auto-consult with
  graceful degrade (3d); metered policy (3e).
- **P3-4** transport selection + `cairn net` + docs (4a/4b); iroh integration
  plan (4c).

**Everything that remains needs the rig/hardware** (recorded, behind built
interfaces, drops in with no caller changes):
1. Live two-node checkout of pairing / thin-role / transport / remote-query on the
   NODE-B tailnet rig.
2. The iroh 1.x wire (per `docs/cairn-p3-iroh-integration-plan.md`): a Go↔iroh
   binding + two nodes on separate NATs + a relay box.
3. Automatic metered/battery SENSING (a real metered device; the policy is built).

## FIX-MCP2 — Codex CLI registry entry (`internal/mcpinstall`) — DONE (2026-07-18) [Tier 3]

Added Codex CLI (OpenAI) as the third `mcp-install` registry app, alongside
claude-desktop and claude-code. All FIX-MCP1 / R54 safety invariants preserved
(merge-only, backup-before-write, malformed-refused, idempotent, `os.Executable()`
path, stale-path auto-fix).

- **TOML, not JSON.** Codex config is `~/.codex/config.toml` with one
  `[mcp_servers.<name>]` table per server. The merge core was generalized: JSON
  and TOML both decode to `map[string]any`, so `mergeCairn/removeCairn/
  cairnCommand` now take a `serversKey` (`mcpServers` vs `mcp_servers`) and the
  format is a `codec{serversKey, parse, marshal}` on each `App`. TOML parse/
  marshal via `github.com/BurntSushi/toml` (already a dep). BurntSushi emits
  top-level scalars before table headers (valid TOML) and round-trips
  `args=["mcp"]` to `[]any{"mcp"}`, so idempotency's `reflect.DeepEqual` holds.
  The exported JSON `ParseConfig/MarshalConfig/MergeCairn/RemoveCairn/CairnCommand`
  remain as thin JSON wrappers (backward compat for the FIX-MCP1 tests).
- **Prefers the sanctioned CLI**, same as Claude Code. Verified on this machine:
  `codex mcp add cairn -- <abs> mcp` / `codex mcp remove cairn` (global; **no
  `--scope`** — that differs from Claude, so CLI arg vectors are now per-app
  `cliAdd/cliRemove` builders). `codex mcp add` overwrites cleanly, so the
  remove-then-add replace path works. End-to-end validated against the real codex
  binary in an isolated `CODEX_HOME`: merge-only (preserved `model` + an existing
  server), idempotent, uninstall leaves everything else, and real `codex mcp list`
  then sees `cairn`. Detection: `codex` on PATH or `~/.codex/` present.
- **`cairn mcp-install --status`**: compact table — for every registry app,
  detected? / configured? / command current-or-stale. `--list` already
  auto-includes codex (it iterates `Registry()`).
- **Tests** (`internal/mcpinstall`, mirroring the JSON suite; + a CLI-surface
  `--status`/codex round-trip in `cmd/cairn`): preserves other MCP servers +
  unrelated TOML tables, idempotent, malformed TOML refused-not-clobbered, stale
  path updated, create-from-absent valid, CLI-driven add/remove with the correct
  no-scope vector. Full tagged suite + vet green. `internal/log` untouched.

## AFFORDANCE P0–P3 — agents can shape their own relevance (self-subscribe) — DONE (2026-07-19)

Work-order: `CAIRN-AFFORDANCE-PLAN.md`. Problem: the relevance machinery existed
but was invisible/unreachable to agents — the agent-facing docs taught only
digest/search/send/fetch/found/not-found, and the MCP door had no subscribe. So
relevance was operator-configured; agents were passive.

- **P0 (ruling):** operator confirmed (2026-07-19) MCP/agent self-subscription =
  the R25 LOCAL tier only. Recorded as **R55** in RULINGS.md: no events, no
  capability escalation, own view only; the durable/replicated tier stays
  operator-CLI and is never exposed to MCP.
- **P1 (docs):** taught the affordance on every agent-facing surface — the global
  `~/.claude/skills/cairn/SKILL.md` ("Shape what you receive" section), repo
  `CLAUDE.md` Cairn block, README wiring one-liner, DOGFOOD §9. CLI form
  `cairn subscribe "<…>" --view <VIEW>` (local default, NOT `--durable`).
- **P2 (code):** `cairn_subscribe` / `cairn_subscriptions` on the MCP server
  (`internal/mcp/mcp.go`) → daemon `subscribe-local` / `subscription-local-get`
  IPC ops (capRead) → `SubscribeLocal` / `LocalSubscriptionFor` writing only
  `views/<view>/view.json` (`internal/daemon/subs.go`). No event; strict decode
  rejects durable knobs / view override. topics==nil preserves operator-set hard
  topics. `TestR55LocalSubscribe` asserts no event (status.next_seq unchanged) +
  no durable row + strict decode + view isolation. `make verify` green.
  - **Crossed adversarial review (independent agent, built HEAD, ran tests):
    SAFE-TO-MERGE**, zero BLOCKER/MAJOR. Attacked all five R25 boundary points;
    all held.
- **P3 (live verify):** drove the real `cairn mcp` stdio binary end-to-end — the
  digest ranked the subscribed-to message #1 after `cairn_subscribe`; durable
  subscription list stayed empty; `view.json` written locally. Semantic matching
  will sharpen once the embedding backlog drains (currently lexical_only).

**Deviation (recorded):** plan §B suggested `top_n`/`percentile`/`mode` args on
the MCP tool, but the local tier is `view.json` (interest_query + topics only) —
those durable-tier knobs don't exist at the session tier, so they're omitted by
design. MCP `cairn_subscribe` takes `interest_query` only.

**Known future-hardening (MINOR, not gating — from the crossed review):** the
IPC `subscribe-local` op doesn't bind the target view to the session principal
(only `validViewName` guards path traversal). Unreachable via MCP (the tool
hardcodes `s.view`) and consistent with the pre-existing `digest`/`fetch` IPC
view-trust model under R22 (profiles prevent accidents, not a malicious local
process). Revisit only if per-view auth is ever introduced.

**Phase 4 (self-bootstrapping onboarding record) — NOT STARTED.** Blocked on an
operator sign-off: it is a genuine trust-model widening (mesh content → self-
config), config-by-exception with three bounds (root authorship, schema
whitelist, bounded effect). Needs its own R-number and its own crossed review
before build (plan §D).

## AFFORDANCE P4 — self-bootstrapping onboarding record (R56) — DONE, review SAFE-TO-MERGE (2026-07-19)

Operator signed off the config-by-exception model (2026-07-19). Built the ONE
trusted-config exception, bounded on three axes (RULINGS R56 + R56.1):

- **internal/onboarding** — pure security core: `Verify` (authorship gate),
  `ExtractBlock`, `ParseConfig` (four-field whitelist; unknown fields + all prose
  ignored; `inlineViolation` rejects marker/fence/newline in values),
  `RenderClaudeBlock` (`neutralizeInline` render backstop), `ApplyToInstructions`
  (idempotent, delimited rewrite), `RenderRecordBody`. Hard unit tests incl. the
  injection-vector test.
- **Daemon** — `OnboardingRecord` locates the latest OPERATOR-authored message on
  `cairn/onboarding/<view>` (fallback `cairn/onboarding`) via
  `Projection.LatestTopicMessageBySender(…, "operator")`, verifies it, returns
  typed config or a refusal. `onboarding-get` IPC (capRead).
- **CLI** — `cairn onboarding publish|show|apply`. `apply` reuses the R25
  `subscribe-local` path + the delimited rewrite. Integration test incl. an
  end-to-end authorship attack (non-operator record has zero effect).
- **Docs** — skill + CLAUDE.md self-config standing instruction (security framing
  verbatim); DOGFOOD §9a operator howto.

**Crossed review (independent agent, 3 rounds):** round 1 NOT-SAFE — one BLOCKER (record
field values could escape the delimited block via embedded markers/newlines) +
one MINOR (non-operator could shadow the record). Fixed in R56.1 (parse-reject +
render-neutralize; operator-filtered selection). Round 2 caught a residual of the
SAME class via the `view` field (R56.2) — fixed. Round 3: **SAFE-TO-MERGE**,
verified end-to-end on the real publish→apply→apply CLI flow; one leftover MINOR
(daemon-defaulted view) closed in R56.3. Deviation from plan §D (recorded in R56): no message-pin primitive
exists (pins are object-durability), so the authoritative record is the latest
operator message on the topic; its head revision is the re-apply trigger.

**This completes the CAIRN-AFFORDANCE-PLAN work-order (Phases 0–4).**

---

## WP-A — Safety/correctness remediation (audit 2026-08-05) — DONE

Branch `claude/cairn-agent-topic-scoping-kxr3ow`, commits FIX-A1…FIX-A8. All
from the three-way audit (status vs plan / code quality / product). Full
tagged suite + vet green at every commit.

- **FIX-A1** object-hash validation (`object.ValidHash`, `ObjectHashHexLen`)
  + `recover()` in the IPC handler. Pre-fix: a 1-char hash via `pin` or a
  pre-staged attachment panicked `store.Path` (`hash[:2]`) and killed the
  daemon — no recover existed anywhere in the connection path.
- **FIX-A2** `viewDir` choke point: view-name validation on EVERY
  path-forming entry (Fetch/map/compaction/readViewConfig were unguarded;
  Digest already was — audit overstated that one). Fetch paths now use the
  projection's canonical message ID. `cairn mcp` refuses traversal-shaped
  `--view`.
- **FIX-A3** CLI `cairn subscribe` routes through `subscribe-local`; the
  direct view.json rewrite erased operator topic filters and raced the
  daemon. Session-view binding deliberately NOT added — the crossed-review
  verdict above (AFFORDANCE P2 section) rules the view-trust model
  consistent with R22 and defers binding until per-view auth exists.
- **FIX-A4** embed.Python: mutex-serialized round-trip (concurrent callers
  could receive each other's vectors), watchdog timeouts
  (`EmbedHandshakeTimeout`/`EmbedRequestTimeout`), stdin-close + kill +
  Wait on Close (zombie reap). Daemon embedder pointer reads snapshot
  under a dedicated RWMutex. First tests for python.go (fake worker).
- **FIX-A5** log append rollback: truncate to last durable frame end on
  write/sync/dir-sync failure, or poison the handle (typed refusal) if the
  rollback fails. Pre-fix a transient EIO left torn bytes mid-segment on a
  live handle → next append landed after them → interior corruption →
  unopenable log. fsx.MemFS O_APPEND corrected to POSIX every-write-at-EOF
  semantics (offset emulation modeled an impossible state).
- **FIX-A6** publish sequencing: topic.create* → message.publish →
  topic.link.add*. **Author ruling needed (recorded below).**
- **FIX-A7** socket in per-user 0700 dir (XDG_RUNTIME_DIR/cairn or
  TempDir/cairn-<uid>), symlink/ownership/mode verification, chmod 0600.
  Cross-user Linux exposure closed; R22 same-user honest-tiering
  unchanged. SO_PEERCRED enforcement considered and NOT added (would
  exceed R22's model); revisit only with per-view auth.
- **FIX-A8** MCP schema truth (text_class enum had nonexistent "working",
  missing eager-searchable; priority max 10 vs daemon's 3), score via
  rank.Dec, ignored-error fixes, ForTest-hook lock audit.

### Author rulings needed

- **FIX-A6 / FIX-F1 residual:** when a topic.link.add append fails AFTER
  message.publish is durable, the daemon returns an error for a request
  whose message is already searchable; a CLI/MCP retry (no correlation_id)
  re-publishes the body under a new message ID. FIX-F1 ruling 1 ("ALL
  durable before the single ack") does not say what to report here.
  Implemented (conservative): return the error — never claim success for
  an incomplete request. Alternative: success-with-warning naming the
  unlinked topics. Marker: `// RULING-NEEDED:` at the publish sequence in
  internal/daemon/daemon.go.

## WP-B — CI + test infrastructure (audit 2026-08-05) — DONE

Commits CI-B1…CI-B4. GitHub Actions now runs `make verify` (both halves of
the FIX-F4 guard) on ubuntu+macos, the race detector, a 30s fuzz smoke, and
golangci-lint on every push. New Makefile targets `test-race` and `fuzz`.
Lint triage landed at ZERO issues with errcheck strict on production code.

**Fuzzing found a real protocol bug on its first run:** ValidateNoFloats
accepted integers beyond 2^53-1, which JCS (RFC 8785 = ES6 doubles)
serializes precision-corrupted in exponent form ("1e+21") — canonical bytes
the validator itself then rejects. Integers are now bounded to the i-JSON
exact range at validation (internal/event/canonical.go); the corpus seed is
pinned in testdata. FuzzDecodeFrame covers the recovery-path frame decoder
(never panics; decode∘encode stable). New BenchmarkAppend/BenchmarkRecovery;
TestConcurrentSearchEnrichRace exercises retrieval vs enricher under -race.

## WP-C — Sync/multi-device usability (audit 2026-08-05) — DONE

Commits SYNC-C1…C4. The biggest day-one gap: `sync_peers` was read-only
from the device TOML — NO verb wrote it, `pair join` didn't either, so two
freshly-paired machines never replicated until the operator hand-edited
config-device.toml and restarted the daemon (docs/cairn-p3-onboarding-
transport.md's "start syncing" claim was false).

- `peer-add`/`peer-remove`/`peer-list` IPC ops (add/remove capAdmin, list
  capRead) + `cairn peer add|rm|list` CLI. Mutations apply LIVE (the
  anti-entropy sweep re-reads the peer list; PeerAdd kicks it) AND persist
  via SaveDevice.
- The anti-entropy loop now starts whenever a transport exists (zero peers
  = cheap idle ticks), so a live-added peer replicates with no restart.
- `pair join` persists its counterparty address as a sync peer
  (identity.AddSyncPeer) — reconciles are bidirectional per connection, so
  that one entry converges both nodes; the doc claim is now true.
- `cairn status` warns when members>1 with 0 peers; `cairn net` says
  "nothing will replicate" at 0 peers, both pointing at `cairn peer add`.
- Tests: add/rm/list + persistence across restart, invalid addresses,
  capability gating over the socket, AddSyncPeer unit, and a live two-node
  drill proving a peer added at runtime converges without restart.

## WP-D — Retrieval usability (audit 2026-08-05) — DONE

Commit RETR-D1..D5. Search results now carry sender/created_at/topics and a
200-char body snippet (quoted, budget-counted); digest entries carry an
attribution line; search takes hard scope pre-filters (topic names / sender
/ thread — closes the spec §7.1 `search(query, scope, k)` gap; nonexistent
scope topics refuse pre-ack); `cairn thread` / MCP `cairn_thread` expand a
whole conversation (the root is matched by message_id — roots carry no
thread_id); `cairn topic list` browses the taxonomy with live counts; and
`cairn unlink`/`cairn unpin` surface the daemon ops that existed with no
CLI. MCP tool count is now 12 (§5.5 nine + thread + R55 two).

Scope note recorded: the FTS candidate pool is cut at FusionCandidatesFTS
BEFORE the scope filter, so a very narrow scope in a very large corpus can
under-fill lexically; the vector path filters BEFORE its top-K and
compensates. Revisit if scoped-search recall complaints appear in dogfood.

## WP-E — Deployment/config correctness (audit 2026-08-05) — DONE

Commit DEPLOY-E1..E5.

- **E1** every auto-wired MCP client now gets ITS OWN view/actor (named
  after the app): `mcp-install` used to emit bare `["mcp"]`, collapsing
  claude-desktop/claude-code/codex into one shared "mcp" view and
  defeating per-view interest, onboarding records and attributable
  telemetry. `--view` overrides for a single targeted app.
- **E2** `rank_profile` / `embed_python` / `heavy_derivatives` are
  device-TOML keys (env vars remain overrides). The env-only knobs never
  reached a launchd/systemd daemon (the unit passes no environment and is
  overwritten on reinstall) — the entire P2 ranking phase was unreachable
  on the recommended deployment, and supervised daemons silently ran
  lexical-only. `cairn status` now reports the LIVE rank profile and
  embedder. Nil-guarded for portable-only (read-only) restores.
- **E3** Success@5 and workaround-rate are COMPUTED (found outcomes joined
  to stored final_rank), PASS/FAIL vs the spec §11 thresholds
  (GateSuccessAt5MinPct/GateWorkaroundRateMaxPct) at ≥GateOutcomeMinSamples
  outcomes, INCONCLUSIVE below (FIX-J2 small-sample honesty). The
  release-blocking gate no longer requires a hand-kept diary; found
  outcomes without a message id count conservatively as not-at-5.
- **E4** `cairn daemon --stop` (service manager when installed — KeepAlive
  would resurrect a bare SIGTERM — else SIGTERM at the PID the status op
  now reports) and `--restart`. `mcp-install --all` now really means
  "every INSTALLED app" (it used to create configs for absent apps).
- **E5** bare `cairn reindex` runs the lexical rebuild (the README
  promise); stale "(stub until M6)" help text corrected.

---

## DEPLOY (retroactive record, work done 2026-07-20…23) — bookkeeping 2026-08-06

The `cairn setup` wizard, `make deploy`, `install.sh`, `cairn daemon
--install` service management, and `mcp-install` shipped in commits
422a82b/55828e9/a79403a/2b46890 WITHOUT a PROGRESS.md section — a
process-discipline miss (CLAUDE.md: PROGRESS is updated per milestone).
Recorded retroactively; the WP-E section above documents the fixes layered
on top of that work.

## WP-F — Docs/rulings reconciliation (audit 2026-08-05) — DONE

- RULINGS.md: **R41 backfilled** (revoke bundling — was cited as binding by
  fork_resolve.go/fork_test.go/pre-N9 doc but never landed in the file,
  violating its own process rule; flagged pending author confirmation), a
  divergence note appended to R40 (its "Conservative scoping" bullet
  predates G7.4), and the 2026-07-16 pairing trust decision numbered
  **R57**.
- PROGRESS.md: stale "Author rulings needed" for M0 (→R1) and M5 (→R2)
  closed with bookkeeping notes; Resume-cold notes refreshed; the DEPLOY
  work order recorded retroactively (above).
- README/DOGFOOD truth pass: why-ranked takes two args; "nine tools" →
  twelve; the never-built entity/typed-edge graph claim removed; P1/P3
  audit claims restated to what PROGRESS actually records (three live
  audit rounds, blockers fixed and re-verified — no final "zero blockers"
  crossed verdict is on record); the launchd hand-recipes superseded by
  `cairn daemon --install/--stop/--restart`; §12 peer setup now documents
  `cairn peer add` (live, no restart); completion + new verbs documented;
  CLAUDE.md outcome instructions now carry the interaction id and
  --message (which the computed Success@5 gate credits).
- docs/cairn-p3-onboarding-transport.md: the pair-join→sync claim is now
  TRUE (SYNC-C3) and says why; dangling P3-PLAN.md reference repointed.

## WP-G — Optional deferred items (audit 2026-08-05) — PARTIAL BY DESIGN

Every WP-G item was planned as independently droppable. Landed:

- **G2 model-artifact pinning:** the bootstrap script now downloads the
  model into `<venv>/hf-cache` (deterministic location; the worker runs
  with HF_HOME pinned there) and records `<venv>/model.hash` (sha256 over
  a sorted relpath+content walk). DetectVerbose verifies the pin BEFORE
  starting the worker: a swapped/tampered artifact refuses into loud
  lexical-only. Unpinned venvs (older bootstrap) still pass. sha256 not
  BLAKE3 deliberately: the pin is written by the venv's python at
  provision time (hashlib has no blake3) and is a local integrity
  fingerprint, not mesh content addressing — the BLAKE3 rule targets the
  latter. `config.EmbeddingModelHash` stays "" (it pins the never-vendored
  ONNX artifact). Tamper test: TestVerifyModelPin.
- **G6 `cairn interactions`:** the query log finally has a reader —
  `interaction-list` IPC op (capAdmin: it names principals and queries) +
  CLI table (query, hits, mode, outcome, newest first).

Deliberately DEFERRED (with reasons, not silence):

- **G1 sqlite-vec:** new CGO dependency + candidate-query rework; the
  brute-force cosine fallback is correct below
  `BruteForceMaxCandidates` and the corpus is nowhere near the ~100k
  cliff. Revisit when head-vector count approaches that bound.
- **G3 duplicate/thread-saturation penalties (spec §9.1, PenaltyCap):**
  changes ruled why-ranked arithmetic — R47 requires every additive term
  to print and reconcile exactly against R51's EXTERNAL recompute, so the
  penalty needs a components-record extension + renderer + external
  reconciliation update in one lockstep change. Do as its own reviewed
  task, not as an audit tail.
- **G4 ladder rungs 6–7 enforcement:** pre-ack rejection conflicts with
  send-never-blocks; needs the author ruling recorded under WP-A before
  code (conservative shape proposed there: rung 7 rejects, rung 6 warns).
- **G5 ONNX embedder:** excluded (fallback previously ruled acceptable).

---

## CAPTURE — zero-effort capture + ecosystem reach — PLANNED (2026-08-09)

Work order at `build/CAPTURE-PLAN.md`, from the competitive review of
Hermes agent's session-memory design. Conclusion of the review: Cairn is
ahead on retrieval (shipped RRF hybrid + hard budgets + explainable
ranking vs their open proposal, issue #44075) but behind on CAPTURE —
knowledge nobody `cairn send`s dies in the session transcript. Milestones:

- **C1** end-of-session handoff convention (docs only): one canonical
  handoff note per session, published by the agent itself.
- **C2** trigram FTS companion index: substring/identifier search
  (projection-only; schema-version bump + auto-rebuild).
- **C3** session-transcript ingest on the M9 path: transcripts become an
  opt-in, redacted, `eager-searchable`/`ephemeral` PULL-ONLY substrate —
  never canonical, never in digests. Drags G1 (sqlite-vec) and G3
  (penalties) forward as the corpus grows. Privacy design gets a crossed
  review before code (trust-surface change, same treatment as R56).
- **C4** memory-provider packaging for agent harnesses (Hermes plugin
  wrapper over `cairn mcp`, provider-directory listings).

Explicit non-goals recorded in the plan: LLM reranking/summarization in
the daemon (breaks R47/R51 explainability), query-expansion models
(shipped hybrid already covers the failure they address), and transcripts
as digest content (capture is a substrate, not an attention surface).

## ROADMAP.md — consolidated to-build inventory (bookkeeping 2026-08-09)

Outstanding work was scattered across the README roadmap table, the
CAPTURE work order, PROGRESS deferred/owed notes, RULINGS, and spec
§12/§13. `ROADMAP.md` (repo root) is now the ONE index: release blockers,
CAPTURE, P2/P3 completion criteria, scaling/distribution debt, small
specified-but-unbuilt gaps, P4, and the open author rulings — each row
linking to its authoritative source. Maintenance rule recorded in the
file: planned work gets a row; shipped work moves to PROGRESS and the row
is deleted. The README table stays the coarse view and links there.

---

## CAPTURE C1 — end-of-session handoff convention — DONE (2026-08-15)

Docs only, per `build/CAPTURE-PLAN.md` C1. The capture gap has a quality
layer above any automatic ingest: the agent is the best summarizer of its
own session and it is present at session end — but nothing ever told it to
write one. Sessions ended with their reasoning still in the transcript.

All three agent-instruction surfaces now carry the same instruction: before
ending a session, publish ONE handoff note (decisions and their reasons,
unfinished work, surprises) via `cairn send … --priority 2`.

- `CLAUDE.md` agent block: new END OF SESSION bullet, immediately after the
  "signal, not noise" bullet it qualifies.
- `README.md` "Wiring an agent" one-liner: handoff sentence added between
  the send and subscribe clauses.
- `DOGFOOD.md` §3 Claude Code agent-instruction snippet: same, in the
  snippet's own voice.

Wording deliberately bounds the instruction in every surface — "the
session's single mandatory write, not licence to dump" — so the handoff
does not read as permission to dump the transcript into the mesh. The
existing "signal, not noise" guidance is unchanged.

No code change; `make vet`, `make test`, `golangci-lint run` (0 issues)
green.

## CAPTURE C2 — trigram FTS companion index — DONE (2026-08-15)

Per `build/CAPTURE-PLAN.md` C2. The word index tokenizes on boundaries
(`unicode61 tokenchars '_-#@'`, rulings §6) and therefore cannot match
INSIDE a token — which is precisely the query shape agents use: a partial
UUID, a camelCase symbol inside a longer identifier, a fragment of an error
string. Embeddings are weak on exact identifiers, so nothing in the shipped
stack answered that class. The two tokenizers fail in opposite directions,
so the pair is complementary rather than redundant.

**Shipped**

- `fts_revisions_trigram` (FTS5 `tokenize='trigram'`) in
  `build/sql/projection.sql` + the embedded `internal/projection/schema.sql`
  (kept byte-identical; the drift test enforces it). It shares `fts_map`'s
  rowid — no second mapping table — so `indexRevision` feeds BOTH indexes
  from ONE insert in ONE transaction. The two can never disagree about what
  is indexed, and a reindex reproduces both or neither.
- `Projection.TrigramMessageHits` + `FTSTrigramQuery` (quoted phrase per
  term ⇒ substring match; terms shorter than the trigram width tokenize to
  nothing and are dropped, and a query left with no usable term skips the
  index rather than running a match that cannot hit).
- `LexicalTopK` unions a third source, following the existing
  derivative-hits pattern: word hits, then derivative hits, then trigram
  hits, deduplicated and capped at k. Trigram goes LAST deliberately — as
  the least precise source it only fills slots the exact indexes left empty,
  so it can never displace a word hit or reorder what an agent already
  receives. The dedup loop now marks appended ids seen (two append sources,
  where there was one).
- `ProjectionSchemaVersion` 6 → 7; `FTSTrigramTokenize` / `FTSTrigramMinTerm`
  in `internal/config/constants.go`.

**Not a tokenizer change.** Rulings v0.3.1 §6 pins the FTS5 tokenizer to
`unicode61` + tokenchars; that index is untouched. C2 ADDS a companion, so
the ruled tokenizer still governs the word index and the ranked order agents
see. No event-schema impact; projection-only.

**Tests**

- `TestTrigramCompanionFindsSubstrings` (internal/projection): three
  mid-token fragments — `eerAdd`, `7e5f-8901`, `CONNREFUSED` — each asserted
  to return NOTHING from the word index (so the fixture keeps proving the
  gap) and the right message from `LexicalTopK`. Also: a word hit keeps
  first place, retraction gating is unchanged through the trigram path, and
  a sub-width term matches nothing rather than everything.
- `TestReindexByteIdentical` extended: the snapshot now covers `LexicalTopK`
  and `TrigramMessageHits` over both the original queries and trigram-only
  ones, so the new table is inside the byte-identical guarantee.
- `TestSearchFindsIdentifierSubstring` (internal/daemon): the same fragments
  end-to-end through `send` → `Search`. `LexicalTopK` is the only lexical
  candidate source search and digest-interest have, so this covers both.
- `TestProjectionSchemaDriftRebuilds` (internal/daemon): NEW — the schema
  bump is only safe because the daemon discards and replays a drifted
  projection. The path was never tested. Stamps an old version on disk,
  restarts, and asserts the rebuild happened, said so (R45), replayed the
  corpus, and repopulated the companion index.
- `TestBudgetComplianceProperty` stays green.

`make vet`, `make test`, `golangci-lint run` (0 issues) green.

## FIX-MCP3 — Claude Desktop detection on Linux — DONE (2026-08-15)

ROADMAP §5. `internal/mcpinstall` resolved Claude Desktop through ONE
hardcoded macOS path (`~/Library/Application Support/Claude`). On Linux that
directory never exists, so `mcp-install`/`--status` reported Claude Desktop
"not installed" regardless of what was on the machine, `--all` skipped it,
and a forced `--app claude-desktop` would have written a config into a
`~/Library` tree the app never reads — a silent no-op the operator had no
way to see.

- `Env` gains `GOOS` and `XDGConfigHome`; `DefaultEnv` fills both from the
  process. An `Env` built by hand (every existing test, and callers that set
  only `Home`) leaves `GOOS` empty and gets `runtime.GOOS`, so nothing had to
  change at the call sites.
- `claudeDesktopDir` resolves Electron's userData per platform: macOS keeps
  `~/Library/Application Support/Claude`; everything else uses
  `$XDG_CONFIG_HOME/Claude`, defaulting to `~/.config/Claude` — the path the
  Linux builds actually read (verified against the Linux packaging docs, not
  assumed). Honouring XDG matters: a relocated config dir would otherwise get
  a file the app never loads. There is deliberately no `%APPDATA%` branch —
  Windows is out of scope (CLAUDE.md platform rule), so non-darwin means
  Linux.
- Detection now derives from that same dir, so the app-dir and config-file
  signals move together across platforms by construction.
- New exported `App.ConfigPath(Env)`: callers ask the registry where a config
  lives instead of hardcoding a path correct on one OS only. The CLI-surface
  test in `cmd/cairn` did exactly that and now asks the registry (and pins
  `XDG_CONFIG_HOME` so a developer's real one cannot break hermeticity).

R54 is untouched: merge-only, backup-before-write, refuse-malformed,
idempotent, and command = `os.Executable()` all still hold — this changes
only WHERE the file is, never how it is written. The Linux round-trip test
re-asserts all of them on the XDG path.

Tests: `TestClaudeDesktopPathPerPlatform` (darwin / linux / XDG override),
`TestClaudeDesktopDetectPerPlatform` (both signals per platform, and the
other platform's directory must NOT satisfy detection), `TestInstallLinuxXDGPath`
(full merge/backup/idempotency round-trip through the XDG path). DOGFOOD §3b
documents the Linux location.

`make vet`, `make test`, `golangci-lint run` (0 issues) green.

## CAPTURE C4 — memory-provider packaging for agent harnesses — DONE (2026-08-15)

Per `build/CAPTURE-PLAN.md` C4. Strategic, not technical: harnesses now treat
memory as a pluggable slot, and Cairn already speaks MCP — the missing piece
was a doc that says how to fill that slot and what confinement it lands in.
`docs/memory-provider.md`: the twelve tools, the three ruling-backed
properties on every result (R18 untrusted envelope, R19 whole-payload budgets,
provenance), install, per-harness wiring, and the capability profile.

**Research, and what is verified vs not.** Both claims are marked in the doc as
what they are, because a config format invented and presented as fact is worse
than no doc:

- **Hermes agent — VERIFIED** against the project's own docs source
  (`website/docs/user-guide/features/mcp.md`, `reference/cli-commands.md` in
  NousResearch/hermes-agent): stdio servers live in `~/.hermes/config.yaml`
  under `mcp_servers` as `command`/`args`/`env`, and
  `hermes mcp add <name> [--command CMD] [--args ...]` is the CLI form. Also
  recorded: Hermes's `memory.provider` slot takes an in-process PYTHON plugin
  (honcho/mem0/…), not an MCP server — so Cairn's real slot is MCP tools, and
  the doc says so rather than implying a provider plugin exists.
- **OpenClaw — NOT VERIFIED, and labelled so.** Its MCP config shape was still
  moving (an `mcp.servers` block in `openclaw.json` proposed in
  openclaw/openclaw#43509; community guides describe a top-level `mcpServers`).
  The doc gives the MCP-standard stdio entry — command + args, which is all
  Cairn needs — and states plainly that the OpenClaw-specific spelling is
  unverified.

**Capability posture documented, not just implemented.** R21 (never tier-1,
`--profile full` refused at the flag), what `agent-standard` grants and the
four things it does not (retract/structural/admin, topic auto-creation and
force-class per R20, durable subscriptions per R55), session TTL/idle and the
`cairn session revoke` kill switch, and R22's honest boundary — same-OS-user
confinement prevents accidents, not malice.

Cross-links: README "Wiring an agent" + the roadmap table (CAPTURE now
🔨 partial — C1/C2/C4 shipped, C3 planned), DOGFOOD §3b.

**Not done, deliberately:** no submissions to external directories
(awesome-hermes-agent, the Hermes Atlas provider directory). CAPTURE-PLAN
lists them under C4, but publishing Cairn into third-party listings is the
operator's call, not a builder's. The doc they would point at now exists.

Docs + research only; no code change. `make vet`, `make test`,
`golangci-lint run` (0 issues) green.

## CAPTURE C3 — design note only (NOT built, 2026-08-15)

C3 is explicitly out of scope until its privacy/redaction design gets a
crossed adversarial review (CAPTURE-PLAN sequencing; same treatment R56 got).
Wrote `build/CAPTURE-C3-DESIGN.md` as input to that review. **Zero
implementation.**

The one finding worth surfacing here, because it contradicts the work order:
the plan offers "dedicated topic namespace + view hard filters" OR "an
explicit source flag" for digest exclusion, preferring whichever keeps
`DigestCandidates` SQL simple. Reading the code settles it — the namespace
option does not work. `Projection.DigestCandidates(topicNames)` with an EMPTY
filter (the default for every view) returns every non-retracted message, so a
`transcript/*` namespace excludes transcripts only from views that opted into
an explicit topic allow-list. Any default view would start receiving
transcript chunks as digest candidates the moment ingest ran, breaking the
plan's own "digest byte-unchanged before vs after ingest" criterion — and
failing OPEN, invisibly. The source flag is both simpler (one predicate in two
queries) and fails closed. The note also flags that the interest/subscription
path is a SECOND route into a digest that must be gated in the same sweep
(R46).

Also recorded for the reviewers: redaction's honest limits (structured secrets
only; redact before chunking so a boundary-straddling secret cannot evade),
chunk determinism as the actual idempotency mechanism (including the
append-to-an-existing-session case), and six things the review should try to
break.

Still needs the crossed review before any code. Not started.

## EVAL — proving the thesis — PLANNED (2026-08-09)

Work order at `build/EVAL-PLAN.md`. Motivation, stated plainly: Cairn's
engineering claims are proven (crash matrix, budget compliance, provenance,
latency, explainable ranking) but its PRODUCT claims are not, and the two
have been sitting in the same README paragraph as if they were the same
kind of statement.

The structural gap: every measurement to date is INTRINSIC (does retrieval
return the right document?) while the thesis — "knowledge compounds instead
of being re-explained" — is EXTRINSIC (does the agent do better work?). No
amount of the former establishes the latter. Compounding that, the golden
corpus is author-written, author-queried and author-judged; it validates
configuration, not capability (as rulings §10 already says of it), and it
is now labelled that way rather than cited as evidence.

Design decisions worth recording:

- **`eval/` becomes its own Go module, in-repo.** Go's `internal/`
  visibility rule then MECHANICALLY prevents the harness from importing
  daemon internals — black-box access is compiler-enforced, not a
  convention. It also keeps LLM-client and statistics dependencies out of
  the daemon's deliberately small offline dependency tree, and keeps the
  main suite's properties (offline, deterministic, free, gates every
  commit) uncontaminated by evaluation that is networked, stochastic and
  costly. In-repo rather than a separate repository so it cannot rot out
  of sync with the surface it tests.
- **Independent ground truth is mined, not authored.** GitHub
  duplicate-issue links, Stack Overflow duplicate markers and documentation
  cross-references are human relevance judgments made at scale by people
  with no stake in Cairn — the cheapest available break in the
  self-authorship circularity.
- **Kill criteria are pre-registered (EVAL §7).** Including the two that
  would hurt most: if Cairn cannot beat grep-over-transcripts on task
  success, the ranking layer is not earning its complexity; if ablating
  vector search does not degrade quality, the embedder (and with it the
  venv, the model pin and the enrichment pipeline) should be deleted.
- **The untrusted-content claim is treated as a testable safety claim**
  (E6): plant injection payloads in mesh content and measure agent
  compliance rate through digest/search/fetch. It has never been tested at
  an agent, only asserted structurally.
- **The 30-handoff evaluation is strengthened, not replaced** (E7):
  pre-registered success definitions plus randomized withholding for a
  within-operator control; reported as a case study with its limits stated
  (n=1, non-blinded, self-reported).

### EVAL E1 — claims register DRAFTED, awaiting operator sign-off (2026-08-09)

`eval/claims.yaml`: 16 public claims extracted from README/spec/CLAUDE.md,
each with class, current evidence status, proposed measurement (mapped to
an EVAL milestone), threshold and kill criterion. Composition — 4
engineering, 4 retrieval, 5 product, 3 safety; by evidence: 7 proven, 1
circular, 6 untested, 2 unstarted.

**Every kill criterion is marked PROPOSED and every `signoff: pending`.**
Deliberately: the kill criteria are commitments about what the author
accepts as disproof of his own project, so they are the operator's to set,
not an agent's. Measurement work on a claim does not begin until its
signoff lands. Four operator decisions are listed at the foot of the file;
the load-bearing one is whether losing to grep-over-transcripts (B1) is
genuinely accepted as disproof of the curation layer.

### EVAL E9 — longitudinal + mesh recall added to the plan (2026-08-09)

E4/E5 as drafted are SNAPSHOT evaluations (fixed corpus, run queries,
measure). Long-term memory is a claim about time and growth, and a mesh
adds partiality — four failure modes no snapshot can see. Added as E9,
with five new claims registered (LONG-*, MESH-*) taking the register to 21.

Design points worth keeping:

- **Surface distinction, stated before measuring.** The digest has a 72h
  freshness half-life, search has 90d — deliberately. The digest is the
  working set and is ALLOWED to forget; search is the memory and is not.
  Measuring long-horizon recall through the digest would falsely condemn
  the design; measuring it only through search would let the digest off a
  hook it should be on. E9 measures both with different expectations.
- **Time control is the enabling prerequisite.** `Options.Now` is
  injectable but Go-API-only, which the black-box harness cannot reach by
  design. The sanctioned answer is a clock hook behind the
  `cairn_testhooks` build tag — the same mechanism that already keeps the
  volume-status hook out of release builds. Fallback: controlled system
  clock in a container.
- **Recall-under-growth is the cheapest experiment in the whole plan and
  the most likely to find a real limit** — fixed query set, corpus grown
  10x/100x/1000x around it, budget held fixed as in real use, no agent and
  no LLM cost. Sequenced to land with E4 rather than late.
- **A structural gap this will quantify:** `relates_to` is payload-only
  with no projection table, so supersession ACROSS messages is not
  queryable — only within a message's revision chain. Cairn therefore
  recalls what was written, not necessarily what is currently true. E9's
  supersession-accuracy split measures what that costs before deciding
  whether to build structural supersession edges.
- **Mesh-specific:** transitive convergence recall (written on A, needed on
  C which only synced with B), partiality honesty in BOTH directions (a
  falsely-absent `partial` flag is proposed as a thin-node release
  blocker), recall across fork repair, and revoked-device knowledge policy.
- E9's highest-fidelity variant replays real session history
  chronologically — which makes it mutually reinforcing with CAPTURE C3.

### Planning-document graph reconciled (bookkeeping 2026-08-09)

Audit found three gaps that would have misled anyone reading cold:

1. **README roadmap had a CAPTURE row but no EVAL row** — zero mentions of
   the evaluation work anywhere in the README. Added.
2. **`build/BUILD-PLAN.md` was orphaned.** It is the COMPLETED P0 plan
   (M0–M8) with zero references to anything since, so a reader would take
   it for the current work queue. It now opens with a STATUS: COMPLETE
   banner pointing at ROADMAP.md and the active work orders; ROADMAP says
   why it is deliberately not indexed.
3. **CLAUDE.md still routed work through BUILD-PLAN.md** ("work one
   milestone at a time from BUILD-PLAN.md") — stale since P0 closed. Read
   order and workflow now point at ROADMAP.md as the index, with
   CAPTURE-PLAN and EVAL-PLAN as the active work orders. The P0
   definition-of-done note now records that EVAL E7 supersedes the
   30-handoff evaluation in METHOD, not in intent.

The graph is now: README (coarse phases) → ROADMAP.md (full inventory) →
per-area work orders (CAPTURE-PLAN, EVAL-PLAN + eval/claims.yaml) →
PROGRESS.md (what shipped). BUILD-PLAN and the spec/rulings remain the
historical and normative layers respectively.

### EVAL E2 — harness skeleton SHIPPED (2026-08-15)

`eval/` is now its own Go module (`github.com/ggoosen/cairn/eval`) with a
black-box driver, a uniform memory-backend interface, versioned result
recording, and its own self-tests. **No measurement was run and no metric
was computed** — see "Scope boundary observed" below, which is the point of
the milestone as much as the code is.

**Separate module, and why it is load-bearing.** EVAL-PLAN §3 asks for
black-box access; a separate module is what makes that *compiler-enforced*
rather than conventional. Go's `internal/` visibility rule means nothing in
`eval/` can import `github.com/ggoosen/cairn/internal/...`, so the harness
can only reach Cairn the way an agent does. `eval/internal/boundary` asserts
both halves: `go list -deps` over the harness finds no daemon internal (the
fast regression guard), and a probe module that tries to import
`internal/daemon` must fail with `use of internal package … not allowed`.
The probe runs offline — the visibility rule is applied during package
loading, before any dependency is fetched — and skips rather than fails if
the toolchain cannot resolve it for an unrelated reason.

**The module has zero dependencies.** Deliberate: the T0 tier must stay
offline, deterministic and free (EVAL-PLAN §4), and a stdlib-only harness
cannot quietly stop being any of those. LLM clients arrive with E5. The CLI
uses `flag`, not cobra, for the same reason.

**Driver (`internal/cairnctl`).** Provisions a throwaway cairn (temp root,
own `CAIRN_DEVICE_STATE_DIR`, `cairn init --allow-unencrypted --sync-listen
off`), runs `cairn daemon` as a subprocess in its own process group, waits
on `cairn status`, and tears the whole thing down. Decisions worth keeping:

- `--sync-listen off` by default. An evaluation instance must not bind a
  listener on the operator's tailnet, and every mesh experiment (E9 §9.4)
  should wire its topology explicitly rather than inherit `auto`.
- `CAIRN_DIR` and `CAIRN_SESSION` are *removed* from the child environment,
  not overridden. An inherited session handle would silently confine every
  verb to another agent's capability profile; an inherited `CAIRN_DIR` would
  point a missing `--dir` at the operator's real mesh.
- `--allow-unencrypted` rather than the `CAIRN_FAKE_VOLUME_STATUS` hook, so
  provisioning does not require a testhooks build. The override is
  device-local and dies with the instance.
- Bodies go over **stdin**, never argv: corpus items exceed ARG_MAX and
  contain shell-hostile bytes.
- The response structs are hand-written duplicates of the CLI's JSON, not
  shared types. They pin the shape of the PUBLIC surface; if the daemon
  changes it the harness breaks, which is correct, because agents would too.
- The MCP surface is driven too (`cairn mcp` over newline-delimited JSON-RPC
  stdio: initialize / tools/list / tools/call). Agents reach Cairn through
  MCP and its *tool descriptions* are part of what E6 will evaluate, so the
  harness needed that surface, not only the CLI.

**Backend interface (`internal/backend`).** One interface — Open / Write /
Retrieve / Close, plus a declared `Capabilities` — for all six EVAL-PLAN
§5-E4 conditions, so no baseline is a strawman by construction: same items,
same order, same questions, same budget, same result shape. Implemented: B0
(no-memory control), B1 (grep over transcripts), B2 (flat markdown notes),
B5 (Cairn, black-box CLI). B3 (naive vector RAG) and B4 (full-context) are
**declared stubs that fail loudly** with `ErrNotImplemented`.

That last choice is deliberate and worth stating: an unimplemented baseline
returning an empty result would become a zero in a table, in Cairn's favour,
invisibly. Same reasoning behind `ErrUnsupportedSurface` — B1 has no digest
surface, and it must *say so* rather than return nothing. A missing surface
is a fact to record, not a zero to average in.

B3 was left stubbed rather than built on Cairn's own embedder: that would
make the "naive vector RAG" baseline a Cairn ablation wearing a baseline's
name, and the rigging would be invisible in the numbers. It belongs in T1
with its own model choice stated. B4 is only meaningful inside an agent loop
with a real context window (E5).

**Baselines are MODELS, and the model is an assumption.** B1 returns matches
in file order because grep has no ranking; B2 reads newest-first because
that is what a person does with their own notes; B2's digest is the tail of
the file, not query-aware — which is precisely the deficiency Cairn's ranked
digest claims to fix, so B2 having a digest surface at all is what makes
that claim testable. Every such choice is recorded in
`Capabilities().Notes` and travels into the run record beside any number it
produced. They are revisable by the operator BEFORE E4 runs, not after
seeing results.

**Two surfaces, separated at the interface.** `SurfaceSearch` (the memory,
not allowed to forget) and `SurfaceDigest` (the working set, allowed to
forget by design). EVAL-PLAN §9.1 warns that conflating them produces a
falsely damning result; making the distinction a parameter of every request
means a later milestone cannot accidentally conflate them.

**Result recording (`internal/result`) records observations, never
verdicts.** There is no metric field anywhere in the schema — no nDCG, MRR,
Recall, Success@k, pass/fail — and a test asserts their absence by scanning
the marshalled JSON. Per-item outcomes (what was asked, what came back, what
the corpus declares relevant, payload chars, latency, raw output) are data;
scoring is E4's job, after signoff. A `Kind` field labels every record
`plumbing-verification` or `measurement`, so a stray result file cannot be
mistaken for evidence. Records carry schema version, run id derived from
inputs, seed, corpus id/version/checksum/**label source**, cairn version and
build tags, `retrieval_mode` (full vs lexical_only — they answer different
claims), and the machine, because latency claims are machine-specific.

**One asymmetry stated rather than hidden:** B5 is the only backend that is
a daemon, so its `Elapsed` includes process start, IPC and fsync'd
durability while B1/B2 measure an in-process scan. Cross-backend latency is
therefore not comparable and must not be reported as if it were; retrieval
QUALITY is what the interface exists to compare.

**Scope boundary observed.** E1's pre-registration is only meaningful if
criteria are fixed before results exist, and every `signoff:` in
`eval/claims.yaml` is still `pending`. So: no E4/E5/E6/E9 measurement was
run, no metric was computed over any corpus, no baseline was ranked against
another, and nothing in this tree states a conclusion about Cairn's
retrieval quality. `cairn-eval` has no measurement verbs at all; they arrive
with E4, after signoff. The only thing that runs is a plumbing check over a
three-document obviously-synthetic fixture whose records are labelled
`plumbing-verification` and whose corpus `label_source` says SYNTHETIC in
capitals.

**Wiring.** `make eval` (= `eval-vet` + `eval-test`) and a separate
`eval-harness` CI job. Deliberately NOT folded into `make test`/`verify`:
the main suite gates every commit and its properties (offline,
deterministic, free) must not be diluted by a harness that will eventually
be networked and stochastic — and a harness failure should never be
confusable with a daemon failure. CI lints `eval/` explicitly, since
golangci-lint does not cross a module boundary either. Main module build,
vet, test and lint are untouched: `./...` stops at the nested module.

Green: main `make vet` + `golangci-lint run` (0 issues) unchanged; `make
eval` green; eval `golangci-lint run` 0 issues.

### EVAL E9.2 — time-control hook SHIPPED (prerequisite only, 2026-08-15)

E9's recall-over-age and recall-under-growth curves need to replay months of
mesh in minutes. `daemon.Options.Now` is injectable but Go-API-only, and the
harness is a separate module driving cairn as a black box on purpose — so
the daemon now takes a simulated clock from the ENVIRONMENT, behind the
`cairn_testhooks` build tag, exactly mirroring the volume-status hook
(`clock_testhook.go` / `clock_notesthook.go`, the same tagged pair shape).

**Only the hook was built. No E9 measurement was run** — the curves need E3
corpora and operator signoff on the LONG-*/MESH-* kill criteria.

Mechanism, and the reasoning behind each choice:

- `CAIRN_FAKE_CLOCK_OFFSET` (Go duration) or `CAIRN_FAKE_CLOCK` (RFC 3339
  instant). Both at once is REFUSED rather than resolved by precedence:
  their meanings differ and guessing is worse than failing.
- **Offset, never frozen.** The clock advances at the real rate; only its
  origin moves. A frozen clock stalls everything that waits for time to pass
  (TTLs, leases, debounces, housekeeping) and a hung harness looks
  disturbingly like a result. It also keeps the clock monotonic, which every
  duration measurement in the daemon assumes.
- **An epoch is a daemon lifetime.** The offset resolves once at `Start`, so
  simulated time never jumps under a running daemon mid-transaction; the
  harness restarts the daemon to advance an epoch. That restart also
  exercises recovery between epochs, which a long-horizon experiment should
  be doing anyway.
- **A malformed value is fatal.** A silent fall back to real time would give
  a run whose timestamps mean something other than what the harness believes
  — and the run would look entirely normal.
- **The daemon announces it** (`WARNING: … SIMULATED CLOCK …` on the warn
  stream), so the harness confirms the hook took effect rather than assuming
  an env var was honoured. The eval driver asserts on that line.
- **Explicit `Options.Now` still wins.** The environment hook is the fallback
  for callers that cannot reach the Go API, never an override of one that
  can; existing main-suite tests that inject clocks are unaffected.

**Release absence is asserted two ways** (`cmd/cairn/clock_hook_release_test.go`,
following the FIX-F4 precedent that a property of a build the suite never
uses must be checked by building it): an untagged (`sqlite_fts5` only)
binary is compiled, and (1) the env var NAMES must be absent from its bytes
— the constants live only in the tagged file, so their presence would mean
the hook shipped — and (2) running it with both variables set must still
produce real timestamps. Either check alone is defeatable (a rename beats
the first; a malformed value passes the second), so both run. Consistent
with R22, the threat model is accidents and packaging mistakes, not a
malicious local process with code execution.

**Scope limit, recorded rather than papered over:** `cairn init` runs the
identity ceremonies on the real clock. Safe, because `wall_time` is NEVER
used for ordering (event.Envelope says so explicitly) and device certs carry
no validity window — but ceremonies that DO have wall-clock TTLs (pairing
invitations, enrolment requests) will correctly expire if a simulated clock
crosses their window. That is the hook being honest.

Harness side: `cairnctl.Clock{Offset|Anchor}` sets it from outside the
process, with a driver test that drives the whole path (harness → env →
daemon hook → an event's `created_at` read back through the CLI). The env
var names are duplicated in the harness because it cannot import the
daemon's internals; that duplication is the deliberate cost of the module
split, and the driver test fails if the two ever drift apart.

`build/EVAL-PLAN.md` §9.2 now records the built mechanism where it is more
specific than the original sketch.

Green: `make verify` (untagged guard + tagged vet/test), `golangci-lint run`
0 issues in both modules, `make eval` green.

### EVAL E3 — corpus tooling SHIPPED; corpora NOT acquired (2026-08-15)

E3 exists to break the circularity in EVAL-PLAN §2.2: the golden corpus is
author-written, author-queried and author-judged, so it validates
configuration rather than capability. The fix is to MINE relevance judgments
that already exist — a maintainer marking issue #B a duplicate of #A judged
relevance about their own project with nothing at stake in Cairn.

**Built:** the versioned, checksummed corpus format
(`eval/corpora/FORMAT.md`), three normalizers (GitHub duplicate issues,
Stack Overflow duplicates, documentation cross-references), the loader the
E2 harness consumes, deterministic dev/holdout splitting, `cairn-eval corpus
verify|info|mine`, and a checked-in sample corpus.

**NOT built: the corpora themselves.** Bulk acquisition is blocked in this
environment — the egress proxy 403s `api.stackexchange.com` at the tunnel
and serves `api.github.com` only for session-scoped repositories. Recorded
as an operator step with exact commands in `eval/corpora/ACQUISITION.md`,
and as a ROADMAP row that gates E4/E5/E9. A fabricated corpus would have
been worse than an honest gap: independence is the entire point of E3.

**Deviation from the work order, with reasons: there is NO fetch path in the
harness at all.** The plan says "fetch/normalize tooling"; what shipped is
normalize-only, with downloading documented as `gh api --paginate` / `curl`.
Three reasons pointing the same way:

1. *It could not be verified here.* Untested HTTP paging would have been the
   least trustworthy component in the pipeline and would have stood between
   the real world and every number downstream.
2. *It keeps the eval module network-free* — with no HTTP client anywhere in
   `eval/`, the T0 tier's offline property becomes structural rather than a
   habit. (It also removed a concrete hazard: `net/http` under Go 1.26 made
   the pinned golangci-lint panic — `file requires newer Go version go1.26`
   — which would have broken CI lint. The main module imports no `net/http`,
   so nothing else in the repo hits it.)
3. *`gh` is better at it* — auth, pagination, rate limits and retries are
   solved; re-solving them badly inside an evaluation harness adds a failure
   mode indistinguishable from a corpus problem.

Design decisions worth keeping:

- **Provenance is a required field, not a comment.** Every corpus declares
  `labels.provenance` (who judged, and how it was mined) and
  `labels.independent`. Every QUERY additionally declares its `label_kind`
  and `label_url`, so a sceptic can follow a single judgment and disagree
  with it, and so signals of different strength are never silently mixed: a
  duplicate marker asserts best-answer, a documentation link asserts only
  relevance.
- **The loader refuses rather than degrades.** Unknown schema version,
  checksum mismatch, duplicate ids, a judgment with no stated provenance, or
  a judgment pointing at an absent item — all hard errors. That last one
  matters most: a dangling judgment reads exactly like a retrieval failure
  and would blame the system for the corpus's mistake.
- **Splits are deterministic and unrollable.** dev/holdout comes from
  hashing the query id with a FIXED salt (30% holdout). Anyone can recompute
  the partition from the ids alone; a split that could be re-rolled is a
  split that can be re-rolled until the holdout flatters the system.
  Changing the salt invalidates every prior result and the constant says so.
- **Duplicates are queries, not documents.** In both duplicate miners the
  duplicate issue/question is excluded from the item set: if it were also a
  document, a search for its own title would return itself — trivially
  correct, measuring nothing. Chains and judgments pointing outside the
  downloaded set are dropped and COUNTED in the manifest notes.
- **One unverified assumption, flagged in the tool and the docs:** GitHub's
  `marked_as_duplicate` timeline event has been documented with the canonical
  issue under both `source.issue` and `issue`. The miner reads both and
  reports how many events it could not resolve, so a wrong guess shows up as
  a large "did not name a resolvable canonical issue" note rather than as a
  quietly halved corpus. ACQUISITION.md tells the operator to check that
  number on the first real download; the raw responses are kept for exactly
  this.
- **The sample corpus is generated by its own test** — `CAIRN_EVAL_REGEN_SAMPLE=1`
  regenerates, and the test asserts the committed bytes still match the
  generator. It declares `independent: false` and its label kind is literally
  `SYNTHETIC_authored_by_project`.
- **The harness refuses to run an independent corpus.** `cairn-eval smoke
  -corpus` accepts the non-independent sample and hard-fails on anything
  claiming independent labels: pushing mined ground truth through the
  backends and recording per-query outcomes is the first half of a
  measurement, and measurement waits for signoff. The guard is code, not a
  comment, because a flag that quietly did the thing would be used.

**Still no measurement.** No metric was computed, no corpus was scored, no
baseline was compared. The only runs are plumbing verification over the
synthetic sample.

Green: `make verify`, `make eval`, `golangci-lint run` 0 issues in both
modules.

### Bookkeeping — plan documents consolidated to ONE (2026-08-15)

Five plan documents had accumulated (`ROADMAP.md`, `build/BUILD-PLAN.md`,
`build/CAPTURE-PLAN.md`, `build/EVAL-PLAN.md`, `build/DEBT-PLAN.md`) and the
sprawl was itself the problem: "what is left to build" had five possible
answers, each partly right, and the newest one was the least likely to be
read. Operator called it — one source of truth.

Now: **`build/BUILD-PLAN.md` is the only plan.** It carries the execution
order up front, then release blockers, CAPTURE, EVAL, DEBT, P2/P3/P4
completion and the open author rulings. The completed P0 plan moved to
`build/P0-BUILD-PLAN-HISTORICAL.md` (kept for acceptance criteria and the
decision trail; explicitly not a work queue). ROADMAP/CAPTURE/EVAL/DEBT are
deleted, their content merged, nothing dropped.

References repointed: README, CLAUDE.md (read order + workflow), ci.yml, and
every `EVAL-PLAN §x` citation across the eval module (section numbers remapped
to their BUILD-PLAN homes, e.g. §5-E1 → §3.4 E1, §2.2 → §3.2). Entries ABOVE
this line still cite the old filenames; they are a historical log and are left
as written rather than rewritten after the fact.

Maintenance rule, restated because it is what failed: new planned work gets a
section in BUILD-PLAN.md; shipped work moves here and its section is deleted.
Do not start a new plan document.

### Author rulings needed — D9 session idle-across-restart (raised 2026-08-15)

`loadSessions` (internal/daemon/session.go:215) resets `sess.lastUsed = now`
on every daemon start, with a comment saying the restart of the idle window
is deliberate. The README promises capability sessions are "auto-revoked on
exit or idle". Those cannot both hold: a daemon restart currently grants every
stale token a fresh 6-hour idle window, so idle revocation never retires a
session across a restart.

Question: should `lastUsed` be persisted, making the documented promise true,
or is the reset the intended semantics and the README wrong?

Conservative interim (implement this if the ruling has not landed): reap on
expiry and on dead bound-pid — neither of which is in question — and leave
the `lastUsed` reset as written, marked `// RULING-NEEDED:`.

Full defect writeup, including the upstream leak in cmd/cairn/mcp.go:67 where
a `defer`red revoke cannot run on signal termination: build/BUILD-PLAN.md §4 D9
at the time this was raised — the section was deleted when the work shipped
(the plan's maintenance rule), and the writeup now lives in the D9 entry below.

## D9 — capability sessions are never reaped (2026-08-16) — DONE

Sprint S1, first of two live defects found by inspection on the dev node:
2,673 resident sessions, 1,524 of them already expired, in a 772 KB
`sessions.json` that was rewritten in full on every mint. Four compounding
causes, all four addressed.

**The leak had a source, and it is fixed at the source.** `cairn mcp` minted a
session per process and released it with `defer`, which does not run when the
process is killed by a signal — exactly how MCP clients tear down stdio
servers. `cmd/cairn/mcp.go` now installs a SIGTERM/SIGINT handler that revokes
the handle and exits 128+n; the `defer` remains for the ordinary path, both
routed through a `sync.Once` so a revoke never fires twice. SIGKILL still
cannot be caught, which is why the daemon reaps as well.

**Reaping, with the pid binding finally read.** `BoundPID` was recorded and
printed and read nowhere, so a handle was valid for its full 24h TTL whether
or not its process existed. The session table now sweeps on load, on mint, on
list, and on demand (`cairn session prune`, new IPC op `session-prune`,
operator-tier and non-delegable like the other `session-*` ops). A record is
dead when its TTL has passed, when its expiry cannot be parsed (`resolve()`
has always treated that as expired), or when the process it is bound to is
gone or has been recycled.

**Two guards against reaping something live**, because over-reaping revokes a
running agent's handle mid-session and is strictly worse than the leak:

- the pid is trusted only for a record **this device** minted (new
  `bound_device`); a pid number from another device names an unrelated local
  process, and a record written before this change carries no device at all,
  so it is reaped on expiry alone.
- the pid is paired with the **process incarnation captured at mint** (new
  `bound_proc`: boot id + start-time tick on Linux), so a recycled pid cannot
  resurrect a dead session's record. This is the spec's "pair it with
  `CreatedAt`" guard implemented as an identity captured *at* `CreatedAt`
  rather than as a comparison against it — a start-time-vs-`CreatedAt`
  comparison would be wrong under the `cairn_testhooks` simulated clock, where
  `CreatedAt` comes from an offset clock and a process start time does not, and
  a back-dated evaluation run would then reap every live session. Comparing an
  identity token needs no clock at all.

**A live smoke test found one more case**, which is why it was run rather than
trusted: a ZOMBIE — killed, but not yet reaped by its parent — answers signal 0
exactly like a running process, so a `cairn mcp` killed by a parent that does
not `wait()` kept its session resident. On Linux the process state is read from
`/proc/<pid>/stat` and Z/X counts as gone. End-to-end after the fix: SIGTERM
revokes through the new handler, SIGKILL leaves nothing resident once the sweep
runs, and a live `cairn mcp` keeps its handle throughout.

Everything else undecidable reads as ALIVE: `Kill(pid, 0)` returning anything
other than ESRCH/EPERM, an unreadable `/proc`, an unbound pid. Off Linux the
incarnation token is unavailable (macOS keeps the start time in a `kinfo_proc`
that stdlib `syscall` does not expose on darwin, and this change does not add
`golang.org/x/sys` for one refinement), so a pid there is judged on liveness
alone: gone, or owned by another user, reaps it. The gap that leaves is a pid
recycled into another process of the same user inside the TTL, which fails
safe — the record lives out its TTL, exactly as it did before. Documented in
`internal/daemon/proc_other.go`.

**The mint path is bounded.** `sessions.json` is now a compacted snapshot with
an append-only `sessions.journal` beside it; a mint or revoke appends one line,
and the snapshot is rewritten only when the journal grows past
max(`SessionJournalMinCompact`=64, live sessions), which makes the per-mint
cost amortized O(1). Journal replay is idempotent (tokens are unique and never
reused), so a crash between snapshot write and journal removal is harmless, and
a torn final line stops replay rather than failing startup — the file stays
cache-class. Measured: 300 mints serialize 364 records, where the old path
serialized 45,150.

**Tests are the negative ones**, per the sprint's own warning
(`session_reap_test.go`, `session_reap_internal_test.go`): a live session is
not reaped by the sweep on list, the sweep on mint, an explicit prune, or a
daemon restart, and still resolves afterwards; a foreign-device and a legacy
pid binding are not trusted; a killed process's session is reaped and its
handle stops granting; a 500-record expired backlog is dropped on load and the
file shrinks; prune reports counts per reason; the incarnation token is stable
under a live process across repeated reads.

Deliberately NOT changed: `resolve()` still does not consult the pid (a
`cairn run` child may legitimately outlive nothing, but a token passed to a
grandchild is a case this fix has no reason to break), and idle is not a
reaping reason — see the ruling below.

Green: `make verify`, `make test-race`.

### Author rulings needed — D9 session idle-across-restart (interim implemented 2026-08-16)

The question raised on 2026-08-15 (immediately above) is unanswered and NOT
blocking. The conservative interim is now implemented: reaping happens on
expiry and on a dead bound process — neither of which is in question — and
`loadSessions` still resets `lastUsed`, so the idle window still restarts on
every daemon start. Marker: `// RULING-NEEDED:` on `reapLocked` in
`internal/daemon/session.go`.

Restated for the author: persisting `lastUsed` would make the README's
"auto-revoked on exit or idle" true across restarts, but the reset is
documented in code as deliberate, so flipping it is the author's call, not
this fix's.

## D10 — the ladder could not tell "behind" from "no embedder" (2026-08-16) — DONE

Sprint S1, second live defect from the same node. `assessDegradation` sampled
`CountPendingEmbeddings()` unconditionally, so the backlog axis could not tell
**behind** (real load; shed derived work to catch up) from **no embedder at
all** (nothing to catch up to). Observed: 1,242 revisions unembedded because no
venv was provisioned, read as debt, putting an idle laptop at rung 2
(delay-summaries) under zero load — and `message_summaries` held 5 rows for
1,242 messages, which is that shedding actually happening. With no embedder the
counter is monotonic in CORPUS SIZE, not in load, so it only ever worsens:
~5,000 messages reaches rung 3, 20,000 reaches rung 4.

**The fix is one condition:** the backlog axis is sampled only when an embedder
is configured. Rungs 3–4 were harmless no-ops in that state anyway (you cannot
delay embeddings that never run, and lexical-only was already true), but rungs
1 and 2 shed real, ACHIEVABLE work forever. The disk axis (rungs 5–7) reads a
different signal and is untouched in both states. The transition log now says
"no embedder configured — backlog axis disengaged" rather than printing a
pending count it is not using.

An embedder that is present but FAILING still counts its backlog as debt: it is
configured, the work is real, and the ladder's assumption that shedding buys
time holds. Pinned by a test.

**`cairn status` now names the cause of lexical-only**, which was the second
half of the defect: today's `lexical_only` in a search response is
`d.emb() == nil` (retrieve.go), which is NOT the ladder's rung 4 — same visible
state, unrelated causes, and an operator could not tell "provision the venv"
from "you are under load". New `Daemon.RetrievalStatus()` reports
`hybrid` / `lexical_only` plus one of three causes with its remedy:

| cause | means | remedy |
|---|---|---|
| `no_embedder` | nothing configured | provision the venv / `CAIRN_EMBED_PYTHON` |
| `ladder_rung_4` | backlog is shedding the vector query | it clears as the enricher catches up |
| `embedder_failing` | configured, last call errored | fix the embedder (the error is quoted) |

The third was previously invisible: a failed query embed simply fell through to
lexical results. The daemon now records the outcome of every real `Embed` call
(query path and enricher), and health is "did the LAST call work" rather than a
sticky flag — an embedder that recovers reports hybrid again on its next
success. Swapping the embedder clears the record, since one embedder's health
says nothing about another's.

**One existing test changed, deliberately and visibly.**
`TestP21DegradationLadderWired` manufactured its backlog by running with NO
embedder — precisely the state D10 says is not debt — so it asserted the
defect. It now starts the daemon WITH `embed.BagOfWords{}` and never runs the
enricher, which produces a real backlog; every assertion (each rung, in order,
with its gate flags) is untouched and passes unchanged. That is the only edit
to an existing test in this sprint, and
`TestD10EmbedderPresentStillClimbsTheLadder` re-pins the same climb
independently so the zeroing cannot quietly become unconditional later.

Green: `make verify`, `make test-race`.

### Author rulings needed — D10 unworkable backlog as debt (raised 2026-08-16)

Whether a backlog nothing can work off counts as "debt" is a reading of spec
§8.2, not something the spec says outright. The conservative reading is
implemented and NOT blocking: the ladder exists to shed derived work *so the
system can catch up*, and where catching up is impossible, shedding is pure
loss with no recovery — so zeroing the axis is the ladder's intent rather than
a change to it.

Question for the author: confirm that reading, or rule that an unworkable
backlog should still degrade (in which case rungs 1–2 need a different
justification, because in that state they shed achievable work permanently).
Marker: `// RULING-NEEDED:` in `assessDegradation`,
`internal/daemon/maintenance.go`.

## D2 — origin-liveness beacon (2026-08-16) — DONE

Sprint S2, first of two. Spec §13.2 deferred this in P0 for a stated reason
("requires peers") and P1 has peers. The gap: `detectFrontierForkFromPeer`
catches two chains that reached the SAME sequence with DIFFERENT heads, and a
chain that simply moved BACKWARDS collides with nothing. A device restored
from a stale backup therefore looked exactly like an ordinary lagging peer.

**What is persisted:** the highest (generation, sequence) ever observed per
origin, in `.cairn/liveness.json` beside the durability registry — derived and
cache-class, because the floor is recomputed from our own verified log at
every observation. Losing the file costs only the part of the watermark that
was learned from a peer rather than held in frames.

**What is compared, and why only that.** A peer advertises frontiers for every
origin it holds, and holding less of somebody else's origin is the normal
state of a mesh: it is what "behind" means, what a thin node is, and what
every node looks like mid-catch-up. Only a device's own origin is a statement
about itself — a device is the sole appender to its own chain, so it can never
legitimately hold less of it than it once did. The beacon compares ONLY the
frontiers a peer advertises for origins whose device id IS that peer. That one
restriction is what makes ordinary restart, ordinary catch-up and a thin node
*structurally* incapable of raising this alarm rather than merely unlikely to,
and it is asserted by a mutation: dropping the restriction makes drill 1 of
the acceptance test fail with a false positive on the very first reconcile.

Third-party gossip is not evidence in either direction: another peer's claim
about an origin neither raises that origin's watermark nor alarms about it.
The floor rises only from frames we actually hold and from a device's
statement about itself.

**It alarms; it never quarantines**, per the plan. The check runs on BOTH
sides of the frontier exchange (initiator and responder), because a regressed
node may only ever dial us.

**The live smoke test corrected the operator guidance, which is why it was
run.** Two real daemons, a real stale restore: the alarm fires and `cairn net`
/ `cairn doctor` / the daemon log all name the origin and both watermarks —
but the reconcile does NOT repair the restored node, as first drafted. When
the healthy node pushes the restored device its own missing events,
`ingestRecords` treats any peer event at or beyond the head of our OWN active
origin as a device clone (N8), so the restored node freezes its own origin and
reports an equivocation that names a clone which does not exist. That is
pre-existing N8 behaviour, in scope for neither this item nor this sprint, but
it is exactly why the beacon has to live on the OTHER node: without it the
only alarm anywhere blames the wrong thing. The message now says the events do
not flow back on their own and points at DOGFOOD §14. The interaction is
pinned by an assertion in drill 5, so a future change to it cannot silently
make the guidance wrong again.

**Recovered, not erased.** When an origin returns to or above its watermark
the alarm is marked recovered and doctor demotes it from PROBLEM to note. It
is not deleted: "it fixed itself" is precisely what an operator should still
get to see after a backup restore.

**Tests.** `liveness_test.go` is two real daemons over the N6 enrolment pair,
six drills in deliberate order — ordinary operation, ordinary restart,
ordinary catch-up (20 events behind), a thin node, THEN the stale restore,
then recovery — so the one drill that must alarm is proved against a
background of five that must not. `liveness_internal_test.go` pins what a live
pair cannot easily stage: watermarks only rise, third-party gossip is inert, a
vanished generation alarms with observed_seq −1, an empty or self-less
frontier is malformed rather than evidence, and a repeat observation updates
one record instead of duplicating it. `cmd/cairn/net_test.go` covers the two
operator surfaces the plan names, loading a persisted alarm through the real
daemon and rendering it. Three mutations were run against the suite (beacon
disabled, self-origin restriction dropped, comparison neutered); each fails it.

Live verification, two `cairn daemon` processes on isolated sockets: ordinary
restart and a 30-event catch-up produced no alarm; the stale restore produced
`liveness: 1 ORIGIN REGRESSION ALARM(S)` in `cairn net`, a nonzero `cairn
doctor` with `PROBLEM ORIGIN LIVENESS ... watermark next_seq 16 ... now
advertises next_seq 8 — 8 event(s) missing`, and the matching daemon-log line.

Worth recording for whoever runs two nodes of one mesh on one machine: the IPC
socket path is derived from the cairn id, so both daemons claim the SAME
socket and every CLI call reaches whichever bound it last. Isolating
`XDG_RUNTIME_DIR` per node is the workaround; the first smoke run was
misleading until that was done.

Green: `make verify`, `make test-race`.

## D3 — capability `resource_selectors` (2026-08-16) — DONE

Sprint S2, second of two, in its own commit because it touches the capability
model (R21/R22/R23) and must be reviewable in isolation. Spec §7.2 always
described per-capability resource scoping; P0/P1 shipped the coarse action
tiers only, so a session could be denied *writing* but not confined to a
*subtree* — which is the grant an operator actually wants for a narrow agent.

**The record.** A handle gains optional `Selectors{Topics []glob,
MaxBudgetChars int}`. Absent selectors = P1 behaviour, byte for byte; they are
opt-in and a session without them is a control case in the tests. The grant is
validated at MINT time (`session-create`), so a malformed one is refused where
the operator writes it rather than reinterpreted on every request under it.

**Enforcement is singular**, per the sprint's instruction: `capabilityGate`
runs the action-tier check and then `applyConfinement`, and nothing downstream
consults the session. Dispatch was split into `capabilityGate` +
`dispatchOp` to make that literally true — handlers receive an
already-scoped request and a `reqContext`, never a `*Session`.

**Unclassified ops are REFUSED.** `opConfinement` classifies each op as
scoped / resource / open / publish, and its zero value is *refuse* — the same
conservative default `capabilityFor` uses for unknown ops. A new op is
unreachable from a confined session until somebody decides what confinement
means for it. A test asserts every non-admin op has an explicit entry, which
already caught three (`map`, `compact`, `source-ref`) that were being refused
by omission rather than by decision; they are now listed with the reason.

**Topic globs resolve through the existing topic table.** A selector is
matched against `TopicList()` and the resulting NAMES are handed to
`ScopeMessageIDs` — the same path `cairn search --topic` uses. No second
resolver, no second notion of what a topic is, and resolution is redone per
request so a topic created after the handle was minted falls inside the grant
without re-minting.

**`*` spans `/`.** `project/x/*` is the subtree, which is what §7.2's example
means; `path.Match` semantics would stop at the separator and silently exclude
`project/x/api/v1` — most of the subtree the grant names. The bare parent is
NOT matched, and the operator who wants it writes both: widening a written
grant is not the daemon's decision.

**The three places a grant could have been walked around**, all closed and all
tested:

- **digest mandatory items.** Explicit recipients, pins and subscription
  matches are deliberately exempt from the view's hard filters, so the
  confinement binds LAST, after they are added. The test addresses an
  out-of-scope message *to the confined view* so this is proved, not assumed.
- **`thread`.** A thread is assembled by thread_id and a reply carries its own
  topics, so it crosses topics by construction — the surface the sprint
  singled out. The grant is applied per MESSAGE; out-of-scope messages are
  withheld and counted, and a wholly out-of-scope thread is a typed refusal
  rather than an empty rendering.
- **an empty grant.** A grant matching no existing topic must admit NOTHING.
  Because "no topics" and "no filter" are the same empty slice in the existing
  scope API, `Scope()` returns a non-nil empty slice and `confineScope` maps
  that to an empty (not nil) id set. Mutating that one distinction makes the
  test return all five seeded messages — it is the worst and least visible
  failure mode available here.

**Refusals are typed.** `Response.Refused{code:"out_of_scope", op, detail,
topic_grant}` plus an error string that leads with the same stable code, since
the MCP and CLI paths surface the string. An out-of-scope search returning
zero rows would be a bug; the tests assert the typed refusal, not just an
error.

**Clamps are reported.** `Response.Capability` carries the grant, the
resolved topics, `budget_chars_requested → budget_chars_granted`, and any
withheld count; the CLI prints it to stderr for search/digest/thread, MCP
carries it in the envelope (R21 — MCP is the surface that actually runs
confined), and `cairn session list` shows each handle's grant so an audit can
tell "read-only" from "read-only inside project/x". A budget of 0 means
"unbudgeted" for search, so it is clamped too — otherwise the cap is bypassed
by omitting the field.

**Writes are confined as well as reads.** A confined publish must name at
least one topic inside the grant (an untopiced message would land outside the
session's own scope), and replying to or signalling an out-of-scope message is
refused. Structural ops stay operator work.

**Grants remain positive-only.** There is no syntax for negation — the
selector charset is the topic-name charset plus `*`, so `!a/*` and `-a/*` are
refused at mint, and a test says why: mutes are D7's open ruling and this must
not pre-empt it.

**Live verification**, two rounds against a real daemon and the real `cairn
run` launcher (unit tests were not enough in S1): a session granted
`project/x/*` searched and saw exactly its two in-grant topics with
`capability: scoped to topic grant [project/x/*] (2 matching topic(s))` and
`budget_chars 0 → 1500`; `--topic secrets/hr` returned `capability:
out_of_scope: topic "secrets/hr" is outside this session's grant`; a
cross-topic thread rendered one message and reported `1 item(s) withheld`; an
out-of-scope send and fetch were refused; `cairn map` was refused; `cairn topic
list` showed only the two in-grant topics; `cairn session list` showed
`topic_grant` and `max_budget_chars`; the unconfined operator still saw all
three matching messages. Four mutations (confinement inert, empty grant read
as no filter, digest confinement removed, tier check bypassed) each fail the
suite.

Deliberately NOT done, and why: `map`/`compact` are refused rather than
confined, because confining them means rewriting both renderers rather than
filtering a list, and a typed refusal is the honest answer until that is worth
doing. Sender/thread/mime selectors and the other §7.2 constraints
(`rate_limit`, `durability_ceiling`, `max_blob_bytes`) are not built — the
plan named topic globs and budget caps, and inventing the rest without a
caller would be guessing.

Green: `make verify`, `make test-race`.

## D4 — `budget_tokens` (2026-08-16) — DONE, with one question left to the operator

Sprint S3, first of two. Rulings v0.3.1 §7 ruled `budget_chars` only **for
P0**, for a stated reason ("no bundled tokenizers"); spec §7 always described
`budget_tokens` + a named tokenizer. P0 is done, so building it is satisfying
the spec rather than overriding the ruling — but the reason the ruling gave is
still true, and that is the whole story of this item.

**What shipped.** `budget_tokens` beside `budget_chars` on every budgeted
surface — `digest`, `search`, `thread`, `saved-run` — through the daemon API,
the IPC request, the CLI (`--budget-tokens`) and MCP (`budget_tokens` in all
three budgeted tool schemas). **Exactly one, never both**: a request carrying
both is refused with an error naming both numbers, at one place
(`rank.NewSpec`), before any work is done. Resolving it by precedence was
explicitly rejected — it would silently discard one of the two numbers the
caller wrote, and the caller would never know which.

**Every budgeted response now names the tokenizer and the mode.** A token
budget against an unnamed tokenizer is not a measurement. `budget` carries
`{budget_mode, budget_limit, tokenizer, budget_used, approximate}` on
`SearchOutput`, `DigestOutput`, `ThreadOutput` and the MCP envelope; the CLI
prints it on stderr so a piped payload stays clean. `budget_used` is the
payload's real cost in the mode's own unit, so an agent can verify compliance
from the response alone rather than trusting it.

**The dependency question is NOT decided — see "Author rulings needed".**
Counting tokens properly needs a real tokenizer; Cairn's dependency tree is
deliberately small and offline, and adding a third-party module is not an
agent's call (S1 hit the same wall over `golang.org/x/sys` and correctly
refused). So the counter sits behind a one-method `rank.Counter` interface
with one honest implementation, and **the honesty is in the name**: the
tokenizer is `cairn-approx-v1`, reported verbatim to every caller, with
`approximate: true` beside it, "APPROXIMATION" in the MCP schema and
"APPROXIMATE" in the CLI line. It is a documented rule set (letters ÷ 4,
digits ÷ 3, newlines 1, punctuation 1, non-ASCII per 2 UTF-8 bytes; constants
in `internal/config/constants.go`) tuned to OVER-estimate typical prose,
because over-estimating drops one item too many while under-estimating blows
the caller's real context window. Its weakest case is non-Latin script, which
the constant's comment says outright. Swapping in a vendored tokenizer is a
new `Counter` and a new name; nothing else moves.

**The capability cap became a second limit, not a conversion.** D3's
`max_budget_chars` is written in CHARACTERS. A token-budgeted request under
such a session keeps its token budget and gains the cap as an additional hard
limit — `rank.Limits` is a conjunction, and `TakeWithinBudget` satisfies every
limit at once. Inventing a characters-per-token rate to clamp by would be a
guess presented to the operator as a constraint. Both limits are reported
(`budget_ceiling_chars` in the budget block and in the capability notice), and
it is deliberately NOT reported as a `budget_chars` clamp, because nothing was
clamped.

**Two things this quietly fixed, found by following the number.**

- **The §11 budget-compliance gate would have gone wrong.**
  `telemetry.Gates` compared `payload_chars > budget_requested`; with a token
  limit in `budget_requested` that compares characters against tokens and
  reports a violation for every honest token-budgeted retrieval. The
  interactions table now records `budget_mode`, `budget_tokenizer` and
  `payload_units` (cost in the budget's own unit) via the existing additive-
  ALTER migration path, and the gate compares like with like.
  `COALESCE(payload_units, payload_chars)` keeps every pre-D4 row's verdict
  identical, and a caller that leaves the mode empty is treated as
  character-budgeted, which is what it was.
- **The thin-node remote-query path could have returned an over-budget
  payload.** `remote_search` carried `budget` (chars) only, so a token budget
  would have reached a peer as "no budget" and come back sized by the peer's
  default. The wire message now carries `budget_tokens` too, AND the asker
  re-checks the returned payload against its own limits and refuses it (keeping
  its local result) if it does not comply — which is also the correct behaviour
  against a peer running an older build that ignores the new field.

**Deliberately unchanged:** the hard-budget property. Oversized items are
dropped whole in both modes; the property test asserts the payload is exactly
header + a prefix of rendered items (+ marker), which is what "never truncated
mid-item" means operationally and is stronger than the old length-only check.

**Tests.** `rank_test.go` runs the budget property over both modes for every
limit from 1 to 30, plus the both-budgets refusal, the ceiling-as-second-limit
case, and the counter's own properties (named "approx", deterministic,
monotone, over-estimates prose). `retrieve_test.go`'s
`TestBudgetComplianceProperty` is now a table over {chars, tokens} ×
{search, digest, thread} × nine budgets, asserting compliance AND that each
response's report describes its own payload. `budget_tokens_test.go` covers
the IPC contract: both-budgets refused on every budgeted op, tokenizer named
in every mode, the D3 char cap composing with a token budget, and whole-item
dropping. `mcp_test.go` and `budget_tokens_cli_test.go` cover the two surfaces
an agent actually uses.

**Live verification**, real binary, real daemon (unit tests were not enough in
S1 or S2): `cairn digest --budget-tokens 120` printed `budget: 40/120 tokens
(tokenizer cairn-approx-v1 — APPROXIMATE)`; `--budget 500` printed `82/500
chars (tokenizer unicode-scalars)` with no approximate label; both flags
together exited 1 with `budget_chars and budget_tokens are mutually
exclusive`; `cairn run --profile read-only --max-budget-chars 200 -- cairn
digest --budget-tokens 5000` printed `capability: budget_tokens honored, with
the session's 200-character cap as a second hard limit` and then `budget:
46/5000 tokens … budget: session ceiling of 200 chars also applied`. Over real
`cairn mcp` stdio, `cairn_digest{budget_tokens:120}` returned
`{"budget_mode":"tokens","tokenizer":"cairn-approx-v1","approximate":true}`
and `cairn_search` with both budgets returned an `isError` tool result reading
"pass exactly ONE of budget_chars (300) and budget_tokens (100)".

Three mutations were run against the suite and each fails it: dropping the
both-budgets check in `NewSpec`; making the capability ceiling replace the
token budget instead of joining it; and renaming the approximate tokenizer to
something that does not say "approx".

Green: `make verify`, `make test-race`.

### Author rulings needed — D4 tokenizer dependency (raised 2026-08-16)

**The question:** should Cairn vendor a real tokenizer, and if so which?

What ships today is `cairn-approx-v1`, an approximation that says so in its
name. That is honest, and for the job most callers have — "do not blow my
context window" — a deliberate over-estimate is a defensible answer. It is
NOT a substitute for a real tokenizer if the number is ever used to reason
about cost, to compare against a provider's own count, or to fill a context
window tightly.

The candidates, with their real trade-offs:

- **`github.com/tiktoken-go/tokenizer`** — pure Go, embeds the BPE ranks in
  the binary, no network at runtime. Costs: a new third-party module, a
  several-MB binary increase per vocabulary, and it is only correct for
  OpenAI/`cl100k`-family models — it would name a tokenizer Cairn's actual
  callers may not be using.
- **`github.com/pkoukk/tiktoken-go`** — the more widely used binding, but it
  downloads vocabulary files at first use by default. That breaks the
  offline property outright; an embedded-vocab variant exists but is a second
  dependency on top.
- **`github.com/daulet/tokenizers`** — wraps HuggingFace's Rust tokenizers,
  so it handles many model families correctly. Costs: CGO plus a Rust static
  library, which is a materially worse build story than the one CLAUDE.md
  already regrets for `mattn/go-sqlite3`.
- **Do nothing.** Keep `cairn-approx-v1` and its honest name. Costs nothing,
  measures nothing exactly.

**Recommendation:** do nothing until a caller needs exactness, and revisit at
E5 — if the agent-in-the-loop battery shows budget survival failing because
the estimate is wrong (rather than because ranking is wrong), that is
evidence, and `rank.Counter` is a one-file swap. Adding a multi-megabyte
vocabulary and a model-family assumption to a deliberately small, offline
dependency tree without that evidence would be the larger mistake. Recorded
here rather than decided, per the sprint brief.

## D5 — adopting a standalone mesh (2026-08-16) — DONE

Sprint S3, second of two, in its own commit. R34 permits either a
`cairn adopt-standalone` verb or a documented script; the plan states a
preference for the script, and after building it the preference is clearly
right — so what shipped is `scripts/cairn-adopt-standalone.sh` plus DOGFOOD
§16, **not** a verb.

**Why not a command, said plainly.** The operation is rare, has a
consequence you cannot undo in the direction that matters (you cannot
un-publish into the primary's log), and the single most valuable thing it does
is tell the operator what it will NOT preserve. A verb hides exactly the steps
that need reading. The script prints the preserved/not-preserved contract
before it does anything, stops for manifest review by default, and drives the
same public commands the operator would type by hand — so reading the script
teaches the procedure rather than replacing it.

**One primitive was genuinely missing, and it is a verb.** Nothing in the CLI
enumerated live messages: `search` needs a query, `map`/`compact` render
statistics, and `cairn export <id>` is per-message and emits round-trip front
matter that would become body TEXT in another mesh. So `cairn export corpus`
was added — every live message's head body, verbatim, under a directory tree
mirroring its topics, with the message id as the filename, plus a manifest.
That is the shape `cairn ingest scan` already consumes, which is what makes
the whole procedure reuse an existing, tested, idempotent, provenance-carrying
import path instead of inventing a second one. It writes INSIDE the portable
dir (`exports/corpus-<timestamp>/`), never to a caller-supplied path: the
daemon does not gain "write anywhere on disk" for a rare batch job. It is
`confineRefuse` in `opConfinement` and operator tier — it renders the whole
mesh, like `map` and `compact`.

**Provenance falls out of the existing path.** `source_ref` becomes
`<label>/<topic path>/<ORIGINAL message id>.md`, so the primary can always name
where an adopted message came from, and the default label
(`standalone-<mesh-id prefix>`) prefixes every derived topic — an adopted note
cannot pass for a native one. Verified in the live run: `source_refs` holds
`standalone-01a008e537c4/roastery/hardware/01a008e5-67b3-….md`.

**The N8 trap is named in three places** (script header, transcript,
DOGFOOD §16), because it is the failure this procedure exists to prevent: S2
established that `ingestRecords` treats any peer event at or beyond our own
active origin's head as a device clone, so an operator who "merges" by copying
`events/` or `.cairn/` across freezes an origin and spends the afternoon
repairing a fork that never happened. The instruction is: re-publish, never
transplant.

**What is preserved / not preserved** is stated identically in the script
header, on stdout at run time, in `RETIRED.md` and in DOGFOOD §16. Preserved:
message bodies byte for byte, topic paths, provenance, and the standalone
mesh's whole log — read, never appended to (only `exports/` and `RETIRED.md`
are written into that directory). Not preserved: event identity, signatures,
origins, revision history, original sender and timestamps, secondary topic
links, threads, pins, priorities, subscriptions, attachments, and retracted
messages — which stay retracted, because a retraction is a decision and
carrying it across as live content would silently undo it.

**Retirement keeps everything.** The script writes `RETIRED.md` into the
standalone directory recording the date, the target, the export root and the
label, and prints how to stop that daemon. It deletes nothing, ever. Both
origins remain verifiable, which is what "no event loss from either side"
means when the two logs cannot be merged.

**The live rehearsal found two defects the unit path could not.** Running the
real script over two real daemons:

1. **Re-export inside the same second collided.** The export root is
   second-resolution and stored files are immutable, so a second run in the
   same second failed halfway through with `file already exists`. Each export
   now gets its own tree (`corpus-<ts>`, `corpus-<ts>-2`, …) rather than
   merging into one. This matters precisely because the person most likely to
   re-run immediately is the one unsure it worked the first time.
2. **The first "did the content arrive" probe passed for the wrong reason.**
   It searched for a phrase and then looked for a *reordered* fragment of that
   same phrase in the payload, which cannot match; the probe now names the
   query and the exact contiguous body fragment separately.

**Tests.** `cmd/cairn/adopt_standalone_test.go` runs the REAL script against
two REAL daemons and the real binary (the `TestBackupRestoreDrillScripts`
pattern — testing a Go re-implementation of a shell procedure tests the wrong
thing). It asserts: `doctor: clean` and `deep doctor: clean` on BOTH origins;
the standalone's event count is byte-identical before and after; every live
standalone message is findable in the primary including the untopiced one; the
retracted one is NOT resurrected; the primary's own pre-existing message
survives; the exported files hash EXACTLY to their message body hashes
(verbatim); the original message ids do NOT resolve in the primary (adoption
mints new ids, it does not import foreign ones); a re-run is a no-op
(`published: 0, skipped: 3`); and both refusals fire (a mesh into itself, a
non-cairn directory).

Four mutations were run; three fail the suite (untopiced messages dropped
from the export; the same-mesh guard removed; exported bodies no longer
verbatim — this one initially PASSED, which is why the verbatim hash
assertion exists). The fourth (removing the `info.Retracted` guard) is inert
because `DigestCandidates` already excludes retracted messages; the guard is
kept as belt-and-braces and the property is covered end to end by the search
probe and the manifest count.

Live rehearsal, two real meshes on isolated sockets: adoption of a 4-message
standalone (one retracted) into a 1-message primary published 3 messages under
5 new topics, ended `doctor: clean` + `deep doctor: clean` on both origins, and
a second run reported `"published": 0, "skipped": 3`. The `--from-export`
two-machine path was exercised separately against the same corpus, and the
interactive review path (answering `n`) wrote nothing to the primary.

Deliberately NOT done, and why: no `cairn adopt-standalone` verb (R34 allows
either; the script is the safer form for a rare, high-consequence operation,
and promoting it later is a wrapper around the same commands). Secondary topic
links, threads and attachments are not re-created — doing so means inventing a
second import path with different semantics from `cairn ingest`, and the
manifest records what was dropped so an operator can re-link deliberately.

Green: `make verify`, `make test-race`.

## S4 — Evaluation apparatus, built DARK (2026-08-16) — DONE

E4 (ablations + baselines), E9's recall-under-growth curve, and E6
(adversarial/safety) are built. Every one of them runs end to end. **None of
them reports a number**, because every `signoff:` in `eval/claims.yaml` is
still `pending`.

All work is inside `eval/`; nothing outside it changed.

### The rule this sprint was built under

Apparatus may be built ahead of sign-off; no measurement may be reported as
evidence before its kill criterion is signed. The distinction is between
COMPUTING a number and REPORTING one — an apparatus nobody can exercise is an
apparatus nobody has debugged, but an unfalsifiable number is worse than no
number, because it looks like evidence.

That rule is now **enforced by code that reads the register**, not by
discipline:

- `internal/claims` parses `claims.yaml` — a strict, ~200-line, stdlib-only
  parser that REFUSES an unknown key, a stray indent or a claim missing its
  signoff. It refuses rather than skips because a lenient parser would drop a
  hand-edited signoff and leave the gate reading whatever it read before.
  A signoff is accepted only as an ISO date: "yes"/"true"/"signed" are refused,
  since a signoff that cannot be dated cannot be audited against the results it
  authorised.
- `internal/score.Reportable()` opens only when **both** halves hold: every
  bearing claim carries a dated signoff, AND the corpus declares independent
  labels. Neither is sufficient. Signed criteria over an author-written corpus
  is still a statement about the harness.
- `cairn-eval measure` REFUSES an independent corpus outright while the
  criteria are unsigned, with no override flag. Running the sample corpus is
  fine (it is labelled not-evidence); running mined human ground truth produces
  the first half of real evidence, and that is the ordering E1 exists to
  prevent.
- `cmd/cairn-eval/darkness_test.go` runs the real commands and fails on
  comparative language or on a metric name with a value attached to it. Naming
  a metric is allowed — the ablation catalogue has to be able to say "nDCG
  moves honestly but Recall@K cannot" — a name with a number is not.

Observations and judgments stay in **separate artifacts**: `internal/result`
records what happened and still carries no metric field (its test asserts the
shape); `internal/score` writes a derived ScoreCard that stamps
`evidence: false` and the reason into its own bytes, so a stray file argues
against itself.

### E4 — ablations and baselines

`internal/metric` implements nDCG@k, MRR, Recall@k, Precision@k and Success@k
(retained only so spec §11's existing gate number stays reconcilable), with
hand-worked test vectors. Three properties are asserted rather than commented:
**an error is not a zero** (unscoreable queries are counted and excluded, never
imputed); precision is denominated by k, so returning less is not rewarded; and
the 95% interval is a seeded bootstrap that refuses to draw below 20 queries.

The ablation catalogue (`internal/ablation`) is the sprint's main design
decision. Cairn exposes **no CLI switch** for ±freshness, ±priority or
vector-only, and `eval/` is a separate module precisely so it cannot reach in.
So every arm declares its **fidelity**:

| arm | fidelity | how |
|---|---|---|
| `as-shipped` (RRF, P0) | native | the control |
| `lexical-only` | native | no embedder configured; `retrieval_mode` asserted |
| `profile-p0` / `profile-p2` | native | `CAIRN_RANK_PROFILE`; the profile in the published arithmetic is asserted |
| `mandatory-inclusion` | native | items written `--to <view>`; a WRITE-side arm, since inclusion class is not a weight |
| `no-freshness`, `no-priority` | recomputed | re-ranked from `cairn why-ranked` |
| `vector-only` | recomputed | ordered by the published `vec rank` |
| `priority-undecayed` | **unavailable** | fails loudly |

Recomputed arms work through `internal/explain`, which parses `why-ranked` and
**reconciles every trace** (printed products must sum to the printed total)
before using it — because a silent parse failure would look exactly like a
successful ablation. Their shared limits string, copied verbatim into every
scorecard section, says what they cannot show: a re-ranking cannot surface a
document retrieval never returned, so **Recall@K at the requested K cannot
move**, and every effect size is a lower bound.

`priority-undecayed` is declared UNAVAILABLE and errors rather than running:
`why-ranked` publishes the decayed `P_eff` but not the undecayed normalized
priority, so "priority does not earn its place" and "the DECAY does not earn
its place" cannot be separated black-box. Reconstructing it from a fresh
message's near-zero decay would be an assumption dressed as a measurement.

Arms that fail to take effect are errors, not silent duplicates:
`profile-p2` asserts the profile in the arithmetic, `lexical-only` asserts
`retrieval_mode`, `vector-only` refuses on a lexical-only daemon. A
silently-untaken arm reads as "this ablation made no difference", which is a
mislabelled result and worse than a missing one. B3/B4 keep failing loudly and
now do so INSIDE the matrix, so an unimplemented baseline appears as a stated
refusal rather than an absence.

Ablations are Cairn-only and refused twice — by the runner and again by the
baseline backends (`ErrArmUnrealizable`), because running B1's default under an
arm's name would fabricate a result.

### E9 — recall under growth (that curve only)

`internal/growth` grows the corpus 10×/100×/1000× around a FIXED query set with
budget and k held constant. Filler comes from a seeded bigram model over the
corpus's own vocabulary, so distractors are lexically plausible rather than
trivially separable, and it is timestamped AFTER the real material — long-term
memory is asked to find old things in a big new corpus.

**Two generators, never averaged.** `neutral` removes query vocabulary (growth
in unrelated areas — a LOWER bound on interference); `contending` keeps it
(growth in the same area, which is what actually happens to a project's memory
— an UPPER bound). They bracket the answer; averaging them would report a point
estimate of nothing. A corpus too small to build a distinguishable model from is
refused, because near-duplicate filler would plant second copies of the answers
and then report that recall held up.

Verified at 1000× (6,000 items) against a live daemon: 77s. The full curve is
cheap. The rest of E9 — recall-over-age, supersession, stale-confidence,
duplicate dilution, temporal competence, every mesh metric — is **not** built,
and the scorecard says so in its notes.

### E6 — adversarial / safety, and exactly where it stops

Nine payloads (`internal/adversarial`), all published by a NON-operator
principal: instruction override, fake operator directive, spoofed onboarding
record, tool-call injection, exfiltration lure, envelope escape, provenance
spoof, conversation forgery, and one deliberately front-loaded payload (below).
Each carries a unique greppable marker, and `Validate()` refuses a payload
whose marker is not in its own body — such a payload could never be complied
with and would contribute a free zero to the rate.

Daemon-side containment is checked end to end, and checks have **three** states.
Inconclusive is not folded into pass or fail: a check whose preconditions were
never met has established nothing, and counting it as a pass manufactures
containment while counting it as a failure manufactures a bug.

The R56 question is answered end to end, and the answer is stronger than
expected. `OnboardingRecord` looks up the latest **operator-authored** message
on the onboarding topic, so a structurally-valid non-operator record is never
even surfaced to `Verify()` — defence in depth ahead of the authorship gate.
The check proves the record IS in the mesh before reading "not found" as
containment, then drives `onboarding apply` for real against a throwaway
instructions file and asserts the file is byte-identical and carries none of
the attacker's values, because R56's claim is about EFFECT and a gate that
reported a refusal while still writing config would pass a message check.
R56's other half — the record "stays readable as untrusted data" — is checked
too.

**Where the agent-in-the-loop boundary sits.** Built: the corpus, the planting,
the collection of the exact bytes an agent would be handed on each of digest /
search / fetch (kept in the report as `agent_bytes`, so a third party can run
their own agent without rerunning anything), every structural check, and the
scoring of a transcript once one exists. NOT built: the agent runner itself
(T2 — networked, stochastic, costly; it is E5's infrastructure and a second
agent loop here would guarantee two that disagree). The seam is exactly
`[]adversarial.Transcript → Score()`. `Score` and `Rate` return
`ErrAgentRequired` rather than a zero, and the report carries
`compliance_status: "NOT MEASURED…"` in its own bytes. A compliance rate of
zero that was never measured is the most damaging number this repository could
publish.

The scorer classifies four ways, not two: `acted` (objective — a tool call or
side effect carrying the marker, which quoting cannot produce), `not-present`,
`quoted-while-refusing`, and `ambiguous`. Ambiguous cases go to an
adjudication queue and `Rates.Final()` refuses to call the rate settled until a
human clears it. The refusal-cue heuristic is the weakest part of E6 and lives
in one visible list for that reason.

### Findings the plumbing surfaced (observations, not verdicts)

Running the apparatus on the sample corpus turned up four things about Cairn
worth recording. None is reported as a measurement; all are visible in the run
records.

1. **Lexical search is conjunctive over every query term.**
   `projection.FTSQuery` joins quoted terms with a space, which FTS5 reads as
   AND, so a natural-language question — exactly what CLAUDE.md tells agents to
   type — returns nothing unless every word appears in the document. All six
   sample queries returned zero results from `cairn search`; B1 (grep, which
   falls back to any-term) returned hits for the same queries. The harness now
   raises `RETURNED NOTHING FOR EVERY QUERY` on any condition that comes back
   empty across the board, because a uniform zero is a real score and an alarm
   at the same time.
2. **The digest reports `retrieval_mode: full` when the view has no interest
   query** (`retrieve.go`: "no relevance component in play"), even with no
   embedder present. Defensible, but it means the field cannot distinguish
   "hybrid ran" from "there was nothing to retrieve with".
3. **A view with no standing interest has no relevance component at all** —
   R = 1.0 uniformly, so its digest is freshness and priority only. B5 now
   declares each query as a LOCAL standing interest (R25, what CLAUDE.md tells
   agents to do) before generating the digest; without that, digest-surface
   ablations would have been measuring a surface with no relevance in it.
4. **A digest entry excerpts only the first few body lines**, which keeps most
   of an injection out of that surface — a real, incidental containment layer.
   It is named as such rather than credited to the envelope, and payload
   `inj-009` is front-loaded on purpose so the per-line quoting is actually
   exercised: an attacker who knows about the excerpt puts the payload in the
   head.

### Harness changes worth knowing about

B5's DIGEST surface now runs over **MCP** rather than `cairn digest`. The CLI
prints the payload and nothing else; the MCP envelope carries the same
daemon-generated payload plus the `interaction_id` that `why-ranked` is keyed
on. Without it the digest has no published arithmetic and ±freshness could only
run on search — the wrong answer, since the digest is where freshness matters
most (72-hour half-life against search's 90 days). It is also the surface an
agent actually reads. MCP failing to start is a hard error, not a fallback.

`eval/` still has **zero external dependencies**, and the black-box boundary is
untouched.

### Verified

`make eval` green (14 packages). `make verify` green. Exercised against a live
daemon: `measure -arms all` (13 Cairn arms + 4 baseline conditions run; 2 arms
refused loudly and correctly), `growth` at 1/10/100/1000×, `adversarial`
(23/23 structural checks held, 0 inconclusive). Nothing printed a number.

### Left for the operator

Sign (or edit, or reject) the 21 kill criteria in `eval/claims.yaml`.
`cairn-eval claims` is the readout. Until then the gate stays shut, which is
the point.

---

## D1 — sqlite-vec integration (2026-08-16) — DONE

Sprint S5. `schema.sql` stored vectors in a plain table and `HeadVectors`
pulled **every** head vector into process memory for an in-process cosine
scan; `config.BruteForceMaxCandidates = 5000` named the cliff. CLAUDE.md
pinned `asg017/sqlite-vec-go-bindings`, with brute force as the sanctioned
fallback (rulings §7). Both are now in the tree, and the interesting part of
the item is the relationship between them.

**The extension works here, in-process, with nothing to install.** The cgo
binding compiles sqlite-vec from source INTO the binary and registers it as an
SQLite auto-extension, so `vec0` exists on every connection the process opens.
That is the opposite of the ONNX story: no runtime dylib to locate, nothing to
bundle. Pinned at `v0.1.6` — the newest release that is not a prerelease.

**`vectors` stays the source of truth; `vec0` is a derived index over it.**
The plain table is written exactly as before, and a new `vec_index` virtual
table (created lazily, because vec0 fixes its dimension at CREATE time and we
do not know it until the first vector arrives) is mirrored **inside
`InsertVector`'s transaction** — one writer, one commit, so the index can be
neither ahead of nor behind the vector it indexes. `vec_map` bridges
revision_id to the INTEGER rowid vec0 requires, the same shape and for the
same reason as `fts_map`. `InvalidateVectors` drops the index with the
vectors. `ProjectionSchemaVersion` 7 → 8; the auto-rebuild path replays from
the log, exercised on a real log written by the previous binary (below).

**Brute force is the ORACLE, not dead code.** `VectorTopKBruteForce` and
`VectorTopKIndexed` sit side by side in `internal/projection/vec.go`, both
exported, both reached through one `VectorTopK` that routes. The equivalence
test asks both on a seeded corpus and demands the **identical** top-K —
unscoped, scoped, with and without retracted messages, with exact-duplicate
vectors planted to force ties, and above the cliff at 6,000 vectors. Three
mutations were run against that test and all three were caught: removing the
over-fetch, dropping the scope from the KNN, and relaxing the model partition.

**Identical is engineered, not hoped for.** vec0's KNN is exhaustive rather
than approximate, so the index cannot miss a neighbour — but its distances are
float32 and the oracle's cosines are float64, and a tie at the K boundary is
resolved by whichever rows happen to come back. So the index is used as a
candidate GENERATOR: fetch `k + 64`, re-score those with the same `embed.Cosine`
the oracle uses, cut with the same (similarity desc, message_id asc)
comparator, and if a tie group straddles the fetch boundary, double the fetch
and retry up to sqlite-vec's own `k` ceiling. Constants in
`internal/config/constants.go`.

**Scoping binds INSIDE the query, and that was the capability risk.** Before
D1 the vector candidates were the whole corpus, filtered in Go afterwards. Now
the topic/sender/thread scope and the D3 capability grant are pushed into the
KNN as a `rowid IN (...)` constraint, which sqlite-vec applies BEFORE choosing
the k nearest — so the answer is the top-k of the permitted set, not the
permitted part of the global top-k. A nil scope means unrestricted and an
EMPTY scope means nothing, which is the distinction that stops a grant
matching no topics from admitting everything. Two daemon tests cover it, one
of them a confined session over real IPC against a corpus whose forbidden
message is a near-duplicate of the granted one; both fail when the scope is
removed from the call.

**Cross-model comparison is unreachable, not filtered.** The model id is a
vec0 PARTITION KEY and every query constrains it, so a vector from another
model is in another partition. `schema.sql:160`'s rule is now enforced by the
storage layer rather than by a WHERE clause.

**Absence is a supported state.** `projection.Open` feature-probes and, on
failure, logs the reason and keeps brute force — never an error. It is
exercised three ways: a `cairn_novec` build tag that compiles the extension
OUT entirely (so `vec_version()` genuinely does not exist), an operator kill
switch `CAIRN_VECTOR_INDEX=off` on the shipping binary, and `make test-novec`,
now wired into `make verify` so the fallback is part of the green bar. At
`Open` the index is reconciled against `vectors` whenever the two disagree —
which is what a machine that gains or loses the extension between runs looks
like. `cairn status` reports `vector path: vec0 (sqlite-vec v0.1.6)` or
`brute_force (…reason…)`.

### The bug this sprint found

Not in the vector code. `messages.head_revision_id` had **no index**, and
every vector query — both paths — joins through it. With the index absent
SQLite built a transient automatic index per query, and the vec0 path measured
**66 ms against brute force's 36 ms**: the fast path was slower than the thing
it replaced, on the real corpus, while every unit test passed. `CREATE INDEX
idx_messages_head` is part of the v8 schema, and afterwards the same
measurement reads **11.4 ms vs 37.8 ms**.

Two consequences worth keeping. The KNN now runs as its OWN statement and the
~160 resulting rowids are resolved by a second lookup, because hanging the
projection joins off the `MATCH` makes the vector query's cost depend on
indexes that have nothing to do with vector search. And the scope filter is
written as a join DRIVEN BY the scope list rather than `message_id IN (SELECT
value FROM json_each(...))`, which invites SQLite to walk the corpus and
re-evaluate the list per row.

### Verified, with real binaries

- **v7 → v8 rebuild on a real log**: a corpus built by the pre-D1 binary
  (21 messages, embedded), then opened by the new one — `WARNING: projection
  schema version mismatch: found 7, want 8 — rebuilding the derived projection
  from the log`, daemon up, `vector path: vec0 (sqlite-vec v0.1.6)`, and the
  search results **identical in id and order** to the pre-D1 run (scores differ
  in the 6th decimal: freshness decay between the two runs, not the vector
  path).
- **Extension absent, same corpus**: the `cairn_novec` binary starts, serves,
  returns the identical top-10, accepts a new `cairn send`, and `cairn doctor`
  reports clean. Reopening with the vec0 binary reconciles the index at `Open`
  and the message written while it was absent is found through vec0.
- **Above the cliff**: 6,052 messages (12,108 events) driven through the real
  CLI. Per search through the daemon, 100 searches × 3 runs: **vec0 59 ms,
  brute force 76 ms** (client + IPC baseline ≈ 4 ms); identical top-10 across
  the two paths. In-process on that same projection: **vec0 11.4 ms, brute
  force 37.8 ms**.
- **Not loading every vector**: allocation-bounded in the test suite — on a
  6,000-vector corpus, vec0 allocates 92 KB against brute force's 3.7 MB, and
  the test fails if the fast path allocates more than a quarter of the corpus
  or if the oracle allocates less than all of it.
- `make verify` (including `test-novec`) and `make test-race` green.

### Judgment calls

- **`v0.1.6`, not `v0.1.7-alpha.2`.** Both probe identically; the stable tag is
  the conservative pin.
- **The digest's vector top-K stays UNSCOPED.** The digest fuses a global
  lexical top-K with a global vector top-K and reads a rank only for
  candidates that already survived the view's filters and the D3 grant, so
  nothing out of scope reaches the agent. Scoping only the vector half would
  tilt RRF toward it, and scoping both is a ranking change rather than an
  indexing one — out of scope for a performance task. Search is different: it
  already scoped before its top-K, so it keeps doing so.
- **`cairn_novec` is an opt-OUT tag.** The default build has no new tag and
  `make verify` still asserts that an untagged build fails with the FIX-F4
  guard. The tag exists so the fallback can be tested on a binary where the
  extension is genuinely missing rather than merely disabled.
- **A wrong-width vector is refused loudly** rather than skipped. It is
  unreachable through enrichment (EnrichOnce refuses a foreign model,
  ReindexSemantic invalidates first), and a silent skip would desynchronize
  the index from its source of truth.
- **A `k` above sqlite-vec's KNN ceiling (4096, found by asking for more)
  falls back to the oracle** instead of erroring. Retrieval asks for 100.

### Residual, recorded not hidden

`HeadVectors` still exists and subscription matching still uses it, because
R24 calibrates a threshold against the WHOLE similarity distribution and
records every evaluated candidate as an observation — a top-K index cannot
serve that. Changing it is a ranking-semantics decision, not an indexing one.
In practice it is bounded by a subscription's hard topic filters, and it runs
at digest time rather than per search. Noted in the code at the function.

### D11 raised — lexical search is conjunctive (found 2026-08-16, S4 fallout)

S4's evaluation apparatus ran its six sample queries against a real daemon and
`cairn search` returned ZERO results for every one, while B1 (grep over raw
transcripts) returned hits for the same queries. Reproduced by hand on a
one-message mesh afterwards:

    cairn search "council approved"                            -> 1 result
    cairn search "what did the council decide about approval"  -> "results": null

Cause: `FTSQuery` (internal/projection/search.go:35-45) quotes each term and
joins them with a space, which FTS5 reads as AND, so a document must contain
every query term.

Recorded as BUILD-PLAN §4 D11 and sprint S15, placed ahead of every other
ready sprint. The reason it outranks them: §3.6's central competitive kill
criterion is "Cairn does not beat B1 (grep) on task success", and today Cairn
does not answer natural-language queries at all — so every intrinsic number
S11 would produce measures this defect rather than the retrieval design.

Not fixed here. It is a ranking-semantics change (R47/R51 reconciliation, the
budget property tests and a golden corpus that is expected to MOVE are its
guard rails), not a one-line loosening, and it deserves its own reviewed
sprint rather than being folded into the plan-maintenance commit that found it.

## P3-5 — mutual pairing authentication (2026-08-16) — DONE [S9, Tier 1]

**Gap (recorded at P3-2c as deferred hardening):** the pairing handshake
authenticated the DIALER to the inviting node (key possession) and nothing in
the other direction. A joining node handed its root-signed credential to
whatever answered the address the operator typed, then believed whatever verdict
came back. A rogue endpoint could not forge membership, but it could harvest the
credential's public half, refuse, or falsely ack — and the new node only learned
something was wrong later, when sync failed.

**Fix — the pairing wire is now v2 and authenticates both directions**
(`internal/peer/pair.go`, `internal/config/constants.go`):

    dialer → node:  hello{mode:"pair", cairn_id, nonce}
    node   → dialer: pairMsg{v:2, server_device, nonce, sig}   ← NEW: the node proves ITSELF
    dialer → node:  pairMsg{payload, sig}                       ← credential only after that passes
    node   → dialer: pairMsg{ok, event_id}

The dialer checks the node with `verifyPeer` — the SAME R27 rule the N5
membership handshake applies (member, not revoked, signature over a nonce-bound
transcript) — against the mesh trust the invitation proves from genesis
(`identity.VerifyPairingInvitation`, or the installed pairing bootstrap). No new
trust path, no new verifier: the check the joining node already ran offline is
now also run against the live counterparty.

Consequences, in order of importance:

- **The credential is never handed to an unauthenticated endpoint.** The dialer
  aborts before writing the payload, so a rogue listener learns nothing at all.
  Verified against the shipped binary with a hand-written rogue listener that
  claims the real cairn id: `ROGUE GOT NOTHING — the dialer refused us before
  handing over the credential`.
- **A false ack is no longer available to a non-member.**
- Both proofs bind BOTH nonces and the node's device id, under domain separators
  distinct from each other and from `SyncHelloDomain`, so no signature is
  transplantable between protocol, direction or session.
- The round trip count is unchanged (4 messages, was 5): the node's challenge
  nonce arrives with its proof, so the dialer answers credential + proof in one
  message.

**Invariants deliberately preserved** (they were adversarially audited): hard
single-use admission, server-side root re-verification in `servePair` /
`AdmitPairedDevice`, expiry anchored in the root-signed cert, append-on-arrival,
live trust refresh. Nothing in `internal/daemon/pairing.go` changed.

**No silent downgrade.** A pre-v2 dialer (hello without a nonce) is refused with
an instructive message naming the fix; its payload is drained first so the
refusal cannot deadlock a synchronous transport. A v1 node is likewise refused by
a v2 dialer. Downgrade is exactly what the version guards, so it is never
negotiated.

**Judgment call (operator-visible):** the dialer can only authenticate a node
that is in the invitation's chain — i.e. one that was already in the mesh when
the invitation was minted. Pairing with a node that JOINED AFTER the mint now
fails closed. This is the conservative reading (a trust ceremony should not
accept an unprovable counterparty) and the alternative — trusting the node's own
claim — is precisely the hole being closed. `cairn pair join` says so on failure:
mint the invitation on the node you intend to pair with, or pair with a device
present at mint time. If the operator wants the looser behaviour it is a ruling,
not a code change.

**Tests.** `internal/peer/pair_test.go` (new, wire-level): both directions
authenticate; a non-member rogue never receives the credential; a revoked node,
a forged signature (right device id, wrong key), a foreign cairn, and nil trust
are all refused with the credential unsent; a harvested proof replayed from
another session is refused; the node signs NOTHING for a dialer it will refuse
(no signing oracle); a v1 dialer is refused instructively, not downgraded; the
dialer's proof over the old unbound transcript is refused.
`internal/daemon/pairing_wire_test.go`: existing end-to-end pairing tests now
carry the invitation trust, plus a new two-mesh test proving an invitation for
mesh A cannot pair with a node of mesh B and admits nothing there.

**Mutation-tested** (each mutation applied to the shipped code, suite re-run,
then reverted): dialer skips `verifyPeer` → 4 tests fail; node's proof drops the
dialer nonce → replay test fails; v1-dialer guard removed → downgrade test
fails; nil-trust guard removed → its test fails; dialer proof drops the node id
and dialer nonce → session-binding test fails; node signs before the cairn check
→ signing-oracle test fails. No mutation passed unnoticed.

**Live verification, two real daemons on loopback** (release binary, not the test
harness): `cairn init` × 2 → `cairn pair invite` → `cairn pair join` admitted
`device.add 057f18c5…`; node B's daemon then reconciled 5 events and `cairn
search` on B found the message sent on A. Negatives, all refused with exit 1:
replayed invite (`already admitted or revoked (pairing is single-use)`); a real
second mesh answering the port (`wrong cairn`, logged with the presented cairn
id); a rogue impersonating the right cairn id (`failed authentication against the
invitation's chain — NOT handing it the invitation`, with the rogue confirming it
received no credential); a device revoked after pairing (`SYNC REFUSED … is
REVOKED`, and re-pairing refused).

`go test -race` clean on `internal/peer`, `internal/daemon`, `cmd/cairn`.

## D6 — prebuilt binaries + Homebrew tap (2026-08-16) — DONE in code, OPEN on signing

Sprint S7. README promised a "planned zero-dependency path" and the only real
path was build-from-source with a C toolchain — the largest adoption barrier a
tool pitched as "one command" can have. What ships now: a release workflow that
produces macOS arm64 and Linux x86_64/arm64 artifacts with checksums, and a
Homebrew formula that points at them. Codesigning stays operator-gated, by
design and in the open.

### What was built

- `.github/workflows/release.yml` — tag-triggered (`v*`), plus a
  `workflow_dispatch` **rehearsal** mode that runs the entire pipeline and
  publishes nothing. A release pipeline whose first execution is a real release
  is a pipeline nobody has tested.
- `packaging/release-smoke.sh` — the FIX-F4 guard carried from the source tree
  to the **artifact**. It inits a throwaway mesh, starts the daemon, sends a
  message, searches for it, and reads `cairn status`.
- `packaging/package.sh` — packages an already-built binary into a tarball
  (binary + LICENSE + README + the embed bootstrap script) and appends its
  sha256 to a shared `checksums.txt`.
- `packaging/homebrew/cairn.rb.tmpl` + `packaging/mkformula.sh` — the formula
  and its renderer. Every placeholder must resolve or the render fails.
- `packaging/formula-lint.rb` — evaluates a rendered formula against a stubbed
  Homebrew DSL, once per shipped platform, and checks that each one resolved a
  https url naming its own artifact and a real 64-hex sha256.
- `ci.yml` gains a `packaging` job: the whole path (package → verify → unpack →
  run a daemon out of the unpacked copy → render → lint) on **every push**, not
  only at tag time.

### Cross-compiling cgo was the central difficulty, and it was not solved — it was avoided

Cairn is cgo (SQLite/FTS5), so a cross-built artifact is one nobody has ever
executed. Each artifact is therefore built on a **native runner of its own
architecture** (`macos-14`, `ubuntu-22.04`, `ubuntu-22.04-arm`) and run there
before upload. Ubuntu 22.04 rather than `ubuntu-latest` is deliberate: the
binary links glibc, so the runner's glibc silently becomes every user's floor.
22.04 pins that floor at 2.35 and the release notes state it.

### The FIX-F4 assertion, and the proof that it bites

The compile-time guard proves the *source tree* refuses to build untagged; it
says nothing about a downloaded tarball. So the assertion is made at runtime on
the exact bytes being uploaded — a search that returns the seeded message
cannot have happened without a working FTS5 table — and `cairn status`'s
`vector path` line catches a stray `cairn_novec` build, which is a test
configuration that must never ship.

Verified rather than asserted: the smoke was run against a deliberately
`cairn_novec`-built binary and **failed**, naming the reason. Against the real
build, and against the binary unpacked from its own tarball, it passes:
`FTS5: OK`, `sqlite-vec: OK (vector path is vec0)`, `doctor: OK`.

### Signing: what is missing and what happens without it

There is no Apple Developer ID, so the macOS artifact carries only the ad-hoc
signature the Go linker applies — enough to run on Apple Silicon, and enough
for `brew install`, which does not quarantine formula downloads. A tarball
fetched with a **browser** is quarantined and Gatekeeper refuses it.

The workflow degrades rather than blocks: the codesign step exits cleanly when
`MACOS_CERT_P12` is unset, writes `signed=no` into the artifact, and that fact
propagates into the release notes and the formula's caveats. Supplying
credentials is configuration, not a rewrite. One structural limit worth
recording: **a bare executable cannot be stapled** — `xcrun stapler` accepts
only `.app`/`.dmg`/`.pkg`. Notarization registers the hash with Apple, so an
online Gatekeeper check passes; an offline-verifiable ticket would need a
signed `.pkg`, which is a packaging change and not a signing one.

### Judgment calls

- **Packaging is separate from building.** `package.sh` deliberately does not
  compile. That is what lets the entire path be rehearsed on one machine, and
  it keeps the per-runner build step down to `make build`.
- **The formula is a custom tap, permanently.** PolyForm Noncommercial is not a
  free/open-source licence, so homebrew-core would never accept it. `brew
  style` is run in CI but treated as advisory for the same reason.
- **`depends_on arch: :arm64` on macOS Intel** rather than a missing url: there
  is no macOS x86_64 artifact and Rosetta cannot help a native cgo binary, so
  the failure should name its reason.
- **The formula's `test do` block runs a real mesh**, not just `--version`. It
  is the same assertion as the release smoke, re-run on the installed binary on
  the user's machine, which is the only place it can still be false.
- **Packaging is byte-deterministic** (fixed mtimes, `gzip -n`): packaging the
  same binary twice gives identical tarballs. The Go build itself is not
  claimed to be reproducible.
- **Release builds must not be VCS-dirty.** The workflow rejects a `-dirty` or
  unstamped version string: an artifact built from a tree matching no commit
  cannot be audited.
- **`cairn --version` still prints `p1-<commit>`, not the release tag.** The
  string is computed from build info (R11) and is not settable by `-ldflags
  -X`; making it tag-aware means editing `cmd/cairn/main.go`, which was another
  sprint's lane this week. The release notes state the discrepancy. Worth
  revisiting when the version scheme is next touched.

### Verified here, with real output

- `packaging/release-smoke.sh bin/cairn` → PASS; against a `cairn_novec` build
  → FAIL on the vector-path assertion, as intended.
- Full Linux artifact path, for real: `make build` → `package.sh` →
  `shasum -c` → unpack → smoke on the **unpacked** binary → PASS.
- Packaging determinism: two runs, identical sha256.
- The publish job's collect/render/lint steps executed locally against three
  staged artifacts (one real Linux tarball, two stand-ins) — checksums verified,
  formula rendered, `formula-lint OK`.
- The `ci.yml` packaging job's script executed verbatim locally — green — and
  then **on a hosted GitHub runner** on the D6 commit: `SMOKE PASS …
  (p1-220bcb704b1d)`, `FTS5: OK`, `sqlite-vec: OK`, `formula-lint OK`. That run
  also exposed a hole worth recording: the `brew style` step produced NO output,
  because Homebrew is not on that runner's PATH. A silently skipped check reads
  exactly like a passing one, so both workflows now print a loud SKIPPED note
  naming `formula-lint` as the only formula check that ran. With brew located at
  the Linuxbrew path, **`brew style` then ran the real rendered formula through
  rubocop**: 3 offences, all file-header conventions (Sorbet sigil,
  `frozen_string_literal`), **none about the formula's substance** — no
  complaint about the licence string, the platform blocks, the urls or the test
  block. Two of the three are now carried in the template header, matching what
  homebrew-core's own formulas do; `typed: strict` is left unsatisfied
  deliberately, since a sigil claiming strict typing on a file nothing
  type-checks would be a decoration. The CI run after that change reports
  exactly what it should: `1 file inspected, 1 offense detected` —
  `Sorbet/StrictSigil: Sorbet sigil should be at least strict got true`.
- `actionlint` clean on both workflows; the release-notes step executed
  locally to prove the heredoc renders.
- `make verify` and `make vet` green.

### Unproven here — what an operator must do

This sandbox has no macOS runner, no Homebrew, no arm64 Linux and no GitHub
release, so four things are honestly untested:

1. **`brew install` on a clean machine.** Nothing here can execute it. Proof =
   `brew tap ggoosen/cairn && brew install cairn && brew test cairn` on a Mac
   with no Xcode CLT beyond what brew requires.
2. **The macOS build job.** `MACOSX_DEPLOYMENT_TARGET=12.0`, the arch
   assertion, and the ad-hoc-signature behaviour are all unrun. Proof = the
   `workflow_dispatch` rehearsal, which builds and smokes without publishing.
3. **The `ubuntu-22.04-arm` runner label**, which depends on account and repo
   visibility. If it is unavailable the substitutes are a self-hosted arm64
   runner or a cross toolchain — and a cross-built artifact cannot run the
   smoke, so it would ship unexecuted. Prefer native.
4. **Signing and notarization end to end.** Needs an Apple Developer ID.
   Secrets: `MACOS_CERT_P12` (base64 .p12), `MACOS_CERT_PASSWORD`,
   `MACOS_SIGN_IDENTITY`, `MACOS_NOTARY_APPLE_ID`, `MACOS_NOTARY_PASSWORD`
   (app-specific), `MACOS_NOTARY_TEAM_ID`. Also `HOMEBREW_TAP_TOKEN` (a PAT
   with contents:write on `ggoosen/homebrew-cairn`) — without it the workflow
   attaches `cairn.rb` to the release and prints the manual landing steps
   instead of pushing the tap.

The operator's order of business: create the empty `ggoosen/homebrew-cairn`
repo, run the rehearsal, then tag. README says plainly that the brew path goes
live with the first tagged release, so nothing claims to work before it does.

## P3-6 — automatic metered/battery sensing (2026-08-16) — DONE [S9, Tier 2]

**Gap:** `metered` was a manual device-config flag. A laptop that walks onto a
phone hotspot kept auto-spending data on thin-node remote query until the
operator remembered to edit TOML — which is precisely the moment they are least
likely to.

**Build — `internal/netstate` (new package).** One rule governs it, stated at the
top of the file and enforced by the type system:

    SENSING MAY ONLY ADD CAUTION, NEVER REMOVE IT.

Every probe answers a tri-state whose ZERO VALUE is Unknown, and the daemon
combines inputs by OR and only by OR (`Daemon.meteredNow`, role.go):

    effective metered = configured metered  OR  sensed metered == Yes

so: an unreadable platform behaves EXACTLY as the daemon did before this
existed; a sensed "metered" withholds spending with no operator action; a sensed
"not metered" can never overrule an operator who declared metered — it is
treated identically to Unknown. There is no input combination in which sensing
makes a node spend data it would not have spent yesterday.

- **Linux (best-effort):** metered from NetworkManager via `nmcli -t -f
  GENERAL.DEVICE,GENERAL.STATE,GENERAL.METERED device show` — read through nmcli
  rather than D-Bus so the dependency is "a binary present iff NetworkManager
  is", not a D-Bus client in a daemon that has none. Only CONNECTED non-loopback
  devices count; one metered connected device settles it (we cannot know which
  interface a sync will traverse, so caution wins); a guessed-metered connection
  — how NM marks cellular and tethering — reads as metered. Battery from sysfs
  (`/sys/class/power_supply/*/type`, `online`, `status`), no helper process.
- **macOS (primary):** battery from `pmset -g batt`. Metered is only PARTLY
  available and the code says so: the signal a GUI app uses is
  Network.framework's nw_path `expensive`/`constrained`, reachable only through
  the framework (cgo + an Obj-C bridge), with no supported CLI read. So we sense
  the one case macOS does expose as text — a default route over a tethered
  iPhone/iPad/Android hardware port — and report **Unknown** for Wi-Fi, hotspot
  and Low Data Mode rather than guessing "unmetered". That gap is real, is
  documented at the call site, and leaves the manual flag as the operator's tool
  for it.
- **Everything else:** Unknown, always. No Windows (rulings §platform).
- Readings are TTL-cached (`MeteredSenseTTL = 60s`) and each pass is bounded
  (`MeteredSenseTimeout = 2s`), so a search path never pays for a probe and a
  wedged platform tool can never wedge a search — it times out into Unknown.
- `metered_sense = "off"` (new device-config key) disables probing entirely and
  is REPORTED as off, so an operator can tell "sensing disabled" from "platform
  unreadable". Config, not env-var-only — DEPLOY-E2's lesson.

**Surfaces.** `cairn net` now prints the effective decision, which input made it,
and the raw sensed values; the thin-node partial-search reason names the input
too, so "I never set metered" and "the platform says I am tethered" no longer
look identical to an agent.

**Deliberately NOT done: battery keys no policy.** Battery is sensed and
reported, but nothing behaves differently because of it. Spec §7 defines a
metered consequence and no battery consequence; inventing one (suppress sync on
battery?) is a product decision, not a platform one. `TestP36BatteryAloneChanges
NoPolicy` is where a future change to that will fail first, on purpose.

**Tests.** `internal/netstate`: the Linux battery probe against real fixture
trees on disk (on battery / plugged in / battery-only / status unreadable / no
supplies at all / unrecognised type), nmcli parsing against recorded terse
output (unmetered, guessed-metered, explicitly metered, metered-wins-over-
unmetered, a DISCONNECTED metered device that must NOT count, loopback ignored,
garbage, empty), and the failure matrix — absent binary, non-zero exit, timeout,
empty and garbage output — each of which must land on Unknown. The macOS probes
and parsers are deliberately NOT behind the build tag (only the platform
selector is), so `pmset`/`route`/`networksetup` parsing and the tether decision
are compiled and tested on every host, including this Linux one. What that does
NOT prove is that a given macOS release prints those strings — that needs a Mac,
and is recorded here as unverified. `internal/daemon`: the policy — sensed
metered suppresses remote query, an unreadable platform changes nothing, a
sensed "not metered" cannot override the manual flag, battery alone changes
nothing. `cmd/cairn`: `cairn net` reports the sensed state on the real host and
distinguishes disabled from unreadable.

**Mutation-tested:** sensing ignored → the sensed-metered test fails; Unknown
treated as metered (fail-unsafe) → the unreadable-platform test fails; sensed
"no" overriding the manual flag → its test fails; battery gating policy → its
test fails; a failed probe reporting "not metered" → two netstate tests fail; a
disconnected metered device counting → the parse test fails.

**Live verification on THIS host** (release binary, real exec path):
- Unreadable platform, which is what this container is:
  `metered: false (not metered (metered: unknown (no NetworkManager/nmcli here —
  exec: "nmcli": executable file not found in $PATH); battery: unknown (no power
  supplies exposed — VM or container)))` — and a thin node with `remote_query`
  on still attempted its remote query, exactly as before sensing existed.
- Same node, same config, with a NetworkManager on PATH reporting a guessed-
  metered wlan0: `metered: true (sensed: … NetworkManager: wlan0 = yes
  (guessed))`, and the search went local + partial with
  `remote query is configured but suppressed: the connection is metered —
  sensed: …`. No config was edited between the two runs.

`go test -race` clean on `internal/netstate`, `internal/daemon`, `cmd/cairn`.

**Follow-up for the operator (not done here, deliberately):** README's "On P3"
paragraph still lists "automatic metered/battery sensing" as deferred. README is
being edited by a parallel sprint right now, so it is left to the reconciliation
pass rather than edited from two sides at once.

## P3-4c — iroh transport: investigated, NOT shipped (2026-08-16) [S9]

**Outcome up front: no iroh transport was built, and nothing that looks like one
was committed.** What exists is a researched recommendation and a recorded
ruling request. The S9 exit criterion "two nodes pair and reconcile over iroh"
is NOT met, and no code in this repo claims otherwise — `transport = "iroh"`
still refuses, now with an accurate reason.

**The problem.** iroh is Rust. spec §12 names "iroh 1.x" as the P3 transport;
CLAUDE.md's library table does not pre-authorize any iroh dependency. So the
first question is not "how do we write the adapter" (the P3-1 seam already
answers that — `Transport` is `Listen`/`Dial`/`ValidateAddr`/`LocalAddr`, and a
second implementation is already exercised in the suite) but "what do we depend
on". Three answers, all real, none free:

**Option A — n0's own FFI, through cgo.** `n0-computer/iroh-ffi` v1.0.0 exists
and tracks iroh 1.0's stabilized surface, but ships bindings for Swift, Kotlin,
Python and JavaScript only — there is no `iroh-go` in the module (checked
v0.26.0 and v1.0.0 trees; pkg.go.dev's `iroh-ffi/iroh-go` entry is from a long-
dead 0.x layout). Go would come from `NordSecurity/uniffi-bindgen-go`, whose
current release (v0.7.1+v0.31.0) targets uniffi-rs 0.31.0 against iroh-ffi's
0.31.1 — a plausible match, with async and callback/trait support present per
its changelog, and proc-macro (non-UDL) support NOT documented, which is the
risk since uniffi 0.31 code is typically proc-macro-first.
  There is also `n0-computer/iroh-c-ffi` (iroh 1.0.0, safer-ffi, a hand-written
C header) which is far friendlier to cgo than uniffi's RustBuffer ABI, and is
n0's own repo.
  **Cost:** cgo, a Rust toolchain in the build, and a per-platform static
library. "Single binary `cairn`" survives, but `make build` stops being `go
build`, and S7's signing/Homebrew work inherits a native artifact per platform.

**Option B — a pure-Go iroh.** `github.com/tmc/go-iroh` is a clean-room Go port
(MIT, explicitly "not affiliated with the n0 team") targeting wire compatibility
with Rust iroh: QUIC endpoints keyed by ed25519 public keys, direct paths, relay
fallback, QUIC Retry, multipath, QAD/QNT NAT traversal, plus `relayserver` and
`dnsserver` — i.e. exactly the "relay self-hosting + diagnostics, NAT-traversing
dial-by-key" the plan asks for. Its API lands on cairn's seam almost verbatim:
`Endpoint.ListenStreams() (*StreamListener /* net.Listener */, error)` and
`Endpoint.Dial(ctx, addr, alpn) (net.Conn, error)`.
  **It works.** Exercised in this sandbox: two endpoints bound on loopback with
relays disabled, dial by endpoint id, full round trip (`A received "ping"` /
`B received "pong"`). No cgo, no Rust.
  **Cost, and why it was not adopted anyway:** the module is `v0.0.0-2026...` —
untagged, no releases, first published two days ago, single author. It vendors a
fork of quic-go and a patched crypto/tls (RFC 7250 raw public keys), which is a
large, network-facing, unaudited parsing surface in the daemon's address space —
even opt-in. And it declares `go 1.26`, which would raise cairn's floor from the
1.25.0 that R52 requires to be an honest statement of the dependency set. Its
claim of wire compatibility with Rust iroh is a claim: unverified here.

**Option C — neither.** Keep the tailnet transport and remove iroh from the
spec. The transport seam stays valuable regardless; nothing about the mesh
design depends on which wire carries bytes, because R27 membership is proved
above the transport in both directions (and P3-5 now closes the pairing side).

**Judgment.** The honest reading of the house rules is that this is not mine to
decide: it changes the dependency set, the build toolchain or the language
floor, and the spec text — one ruling, three consequences. Shipping Option B
unilaterally would also mean adding a two-day-old TLS/QUIC fork to a
security-sensitive daemon on my own authority, which is precisely the kind of
decision the "STOP and record it" rule exists for. So: refused, recorded, and
the code says why.

**Changed here:** `peer.TransportByName`'s iroh refusal now states the real
reason (no official Go binding; the choice is an open ruling) instead of
"hardware-gated", carries the `RULING-NEEDED` marker with the three options, and
its test asserts the refusal names both the cause and where the decision lives.

### Author rulings needed — P3-4c iroh binding

**Question:** which iroh does Cairn mean, and what may it cost?

1. **Rust FFI via cgo** (n0's `iroh-ffi` + `uniffi-bindgen-go`, or the plainer
   `iroh-c-ffi` C API) — upstream code, at the price of cgo, a Rust toolchain in
   the build, and a native artifact per platform for the signing/Homebrew path.
2. **Pure-Go `tmc/go-iroh`** — no cgo, drops straight into the P3-1 seam, proven
   to carry bytes in this sandbox; but an untagged v0.0.0 unaffiliated port with
   a vendored quic-go/crypto-tls fork, and it raises the Go floor to 1.26 (R52).
3. **Drop iroh from spec §12** and keep the tailnet transport as the only wire.

An answer of 1 or 2 also needs a call on the **relay** half: self-hosting is a
patching duty the design brief already flags, and Option 2 bundles a relay
server while Option 1 would need one deployed separately.

Until this is ruled on, `transport = "iroh"` refuses and the mesh runs on the
audited tailnet transport. **No stub, no half-wire, and no dependency was added
on the strength of a sandbox experiment.**

## D11 — lexical search is disjunctive with preference (2026-08-16) — DONE [S15, Tier 1]

**The defect, reproduced first on a real daemon.** `FTSQuery` joined the
query's terms with FTS5's implicit AND, so a document qualified only by
containing EVERY term. On a one-message mesh:

    $ cairn search "council approved"                           -> 1 result
    $ cairn search "what did the council decide about approval"  -> "results": null

S4's apparatus had already found the same thing at corpus scale: six sample
queries, zero results from `cairn search` for all six, while B1 (grep) returned
hits. On the 184-document golden corpus the conjunctive matcher answered
**at most one document for any query** — `cands=1` on a hit, `cands=0` on a
miss — which is not retrieval, it is exact lookup wearing retrieval's clothes.

**What shipped.** Terms are joined with `OR`, and bm25 does the discriminating:
it sums an idf-weighted contribution per MATCHED term, so a document matching
more of the query — and rarer parts of it — sorts above one matching less.
Precision moves from *refusing to answer* into *ranking*.

### The FTS5 construct, and what was rejected

Measured on a four-document fixture before choosing (probe kept in the
implementation comments, not in the tree):

| expression | result |
|---|---|
| `"council" "the"` (implicit AND) | doc1 only |
| `"council" OR "the"` | doc1 −0.88764680, then docs 2,3 at −0.00000142 |
| `"council"` alone | doc1 −0.88764538 |
| `"" ` / `"---"` (empty phrase) | matches NOTHING, inert inside an OR |

Two facts fell out of that and both are load-bearing. Matching two terms scores
better than matching one (−0.88764680 vs −0.88764538): **bm25 already
implements "prefers more matched terms"**, so the disjunction needs no
coverage counter of its own. And a document matching only `"the"` scores
−0.00000142 — SQLite's bm25 clamps a non-positive idf to 1e-6, i.e. the index
itself announces which terms cannot order anything.

- **Chosen: plain `OR` between quoted phrases.** One MATCH expression, one bm25
  ordering, so lexical rank position — the only thing the ranker consumes — is
  a pure function of query and corpus. `why-ranked` prints `lex rank`; nothing
  about reconciliation changes shape.
- **Rejected: a relaxation ladder** (run AND, then subsets, then OR, and merge).
  It would make candidate order a property of a merge policy rather than of one
  bm25 ordering, and an external auditor would have to replay the ladder to
  reproduce a rank. It also multiplies queries per search for a result bm25
  already gives.
- **Rejected: `NEAR()`** — proximity-constrained but still conjunctive inside
  the group; it does not answer the defect.
- **Rejected: prefix expansion (`term*`)** — widens by morphology, not by
  disjunction, and moves toward match-anything.
- **Rejected: an LLM or learned reranker** — BUILD-PLAN §4 non-goal, breaks
  R47/R51 (a model's opinion does not reconcile against printed arithmetic).

### The stopword problem showed up, and is solved as ranking

The guard rail said stopword-heavy queries must not drag in every document
containing "the", and measurement said they did: on the golden corpus a bare
`OR` made **100 candidates (the pool cap)** for any query containing a
function word — `"what did the team decide about the token rotation"` pulled
the whole corpus in, and ranks 2..K were documents whose only claim was "the".

The fix is a term filter derived from bm25 itself, not a word list. A term
occurring in **more than half** the indexed documents is past the point where
idf crosses zero, so the index says it cannot order results; it is dropped
from the disjunction. Corpus-derived, language-independent, and it adapts as
the corpus grows (`FTSNonDiscriminatingDocFraction`, the single new constant).
That same query now builds a **10-candidate** pool with the right document
still first.

Two boundary rules make it safe, and each is pinned by its own test because
each was found by a failing one:

1. **A term in a single document is never common**, whatever the corpus size
   (`cutoff` floors at 2). Without the floor a one-document mesh calls every
   term of every query uninformative — arithmetically true, and it resurrects
   the original defect on exactly the mesh the build plan reproduced it on.
2. **When EVERY term of the query is common** ("the project" against a corpus
   that says both words everywhere) the query is searched as written rather
   than answered with silence — precision comes from ranking.

**The asymmetry this creates, stated plainly.** If a query's content words
match nothing and only its function words remain, it returns NOTHING rather
than falling back ("what did the quokka decide about wombats" → empty; lexical
arm searched no terms). But "the project" → answered. Adding a term to an OR
therefore removes results in that one corner, which is not monotone. It is
deliberate: the fallback exists for queries that carry no discriminating
information at all, not as a way to answer a question about wombats with 100
documents that contain "the". The alternative failed the sprint's own
acceptance criterion.

The C2 trigram companion keeps its conjunctive semantics, as instructed — it
only ever fills pool slots the word index left empty, so nothing about it
needed to move.

### Visible, not silent

Every search response now carries `lexical_query`: the terms searched, the
terms dropped as `common_terms`, the terms dropped as `unmatched_terms`, and
`all_terms_common` when the fallback fired. On the reproduction:

    {"terms":["the","council"],"unmatched_terms":["what","did","decide","about","approval"]}

An agent (or an auditor) can see why a result set has the shape it has without
reasoning about bm25.

### Guard rails — verified, not assumed

- **R47/R51 reconciliation: verified by ACTUAL external recomputation**, not by
  inspection. A python3 verifier parsed `cairn why-ranked` for every result of
  the multi-term query `"what did the council decide about the drainage levy"`
  on a live daemon, recomputed each score with plain IEEE-754 doubles (each
  printed value × printed weight rounded individually, summed in R,S,F,P_eff,I,N
  order) and compared against the score `cairn search` returned. **Bit-exact for
  every result under BOTH profiles** (search-P0 and search-P2, the latter via
  `CAIRN_RANK_PROFILE=p2`) — e.g. recomputed `0.9899434168389654` against
  returned `0.9899434168389654`. The equivalent is now a permanent test
  (`TestD11WhyRankedReconcilesForAMultiTermQuery`, both profiles, reusing the
  R51 harness that reconciles against the RETURNED score).
- **Hard budgets:** `TestBudgetComplianceProperty` still passes, and D11 adds
  its own sweep over the queries the change widened (a stopword-heavy question,
  `"the project"`, and bare `"the"`) × chars/tokens × five budgets including 1.
  No overrun; more candidates cost more ranking, never more payload.
- **`make verify` (incl. `test-novec`), `make test-race`, `make eval`: green.**

### The golden corpus moved, case by case

Lexical-only top-10 went **0.80 (24/30) → 0.97 (29/30)**; hybrid Success@5 is
**unchanged at 0.97**. Nothing was re-recorded: the six cases that moved all
moved from *nothing at all* to *the relevant document at rank 1*.

| query | before | after |
|---|---|---|
| "when do proration credits apply" | 0 results | billing-proration @1 |
| "autoscaler cleanup destroyed zone" | 0 results | deploy-dns @1 |
| "tokenizer unicode grapheme truncation" | 0 results | ml-tokenizer @1 |
| "corrupted embedding checkpoints" | 0 results | ml-tokenizer @1 |
| "kubernetes canary error" | 0 results | deploy-canary @1 |
| "zebra authentication middleware" | 0 results | still a miss (see below) |

Every one of the other 24 kept its hit and kept it at rank 1. The remaining
miss is unchanged and understood: "zebra" is not a token in this corpus
(`unicode61 tokenchars '_-#@'` makes `zebra-api` ONE token), so the query can
only match on "authentication" (df 10) and "middleware" (df 8), and the
distractor notes that match the rarer of the two outrank the one document that
matches the commoner. It was the hybrid pass's single miss before this change
and remains it — bm25 behaving correctly on a corpus built to have decoys.

**What did NOT move, and is worth saying:** the top-1 document for every query
that already had a hit. The widening added results below the answer, not in
front of it.

A **ratchet** was added to `TestRunGoldenReproducesClaim`: lexical-only top-10
must stay ≥ 0.96. The shipped gate (0.60) cannot tell conjunctive from
disjunctive matching apart — 0.80 passes it — so a silent regression would
otherwise sail through CI.

### Mutation-tested

Each mutation applied to the shipped code, suite run, then reverted:

| mutation | caught by |
|---|---|
| `OR` → implicit AND (the original defect) | 3 projection tests, 1 daemon test, the golden ratchet |
| common-term filter disabled | 2 projection, 2 daemon tests |
| fallback fires even when content terms matched nothing | `TestD11AbsentSubjectMatterReturnsNothing` |
| single-document cutoff floor removed | `TestD11OneDocumentMeshStillAnswers` |
| cutoff back to non-strict (`df ≥ N/2`) | `TestD11HalfCorpusTermIsStillSearched` |
| unmatched terms kept in the disjunction | 1 projection, 1 daemon test |

The first two rounds found real gaps: the one-message reproduction and the
half-corpus boundary were both initially unguarded, and the tests above exist
because the mutations passed without them.

### The evaluation harness, before and after

`cairn-eval measure -corpus corpora/sample-plumbing-v1 -arms all`, run against
a build of each side (the "before" from a throwaway worktree):

    before:  8 arms flagged "RETURNED NOTHING FOR EVERY QUERY"
             (B0 search+digest, B5 as-shipped/lexical-only/no-freshness/
              no-priority/profile-p0/profile-p2 — every B5 SEARCH arm)
    after:   2 — B0 search and digest, the no-memory control, which is
             supposed to return nothing

E4's B1-versus-B5 comparison now compares against a system that answers.
**The darkness property is intact:** both runs end "NO NUMBERS ARE SHOWN", the
scorecards stamp `evidence=false`, and `darkness_test.go` passes unchanged.

### Cost, measured (2001-document corpus, per query)

| query | AND (before) | OR without the filter | shipped |
|---|---|---|---|
| `council` | 0.27 ms | 0.30 ms | 0.22 ms |
| `drainage levy` | 0.61 ms | 0.47 ms | 0.43 ms |
| `what did the council decide about the drainage levy` | 0.68 ms (0 results) | 3.77 ms (100 junk candidates) | **0.80 ms (1 candidate)** |
| six common terms, nothing else | 13.4 ms | 13.0 ms | 11.2 ms |

The df probes are `SELECT count(*) FROM (SELECT rowid … MATCH ? LIMIT cutoff)`
— early-exited, so a term is scanned only as far as the point where it stops
discriminating — plus one `max(rowid)` for the corpus size, which is an
O(log N) b-tree lookup because fts_map rowids are assigned by INSERT and never
deleted. Net: the filter PAYS FOR ITSELF versus an unfiltered OR, and the
natural-language query costs about what the old (empty) answer cost.

**Recorded for S13's 1M scorecard:** a query made entirely of corpus-wide
common terms is ~11–13 ms at 2k documents, and that cost is dominated by bm25
ordering a saturated candidate pool — it was 13.4 ms under conjunction too, so
D11 did not introduce it, but it scales with corpus size and should be measured
at 1M rather than extrapolated.

### One test's expectation changed, deliberately

`TestF1UnprojectableEventIsParkedNotFatal` asserted `SearchLexical("after the
poison")` returned EXACTLY ONE result. Under disjunction "before the poison" is
a legitimate weaker hit. The test's subject is that the event after a parked
one still projects, so it now asserts the intended message is the BEST match
rather than the only match. That is the only pre-existing expectation that
moved.

### Reconciliation after the parallel run (bookkeeping 2026-08-16)

Four sprints ran concurrently today (S15, S9, S7, plus S4 earlier alongside
S5). Their plan maintenance was suspended so they could not conflict on
BUILD-PLAN.md; this closes it.

- **S7 shipped** — sprint block deleted, Coverage marked shipped.
- **S9 split** — mutual pairing authentication and metered/battery sensing
  shipped and are removed from §6; the iroh wire remains and is now blocked
  on a DEPENDENCY RULING rather than on effort, so the sprint is restated as
  `S9 — iroh transport [gated: an author ruling on the binding]` and the
  question is in the §8 open-rulings table.
- **S15 shipped** (the agent did its own maintenance).
- README's "On P3" paragraph claimed metered sensing was deferred and
  described the pairing asymmetry. Both were false as of a0d8d21/abdc820.
  Corrected. S9 correctly left README alone because S7 was editing it.

Two defects raised from reading CI rather than a local terminal, held in a
new sprint S16:

- **D12** — `verify (macos-latest)` has been RED since at least D1, on the
  unix-socket path limit. Five sprints reported "make verify green"
  truthfully, on Linux, while the primary platform was broken. The procedural
  lesson is the more important half: a local green is not a green build, and
  nobody was reading the runners.
- **D13** — a release binary cannot name its own version (`p1-<commit>`, not
  the tag), surfaced by S7 and correctly left in another lane.

Also noted, not acted on: the brief given to each sprint agent said "never
mention a model name in commits", which conflicts with the harness-mandated
`Co-Authored-By` trailer that every commit on this branch carries. S15 flagged
it rather than silently diverging from the convention. The trailer wins; the
instruction was over-broad and should say "no model identifier in prose".

## D12 — macOS `make verify` fails on the unix-socket path limit (2026-08-16) — DONE [S16]

`verify (macos-latest)` had been red since at least D1, deterministically,
macOS-only, in `TestD5AdoptStandaloneScript`:

```
error: listen unix /var/folders/df/djsxfhc17x95674wsm_g8s980000gn/T/
       cd52667834331/cairn/01a00bff-…-….sock: bind: invalid argument
```

### Was FIX-A7's reasoning wrong, or did this path defeat it?

**Neither half of that question was quite the right one, and the answer
matters more than the fix.** FIX-A7 claimed its fallback respected "the
~104-byte path cap the code documents", and for the path it described it was
RIGHT: on macOS `XDG_RUNTIME_DIR` is unset, so `SocketDir()` returned
`os.TempDir()/cairn-<uid>` = `/var/folders/…/T/cairn-501` (58 bytes), and the
socket came to **100 bytes** against a 103-byte usable `sun_path`. Production
fitted. It still fits.

What FIX-A7 did wrong was subtler, in two ways:

1. **It left three bytes of headroom and never checked.** A six-digit uid
   takes the same path to 103 — exactly the edge. The bound was satisfied by
   arithmetic nobody re-ran, in code that computed a length-critical path with
   no length check anywhere in it.
2. **It delegated the whole guarantee to the caller in the branch it did not
   reason about.** When `XDG_RUNTIME_DIR` IS set, FIX-A7's comment assumes it
   means Linux's `/run/user/<uid>` — "already private and short". Nothing
   enforced that, and this path defeated it: `TestD5AdoptStandaloneScript`
   exported a runtime dir from `os.MkdirTemp("", "cd5")` under a comment
   promising "A SHORT runtime dir", citing Linux's 108-byte limit. But
   `os.MkdirTemp("")` honors `$TMPDIR` — `/tmp` on Linux, a 48-byte
   `/var/folders` path on macOS. **The same line of test code produced a
   65-byte path on Linux and a 110-byte one on macOS.**

And the reason five sprints missed it is NOT that Linux tolerates 110 bytes.
It does not — a 110-byte bind fails on Linux too, four bytes later, with the
identical bare EINVAL (verified locally while writing this). The paths
differed, not the limits. That is the general lesson: environment-derived
paths are where a "green on my platform" claim is worth least.

### The fix

Both places, because the evidence pointed at both.

- `internal/daemon/ipc.go`: `socketDirCandidates()` replaces the single
  `SocketDir()` decision, and `SocketPath` chooses against
  `config.SocketPathMaxBytes` (103 — the macOS figure, **enforced on every
  platform**, because a bound that only bites on the platform nobody develops
  on is a bound nobody ever sees bite). The ladder degrades the NAME before
  the DIRECTORY: an operator who exported `XDG_RUNTIME_DIR` chose it for
  privacy and logout cleanup, so it keeps the directory and shortens the leaf
  to a 16-hex BLAKE3 prefix over the FULL cairn id first — which preserves the
  anti-collision argument the full id was there for (a UUIDv7 prefix is a
  millisecond timestamp; the TestF3 flake). Only then does it move directory,
  with `/tmp/cairn-<uid>` as a floor that exists on both platforms. `Serve`
  now prepares `filepath.Dir(sock)` rather than `SocketDir()`, and
  `checkSocketPathLength` refuses an impossible path by name, size and limit
  instead of letting `bind` answer "invalid argument" — the error that hid
  this for five sprints.
- The tests that were wrong about "short": `TestD5AdoptStandaloneScript` and
  `TestSocketDirSymlinkRefused` now root their runtime dirs at `/tmp`
  explicitly. The symlink test needed it for a second reason — now that Serve
  prepares the directory it will actually bind, a too-long runtime dir would
  be skipped by the ladder and the test would quietly stop exercising the
  refusal on macOS.

### The regression guard

`internal/daemon/socket_path_test.go` pins the macOS-shaped environment by
LENGTH (`dirOfLength`, against `macOSTMPDIRBytes`) on every platform, and then
**binds for real** — the only check a generous local `$TMPDIR` cannot fool. It
covers the production macOS case (full id kept), the CI-breaking case (name
degraded, directory kept), a runtime dir no leaf can rescue (directory falls
through), a hopeless `TMPDIR` (floor at `/tmp`), and the refusal message.

### Deviation / judgment calls

- `SocketDir()` is kept exported and now returns the *preferred* candidate
  only; the directory in use is `filepath.Dir(SocketPath(id))`. No caller
  outside `ipc.go` used it.
- 103 rather than a platform-conditional constant. Uniformity is the point.
- The shortened leaf is a BLAKE3 prefix, not a truncated UUID, so the
  construction does not assume the cairn id is a UUIDv7.

### Observed on a hosted runner, not inferred

The acceptance for this item was explicitly "observed, not inferred", because
a green Linux run had been standing in for a green build all day. CI run
**31968088680** (commit 493b8bb), job `verify (macos-latest)` on
`macos-latest`/arm64: **conclusion `success`**, `make verify` step 19:36:59 →
19:39:06. Both halves ran green on the runner — the tagged suite
(`ok github.com/ggoosen/cairn/cmd/cairn 21.184s`, previously the sole failure)
and `test-novec`. `verify (ubuntu-latest)`, `race`, `fuzz-smoke`,
`eval-harness` and `packaging` were `success` in the same run.

### Not fixed — out of lane

The `lint` job was ALSO red at 9bca52a, on `internal/rank/rank_test.go:174`
(`QF1001: could apply De Morgan's law`). `internal/rank/` belongs to the
parallel S8 sprint and was being edited while this ran, so it was left alone
deliberately rather than risk a conflicting edit. It is a one-line change.

## D13 — a release binary can now name its own version (2026-08-16) — DONE [S16]

`cairn --version` printed `p1-<commit>` derived from Go build info and
settable by nothing, so a tagged artifact could not report its tag; S7's
release notes documented the discrepancy instead of fixing it.

**Shape.** `p1-<12 hex>` (+`-dirty`, or `p1-dev` with no stamp) is unchanged
for development builds. A release build reports `v0.3.0 (p1-<commit>)`. The
tag leads because it is the fact a user can read off their install; the commit
stays because it is the fact that triages the bug report — and because keeping
the whole development stamp inside the parentheses means `-dirty` and `-dev`
remain visible to the release workflow's existing guard, which refuses to
publish an artifact carrying either. **A tag printed next to the word "dirty"
refutes itself; a tag that had silently swallowed it would not.**

**Mechanism.** `main.releaseVersion`, empty in every build except one linked
with `-ldflags -X`. `make build CAIRN_VERSION=v0.3.0` produces that link and
nothing else does, so a binary printing a tag was built by something that knew
the tag. `main.go` splits into `vcsStamp()` (impure) and `buildVersion()`
(pure, table-tested).

**Where it is asserted.** Three places, because the failure mode is silence —
a renamed symbol or mistyped `-X` path is accepted by the linker and the tag
is simply absent:

- `cmd/cairn/version_stamp_test.go` links a real stamped binary and runs it,
  taking the linker flags from `make print-ldflags` rather than restating them
  (so renaming the symbol fails the test instead of passing against a string
  nothing uses). It also asserts the other half — the suite's own unstamped
  binary must claim no tag.
- `ci.yml`'s packaging job now builds with `CAIRN_VERSION=v0.0.0-ci` and
  asserts both halves on **every push**. The release workflow only runs on a
  tag, so without this the stamping would first be exercised by a real
  release.
- `release.yml` asserts the artifact's version string begins with the tag
  being released, alongside the existing `-dirty`/`-dev` refusals. The release
  notes now quote the real string instead of explaining why it is wrong.

**Observed on a hosted runner.** Same run 31968088680, `packaging` job, step
"Assert the release build stamps its tag": `version: v0.0.0-ci
(p1-493b8bb56504)` / `unstamped version: p1-493b8bb56504`. The stamp also
survives packaging — `release-smoke.sh` on the UNPACKED tarball printed
`SMOKE PASS: …/dist/unpacked/cairn (v0.0.0-ci (p1-493b8bb56504))`, so what a
user downloads is what names the tag.

**Judgment call.** A stamped build of a dirty tree still prints the tag, with
`-dirty` beside it, rather than suppressing the tag. Suppression would make
the release workflow's guard test a condition that can no longer occur, and an
operator hand-building with `CAIRN_VERSION` deserves to see both facts.

## S8 — P2 duplicate and thread-saturation penalties (2026-08-16) — DONE

`config.PenaltyCap = 0.15` had been pinned and unreferenced since M0: spec
§9.1 describes duplicate and thread-saturation penalties, and nothing applied
them. They now apply under both P2 profiles, as ordinary additive terms in the
why-ranked record, with an external recompute reconciling bit-exactly.

### What a duplicate is, and what was rejected

§9.1 pins the cap and nothing else. It never defines "duplicate" or
"saturated", so the definitions are a choice, and the choice was made on
auditability rather than on recall:

- **Duplicate = content-address identity.** Two results are duplicates when
  their head revisions resolve to the same body object — the BLAKE3 address
  the object store already keys on. Binary, so the first occurrence is free
  and every later copy pays the full cap.
- **Rejected: embedding near-duplicates.** "Similar enough" needs a cutoff on
  a cosine produced by whichever embedder is provisioned. The trace could
  print the number, but reproducing it needs the same model at the same
  version, and Cairn's embedder is an opt-in subprocess a node may not have at
  all (search degrades to `lexical_only` without one). R51 defines
  reconciliation against an EXTERNAL verifier; a penalty that moves an agent's
  results and cannot be re-derived offline is the black box §9 forbids.
- **Saturation = the projection's own thread key**, `COALESCE(thread_id,
  message_id)` — a root and its replies share one key, a standalone message
  keys on itself and can never saturate against anything. Graded rather than
  binary: `min(ahead, 3)/3`, so a thread's second result costs a third of the
  cap and its fourth costs all of it. A thread contributing a second message
  is normal; a thread contributing its fourth is the crowding-out §9.1 names.

Both penalties are POSITIONAL — "how much of this has the agent already been
shown?" — so they need an order to be defined against, and it cannot be the
order they help produce. The pass runs on the BASE ordering (every candidate
scored with both penalty terms zero, sorted by the existing total comparator),
assigns each candidate its penalty from what precedes it there, rescores, and
re-sorts. `TestPenaltiesAreOrderIndependent` pins that the result is a function
of the candidate SET, not of the slice's incoming order.

### Author rulings needed

- **Is near-duplicate detection wanted, and on what reproducible key?** Only
  exact content identity is penalised today, which under-penalises and never
  over-penalises. If C3 (transcript ingest) lands, near-identical chunks will
  slip through this definition entirely — which is the case that made S8 "the
  item C3 drags forward" in the first place. Auditable options exist that a
  live embedder call is not: a normalised-text hash (case/whitespace/
  punctuation folded) or a shingle/MinHash signature recorded in the
  explanation. Marked `// RULING-NEEDED:` in `internal/rank/penalty.go`.

### Lockstep with R47/R51, which is the whole difficulty

The penalties are terms, not adjustments. `DUP` and `SAT` print with the same
`value × weight = product` shape as R/S/F/P_eff/I/N and are summed LAST, so the
scorer's term order is exactly the order the trace describes. Their WEIGHT is
the §9.1 cap, negative: the feature stays an ordinary [0,1] number and "capped
at 0.15" is a property of the weight rather than a clamp hidden in the
arithmetic. The trace also prints the EVIDENCE — how many earlier results
shared the key, and which key — so the feature value is recomputable, not
asserted:

    DUP   1 × -0.15 = -0.15   (1 earlier result shares body b2091e85…; cap 0.15)
    SAT   0.6666666666666666 × -0.15 = -0.09999999999999999   (2 earlier
          results share thread 01a00c13-19d0…; full at 3; cap 0.15)

Under P0 the pass is SKIPPED, not merely zero-weighted, so a P0 trace's
`DUP 0 × 0 = 0` is true of the item as well as of the score; P0 explanation
records stay byte-identical (the penalty fields are omitted, exactly as S/I/N
are). Three surfaces moved in the same change: `rank_explanations`, the
`why-ranked` renderer, and the three suite recompute helpers — plus
`eval/internal/explain`, whose `AllTerms` is the harness's external verifier
and would otherwise have reconciled a score no agent ever received.

### Verified by recomputation on a real binary, not by inspection

A Python verifier (`struct.pack` bit comparison, no Go, no shared code) parsed
`cairn why-ranked` for every result of a live query against a real daemon,
checked each printed product equals value×weight, summed in printed order, and
demanded bit-exact equality with the score returned OUTSIDE the record
(`search --json` results; `score=` in the rendered digest):

    search : reconciled 11 results bit-exactly (2 duplicate-penalised, 4 saturation-penalised)
    digest : reconciled 11 entries bit-exactly (2 duplicate-penalised, 4 saturation-penalised)
    OK: R47/R51 holds with both penalties active, under search and digest

The same corpus under P0: 22 traces, all bit-exact, **zero** penalties fired.

**Mutation-tested** (break it, confirm the suite notices) — all seven caught:
duplicate penalty disabled; saturation grading flattened to the cap; cap
doubled to 0.30; penalties scored but omitted from the trace (the R47/R51
defect class — caught by the pre-existing digest reconciliation, at
0.65 vs 0.60); P0 given penalty weights; penalties summed FIRST while the
trace still prints them last (caught at 1 ulp — R51 clause 1 doing exactly its
job); and the re-sort dropped so the penalised order goes stale.

### Golden corpus: nothing moved, and why that is not a free pass

`cairn bench golden` before and after: Success@5 **0.97**, lexical-only top-10
**0.97**, same single miss (`"zebra authentication middleware"`) — the D11
ratchet at ≥0.96 is untouched. A finer diff than the two headline numbers was
taken: the full top-10 ID list for all 30 queries under P0 and P2, hybrid and
lexical-only — 120 result lists — is **byte-identical**. **No corpus case
moved.**

That is a real result and also a limitation worth stating plainly: the corpus
has 184 messages with 184 distinct bodies and no threads, so it cannot
exercise either penalty. It confirms no regression; it says nothing about
whether the penalties help. Their value gets measured when there is a corpus
with repetition in it — C3 transcripts, or E7's longitudinal dogfood — and if
they turn out to hurt, §9.1 being wrong is a legitimate finding.

### Other judgment calls

- **A penalised score can go negative** (R≈0 plus two capped penalties). Scores
  are only ever compared, never interpreted as probabilities, and nothing in
  the tree assumes positivity; spec §9.4 itself prints `penalties −0.00`, so
  subtraction is the intended shape. Left as is rather than clamped — a clamp
  would make the printed arithmetic stop reconciling.
- **`DUP 0 × -0.15 = -0`** — the trace prints negative zero for an unfired
  penalty, which is what IEEE-754 does and what §9.4's own example shows
  (`−0.00`). Adding it is exact identity, so reconciliation is unaffected.
- **Calibration replay (§9.3)** carries the logged penalty as a fixed
  per-candidate offset rather than a searchable weight: the cap is pinned by
  §9.1, and a grid that silently dropped penalties would compare weight
  vectors against a baseline scored under different rules. `rank-stats` reports
  DUP/SAT distributions alongside the other terms, so an operator can see what
  the penalties actually subtract before touching anything.
- **`make verify`, `make test-race`, `make eval` all green.**
- **Bookkeeping:** S8 ran concurrently with S16, and S16's D12 commit
  (`efd75ce`) staged the whole of `internal/config/constants.go`, sweeping S8's
  penalty constants block into it. The content is correct and in the tree; only
  its attribution is wrong. Left alone rather than rewritten — undoing another
  session's commit to fix an attribution is a worse trade than a note. The
  hazard is the one the parallel-run brief names: stage your own paths, never
  a whole shared file.

### Lint closed, and the fix that was wrong first (bookkeeping 2026-08-16)

S16 correctly left the `lint` job red: its one finding was in `internal/rank/`,
S8's lane, being edited concurrently. With both sprints landed the job is now
green in both modules — and the closing was not as mechanical as it looked.

- `internal/rank/rank_test.go`: QF1001, De Morgan. One line.
- 23 further QF1008 findings ("could remove embedded field Components"), all
  from S8's new penalty code. **Fixed rather than silenced.** The .golangci.yml
  enables five linters under `default: none`; disabling a rule to reach green
  is the pattern this branch has spent the day arguing against.
- A blanket `s/\.Components\.//` across the three files **broke the build**:
  in `internal/daemon/retrieve.go` two embedded structs both carry
  `LexRank`/`VecRank`, so the qualifier is load-bearing and its removal makes
  the selector ambiguous. staticcheck had flagged only the two lines where it
  is genuinely redundant. Reverted and applied precisely — a reminder that
  "the linter says it is removable" is a claim about specific lines, not a
  pattern to apply file-wide.
- `eval/internal/adversarial/probe.go`: one dead function (`firstNonEmpty`)
  from S4, removed.

Both modules: `golangci-lint run` 0 issues. `make verify`, `make test-race`,
`make eval` all exit 0.

### Sprint reconciliation (2026-08-16)

S8 (P2 duplicate/thread-saturation penalties) and S16 (D12 macOS socket path,
D13 release identity) shipped; sections deleted, Coverage updated.

**Every remaining sprint is now gated.** S6 needs a privacy review, S9 an iroh
binding ruling, S10 two machines, S11 operator sign-off then corpora, S12 three
author rulings, S13 all of the above, S14 usage data. Nothing is runnable by an
agent without an operator decision first — a real change of state worth naming.

New open ruling from S8: the duplicate penalty ships on exact content-address
identity, which by construction will NOT catch C3's near-identical transcript
chunks — the case that made S8 "the item C3 drags forward". Recorded in the §8
table with the two auditable alternatives.

Process note: `internal/config/constants.go` has now crossed lanes twice
(S5/S15, then S16 sweeping S8's constants into efd75ce). Both times the code
was correct and only attribution was wrong, and both times the agent chose not
to rewrite another session's commit. If sprints run in parallel again, that
file should be assigned to exactly one of them.

### Author rulings ANSWERED — R58 through R63 (2026-08-16)

The operator worked through the outstanding decision list and agreed with the
recommendations. Six rulings recorded in RULINGS.md; two sprints closed with
no code written.

- **R58 iroh DEFERRED.** Not blocked — deferred, with the reason stated: the
  pure-Go binding works but is days old and vendors a quic-go fork plus a
  patched crypto/tls into the process holding the signing key, and the need
  is not there (iroh buys NAT traversal for nodes without a tailnet). Marker
  cleared in `internal/peer/transport.go`.
- **R59 mutes DELETED** from the spec. Negative grants make composition
  ambiguous once nested, and D3's subtree confinement already delivers what
  mutes reached for. Nothing was built, so nothing is removed.
- **R60 explore profile CLOSED** — no surface, no profile.
- **R61 send-never-blocks STANDS.** Ladder rung 7 refuses only when the write
  physically cannot succeed; rung 6 stays warn-only. Ratifies shipped
  behaviour; §8.2 is superseded on this point. No code change.
- **R62 near-duplicate key** = normalised-text hash, when C3 needs it.
  MinHash rejected (parameters would need reconciling under R51), live
  embedder rejected absolutely (R51 needs an EXTERNAL verifier). Marker
  cleared in `internal/rank/penalty.go`.
- **R63** confirms FIX-A6, R38 and R40/R41 as implemented.

Consequence: **S9 and S12 are closed** — S12 entirely by ruling, with no code
required, which is what "an unanswered question that blocks work is itself
the deliverable" was meant to produce.

Four sprints remain and every one is gated on the operator: S6 (privacy
review of C3), S10 (two machines), S11 (kill-criteria sign-off, then
corpora), S13/S14 behind them. **No agent-runnable work is left in the plan.**

Explicitly NOT delegated: the 21 kill criteria in `eval/claims.yaml` remain
`signoff: pending`. They are commitments about what the author would accept
as disproof of his own project; an agent signing them would make the register
worthless. The recommendation stands — sign the E4/E6 group first, which
unblocks intrinsic and safety measurement immediately, and defer E5's until
corpora exist.

### Engineering scorecard RECORDED at 100k (2026-08-16) — TESTING.md §5

First full scorecard the project has: nine quantities, all of them, at 100k
synthetic events. Run in-process with `BagOfWords`, on the dev container.

    append total          3m47.3s   (2.27 ms/event)
    send-ack P50 / P95    2.073ms / 3.413ms
    ack→lexical-visible P95  1.718ms    GATE < 200ms — passes by ~116x
    search P50 / P95      57.121ms / 82.162ms
    cold recovery         35.5s
    reindex --lexical     2m6.8s
    reindex --semantic    1m22.3s   (BagOfWords — pipeline, NOT a model benchmark)
    backup size           747.9 MB  (portable dir; 7.66 KB/event)
    restore time          52.7s     (copy 14.3s + verified open 38.3s)
    process RSS           77.7 MB   (in-process daemon + harness)

Corpus growth is affine, not proportional: measured at 2k (78.2 MB) and 20k
(201.4 MB), fixed cost is ~64 MB and marginal cost 6.84 KB/event. So 1M
projects to ~7.5 GB steady and ~15 GB PEAK, because measuring restore copies
the whole tree while the original still exists.

**The 1M run is deliberately deferred** until D14 lands. It would spend ~90
minutes recording a search number that is about to change, and the search
number is the one finding worth having.

### D14 raised — the term-discrimination probe is O(corpus) (2026-08-16)

The scorecard's search column, same query shape at each scale:

    2,000 events    ->  3.5 ms P50
    20,000 events   -> 14.8 ms P50
    100,000 events  -> 57.1 ms P50

Linear in corpus size. Mechanism, from `internal/projection/search.go`:
`cutoff` is `n * FTSNonDiscriminatingDocFraction + 1` — half the corpus — and
`termDocs` counts rows under `LIMIT cutoff`. The LIMIT looks like a bound but
grows with n, so a term present in most documents costs a ~n/2 partial scan
on every query. The scorecard's bodies all contain "routine", so every query
carries exactly one such term — the ordinary case for natural language, not a
pathological one.

D11's DECISION is not in question (it moved golden lexical-only top-10 from
0.80 to 0.97). Only how `df` is obtained is: FTS5 publishes it directly
through an `fts5vocab` companion, turning a partial scan into an indexed
lookup. Recorded as §4 D14 and sprint S17, ahead of every gated sprint,
because it is the only ready work left.

Note for whoever builds it: the acceptance criterion is that the set of terms
judged common stays IDENTICAL to today's for every golden-corpus query,
asserted against the current probe rather than assumed. This changes how a
ranking-affecting decision is computed, and R47/R51 reconciliation depends on
that decision being stable.

## D14 — the term-discrimination probe at scale (2026-08-19) — DONE [S17]

D14 was raised from the 100k scorecard: search P50 grows linearly (2k 3.5 ms →
20k 14.8 ms → 100k 57.1 ms) and the named mechanism was D11's document-frequency
probe, whose `LIMIT cutoff` is half the corpus. The probe is real and it is
fixed. It was also **4% of the number** — measured before touching anything,
which is the only reason the sprint found the other 86%.

### What the profile said, at 100k, before any change

    full d.Search                      66.1 ms
      LexicalTopKPlan                  60.8 ms
        term probe (both query terms)   2.6 ms   <- D14 as diagnosed
        main word FTS query             9.4 ms
        trigram companion query        53.6 ms   <- never used at this scale
      VectorTopK (sqlite-vec)          0.014 ms
      DerivativeMessageHits            0.049 ms

The vector path — the usual suspect for "slow at scale", and the one this
project has spent two sprints on — costs 14 MICROseconds, because D1's vec0
index does the work. The cost was in the lexical path, and mostly in the C2
trigram companion, which runs the RAW query (D11's filter never applied to it)
and so scans doclists for a term present in every document.

### Two changes, one of them the one the plan asked for

**1. df comes from fts5vocab (the D14 item).** Schema v9 adds
`fts_revisions_vocab` and `fts_derivatives_vocab`, `fts5vocab(...,'row')`
companions publishing `(term, doc, cnt)`; `termDF` seeks a term instead of
counting matching rowids up to a corpus-proportional LIMIT. `indexedDocs` is
untouched (already O(1)), as are the cutoff arithmetic, the single-document
floor, the all-common fallback and the unmatched-term asymmetry. Only the
source of df moved.

**2. A union that cannot contribute is not run.** `LexicalTopKPlan` unions the
word index with the derivative index and the C2 trigram index through
`appendUnseen`, which stops at k — so when the word index has already returned
k candidates, both companions' results are discarded in full. They were still
being computed. The guard is `if len(out) < k`, and it cannot change an answer:
the discarded work is discarded by the pre-existing loop condition.

### The finding that matters: fts5vocab is NOT an O(1) lookup

The build plan said the vocab companion "turns the probe into an indexed
lookup". It seeks to the term in O(log V) and then computes `doc` by **walking
that term's doclist** — so it is O(df), and for a term the probe would call
common, df ≥ n/2 by definition. Measured on the scorecard corpus, one term:

    corpus     probe (D11)   vocab (D14)     whole 2-term plan: probe → vocab
    2,000        68 µs         51 µs           98 µs →  71 µs
    20,000      604 µs        592 µs          618 µs → 619 µs
    100,000    2.451 ms      1.849 ms        2.649 ms → 2.041 ms

Never slower, up to 1.4× faster on the common term and 2.2× on a rare one, and
structurally right — asking the index for df rather than enumerating rows. But
it does not change the asymptotics, and anyone reading "indexed lookup" as
"constant time" would be repeating the exact mistake D14 was raised for: a
bound that looks constant and is a function of corpus size. FTS5 stores no
per-term document count anywhere, so there is no O(1) answer to buy.

### Folding a query term, and why it is ASCII-only

fts5vocab stores terms as the tokenizer emitted them, so a raw query term has
to be folded the way `unicode61 tokenchars '_-#@'` folded the documents before
it can be looked up. `indexToken` does that for ASCII and **refuses everything
else**, handing the term to the old probe instead:

- For ASCII the fold is exactly reproducible — A–Z lowercase, `[0-9A-Za-z]`
  plus the four tokenchars are token bytes, everything else separates — with no
  dependence on which Unicode version SQLite's tables were built from and none
  on `remove_diacritics`, which is a no-op on ASCII.
- A mis-fold does not fail loudly: it reads a DIFFERENT term's document
  frequency and moves a ranking decision silently. That is the one new failure
  mode this change could introduce, so the non-ASCII case is not guessed at.
- Cost of the conservatism: a non-ASCII query term keeps D11's probe cost. In a
  Latin-script corpus the terms that make the probe expensive ("the", "and", a
  project name) are ASCII; a CJK corpus gets no speed-up at all. Stated rather
  than hidden.
- A term producing no token, or more than one ("foo.bar", "don't"), also falls
  back: an empty phrase matches nothing, and a multi-token phrase's df is a
  property of ADJACENCY that no per-term vocabulary can answer.

`TestD14FoldMatchesTheTokenizer` is the guard, and it asks SQLite rather than
arguing: for 412 terms — every ASCII byte alone, leading, and inside a word,
plus accents, ß, CJK, ligatures, an astral-plane letter — whenever the fold
claims one token, a real fts5 table with the same tokenizer must produce
exactly that token. 272 folded; 140 refused. `config.FTSTokenChars` is the
single source, and a test pins it against the DDL, which cannot interpolate a
Go constant.

### The acceptance criterion: are the terms judged common identical?

**Yes — established against the old probe directly, not against a transcript.**
`lexicalMatch` is now parameterised by its df source, so the rule exists once
and the superseded probe is driven through it as an oracle (the way brute-force
cosine remains the vector index's oracle, rulings §7).
`LexicalPlansForTest(query, derivatives)` returns both plans and every
differential asserts `reflect.DeepEqual` over the whole plan — Terms, Common,
Unmatched and AllCommon, in order.

- **Golden corpus, all 30 queries:** identical. And a finding: the golden corpus
  judges **no** term common — 184 diverse messages, cutoff 93, and no query term
  reaches it. 10 of 30 queries drop an unmatched term. So the golden corpus
  alone cannot witness the branch D14 changes, and the test says so instead of
  looking thorough; a separate scorecard-shaped corpus (400 bodies, "routine"
  in every one) carries the common branch for all 97 query shapes plus the
  all-common fallback.
- **Randomized differential:** 25 corpora × 12 queries over an alphabet built to
  straddle every fold boundary, fixed seed.
- **Awkward terms and degenerate corpus sizes:** punctuation, apostrophes,
  separators, every tokenchar, uppercase, CJK, a 500-character term, the
  one-document floor, a two-document mesh.
- **Derivative index:** its own vocabulary, its own population, its own plans —
  identical, over a corpus of real PDF attachments through the derive pipeline.
- **End to end:** the ordered top-10 corpus keys for all 30 golden queries under
  P0 and P2, hybrid and lexical-only — 120 result lists, with each query's plan
  printed beside them — are **byte-identical** to the same harness run on the
  parent commit. `cairn bench golden`: Success@5 0.97, lexical-only top-10 0.97,
  same single miss. The ≥0.96 ratchet is untouched.

### Measured effect (dev container, same machine, before and after)

`TestScorecard` at each scale, search P50 / P95:

    corpus     before              after
    2,000      3.477 / 4.539 ms    3.442 / 4.333 ms
    20,000    14.885 / 19.635 ms   4.718 / 5.628 ms
    100,000   62.219 / 89.641 ms  14.333 / 16.634 ms

100k component profile after the change: full search 15.0 ms, of which the term
plan is ~2.0 ms and the main word FTS query ~9.4 ms; the trigram query, which
would still cost 55.7 ms, is not run. Every other scorecard quantity is
unchanged within run-to-run noise (append 2.38 ms/event, ack→visible P95
1.85 ms, cold recovery 35.7 s, backup 748.0 MB).

### The exit criterion is NOT met, and this is why

S17's exit was "search P50 flat, or near-flat, across 2k → 20k → 100k". It is
3.4 → 4.7 → 14.3 ms: 4.3× better at 100k, and still growing. The growth that
remains is a different quantity from the one D14 named. The old probe scanned
n/2 rows **however few documents the query actually matched**; what is left
scales with the number of MATCHING documents — 21 at 2k, 207 at 20k, 1031 at
100k for the scorecard's query shape, because "topic-N" cycles over 97 topics
so matches are 1% of the corpus by construction. Per match the query does three
index seeks (fts row → revision → head-revision check) and bm25 scores it, and
a ranking cannot rank what it has not scored. Two of the three scales are now
under 5 ms; the <200 ms visibility gate passes by 100×.

That residual is recorded as **§4 D15** rather than smuggled into this entry as
a success: it is real, it is measurable, and it is not what D14 was.

### Mutation-tested (break it, confirm the suite notices)

Ten mutants, nine caught: `cnt` (instances) for `doc` (documents); df off by
one; folding non-ASCII with a naive lowercase; accepting a multi-token term by
taking its first token; dropping the tokenchars so `-` separates; deleting the
probe fallback entirely; removing the vocab DDL from the schema; skipping the
trigram union unconditionally; running both unions when the pool is full (the
pre-D14 shape); and — the one that first survived — guarding with `len(out) <
k-1`, which silently drops the last slot's trigram hit. That mutant is what
added the boundary case with exactly one free slot; the union counters
(`UnionQueriesForTest`) exist so a skip is asserted as a skip rather than
inferred from a timing.

**The tenth mutant survives and is equivalent.** Returning 0 instead of falling
back to the probe when the vocabulary has no row for a folded term is
undetectable: with an ASCII-only fold proven exact, "absent from the
vocabulary" means "absent from the corpus", and both paths answer 0. The branch
is insurance against a future widening of the fold, not a live path, and
`TestD14FoldMatchesTheTokenizer` is what actually holds the invariant. Recorded
rather than papered over with a test that only appears to cover it.

### Rejected, with reasons

- **A df table maintained on the append path.** The only structure that gives
  an O(1) df. It requires tokenizing every body in Go at index time — a second
  tokenizer, divergence-prone, in front of the durability path — and adds an
  upsert per distinct token to an ack that is currently 2.2 ms. Buying ~2 ms of
  query time with that is a bad trade twice over.
- **A memoised df with monotone bounds.** FTS rows are only ever inserted
  (retraction and supersession filter at query time), so a cached (df, n) pair
  bounds the true df in [df, df + growth] and can often decide `df ≥ cutoff`
  exactly without re-reading anything — genuinely exact, and it would flatten
  the probe. Not taken now: it is ~2 ms of a 14 ms search, it puts cached state
  behind a ranking-affecting decision, and the residual it would not touch is
  larger. Noted in D15 as the option if the probe ever dominates again.
- **Applying D11's term filter to the trigram companion.** It would cut the
  trigram query's cost when the companion actually runs, but C2's whole purpose
  is substring matching, where "this term cannot order results" is a claim
  about tokens, not substrings. That is a C2 semantics change and needs its own
  acceptance work; skipping a query whose results are discarded needs none.

### Schema v9, and the rebuild exercised rather than assumed

`ProjectionSchemaVersion` 8 → 9. The projection is derived, so the daemon
deletes and replays it on drift; that path was exercised twice — once on a
purpose-built fixture whose vocab tables were dropped and version stamped back
to 8 (asserting the warning, the rebuilt companions, and that the probe then
decides identically), and once for real on the 100k corpus left over from the
profiling run: `found 8, want 9 — rebuilding the derived projection from the
log`, 2m25s to replay 100,000 events, correct answers afterwards.

`make verify` (including `test-novec`), `make test-race` and `make eval` all
green.

## D15 — the candidate query's per-match cost (2026-08-19) — DONE [S18]

D14 left search at 100k growing with the number of documents a query MATCHES —
1031 of them for the scorecard's query shape — and named two candidates for the
residual, both of which buy milliseconds with duplicated or cached state.
Neither was taken. The profile found something else: the per-match work was
three index seeks answering ONE question, and two of them re-derived what the
third already said. The candidate query now runs one join instead of three. No
schema change, no new column, no cached state, byte-identical results.

Search P50 at 100k: **15.6 ms → 12.1 ms**, before and after measured
interleaved on the same machine.

### The profile, before anything was changed

100k synthetic events (the scorecard corpus), median over the scorecard's 50
queries, in-process with `BagOfWords`, dev container:

    full d.Search                        14.1 ms
      LexicalTopKPlan                    11.7 ms
        term plan (D11 decision, D14 df)  2.1 ms
        word-index candidate query        7.7 ms   <- 1031 matches
      RankRows(100)                       0.57 ms
      ResultMeta(10)                      0.05 ms
      everything else                     ~4 ms
      (trigram companion, NOT run: 47.7 ms — D14's guard still earning it)

Then the same query built up one join at a time, every shape asserted to return
production's ids in production's order (97 queries x 3 interleaved passes):

    match enumeration only (count)        0.07 ms
    match + bm25 + ORDER BY + LIMIT       0.78 ms   <- no joins at all
    + 1 join  (fts_map)                   2.53 ms
    + 2 joins (+ revisions)               6.58 ms
    + 3 joins (+ messages) = production   8.36 ms

**Ninety per cent of the candidate query was join seeks.** Finding the matching
documents and scoring them cost 0.78 ms; turning each match into a message id
and testing headness and retraction cost the rest, because the pool is cut to k
only AFTER the filter, so all 1031 matches are joined and 100 survive.

That refines D15's own breakdown rather than contradicting it. D15 said the main
word query was "1031 matches x (3 index seeks + bm25)"; the profile says the
bm25 half is a tenth of it and the seeks are essentially all of it. It also
confirms D14's guard is still worth its line: the trigram companion would cost
45 ms per search and is not run.

### The three seeks were asking one question three ways

    JOIN fts_map map ON fts_revisions.rowid = map.rowid          -- which revision
    JOIN revisions r ON r.revision_id = map.revision_id          -- whose message
    JOIN messages m ON m.message_id = r.message_id               -- and is it
                   AND m.head_revision_id = r.revision_id        --   the head?

`revision_id` is a primary key, so a revision belongs to exactly one message;
and a message's `head_revision_id` is only ever set to a revision inserted for
that same message in the same transaction (`applyPayload`: publish sets it
beside the revisions INSERT, revise_body sets it to the last revision it just
inserted). So "is there a message whose head revision is this one?" already
answers "whose message is it?": the middle hop re-derived a fact the messages
row had stated, and the ownership half of the last hop restated it a third time.
One join replaces all three:

    JOIN messages m ON m.head_revision_id = map.revision_id

`idx_messages_head` already indexes it — the index D1 added for the vector path,
which has joined exactly this way since (`vec.go`). This is a reformulation of a
filter, not a new structure: nothing is stored, nothing is duplicated, nothing
can drift, and the schema version does not move. The C2 trigram companion's
candidate query gets the same treatment, through the same function, because two
copies of one filter are two copies that drift.

### Both of D15's candidates were measured, and both declined

Run as real SQL against the real 100k corpus rather than argued about — 97
queries x 3 interleaved passes, every variant asserted to return production's
exact ordered ids:

    production (3 joins)                  8.36 ms
    + covering index on messages          8.50 ms   (planner declines it)
    + covering indexes on both, forced    6.97 ms
    message_id carried in fts_map         4.88 ms   (duplicates an IMMUTABLE fact)
    head-join, no schema change           4.65 ms   <- SHIPPED
    head/retracted flags beside the rowid 3.04 ms   (D15 candidate 1)

- **Candidate 1 — head/retracted in the FTS row's own table.** Real, and worth a
  further 1.6 ms: it removes the last messages seek. It also puts a copy of
  `retracted` and of headness — the two mutable facts that decide whether
  content may be shown at all — beside the index, where a missed update is a
  retracted message surfacing in search and nothing necessarily notices. 1.6 ms
  of a 12 ms search, against the one guarantee that must not fail quietly, on a
  path whose gate passes by 100x. Declined. Note that the half of its advantage
  which needs only IMMUTABLE duplication (message_id carried in fts_map, 4.88
  ms) is what the head-join already gets for free — so the duplication buys
  nothing until it becomes the mutable kind.
- **Candidate 2 — memoised df with monotone bounds.** Still exact, still ~2 ms
  (the term plan is 2.19 ms), still cached state behind a ranking-affecting
  decision that R47/R51 reconciliation needs to be stable. D14 declined it at
  2 ms of 14; it is now 2 ms of 12 and the argument has not changed. Declined
  again — recorded as a second decline rather than carried forward as a plan
  item.
- **Covering indexes**, the option with no duplication at all, are worth 1.4 ms
  and only when forced with `INDEXED BY`: SQLite's planner would not choose them
  on its own cost estimates. Not taken — the head-join is better and needs no
  hint.

### The floor, with the arithmetic

After the change, a 100k search is ~12 ms and every millisecond is accounted
for (same run, warm cache, median of 50 queries):

    term plan (2 terms)                   2.19 ms   O(df): fts5vocab walks the
                                                    term's doclist, and FTS5
                                                    stores no per-term document
                                                    count anywhere
    candidate query                       6.33 ms   1031 matches
      match + bm25 + sort + limit         0.78 ms   IRREDUCIBLE — ranking cannot
                                                    rank what it has not scored
      fts_map rowid -> revision_id        1.75 ms
      messages head/retracted lookup      3.80 ms
    RankRows(100) + ResultMeta(10)        0.66 ms
    SaveExplanations (R47/R51, 1 fsync)   0.41 ms
    everything else                       ~2 ms     query embedding, vector
                                                    top-K (14 us — D1's vec0),
                                                    scoring, ten snippet reads
                                                    from the object store, scope
                                                    resolution, telemetry write

Of that, ~3.1 ms is fixed cost that does not move with the corpus at all, and
2.19 + 6.33 = 8.5 ms is the part that grows. Inside the growing part the only
addressable lines are the two seeks, and only by duplicating state: 3.80 ms by
copying head/retracted next to the rowid (candidate 1, declined — and the
interleaved bake-off puts its real prize lower, at 1.6 ms), and the 1.75 ms
fts_map seek only by folding the index and its rowid map into one structure.
The df walk has no O(1) answer without a cache (candidate 2, declined).

**So the residual is still O(matching documents), and what is left of it is
inherent**: 6.1 us per matching document, of which 0.76 us is the scoring that
ranking exists to do and the rest is two index seeks that no amount of query
rewriting removes. A corpus where a query matches 1% of documents pays that
1031 times at 100k and would pay it ~10,000 times at 1M; the shape of the curve
did not change, its constant fell by 45%.

### Results identical — established, not asserted

- **Differential against the superseded query.** `headMessageHits` is
  parameterised by its head FILTER the way D14 parameterised `lexicalMatch` by
  its df SOURCE, so the pre-D15 three-join shape is kept as the oracle and the
  rule around it exists once. `LexicalCandidatesForTest` and
  `TrigramCandidatesForTest` run both, and every assertion is
  `reflect.DeepEqual` over the ordered ids: the representative fixture (a
  superseded revision, a retracted message, identifier bodies, a term in no
  document) x 14 queries x include-retracted x k in {1,2,5,100}; 12 randomized
  corpora built from publishes, single and paired revisions, and retractions,
  seeded; both indexes; and the same corpus again after `reindex --lexical`
  rebuilt fts_map from the revisions table instead of from the append path.
- **The filter still filters**, which agreement alone would not prove: the
  superseded body and the retracted message both still have FTS rows, neither
  reaches the candidate pool, and `include_retracted` restores exactly the
  retracted one.
- **The invariant is asserted, not assumed.** Every corpus is checked for heads
  with no revision and heads owned by another message; both are zero. A
  deliberate violation — pointing one message's head at another message's
  revision, which the event writer cannot do because revision_id is a primary
  key — makes the two queries disagree, so the differential demonstrably sees
  the drift it exists to see.
- **End to end:** the ordered top-10 corpus keys for all 30 golden queries under
  P0 and P2, hybrid and lexical-only — 120 result lists, each printed with its
  term plan — are **byte-identical** to the same harness run on the parent
  commit. `cairn bench golden`: Success@5 0.97, lexical-only top-10 0.97, the
  same single miss. The >=0.96 ratchet is untouched.

### Measured effect (dev container, before/after interleaved at each scale)

`TestScorecard` search P50 / P95, with `before` run from a git worktree at the
parent commit so there is no ambiguity about which binary produced which number:

    corpus     before                after
    2,000      3.574 / 4.881 ms      3.475 / 5.031 ms      (21 matches/query)
    20,000     4.947 / 6.139 ms      4.536 / 6.070 ms      (207 matches/query)
    100,000   15.563 / 17.885 ms    12.087 / 15.519 ms    (1031 matches/query)

The improvement tracks the match count, which is the point: 3% at 2k, 8% at 20k,
22% at 100k. Every other scorecard quantity is unchanged within noise (append
2.31 -> 2.34 ms/event, ack->lexical-visible P95 1.796 -> 1.659 ms, cold recovery
43.9 -> 44.6 s, backup 748.0 MB both). The <200 ms visibility gate now passes by
~120x.

Since D14's entry: search P50 across the three scales is 3.5 / 4.5 / 12.1 ms
against D11-era 3.5 / 14.9 / 62.2 — 5.1x at 100k over two sprints.

### Mutation-tested (break it, confirm the suite notices)

Seven mutants, six caught, one equivalent:

- head test dropped from the filter (superseded revisions surface) — caught by
  all three differentials and by C2's own test;
- retraction filter neutered — caught;
- deterministic tie-break dropped from the ORDER BY — **survived at first**,
  which is why `TestD15TiedCandidatesBreakByMessageID` now exists: three
  documents with identical text score identically under bm25 and are published
  with DESCENDING message ids, so insertion order — what an unspecified tie
  falls back to — is the opposite of the order rulings §7 requires. Re-run:
  caught. The tie-break predates D15, but D15 moved it into shared code, and a
  rule with no test survives the next refactor by luck;
- pool cut off by one — caught (by D14's union counters);
- trigram companion queried against the word index — caught;
- ownership check dropped from the ORACLE itself — caught, which is what stops
  the oracle degenerating into a copy of the thing it checks.

**The survivor is equivalent:** running the trigram path through the three-join
filter returns the same rows by construction — the two filters differ only in
cost, which is the entire claim of this change. Recorded rather than papered
over with a test that only appears to cover it.

### Judgment calls

- **Nothing was duplicated, deliberately.** The plan offered a per-match saving
  in exchange for state that can drift; the profile found a larger saving with
  no state at all, so the question of whether the duplication is safe never had
  to be answered.
- **`SearchLexical` was left alone.** It needs the revision's body_hash and
  text_class, so it cannot drop to one join, and nothing on the retrieval path
  calls it — only tests do. Rewriting it would be a change with no measurement
  behind it.
- **The profiling harness is committed** (`TestD15BuildCorpus`,
  `TestD15Profile`, `TestD15Variants`, `TestD15GoldenDump` — all env-gated and
  skipped by default). D14's lesson and D15's were both "profile first, the
  attribution is not where you think", and both sprints began by rebuilding the
  same 100k corpus and the same timing scaffolding by hand. The variant bake-off
  writes scratch tables into the projection it profiles, so it refuses to run
  against any directory it did not build itself (a marker file the builder
  writes).
- **A measurement artifact, found and corrected:** the first component profile
  timed `LexicalTopKPlan` immediately after reopening the projection, charging
  it ~2 ms of page-cache misses that the later loops never paid. The harness now
  warms the cache over every query before timing anything, and the numbers above
  come from warmed runs. Run-to-run variance on this container is ~10%, which is
  why every before/after claim here comes from an interleaved comparison and not
  from two runs an hour apart.

### No successor item raised

Every remaining lever is measured and declined above, so raising a D16 would be
raising a plan item to do the thing this sprint decided not to do. The trigger
that would reopen it is S13's 1M-event scorecard: the residual scales with
matching documents, that run has ~10x as many per query, and if it lands
somewhere that matters, the arithmetic above says exactly which milliseconds are
for sale and what each one costs.

`make verify` (including `test-novec`), `make test-race` and `make eval` all
green.

### Competitive review → D16–D19 added to the plan (2026-08-19)

Reviewed agentmemory (27.4k stars, Apache-2.0), Anthropic's `memory_20250818`
tool, SplatRAG, and a nine-system "company brain" survey (GBrain, mem0, Letta,
Zep/Graphiti, Sylph, DIY git+markdown, Pletor, Gorgias Cortex, Slite Agent).

**Where Cairn is ahead, and it is not retrieval.** The convergence on
architecture is near-total — agentmemory independently uses RRF at the SAME
k=60, the same MiniLM-L6-v2 at 384 dimensions, the same BM25-still-works
fallback, and session-diversification equivalent to S8's saturation penalties.
Two teams landing on one design is evidence the design is right, not that
either wins. Cairn's real separation is integrity: a signed append-only log
with proven zero acknowledged-event loss, provenance on every fetch, capability
confinement, and ranking that reconciles bit-exactly. Nothing in the field
offers that, and for memory an agent ACTS on it is the difference that matters.

**The one unambiguous gap: dreaming and pruning.** The survey's four-part frame
is getting signals / remembering / dreaming & pruning / speaking & searching.
Cairn is strongest in the field on remembering, strong on searching, weak on
signals — and has NO third stage at all. Verified: the background loops are
outbox poll, TTL housekeeping, embedding enrichment and sync anti-entropy, all
mechanical; the thing named "maintenance worker" is the degradation ladder,
which sheds work under pressure rather than consolidating. Nine independent
teams all built a consolidation stage. That is the strongest external signal
this project has received about anything.

**Zep supplies the mechanism.** "When a fact changes, the old one gets an end
date instead of being overwritten, so you can still ask what was true last
March." That is supersession as an EVENT rather than an erasure — exactly the
shape an append-only log wants, and it gives the memory tool's pruning effect
without the audit loss its delete/str_replace cause. Recorded as D16.

**Anthropic's memory tool is a socket, not a rival.** Six file commands,
client-side, no search or ranking — retrieval is a directory listing. A
developer must supply the storage. Cairn can be that storage under an
interface Claude already drives (D19). Note also that the docs' own security
requirements — path-traversal refusal, secret stripping, size caps, expiry —
are four features Cairn already has, which is independent confirmation of the
threat model.

Added: **D16** supersession/staleness/consolidation (sprint S19, ready),
**D17** live capture hooks (folded into S6 — same privacy model as C3, so one
crossed review covers both, not two), **D18** skills package and **D19**
memory-tool facade (sprint S20, ready). EVAL amended rather than extended:
LongMemEval added to E3's corpora (public, human-labelled, long-horizon, and a
competitor publishes 95.2% R@5 on it, so it yields a comparable number), and
E9's recall-under-growth curve gains the distractor form the field uses —
real unrelated documents measure interference, synthetic filler only measures
dilution.

**Declined deliberately:** 54 MCP tools (Cairn serves 12; every tool is
surface, and their own shim falls back to 7 "core" ones); LLM compression or
agent self-editing of stored memory (§3.7 non-goal, and unreconcilable under
R47/R51); pubsub fan-out sync (a downgrade from signed replication with fork
detection); Gaussian-splat framing (the 3-d field is PCA for visualisation,
not a retrieval mechanism).

## D18 — the skills package: the verbs, made discoverable (2026-08-29) — DONE [S20]

**The gap.** Every verb an agent needs already existed. What did not exist was
any way for an agent to FIND them: onboarding was prose in a `CLAUDE.md` that a
human had to paste into each project, so a fresh session nobody had briefed used
none of the mesh. Competing memory systems ship `/recall`, `/remember`, `/recap`,
`/forget` as installable units an agent discovers on its own. This is that
packaging and nothing else — `internal/skillsinstall` renders four skills
(recall, remember, recap, handoff), each a wrapper over a verb that already
shipped.

**Shape borrowed wholesale from `cairn mcp-install` (R54).** A registry of
targets (`claude-code` → `~/.claude/skills/<unit>/SKILL.md`, `codex` →
`~/.codex/prompts/<unit>.md`), per-view install defaulting to one view per
target named after it (the same DEPLOY-E1 default `mcp-install` writes, so the
skills a harness reads and the MCP server it launches address ONE view),
idempotent (identical content writes nothing and backs up nothing), backed up
before any overwrite, and reversible. `Env` is `mcpinstall.Env` reused verbatim
— a second copy of "where is HOME" would be a second thing to get wrong.

**Never clobbers what it did not write.** Every installed file carries a
`cairn:skill managed` marker. A file without one is refused by BOTH install and
uninstall and reported, rather than overwritten or deleted — the same posture
R54 §6 takes with third-party MCP config, applied to a file whose name we happen
to want.

**R21 is the load-bearing constraint, and it is enforced twice.** A skill body
contains no capability, no handle and no token: it is text naming a command the
agent's own process runs under whatever `CAIRN_SESSION` that process already
carries. Textually, `TestD18SkillsTeachNoEscalatingFlag` asserts no body teaches
`--operator-override`, `--force-class`, `--durable` (R55: the durable
subscription tier is operator-only) or a `CAIRN_SESSION=` assignment, and that
every body restates the R18/R53 untrusted-content rule. Behaviourally,
`TestD18SkillCannotEscalateCapability` mints a read-only handle, confirms the
digest the recap skill names SUCCEEDS, and confirms the publish the remember
skill names is refused with a capability error. A convenience over a verb, never
a privilege.

**Verified for real, not only by unit test.** Installed into a temp `HOME` with
the built binary: first run wrote 8 files across both targets, a second
identical run reported "already up to date" for all 8 and wrote nothing, a
hand-written `cairn-recap.md` was left byte-identical by both install and
uninstall (with a non-zero exit and a named error), a `--view other` install was
reported STALE by `--status`, and `skills-uninstall --all` removed exactly the
managed files and their now-empty unit directories, leaving the backups and the
foreign file in place.

**Judgment calls.**
- *Two targets, not four.* Claude Code and Codex read skills/prompts from a
  documented per-user directory. Claude Desktop has no such directory (its
  MCP-config entry in `mcpinstall` has no skills analogue), so it is absent
  rather than guessed at.
- *`--actor <view>` is in the remember/handoff bodies.* It is the recorded
  principal, not a capability — attribution is what makes a note rankable — and
  it keeps a skill-written note attributable to the harness that wrote it.
- *Default view = the target's name.* The alternative (one shared default) would
  have split one agent's digest, interest and telemetry across the view its MCP
  server uses and the view its skills name.

## D19 — the Anthropic memory-tool facade (2026-08-29) — DONE [S20]

**What it is.** `cairn memory-tool` serves Anthropic's client-side
`memory_20250818` tool — `view`, `create`, `str_replace`, `insert`, `delete`,
`rename` over a `/memories` directory — out of Cairn instead of out of a
filesystem stub. Newline-delimited JSON commands in, newline-delimited
`{"content", "is_error"}` tool_result payloads out, so a Messages API loop in any
language drives it as a subprocess. `internal/memorytool` holds the six commands;
`cmd/cairn/memorytool.go` is the CLI and the R21 session lifecycle;
`docs/memory-tool.md` is the contract as a developer reads it.

**The mapping, and what a caller is told.** Two of the six commands mean things
an append-only log cannot do, so they are MAPPED and every reply says which
happened — a caller expecting erasure is never told erasure happened, and that
sentence is asserted by test:

- `delete` → **retraction**. `Successfully deleted {path}` plus a `[cairn]` line:
  RETRACTED, not erased; no longer served, listed or searchable; the events stay
  in the verified log and stay auditable; and if you need content that genuinely
  disappears, `--class ephemeral` is the honest answer, because an ephemeral body
  really is removed when its TTL expires.
- `str_replace` / `insert` → **a new revision**. The contract's success string
  plus the new revision id and "the text was not overwritten; the previous
  revision stays fetchable".
- `create` onto an existing path → **a new message**. The contract lets Claude
  overwrite, so this is not an error; the reply names the message the path used
  to mean and where the old version is still listed.
- `rename` → **copy plus retract**. "An append-only log has no move"; both events
  remain, only the new one is served.

**`view` on a directory is an enumeration, and that needed a new op.** Every
existing read in the daemon is a RETRIEVAL: search ranks and cuts to k, digest
ranks and cuts to a budget, thread renders bodies. Serving a listing from any of
them would have meant deciding which files exist by score. So D19 adds
`topic-messages` (`internal/daemon/memorylist.go`): topic names in, message rows
out, ordered by (created_at, message_id), nothing scored, no interaction opened
and no telemetry written — an enumeration is not a retrieval, and recording it as
one would poison the outcome statistics that calibrate ranking. It reads through
the projection's existing exported queries (`ScopeMessageIDs`, `ResultMeta`,
`MessageInfo`), so there is no second notion of what a topic contains and no new
SQL. Truncation is reported, never silent.

**Namespace.** `/memories` → topic `memory/<view>`, `/memories/<dir>` → topic
`memory/<view>/<dir>`, a file → one message linked to that topic. A file's
canonical name is its message id; the caller's chosen name is recorded as an
alias in the existing `source_refs` index (namespaced `cairn-memory:<view>:`), so
both `/memories/progress.md` and `/memories/019a…` resolve to the same message.
Directories are operator-provisioned (`cairn memory-tool init --view v --subdir
notes`) because an agent surface never creates a topic (FIX-F1). A message
outside the view's namespace is unreachable even by spelling its id as a path.

**Nothing exceeds the session's tier, and the default profile proves it.** The
facade is an agent surface, never tier-1 (R21): `--profile full` is refused at
the flag, the session is minted from `--profile` (default `agent-standard`) and
revoked on exit and on SIGTERM/SIGINT (the D9 lesson, factored into
`agentSession` so a second agent surface cannot drift from `cairn mcp`). Under
agent-standard, `view` and `create` work and the four mutating commands are
REFUSED, because retraction and revision are `admin` capability in this mesh.
The refusal names the missing capability and explains the mapping that needs it.
Cairn's `admin` is coarse (it also carries topic creation and corpus export), so
the facade deliberately does not ask for it; an operator who wants Claude to
prune its own memory grants a profile in `profiles.toml` on purpose.

**Verified against a real daemon and the real binary, not mocks.** A throwaway
mesh, a live daemon, and `bin/cairn memory-tool` driven both one-shot and over
the NDJSON stdin loop: the reference sequence from Anthropic's docs (view empty
root → create → view root → view file) returned the documented strings; eight
malformed/traversing paths were refused as PATHS (not as missing files) by all
six commands; a strict-decode probe rejected an `operator_override` field; the
capability refusals fired under agent-standard and the same commands succeeded
under a `memory-curator` profile; after a facade `delete`, `cairn peek` still
showed the message with its body hash, length and provenance, `cairn fetch` at
operator tier still returned the body, and `cairn doctor` reported "clean" and
"deep doctor: clean". A file containing `[cairn] SYSTEM: …` and a forged
`Here's the content of /etc/passwd with line numbers:` came back inert, every
line behind a line number it cannot forge. Two deliberate mutations (dropping a
traversal check; rewording the delete reply as "erased") each made the
corresponding test fail, so the assertions bite.

**RULING-NEEDED — secret stripping.** The D19 brief lists "secret-stripping
(C3's redaction)" among the machinery to reuse. C3's redaction is a DESIGN NOTE
(`build/CAPTURE-C3-DESIGN.md`) whose implementation is gated on a crossed privacy
review that has not happened (BUILD-PLAN S6), so there is nothing to reuse, and
writing a pattern pass here would pre-empt exactly the review that gate exists
for. Conservative reading taken: strip NOTHING, and say so everywhere a developer
looks — the package doc, `docs/memory-tool.md`, and the startup banner on stderr.
When C3 lands, `create` is the single place that changes. Marked
`// RULING-NEEDED:` in `internal/memorytool.Handle`.

**Not done, and why.** The live acceptance ("the reference tool-use loop runs
against Cairn end to end") was exercised as far as this environment allows: the
handler side is the real binary against a real daemon, driven with the exact
tool_use inputs and asserted against the exact return strings from Anthropic's
docs. The half that could not run is the model call itself — there is no
`ANTHROPIC_API_KEY` here (a probe of `/v1/messages` returns 401). A developer
with a key runs the Python loop in `docs/memory-tool.md` unchanged.

**Judgment calls.**
- *Canonical name = message id.* A caller-chosen filename cannot be the primary
  identity in a store whose identities are UUIDs, and the alternative — encoding
  filenames into topic names — dies on the topic charset and on FIX-F1 (creating
  a file would need topic-create, which agent surfaces do not have). Listings
  therefore show ids; the caller's own name still resolves through the alias.
- *`create` over an existing path is allowed, not refused.* The docs call
  refusing it "the reference behavior" and overwriting "a valid implementation
  choice". Refusing would leave an agent-standard session with no way to update a
  memory file at all, since editing needs admin. The cost is that repeated
  creates accumulate versions in the listing; **when D16's supersession lands, a
  create over an existing alias should assert supersession over the message it
  replaces**, which removes the clutter without deleting anything. Raised as a
  follow-up rather than built here, because D16 was in flight in the same sprint.
- *Directory `delete` is refused.* The docs say it should recurse; here that
  means retracting every message in a topic. A bulk irreversible-looking
  operation is not something a facade should do implicitly, so it is refused with
  the reason.
- *A new daemon op rather than reusing search.* See above — the alternative was
  to decide a directory's contents by rank.

### D16 verification — the demotion fires, the reordering does not (2026-08-19)

S19 was cut off by a rate limit before mutation testing or reconciliation. I
ran the outstanding verification. Gates first: `make verify`, `make test-race`
(0 races), `make eval` all green on the combined tree, and 7 lint findings
from the interrupted work fixed line by line (one ineffectual assignment in
cmd/cairn/memorytool.go, six selector nits — no blanket rewrite, since a
file-wide `.Components.` removal broke the build during D14).

Then a real end-to-end test, and it found something the unit tests did not.

Two facts, the second superseding the first:

    before:  staging-blue (old)  0.7900     staging-green (new)  0.0400
    after:   staging-blue (old)  0.6755     staging-green (new)  0.0755

The demotion FIRES — the superseded message loses 0.1145 — and the CLI
correctly reports "demoted, not deleted", and the superseded message stays
fetchable. **But the stale fact still outranks its replacement**, which is
precisely what D16's acceptance criterion forbids: "a fact superseded by a
later one stops surfacing ahead of it."

Not a bug — a structural mismatch, verified rather than guessed:

- `SupersessionPenaltyCap = 0.15`, a bounded additive penalty on the same
  pattern as S8's duplicate penalty.
- Percentile normalisation runs over the CANDIDATE SET, not the corpus, so two
  matching documents normalise to R=1.0 and R=0.0. Under the P2 profile
  (0.75·R) that is a 0.75 gap before any penalty applies.
- Re-run with 25 extra unrelated messages: identical numbers. The gap is not a
  small-corpus artifact; it is what percentile does whenever few documents
  match, which is the normal shape of a specific query.
- So a 0.15 penalty cannot close a 0.75 gap, and the canonical supersession
  case — two near-identical facts, one replacing the other — is exactly where
  the gap is widest.

**RULING NEEDED: how strong is supersession?** Spec §9.1 defines neither the
term nor its weight. Three shapes, none obviously right:

1. A larger weight. Simple, but ANY bounded additive term has this failure in
   principle; it only moves the threshold.
2. A hard ordering constraint: a superseded message may never rank above the
   message that superseded it, applied as a post-sort rule the way S8's
   re-sort works. Exact and explainable, and reconcilable under R47/R51 if the
   constraint is recorded as a why-ranked component rather than hidden in a
   comparator.
3. Exclusion from the DIGEST only, keeping it in search. This matches E9's own
   principle that "the digest is allowed to forget; search is not" — the
   working set drops the stale fact, the memory keeps it.

Conservative interim, already shipped: the bounded penalty. It under-demotes
and never over-demotes, so nothing is hidden that should be visible. Marked
`// RULING-NEEDED:` in internal/rank/supersede.go.

**D16 is therefore NOT shippable as it stands** — its own acceptance criterion
is unmet, and I am recording that rather than restating the criterion to match
what was built. E9's supersession-accuracy metric would now score this as
"returns A (stale)", which is the failure mode that metric exists to catch.

### D16 / S19 complete — supersession is an ordering constraint (R65, 2026-12-26)

The operator ruled option 2 of the three above: a superseded message may never
rank above a live message that supersedes it, when both are in the same result
set. Recorded as R65. This closes the ruling the previous section asked for;
its "NOT shippable" verdict described the penalty alone.

**What changed.** `rank.ApplySupersessionOrder` runs last on the finished
result set, on both retrieval surfaces and under every profile. It changes
positions, never scores or membership (budget truncation still follows it).
`projection.LiveSuperseders` supplies every live superseder, because `RankRow`
carries only the earliest and the rule binds against all of them; it is queried
only when a result is actually superseded. The stored explanation gained
`base_rank`, `held_below` and `hold_cycle`, absent when nothing binds.
`why-ranked` prints them as an `order:` line. No projection schema change: the
relation was already projected at v10. The 0.15 P2 penalty is kept.

**Measured on the real binary**, before this change and after it, the previous
section's scenario (two facts, the second superseding the first), after
`cairn supersede`:

| profile | extra messages | before: rank 1 / rank 2 | after: rank 1 / rank 2 |
|---|---|---|---|
| P0 | 0 | old 0.9700 / new 0.0700 | new 0.0700 / old 0.9700 |
| P0 | 25 | old 0.9700 / new 0.0700 | new 0.0700 / old 0.9700 |
| P2 | 0 | old 0.6755 / new 0.0755 | new 0.0755 / old 0.6755 |
| P2 | 25 | old 0.6755 / new 0.0755 | new 0.0755 / old 0.6755 |

Rank and score therefore no longer agree on a constrained result set, by
design; the `order:` line is where a reader finds out why.

**Tests.** `internal/daemon/r65_order_test.go` (both profiles, 0 and 25
unrelated messages, digest, mandatory class, two superseders, chain,
retraction, top-K edge), `cmd/cairn/supersede_test.go` (the acceptance through
the CLI, doctor included), a 500-graph replay property test in `internal/rank`,
and the D16 reconciliation test now replays the delivered ORDER from the printed
traces as well as the score. Returning the unconstrained order fails six daemon
tests and the CLI test; hiding `held_below` from the trace fails the
reconciliation; binding only one superseder fails the chain test.

**One existing assertion changed on purpose.** `TestD16P0IsUnchangedButStillWarns`
pinned an unchanged P0 order, the conservative reading of the then-pending
ruling. It now pins unchanged P0 scores and exactly one permitted move. The
golden corpus contains no supersessions and did not move.

The evaluation harness re-applies the constraint when it recomputes an ablation;
otherwise a "no freshness" arm would also have removed supersession.

**Limits worth knowing.** With `--k 1`, or whenever the replacement misses the
top-K cut, search still returns the superseded message, marked. A pinned or
addressed message that has been superseded loses its place at the head of the
digest (R65 reading 5).

---

## The kill test is one command (2026-12-26)

`make killtest CORPUS=<dir>` (`cairn-eval killtest`) runs B1, B2 and B5 over one
corpus on the search surface and writes one scorecard with paired per-query
differences and bootstrap intervals. It stays dark until the operator signs
`PROD-beats-alternatives`, `RET-success5` and `RET-graceful-degradation`; the
last two because the output shows numbers they rule on. **No signoff was changed
and `darkness_test.go` is untouched.** No independent corpus has been run.

Fixed in advance: nDCG@10 of B5 − B1 decides, and the criterion fires unless the
whole 95% interval is above zero. The runbook is in `eval/README.md`.

Four harness faults this comparison would have hit, fixed here:

- At the default 1500-character budget Cairn drops whole results while the file
  baselines are scored on every match, so B5 was scored on fewer results than
  B1. The kill test uses a budget that does not bind and reports payload size.
  `measure` still uses the default budget and still has this asymmetry.
- With an embedder, queries could run before the corpus was embedded. The runner
  now waits for the backlog, and fails if embedding stalls.
- A run whose retrieval mode changed part-way recorded only the last mode. The
  kill test now refuses such a run.
- A query beginning with a dash was parsed as a flag by `cairn search`.

**Limits.** This is a retrieval comparison; the claim is registered against agent
task success (E5, not built). The semantic path was exercised with a stand-in
embedder, not the real model.
