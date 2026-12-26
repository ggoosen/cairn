package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ggoosen/cairn/eval/internal/claims"
	"github.com/ggoosen/cairn/eval/internal/corpus"
	"github.com/ggoosen/cairn/eval/internal/metric"
	"github.com/ggoosen/cairn/eval/internal/score"
)

// registerWith copies the real register to a temp file with every signoff
// reset to pending except the given ids. The real claims.yaml is never
// written: signing it is the operator's act. Resetting first keeps these tests
// meaning the same thing after the operator has signed.
func registerWith(t *testing.T, signed ...string) string {
	t.Helper()
	blob, err := os.ReadFile(filepath.Join("..", "..", "claims.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, id := range signed {
		want[id] = true
	}
	var id string
	lines := strings.Split(string(blob), "\n")
	for i, l := range lines {
		if rest, ok := strings.CutPrefix(l, "  - id: "); ok {
			id = strings.TrimSpace(rest)
		}
		if strings.HasPrefix(l, "    signoff:") {
			lines[i] = "    signoff: pending"
			if want[id] {
				lines[i] = "    signoff: 2026-12-26"
				delete(want, id)
			}
		}
	}
	if len(want) > 0 {
		t.Fatalf("not in the register: %v", want)
	}
	path := filepath.Join(t.TempDir(), "claims.yaml")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// killCorpus writes a corpus of n documents and n questions that DECLARES
// independent labels, which is what opens the second half of the gate. It is a
// fixture: nothing computed over it leaves the test.
//
// With contended=false each question is one word that only its own document
// contains, so grep and Cairn both return exactly that document. With
// contended=true each question adds a word every document contains and one no
// document does, so grep falls back to any-term matching in file order while a
// ranked index still puts the right document first.
func killCorpus(t *testing.T, n int, contended bool) string {
	t.Helper()
	var items []corpus.Item
	var queries []corpus.Query
	for i := 0; i < n; i++ {
		id, word := fmt.Sprintf("doc-%03d", i), fmt.Sprintf("zq%03dx", i)
		items = append(items, corpus.Item{ID: id, Title: "note " + word,
			Body:      "The service record for " + word + " lives here.",
			CreatedAt: fmt.Sprintf("2026-01-01T%02d:%02d:00Z", i/60, i%60)})
		text := word
		if contended {
			text = word + " service unmatchedword"
		}
		queries = append(queries, corpus.Query{ID: "q-" + id, Query: text, Relevant: []string{id},
			LabelKind: corpus.LabelSynthetic, Split: corpus.SplitHoldout})
	}
	dir := t.TempDir()
	if _, err := corpus.Write(dir, corpus.Manifest{ID: "killtest-fixture", Version: "1",
		Labels: corpus.Labels{Provenance: "test fixture", Independent: true}}, items, queries); err != nil {
		t.Fatal(err)
	}
	return dir
}

func killTest(t *testing.T, register, corpusDir string) (string, *score.ScoreCard) {
	t.Helper()
	dir := t.TempDir()
	out := capture(t, func() error {
		return runKillTest(context.Background(), []string{"-corpus", corpusDir, "-claims", register, "-out", dir})
	})
	card, err := score.ReadFile(filepath.Join(dir, "scorecard-killtest.json"))
	if err != nil {
		t.Fatal(err)
	}
	return out, card
}

func needsDaemon(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("builds and runs a real cairn daemon")
	}
	t.Setenv("CAIRN_EMBED_PYTHON", "")
}

// Pending: the whole comparison runs and is written, and none of it is said.
func TestKillTestIsDarkWhilePending(t *testing.T) {
	needsDaemon(t)
	sample := mustAbs(t, filepath.Join("..", "..", "corpora", "sample-plumbing-v1"))
	for name, register := range map[string]string{
		"the repository's own register": mustAbs(t, filepath.Join("..", "..", "claims.yaml")),
		"nothing signed":                registerWith(t),
		// signed criteria over a corpus this project wrote are still not evidence
		"signed, project-authored corpus": registerWith(t, killTestClaims...),
	} {
		t.Run(name, func(t *testing.T) {
			out, card := killTest(t, register, sample)
			if !strings.Contains(out, "NO NUMBERS ARE SHOWN") {
				t.Fatalf("did not announce the gate:\n%s", out)
			}
			// The claim's own id contains a verdict word. Naming the row that is
			// unsigned is not a verdict, so exactly that identifier is masked.
			assertNoVerdictLanguage(t, "cairn-eval killtest", strings.ReplaceAll(out, killClaim, "<claim id>"))
			if strings.Contains(out, "KILL CRITERION") || strings.Contains(out, "B5 − B1") {
				t.Fatalf("printed a ruling or a comparison while dark:\n%s", out)
			}
			if card.Evidence || card.NotEvidenceReason == "" {
				t.Fatalf("scorecard: evidence=%v reason=%q", card.Evidence, card.NotEvidenceReason)
			}
			for _, n := range card.Notes {
				if strings.Contains(n, "KILL CRITERION") {
					t.Fatalf("a ruling was written into a scorecard that is not evidence: %s", n)
				}
			}
			// it really ran: three conditions, two paired comparisons
			if len(card.Sections) != 3 || len(card.Comparisons) != 2 {
				t.Fatalf("%d sections, %d comparisons", len(card.Sections), len(card.Comparisons))
			}
			if got := card.Sections[2].Arm; got.Backend != "B5" || got.RetrievalMode != "lexical_only" {
				t.Fatalf("the scorecard does not record which Cairn ran: %+v", got)
			}
			if !strings.Contains(out, "lexical_only") {
				t.Fatalf("the output does not say which Cairn ran:\n%s", out)
			}
		})
	}
}

// Independent labels are refused until EVERY claim whose number would become
// visible is signed, not just the headline one.
func TestKillTestRefusesIndependentLabelsUntilSigned(t *testing.T) {
	dir := killCorpus(t, 2, false)
	for _, signed := range [][]string{nil, {killClaim}, {"RET-success5", "RET-graceful-degradation"}} {
		err := runKillTest(context.Background(), []string{"-corpus", dir, "-claims", registerWith(t, signed...), "-out", t.TempDir()})
		if err == nil || !strings.Contains(err.Error(), "no override flag") {
			t.Fatalf("signed=%v: want a refusal, got %v", signed, err)
		}
	}
}

// Signed and independent: the comparison is printed and the ruling is plain,
// in both directions.
func TestKillTestRulesOnceSigned(t *testing.T) {
	needsDaemon(t)
	register := registerWith(t, killTestClaims...)
	for _, tc := range []struct {
		name      string
		contended bool
		want      killState
	}{
		{"both perfect: no demonstrated win", false, killFired},
		{"grep loses the document in file order", true, killNotFired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, card := killTest(t, register, killCorpus(t, 24, tc.contended))
			if !strings.Contains(out, "KILL CRITERION "+killClaim+": "+string(tc.want)+"\n") {
				t.Fatalf("want %s:\n%s", tc.want, out)
			}
			for _, need := range []string{"NDCG@10", "B5 − B1 [95% CI]", "B5 − B2 [95% CI]", "over 24 queries", "as signed 2026-12-26", "compares RETRIEVAL", "lexical_only"} {
				if !strings.Contains(out, need) {
					t.Fatalf("output is missing %q:\n%s", need, out)
				}
			}
			if strings.Contains(out, "NO NUMBERS ARE SHOWN") || !card.Evidence {
				t.Fatalf("the gate did not open (evidence=%v):\n%s", card.Evidence, out)
			}
			// the budget must not bind, or the conditions are scored on
			// different numbers of results
			if a, ok := card.Sections[2].Get(metric.SuccessAt, 10); !ok || a.Mean != 1 {
				t.Fatalf("fixture: Cairn should find every document, got %+v", a)
			}
		})
	}
}

