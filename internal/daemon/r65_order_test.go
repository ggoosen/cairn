package daemon_test

// R65 — a superseded message never ranks above a live message that supersedes
// it, when both are in the same result set. Through the real daemon, on both
// retrieval surfaces and under both profiles, including the two-document case
// that a bounded penalty cannot satisfy.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ggoosen/cairn/internal/config"
	"github.com/ggoosen/cairn/internal/daemon"
	"github.com/ggoosen/cairn/internal/fsx"
)

// orderTrace is the printed R65 line. Anchored to its exact shape: a reader
// that skipped a line it could not parse would replay an unconstrained order.
var orderTrace = regexp.MustCompile(`(?m)^  order: base rank (\d+) → final rank (\d+)(?:; held below ([^; ]+))?(?:; mutual supersession, not enforced against ([^; ]+))?   \(R65: `)

type tracedOrder struct {
	id    string
	score float64
	text  string
}

// reconcileOrder is the R47/R51 external recompute applied to POSITION. From
// the printed traces alone it (1) checks base ranks are score order, (2)
// replays the R65 rule over base rank + held-below, and (3) requires the replay
// to equal the order the agent was actually given, with `newer` above `old`.
// `got` is in delivered order and must carry no mandatory items (their class
// sorts ahead of score).
func reconcileOrder(t *testing.T, got []tracedOrder, old, newer string) {
	t.Helper()
	type row struct {
		tracedOrder
		base int
		held []string
	}
	var rows []row
	for i, g := range got {
		m := orderTrace.FindStringSubmatch(g.text)
		if m == nil {
			t.Fatalf("no order line in a constrained result set's trace:\n%s", g.text)
		}
		base, _ := strconv.Atoi(m[1])
		if final, _ := strconv.Atoi(m[2]); final != i+1 {
			t.Fatalf("%s delivered at %d but its trace says final rank %d", g.id, i+1, final)
		}
		r := row{tracedOrder: g, base: base}
		if m[3] != "" {
			r.held = strings.Split(m[3], ",")
		}
		if g.id == old && !slices.Contains(r.held, newer) {
			t.Fatalf("the superseded message's trace does not record that it is held below %s:\n%s", newer, g.text)
		}
		rows = append(rows, r)
	}
	slices.SortFunc(rows, func(a, b row) int { return a.base - b.base })
	for i := 1; i < len(rows); i++ {
		if rows[i].score > rows[i-1].score {
			t.Fatalf("base ranks are not score order: %s (%v) precedes %s (%v)", rows[i-1].id, rows[i-1].score, rows[i].id, rows[i].score)
		}
	}
	done := map[string]bool{}
	for i := range got {
		k := slices.IndexFunc(rows, func(r row) bool {
			return !done[r.id] && !slices.ContainsFunc(r.held, func(id string) bool { return !done[id] })
		})
		if k < 0 || rows[k].id != got[i].id {
			t.Fatalf("replaying the recorded components diverges from the delivered order at position %d", i+1)
		}
		done[rows[k].id] = true
	}
	at := func(id string) int { return slices.IndexFunc(got, func(g tracedOrder) bool { return g.id == id }) }
	if at(old) < 0 || at(newer) < 0 || at(newer) > at(old) {
		t.Fatalf("superseded message at %d, its superseder at %d", at(old)+1, at(newer)+1)
	}
}

