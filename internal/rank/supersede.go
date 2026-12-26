package rank

// D16 (S19) — the supersession demotion.
//
// A freshness half-life handles AGE. It does not handle WRONGNESS: a fact
// written last week that a later fact replaced still ranks high, because
// nothing in the scoring function knows the replacement happened. The
// projection now knows — `supersessions` records the relation with an end date
// — and this is the term that spends it.
//
// WHAT IT IS NOT. It is not deletion, and the distinction is the whole design.
// The superseded message keeps its body, its attribution, its topics, its
// signature and its place in search; `cairn fetch` still returns it and says
// what ended it and when. Demotion means the successor outranks it, not that
// the history stops being answerable. The pruning effect arrives without the
// audit loss that delete-and-rewrite causes.
//
// WHAT THE FEATURE IS. Binary: 1.0 when a LIVE message supersedes this one,
// 0 otherwise. The same argument that made S8's duplicate feature binary
// applies with more force here — supersession is a RELATION an auditor looks
// up in a table, not a similarity with a cutoff to argue about. There is no
// model in the loop, no threshold, and no parameter that would itself need
// recording and reconciling under R51. An external verifier reproduces the
// feature by reading the two ids the trace prints.
//
// WHY IT IS NOT POSITIONAL. S8's penalties ask "how much of this has the agent
// already been shown?", so they need a base order to count against. This one
// asks "has this fact been replaced?", which is a property of the candidate
// alone. It is therefore computed once, before any ordering exists, and is
// order-independent by construction rather than by a pass that restores it.
// (That is the SUP feature. The ordering constraint below necessarily runs
// last, on the finished order.)
//
// TWO MECHANISMS, and only one of them is the guarantee (R65).
//
//  1. THE ORDERING CONSTRAINT — ApplySupersessionOrder, below. Inside one
//     result set, a superseded message is never placed above a live message
//     that supersedes it. This is what makes "stops outranking its
//     replacement" true, and it applies under EVERY profile: it is a rule over
//     a recorded relation, not a weight, so it needs no term in §9.1 and P0's
//     scores are untouched by it.
//  2. THE BOUNDED PENALTY — the SUP term, config.SupersessionPenaltyCap, P2
//     profiles only (§9.1 gives P0 no penalty term). It moves a stale fact
//     relative to UNRELATED results, which the constraint deliberately does
//     not. It cannot deliver the guarantee and is not asked to.
//
// Why the penalty alone was not enough, kept because it is the argument for
// the constraint: percentile normalisation runs over the CANDIDATE SET, so two
// matching documents normalise to R=1.0 and R=0.0. Measured on a real daemon,
// the stale fact still led 0.6755 to 0.0755 after the full 0.15 demotion. No
// bounded additive term closes a 0.75 gap, and one large enough to do so would
// bury the old fact, which is deletion in all but name. Ordering demotes
// without hiding. The operator ruled for it on 2026-12-26: RULINGS.md R65.

import (
	"container/heap"

	"github.com/ggoosen/cairn/internal/config"
)

// hasSupersession reports whether this profile scores the supersession term.
// Mirrors S8's hasPenalties: under a profile that does not, the feature is not
// merely zero-weighted but never computed, so the trace's "SUP 0 × 0 = 0" is
// true of the score AND of the arithmetic that produced it.
//
// The EVIDENCE is recorded regardless (see fillSupersessionEvidence in the
// daemon): a trace that read "not superseded" for a message a live successor
// had replaced would be false about the item even while being true about the
// score, and the audit surface must not say a false thing.
func (w weightSet) hasSupersession() bool { return w.Sup != 0 }

// supersededFeature is the [0,1] feature for a candidate: the full value when a
// live message supersedes it, 0 when none does. Supersession admits no
// gradations for the same reason content identity does not — it is a recorded
// relation, not a measurement.
func supersededFeature(supersededBy string) float64 {
	if supersededBy == "" {
		return 0
	}
	return config.SupersededPenaltyValue
}

// applySupersession fills the SUP feature and its evidence on one candidate's
// components. The evidence (which message, and the end date) is carried under
// EVERY profile so the explanation can say what is true of the item; the
// FEATURE is filled only where it is scored, so a P0 trace's zero is honest
// arithmetic rather than a suppressed term.
func (w weightSet) applySupersession(comp *Components, c Candidate) {
	comp.SupBy, comp.SupAt = c.SupersededBy, c.SupersededAt
	if !w.hasSupersession() {
		return
	}
	comp.Sup = supersededFeature(c.SupersededBy)
}

