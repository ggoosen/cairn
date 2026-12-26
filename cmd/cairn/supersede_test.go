package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/ggoosen/cairn/internal/daemon"
)

// D16's acceptance as an operator meets it: the CLI verbs against a served
// daemon, default profile. B supersedes A; B ranks above A; `why-ranked` shows
// the reorder; A still fetches and says what superseded it; doctor is clean.
func TestCLISupersededRanksBelowItsReplacement(t *testing.T) {
	for _, unrelated := range []int{0, 25} {
		t.Run(fmt.Sprintf("unrelated=%d", unrelated), func(t *testing.T) {
			dir := setupEnv(t)
			must := func(args ...string) string {
				t.Helper()
				out, err := runCLI(t, append(args, "--dir", dir)...)
				if err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
				return out
			}
			send := func(body string) string {
				t.Helper()
				var pub daemon.PublishResult
				if out := must("send", body); json.Unmarshal([]byte(out), &pub) != nil || pub.MessageID == "" {
					t.Fatalf("send output: %s", out)
				}
				return pub.MessageID
			}
			search := func() *daemon.SearchOutput {
				t.Helper()
				var out daemon.SearchOutput
				if raw := must("search", "deployment target staging"); json.Unmarshal([]byte(raw), &out) != nil {
					t.Fatalf("search output: %s", raw)
				}
				if len(out.Results) != 2 {
					t.Fatalf("want exactly the two facts, got %d results", len(out.Results))
				}
				return &out
			}
			must("init")
			startTestDaemon(t, dir)
			a := send("The deployment target is staging-blue. Deploy to staging for every release candidate, deployment target staging.")
			b := send("Deployment target changed to staging green")
			for i := 0; i < unrelated; i++ {
				send(fmt.Sprintf("unrelated note %d about gardening and soup, with enough further words about weather and rivers that it reads like an ordinary longer note", i))
			}
			if got := search(); got.Results[0].MessageID != a {
				t.Fatal("precondition: the older fact must lead before supersession")
			}

			must("supersede", a, "--by", b)
			got := search()
			if got.Results[0].MessageID != b || got.Results[1].MessageID != a {
				t.Fatalf("the superseded fact still outranks its replacement: %+v", got.Results)
			}
			if out := must("why-ranked", got.InteractionID, a); !strings.Contains(out, "order: base rank 1 → final rank 2; held below "+b) {
				t.Fatalf("why-ranked does not show the reorder on the superseded message:\n%s", out)
			}
			if out := must("why-ranked", got.InteractionID, b); !strings.Contains(out, "order: base rank 2 → final rank 1") {
				t.Fatalf("why-ranked does not show the reorder on the replacement:\n%s", out)
			}
			if out := must("fetch", a); !strings.Contains(out, `"superseded_by": "`+b+`"`) || !strings.Contains(out, "body_path") {
				t.Fatalf("fetch of the superseded message:\n%s", out)
			}
			if out := must("doctor"); !strings.Contains(out, "deep doctor: clean") {
				t.Fatalf("doctor: %s", out)
			}
		})
	}
}