func r65Publish(t *testing.T, d *daemon.Daemon, req daemon.PublishRequest) string {
	t.Helper()
	req.Actor = "operator"
	res, err := d.Publish(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.MessageID
}

const r65Query = "deployment target staging"

// staleLeads publishes two facts where the OLD one is much the better match for
// r65Query, plus unrelated messages that do not match it at all.
func staleLeads(t *testing.T, d *daemon.Daemon, unrelated int) (old, newer string) {
	t.Helper()
	old = r65Publish(t, d, daemon.PublishRequest{Body: "The deployment target is staging-blue. Deploy to staging for every release candidate, deployment target staging."})
	newer = r65Publish(t, d, daemon.PublishRequest{Body: "Deployment target changed to staging green"})
	for i := 0; i < unrelated; i++ {
		r65Publish(t, d, daemon.PublishRequest{Body: fmt.Sprintf(
			"unrelated note %d about gardening and soup, with enough further words about weather and rivers that it reads like an ordinary longer note", i)})
	}
	return old, newer
}

// D16's acceptance criterion, on the exact shape that failed it: two matching
// documents, a 0.75–0.90 relevance gap, with and without 25 unrelated messages.
func TestR65SupersededNeverOutranks(t *testing.T) {
	for _, p2 := range []bool{false, true} {
		for _, unrelated := range []int{0, 25} {
			t.Run(fmt.Sprintf("p2=%v/unrelated=%d", p2, unrelated), func(t *testing.T) {
				d := startDaemon(t, initCairn(t))
				d.SetRankProfileP2ForTest(p2)
				old, newer := staleLeads(t, d, unrelated)

				before, err := d.Search(daemon.SearchOptions{Query: r65Query, K: 10})
				if err != nil {
					t.Fatal(err)
				}
				if searchRank(t, before, old) != 1 || searchRank(t, before, newer) != 2 {
					t.Fatalf("precondition: want old=1 new=2, got old=%d new=%d", searchRank(t, before, old), searchRank(t, before, newer))
				}
				if text, err := d.WhyRanked(before.InteractionID, old); err != nil || strings.Contains(text, "order:") {
					t.Fatalf("an unconstrained result set must not carry an order line (err %v):\n%s", err, text)
				}

				supersedeOK(t, d, old, newer, "moved")
				after, err := d.Search(daemon.SearchOptions{Query: r65Query, K: 10})
				if err != nil {
					t.Fatal(err)
				}
				if len(after.Results) != len(before.Results) {
					t.Fatalf("the constraint changed membership: %d results, then %d", len(before.Results), len(after.Results))
				}
				if searchRank(t, after, newer) != 1 || searchRank(t, after, old) != 2 {
					t.Fatalf("want new=1 old=2, got new=%d old=%d", searchRank(t, after, newer), searchRank(t, after, old))
				}
				// Without the constraint the stale fact would still lead: its
				// score is higher, so this is the constraint and not the penalty.
				if after.Results[1].Score <= after.Results[0].Score {
					t.Fatalf("fixture no longer exercises the constraint: scores %v, %v", after.Results[0].Score, after.Results[1].Score)
				}
				var trace []tracedOrder
				for _, r := range after.Results {
					text, err := d.WhyRanked(after.InteractionID, r.MessageID)
					if err != nil {
						t.Fatal(err)
					}
					reconcileAgainstReturned(t, text, r.Score)
					trace = append(trace, tracedOrder{r.MessageID, r.Score, text})
				}
				reconcileOrder(t, trace, old, newer)

				got, err := d.Fetch(old, "operator")
				if err != nil {
					t.Fatalf("superseded message not fetchable: %v", err)
				}
				if got.SupersededBy != newer {
					t.Fatalf("fetch does not say what superseded it: %+v", got)
				}
			})
		}
	}
}

// The digest is the other retrieval surface, with its own ordering tail. An
// interest query makes the old fact lead it.
func TestR65AppliesToTheDigest(t *testing.T) {
	for _, p2 := range []bool{false, true} {
		dir := initCairn(t)
		d := startDaemon(t, dir)
		d.SetRankProfileP2ForTest(p2)
		old, newer := staleLeads(t, d, 0)
		view := filepath.Join(dir, "views", "reader")
		if err := (fsx.OS{}).MkdirAll(view, config.DirPerm); err != nil {
			t.Fatal(err)
		}
		if err := fsx.WriteFileAtomic((fsx.OS{}), filepath.Join(view, "view.json"),
			[]byte(`{"interest_query":"`+r65Query+`"}`), config.FilePerm); err != nil {
			t.Fatal(err)
		}
		order := func() string {
			out, err := d.Digest(daemon.DigestOptions{AgentView: "reader", BudgetChars: 1 << 20})
			if err != nil {
				t.Fatal(err)
			}
			o, n := strings.Index(out.Payload, ". "+old), strings.Index(out.Payload, ". "+newer)
			if o < 0 || n < 0 {
				t.Fatalf("both facts must be in the digest:\n%s", out.Payload)
			}
			if o < n {
				return "old first"
			}
			return "new first"
		}
		if got := order(); got != "old first" {
			t.Fatalf("p2=%v precondition: %s before supersession", p2, got)
		}
		supersedeOK(t, d, old, newer, "")
		if got := order(); got != "new first" {
			t.Fatalf("p2=%v: %s after supersession", p2, got)
		}
		d.Close()
	}
}

// "May never rank above" has no exception for mandatory inclusion: a message
// addressed to the view is ordered below its superseder too, and if the budget
// then drops it, it is counted rather than lost silently.
func TestR65CrossesMandatoryClassesAndIsCounted(t *testing.T) {
	d := startDaemon(t, initCairn(t))
	old := r65Publish(t, d, daemon.PublishRequest{Body: "addressed fact, since replaced", Recipients: []string{"reader"}})
	newer := r65Publish(t, d, daemon.PublishRequest{Body: "the replacement, addressed to nobody"})
	supersedeOK(t, d, old, newer, "")

	full, err := d.Digest(daemon.DigestOptions{AgentView: "reader", BudgetChars: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(full.Payload, ". "+newer) > strings.Index(full.Payload, ". "+old) {
		t.Fatalf("an addressed superseded message ranks above its superseder:\n%s", full.Payload)
	}
	// Room for the first entry but not the last. Well under a whole entry short,
	// and well over the few characters a printed score varies by between runs.
	tight, err := d.Digest(daemon.DigestOptions{AgentView: "reader", BudgetChars: len([]rune(full.Payload)) - 80})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(tight.Payload, ". "+old) || tight.OmittedMandatory != 1 {
		t.Fatalf("a dropped addressed message must be counted (omitted_mandatory=%d):\n%s", tight.OmittedMandatory, tight.Payload)
	}
}

// Every live superseder binds, not only the earliest (which is all RankRow
// carries); a chain comes out newest first; and retracting a superseder lifts
// its constraint with no further step.
func TestR65ChainsMultipleSupersedersAndRetraction(t *testing.T) {
	d := startDaemon(t, initCairn(t))
	a, b := staleLeads(t, d, 0)
	c := r65Publish(t, d, daemon.PublishRequest{Body: "a later and much longer note which mentions in passing, among a great many other words, that the target for deployment is no longer staging at all"})
	order := func() []string {
		t.Helper()
		out, err := d.Search(daemon.SearchOptions{Query: r65Query, K: 10})
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, r := range out.Results {
			ids = append(ids, r.MessageID)
		}
		return ids
	}
	if got := order(); !slices.Equal(got, []string{a, b, c}) {
		t.Fatalf("precondition: want a b c, got %v", got)
	}
	supersedeOK(t, d, a, b, "") // earliest live superseder of a
	supersedeOK(t, d, a, c, "") // a second one
	if got := order(); !slices.Equal(got, []string{b, c, a}) {
		t.Fatalf("a must be below BOTH superseders: %v (a=%s b=%s c=%s)", got, a, b, c)
	}
	supersedeOK(t, d, b, c, "") // now also a chain
	if got := order(); !slices.Equal(got, []string{c, b, a}) {
		t.Fatalf("chain order: %v (a=%s b=%s c=%s)", got, a, b, c)
	}
	if _, err := d.SimpleEvent("message.retract", "message", c,
		map[string]any{"message_id": c}, daemon.PublishRequest{Actor: "operator"}); err != nil {
		t.Fatal(err)
	}
	if got := order(); !slices.Equal(got, []string{b, a}) {
		t.Fatalf("after retracting c only b binds: %v (a=%s b=%s)", got, a, b)
	}
	if _, err := d.SimpleEvent("message.retract", "message", b,
		map[string]any{"message_id": b}, daemon.PublishRequest{Actor: "operator"}); err != nil {
		t.Fatal(err)
	}
	if got := order(); !slices.Equal(got, []string{a}) {
		t.Fatalf("a is current again: %v", got)
	}
}

// The constraint is over the RESULT SET. When the superseder did not make the
// cut, the superseded message stays where it is — marked — rather than being
// dragged out of the results by a message the agent is not shown.
func TestR65NeverHidesBehindAnAbsentSuperseder(t *testing.T) {
	d := startDaemon(t, initCairn(t))
	old, newer := staleLeads(t, d, 0)
	supersedeOK(t, d, old, newer, "")
	out, err := d.Search(daemon.SearchOptions{Query: r65Query, K: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Results) != 1 || out.Results[0].MessageID != old || out.Results[0].SupersededBy != newer {
		t.Fatalf("want the superseded message, marked with its successor; got %+v", out.Results)
	}
}