// ApplySupersessionOrder enforces R65 on one result set. `ordered` must already be in its final score order AND already cut to
// the set being returned. `live` maps a message to every live message that
// supersedes it — all of them, not just the earliest, because the constraint
// binds against each.
//
// THE RULE, stated so it can be replayed by hand from the recorded components:
// number the results in their incoming order (BaseRank). Then repeatedly emit
// the lowest-numbered result whose HeldBelow messages have all been emitted.
// So a superseded result drops to just beneath the last of its superseders and
// no further, nothing else changes relative order, and a chain A→B→C comes out
// C, B, A.
//
// WHAT DOES NOT BIND. A superseder outside the set: the relation is recorded
// on the result either way, but there is nothing here to be placed below. A
// retracted superseder: it is not in `live`. And a superseder on a CYCLE with
// the message (two devices each superseding the other's): "each below the
// other" has no solution, so those pairs keep their base order and are
// recorded in HoldCycle rather than silently dropped.
//
// It never changes a score and never removes a result, so the returned slice
// is a permutation of the input. When nothing binds, the input comes back
// untouched with BaseRank 0, which is what keeps the stored records of an
// unsuperseded corpus byte-identical.
func ApplySupersessionOrder(ordered []Scored, live map[string][]string) []Scored {
	if len(live) == 0 || len(ordered) < 2 {
		return ordered
	}
	pos := make(map[string]int, len(ordered))
	for i := range ordered {
		pos[ordered[i].MessageID] = i
	}
	above := make([][]int, len(ordered)) // above[i]: in-set superseders of i
	related := false
	for i := range ordered {
		for _, id := range live[ordered[i].MessageID] {
			if p, ok := pos[id]; ok && p != i {
				above[i] = append(above[i], p)
				related = true
			}
		}
	}
	if !related {
		return ordered
	}

	comp := stronglyConnected(above)
	waiting := make([]int, len(ordered))    // unmet HeldBelow count
	releases := make([][]int, len(ordered)) // releases[p]: results held below p
	for i := range ordered {
		s := &ordered[i]
		s.BaseRank, s.HeldBelow, s.HoldCycle = i+1, nil, nil
		for _, p := range above[i] {
			if comp[p] == comp[i] {
				s.HoldCycle = append(s.HoldCycle, ordered[p].MessageID)
				continue
			}
			s.HeldBelow = append(s.HeldBelow, ordered[p].MessageID)
			waiting[i]++
			releases[p] = append(releases[p], i)
		}
	}

	ready := &intHeap{}
	for i, n := range waiting {
		if n == 0 {
			*ready = append(*ready, i) // ascending, so already a valid heap
		}
	}
	out := make([]Scored, 0, len(ordered))
	for ready.Len() > 0 {
		i := heap.Pop(ready).(int)
		out = append(out, ordered[i])
		for _, d := range releases[i] {
			if waiting[d]--; waiting[d] == 0 {
				heap.Push(ready, d)
			}
		}
	}
	return out
}

// stronglyConnected labels each node with its component (Tarjan). Two results
// share a label exactly when each transitively supersedes the other, which is
// the case where no ordering can satisfy both assertions.
func stronglyConnected(edges [][]int) []int {
	n := len(edges)
	comp, index, low := make([]int, n), make([]int, n), make([]int, n)
	onStack := make([]bool, n)
	var stack []int
	next, label := 1, 0
	var visit func(v int)
	visit = func(v int) {
		index[v], low[v] = next, next
		next++
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range edges[v] {
			if index[w] == 0 {
				visit(w)
				low[v] = min(low[v], low[w])
			} else if onStack[w] {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] != index[v] {
			return
		}
		for {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[w] = false
			comp[w] = label
			if w == v {
				break
			}
		}
		label++
	}
	for v := range edges {
		if index[v] == 0 {
			visit(v)
		}
	}
	return comp
}

// intHeap is a min-heap of base positions.
type intHeap []int

func (h intHeap) Len() int           { return len(h) }
func (h intHeap) Less(a, b int) bool { return h[a] < h[b] }
func (h intHeap) Swap(a, b int)      { h[a], h[b] = h[b], h[a] }
func (h *intHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *intHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
