package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/ggoosen/cairn/eval/internal/ablation"
	"github.com/ggoosen/cairn/eval/internal/backend"
	"github.com/ggoosen/cairn/eval/internal/corpus"
	"github.com/ggoosen/cairn/eval/internal/experiment"
	"github.com/ggoosen/cairn/eval/internal/metric"
	"github.com/ggoosen/cairn/eval/internal/score"
	"github.com/ggoosen/cairn/eval/internal/tunables"
)

// The claim whose kill criterion this command rules on.
const killClaim = "PROD-beats-alternatives"

// killTestClaims are every claim this command's output bears on, and so every
// signoff it waits for. The second and third are here because the comparison
// cannot be printed without also printing numbers THEY rule on: Cairn's
// Success@5 is RET-success5's threshold, and in the default lexical-only
// configuration its hit rate at 10 is RET-graceful-degradation's. A threshold
// signed after its number has been seen is not a threshold (BUILD-PLAN §5-E1).
var killTestClaims = []string{killClaim, "RET-success5", "RET-graceful-degradation"}

// The decision rule, fixed here before any corpus has been run: ONE metric at
// ONE cutoff decides. nDCG because it is graded by position; @10 because that
// is what an agent is handed by default. The rest is printed for diagnosis and
// decides nothing, since picking the deciding metric afterwards would let the
// result choose its own test.
const (
	killMetric = metric.NDCGAt
	killCutoff = tunables.DefaultK
)

// runKillTest runs B1 (grep), B2 (flat notes) and B5 (Cairn) over one corpus
// and compares them query by query.
//
// Search surface only: grep has no digest, and the criterion is about grep.
func runKillTest(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("killtest", flag.ContinueOnError)
	corpusDir := fs.String("corpus", "", "corpus directory (required)")
	split := fs.String("split", "", "query split: dev | holdout | all (default: holdout, or all when the corpus holds nothing out)")
	outDir := fs.String("out", "", "directory for run records and the scorecard (default: a temp dir, printed)")
	seed := fs.Int64("seed", 1, "bootstrap seed")
	claimsPath := fs.String("claims", "", "path to claims.yaml")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *corpusDir == "" {
		return fmt.Errorf("-corpus is required: see eval/corpora/ACQUISITION.md for how to get one")
	}
	reg, err := loadRegister(*claimsPath)
	if err != nil {
		return err
	}
	c, err := corpus.Load(*corpusDir)
	if err != nil {
		return err
	}
	if *split == "" {
		*split = corpus.SplitHoldout
		if len(c.Split(corpus.SplitHoldout)) == 0 {
			*split = "all"
		}
	}
	mat, err := experiment.FromCorpus(c, *split)
	if err != nil {
		return err
	}
	if err := refuseUnsigned(reg, mat, killTestClaims); err != nil {
		return err
	}
	order := chronological(mat.Items)
	dest, err := resolveOutDir(*outDir)
	if err != nil {
		return err
	}
	arm, err := ablation.Get(ablation.AsShipped)
	if err != nil {
		return err
	}

	card := score.New("killtest", *seed, mat.CorpusRef, reg, append([]string(nil), killTestClaims...)...)
	card.Note("query split: %s", *split)
	card.Note("%s", order)
	card.Note("retrieval comparison only: %s is registered against agent TASK SUCCESS (E5, not built)", killClaim)

	outcomes := map[backend.ID]*experiment.Outcome{}
	for _, id := range []backend.ID{backend.B1GrepTranscript, backend.B2FlatNotes, backend.B5Cairn} {
		cond := experiment.Condition{Backend: id, Arm: arm, Surface: backend.SurfaceSearch}
		out, err := experiment.Run(ctx, experiment.Options{
			OutDir: dest, Seed: *seed, BudgetChars: tunables.KillTestBudgetChars, Label: "killtest",
		}, cond, mat)
		if err != nil {
			// Unlike the E4 matrix, a missing arm is fatal: two thirds of this
			// comparison is not a smaller comparison, it is a different one.
			return fmt.Errorf("%s: %w", cond, err)
		}
		outcomes[id] = out
		out.AddTo(card, mat, *seed)
	}
	cairn := outcomes[backend.B5Cairn]
	if len(cairn.Modes) != 1 {
		return fmt.Errorf("B5 reported more than one retrieval mode across the run (%v): that measures neither lexical-only nor hybrid Cairn. The daemon probably shed load or lost its embedder; run records are in %s", cairn.Modes, dest)
	}
	card.Note("B5 retrieval mode: %s", modeMeaning(cairn.RetrievalMode))
	for _, base := range []backend.ID{backend.B1GrepTranscript, backend.B2FlatNotes} {
		card.Comparisons = append(card.Comparisons, experiment.Pair(cairn, outcomes[base], mat, *seed))
	}

	reportable := card.Reportable() == nil
	if reportable {
		state, why, diff, err := killRuling(card)
		if err != nil {
			return err
		}
		card.Note("KILL CRITERION %s: %s (%s; B5 − B1 = %s, n=%d). %s", killClaim, state, metricLabel(killMetric, killCutoff), interval(diff), diff.N, why)
	}
	cardPath := filepath.Join(dest, "scorecard-killtest.json")
	if err := card.WriteFile(cardPath); err != nil {
		return err
	}
	fmt.Print(card.Summary())
	fmt.Printf("B5 mode:    %s\n", modeMeaning(cairn.RetrievalMode))
	if reportable {
		if err := reportKillTest(os.Stdout, card); err != nil {
			return err
		}
	}
	fmt.Printf("\nrun records in %s\nscorecard: %s (evidence=%v)\n", dest, cardPath, card.Evidence)
	return nil
}