// A semantic run must be recorded as one, and must not be asked anything until
// the corpus is embedded. The worker is a stand-in speaking the real worker's
// line protocol; it hashes words, so it stands for the plumbing and not for the
// quality of a real model.
func TestKillTestRecordsASemanticRun(t *testing.T) {
	needsDaemon(t)
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not available")
	}
	worker := filepath.Join(t.TempDir(), "fake-embedder")
	script := "#!" + python + `
import json, sys, zlib
for line in sys.stdin:
    out = []
    for text in json.loads(line):
        v = [0.0] * 384
        for w in text.lower().split():
            v[zlib.crc32(w.encode()) % 384] += 1.0
        n = sum(x * x for x in v) ** 0.5 or 1.0
        out.append([x / n for x in v])
    print(json.dumps(out), flush=True)
`
	if err := os.WriteFile(worker, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CAIRN_EMBED_PYTHON", worker)
	out, card := killTest(t, registerWith(t), mustAbs(t, filepath.Join("..", "..", "corpora", "sample-plumbing-v1")))
	if got := card.Sections[2].Arm.RetrievalMode; got != "full" || !strings.Contains(out, "full (lexical + semantic") {
		t.Fatalf("retrieval mode %q:\n%s", got, out)
	}
}

func TestKillRule(t *testing.T) {
	agg := func(lo, hi float64) metric.Aggregate {
		return metric.Aggregate{N: 100, CI95Low: lo, CI95High: hi, Bootstrapped: true}
	}
	for _, tc := range []struct {
		diff metric.Aggregate
		want killState
	}{
		{agg(0.01, 0.2), killNotFired},
		{agg(-0.2, -0.01), killFired},
		{agg(-0.1, 0.1), killFired},
		{agg(0, 0.1), killFired},
		{metric.Aggregate{N: 6, Mean: 1}, killNoRuling},
	} {
		if got, why := ruleKill(tc.diff); got != tc.want || why == "" {
			t.Fatalf("[%v, %v] bootstrapped=%v: got %s", tc.diff.CI95Low, tc.diff.CI95High, tc.diff.Bootstrapped, got)
		}
	}
}

// Every claim the command waits for must exist, or a renamed row would leave
// the gate permanently shut with nothing to sign.
func TestKillTestClaimsAreRegistered(t *testing.T) {
	reg, err := claims.Load(filepath.Join("..", "..", "claims.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range killTestClaims {
		if _, ok := reg.Get(id); !ok {
			t.Fatalf("%s is not in claims.yaml", id)
		}
	}
}