// chronological puts items in authorship order, because B1 is DEFINED as
// oldest-first and B2 as newest-first; corpus files are sorted by id, which
// would make both orders arbitrary. All or nothing: a partly dated corpus has
// no authorship order to restore.
func chronological(items []backend.Item) string {
	for _, it := range items {
		if it.CreatedAt.IsZero() {
			return "write order: corpus file order, because some items carry no created_at. B1's oldest-first and B2's newest-first are arbitrary on this corpus"
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return "write order: created_at, oldest first"
}

func modeMeaning(mode string) string {
	switch mode {
	case "lexical_only":
		return "lexical_only (no embedder: this is Cairn as installed by default, and says nothing about hybrid search)"
	case "full":
		return "full (lexical + semantic: an embedder was provisioned, which a default install does not have)"
	}
	return mode
}

// killState is the outcome of the decision rule.
type killState string

const (
	killFired    killState = "FIRED"
	killNotFired killState = "NOT FIRED"
	killNoRuling killState = "NO RULING"
)

// ruleKill applies the rule to the paired B5−B1 difference. The criterion is
// "if Cairn does not beat B1", so the burden is Cairn's: an interval that
// reaches zero has not shown a win, and the criterion fires.
func ruleKill(diff metric.Aggregate) (killState, string) {
	switch {
	case !diff.Bootstrapped:
		return killNoRuling, fmt.Sprintf("only %d scored queries; no interval is drawn below %d, so this corpus cannot decide it", diff.N, metric.MinBootstrapN)
	case diff.CI95Low > 0:
		return killNotFired, "Cairn ranked better than grep, and the whole interval is above zero"
	case diff.CI95High < 0:
		return killFired, "Cairn ranked worse than grep, and the whole interval is below zero"
	default:
		return killFired, "Cairn was not shown to beat grep: the interval includes zero. That is absence of a demonstrated win, not proof of a loss; a larger corpus would narrow it"
	}
}

// killRuling finds the one comparison that decides and applies the rule to it.
func killRuling(card *score.ScoreCard) (killState, string, metric.Aggregate, error) {
	for _, c := range card.Comparisons {
		if c.Baseline != string(backend.B1GrepTranscript) {
			continue
		}
		if diff, ok := c.Get(killMetric, killCutoff); ok {
			state, why := ruleKill(diff)
			return state, why, diff, nil
		}
	}
	return "", "", metric.Aggregate{}, fmt.Errorf("the scorecard has no %s comparison against B1, which is the one that decides", metricLabel(killMetric, killCutoff))
}

func metricLabel(m metric.Name, k int) string {
	return strings.ToUpper(strings.TrimSuffix(string(m), "_at")) + "@" + fmt.Sprint(k)
}

func interval(a metric.Aggregate) string {
	if !a.Bootstrapped {
		return fmt.Sprintf("%+.3f (no interval)", a.Mean)
	}
	return fmt.Sprintf("%+.3f [%+.3f, %+.3f]", a.Mean, a.CI95Low, a.CI95High)
}

// reportKillTest prints the comparison. Callers must have checked Reportable;
// it checks again, because this is the only function here that prints a number.
func reportKillTest(w io.Writer, card *score.ScoreCard) error {
	if err := card.Reportable(); err != nil {
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprint(tw, "\nmetric")
	for _, s := range card.Sections {
		fmt.Fprintf(tw, "\t%s", s.Arm.Backend)
	}
	for _, c := range card.Comparisons {
		fmt.Fprintf(tw, "\t%s − %s [95%% CI]", c.Treatment, c.Baseline)
	}
	fmt.Fprintln(tw)
	for _, m := range card.Sections[0].Metrics {
		fmt.Fprint(tw, metricLabel(m.Metric, m.K))
		for _, s := range card.Sections {
			a, _ := s.Get(m.Metric, m.K)
			fmt.Fprintf(tw, "\t%.3f", a.Mean)
		}
		for _, c := range card.Comparisons {
			a, _ := c.Get(m.Metric, m.K)
			fmt.Fprintf(tw, "\t%s", interval(a))
		}
		fmt.Fprintln(tw)
	}
	fmt.Fprint(tw, "mean chars handed over")
	for _, s := range card.Sections {
		fmt.Fprintf(tw, "\t%d", s.MeanPayloadChars)
	}
	fmt.Fprintln(tw)
	if err := tw.Flush(); err != nil {
		return err
	}

	state, why, diff, err := killRuling(card)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nKILL CRITERION %s: %s\n  %s\n  decided by %s, B5 − B1 = %s over %d queries\n",
		killClaim, state, why, metricLabel(killMetric, killCutoff), interval(diff), diff.N)
	for _, b := range card.BearsOn {
		if b.ID == killClaim {
			fmt.Fprintf(w, "  as signed %s: %s\n", b.Signoff, b.KillCriterion)
		}
	}
	fmt.Fprintf(w, "  This compares RETRIEVAL. The claim is registered against agent task success (E5),\n  which is not built; winning here is necessary for that claim, not sufficient.\n")
	return nil
}
