// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package harness

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nacx/dayplan/internal/core"
	"github.com/nacx/dayplan/internal/domain"
)

// The random-history property tests' knobs (apply-remote AC-27, sync-client AC-26).
// DAYPLAN_PROP_N sets how many histories run; DAYPLAN_PROP_SEED picks the first history's seed
// (and then runs one history unless DAYPLAN_PROP_N is set too). History i runs under seed
// base+i, so a failure's seed reproduces it alone.

// PropConfig returns the first seed and the number of histories to run: defaultN from seed 1,
// unless the environment says otherwise.
func PropConfig(t *testing.T, defaultN int) (base uint64, n int) {
	t.Helper()
	base, n = 1, defaultN
	if s := os.Getenv("DAYPLAN_PROP_SEED"); s != "" {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			t.Fatalf("DAYPLAN_PROP_SEED=%q: %v", s, err)
		}
		base, n = v, 1
	}
	if s := os.Getenv("DAYPLAN_PROP_N"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 1 {
			t.Fatalf("DAYPLAN_PROP_N=%q: want a positive integer", s)
		}
		n = v
	}
	return base, n
}

// History is one random history of local commands on 2 or 3 replicas with skewed clocks. It runs
// commands (Step) and checks them, and compares the replicas at the end (Converged); how writes
// travel between the replicas is the caller's (apply-remote exchanges outboxes in process, the
// sync client through a worker). Every check reads the replicas between commands, so the caller
// moves writes between Steps, not concurrently with them.
type History struct {
	T        *testing.T
	Seed     uint64
	Rng      *rand.Rand
	Replicas []*Replica
	// seen is the highest outbox Seq of each replica already checked.
	seen []uint64
	log  []string
	ids  int
}

// NewHistory starts a history under seed: it opens 2 or 3 replicas through open, each with a
// clock skewed from Now by up to ±3 minutes, and in one history in four one replica past every
// other's by more than domain.MaxSkew. On failure the test logs the seed and the history.
func NewHistory(t *testing.T, seed uint64, open func(at time.Time) *Replica) *History {
	h := &History{T: t, Seed: seed, Rng: rand.New(rand.NewPCG(seed, 0x5eed))} //nolint:gosec // a seeded, reproducible test generator
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("property history failed: seed %d (reproduce with DAYPLAN_PROP_SEED=%d)\n%s", seed, seed, strings.Join(h.log, "\n"))
		}
	})
	n := 2 + h.Rng.IntN(2)
	far := h.Rng.IntN(4) == 0
	for i := range n {
		at := Now
		switch {
		case i == n-1 && far:
			at = at.Add(domain.MaxSkew + 6*time.Hour)
		case i > 0:
			at = at.Add(time.Duration(h.Rng.IntN(360)-180) * time.Second)
		}
		h.Replicas = append(h.Replicas, open(at))
		h.seen = append(h.seen, 0)
		h.Logf("replica %d: %s, clock %s", i, h.Replicas[i].ID(), at.Format(time.RFC3339))
	}
	return h
}

// Check fails the history unless replica i's effective state is valid.
func (h *History) Check(i int, what string) {
	h.T.Helper()
	h.valid(what, h.snapshot(i))
}

// today is the day of Now.
func today() domain.Day { return domain.DayOf(Now) }

// DescribeWrites renders writes for failure messages.
func DescribeWrites(ws []core.GroupWrite) string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = DescribeWrite(w)
	}
	return "[" + strings.Join(out, "; ") + "]"
}

// DescribeWrite renders one write for failure messages.
func DescribeWrite(w core.GroupWrite) string {
	return fmt.Sprintf("%s %s %s v%d %s @(%d,%d,%s)", w.Entity, w.ID, w.Group, w.Version, w.Value, w.Stamp.Wall, w.Stamp.Counter, w.Stamp.Replica)
}

// Logf adds a line to the history's log, printed when it fails.
func (h *History) Logf(format string, args ...any) {
	h.log = append(h.log, fmt.Sprintf(format, args...))
}

// Fatalf stops the history, naming its seed.
func (h *History) Fatalf(format string, args ...any) {
	h.T.Helper()
	h.T.Fatalf("seed %d: %s", h.Seed, fmt.Sprintf(format, args...))
}

// newID returns a random canonical version-4 UUID from the history's generator.
func (h *History) newID() domain.ID {
	a, b := h.Rng.Uint64(), h.Rng.Uint64()
	return domain.ID(fmt.Sprintf("%08x-%04x-4%03x-%04x-%012x",
		a>>32, (a>>16)&0xffff, a&0xfff, 0x8000|(b>>48)&0x3fff, b&0xffffffffffff))
}

// state is a replica's effective state as its core reads it.
type state struct {
	order  []domain.Task
	tasks  map[domain.ID]domain.Task
	rel    map[domain.ID]core.Relations
	series []domain.Series
}

// snapshot reads every task of replica i (a wide range around today).
func (h *History) snapshot(i int) state {
	h.T.Helper()
	st := state{tasks: map[domain.ID]domain.Task{}, rel: map[domain.ID]core.Relations{}}
	q := core.SnapshotQuery{From: today().AddDays(-400), To: today().AddDays(400), PageSize: core.MaxPageSize}
	for page := 0; ; page++ {
		if page > 100 {
			h.Fatalf("replica %d: snapshot paging doesn't terminate", i)
		}
		s, err := h.Replicas[i].Planner().Snapshot(context.Background(), q)
		if err != nil {
			h.Fatalf("replica %d: snapshot: %v", i, err)
		}
		for _, task := range s.Tasks {
			if _, dup := st.tasks[task.ID]; dup {
				h.Fatalf("replica %d: task %s listed twice", i, task.ID)
			}
			st.order = append(st.order, task)
			st.tasks[task.ID] = task
		}
		for id, r := range s.Relations {
			st.rel[id] = r
		}
		st.series = append(st.series, s.Series...)
		if s.NextPageToken == "" {
			return st
		}
		q.PageToken = s.NextPageToken
	}
}

// valid fails the history unless st satisfies the invariants of the effective state.
func (h *History) valid(what string, st state) {
	h.T.Helper()
	for k := 1; k < len(st.order); k++ {
		a, b := st.order[k-1], st.order[k]
		if c := cmp.Or(a.Day.Compare(b.Day), strings.Compare(a.Rank, b.Rank), strings.Compare(string(a.ID), string(b.ID))); c >= 0 {
			h.Fatalf("%s: %s (%s %q) listed before %s (%s %q): not a total (day, rank, ID) order", what, a.ID, a.Day, a.Rank, b.ID, b.Day, b.Rank)
		}
	}
	for _, task := range st.order {
		if task.ParentID == "" {
			continue
		}
		p, ok := st.tasks[task.ParentID]
		switch {
		case task.ParentID == task.ID:
			h.Fatalf("%s: %s is its own parent", what, task.ID)
		case !ok:
			h.Fatalf("%s: %s's parent %s isn't live", what, task.ID, task.ParentID)
		case p.ParentID != "":
			h.Fatalf("%s: %s's parent %s is itself a subtask of %s (depth > 1)", what, task.ID, p.ID, p.ParentID)
		case p.Day != task.Day:
			h.Fatalf("%s: %s is on %s, its parent %s on %s", what, task.ID, task.Day, p.ID, p.Day)
		}
	}
	next := map[domain.ID][]domain.ID{}
	for id, r := range st.rel {
		for _, l := range r.Links {
			if l.Role == domain.RoleBlockedBy {
				next[l.Other] = append(next[l.Other], id)
			}
		}
	}
	const (
		unseen = iota
		open
		closed
	)
	mark := map[domain.ID]int{}
	var visit func(domain.ID) bool
	visit = func(id domain.ID) bool {
		mark[id] = open
		for _, n := range next[id] {
			if mark[n] == open || (mark[n] == unseen && visit(n)) {
				return true
			}
		}
		mark[id] = closed
		return false
	}
	for id := range next {
		if mark[id] == unseen && visit(id) {
			h.Fatalf("%s: the Blocks links close a cycle through %s", what, id)
		}
	}
}

// lines renders st canonically (every field but updated_at), for comparing replicas.
func (st state) lines() []string {
	ms := func(t time.Time) int64 {
		if t.IsZero() {
			return 0
		}
		return t.UnixMilli()
	}
	var out []string
	for _, x := range st.order {
		r := st.rel[x.ID]
		links := make([]string, 0, len(r.Links))
		for _, l := range r.Links {
			links = append(links, fmt.Sprintf("%d:%s", l.Role, l.Other))
		}
		slices.Sort(links)
		out = append(out, fmt.Sprintf("task %s parent=%s day=%s rank=%s title=%q notes=%q priority=%d phase=%d reopen=%d postpone=%d created=%d completed=%d collapsed=%v with-parent=%v series=%s note=%q links=%v blocked=%v remind=%d",
			x.ID, x.ParentID, x.Day, x.Rank, x.Title, x.Notes, x.Priority, x.Phase, x.ReopenPhase, x.PostponeCount,
			ms(x.CreatedAt), ms(x.CompletedAt), x.Collapsed, x.CompletedWithParent, x.SeriesID, x.StatusNote,
			links, r.Blocked, ms(r.Reminder)))
	}
	var series []string
	for _, s := range st.series {
		series = append(series, fmt.Sprintf("series %s rule=%+v anchor=%s open=%s", s.ID, s.Rule, s.Anchor, s.Open))
	}
	slices.Sort(series)
	return append(out, slices.Compact(series)...)
}

// rejected reports whether err is a command's ordinary refusal (the command changed nothing).
func rejected(err error) bool {
	return errors.Is(err, core.ErrPrecondition) || errors.Is(err, core.ErrNotFound) ||
		errors.Is(err, core.ErrConflict) || errors.Is(err, core.ErrInvalid)
}

// pick returns a random element of xs, or the zero value when xs is empty.
func pick[T any](rng *rand.Rand, xs []T) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	return xs[rng.IntN(len(xs))], true
}

// filter returns the tasks of st for which keep holds, in list order.
func (st state) filter(keep func(domain.Task) bool) []domain.Task {
	var out []domain.Task
	for _, x := range st.order {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// slot returns a random (after, before) pair of adjacent siblings among sibs (excluding id).
func (h *History) slot(sibs []domain.Task, id domain.ID) (after, before domain.ID) {
	var others []domain.ID
	for _, s := range sibs {
		if s.ID != id {
			others = append(others, s.ID)
		}
	}
	k := h.Rng.IntN(len(others) + 1)
	if k > 0 {
		after = others[k-1]
	}
	if k < len(others) {
		before = others[k]
	}
	return after, before
}

// Step runs one random local command on a random replica and checks what it wrote.
func (h *History) Step() {
	h.T.Helper()
	i := h.Rng.IntN(len(h.Replicas))
	r := h.Replicas[i]
	r.Clock.Set(r.Clock.Now().Add(time.Duration(1+h.Rng.IntN(3000)) * time.Millisecond))
	if h.Rng.IntN(20) == 0 && h.completeSame() {
		return
	}
	st := h.snapshot(i)
	desc, err := h.command(i, st)
	h.done(i, desc, err)
}

// done records a command's outcome and checks it: a refused command wrote nothing; an accepted
// one's parent and link writes are effective, and the state is valid.
func (h *History) done(i int, desc string, err error) {
	h.T.Helper()
	switch {
	case err == nil:
		h.Logf("replica %d: %s", i, desc)
	case rejected(err):
		h.Logf("replica %d: %s: refused (%v)", i, desc, err)
	default:
		h.Fatalf("replica %d: %s: %v", i, desc, err)
	}
	ws := Outbox(h.T, h.Replicas[i].Store())
	var mine []core.GroupWrite
	for _, w := range ws {
		if w.Seq > h.seen[i] {
			mine = append(mine, w)
			h.seen[i] = max(h.seen[i], w.Seq)
		}
		if w.Version != domain.GroupSchemaV1 {
			h.Fatalf("replica %d: %s: a local write of schema version %d", i, desc, w.Version)
		}
	}
	if err != nil && len(mine) > 0 {
		h.Fatalf("replica %d: %s: refused, but wrote %s", i, desc, DescribeWrites(mine))
	}
	st := h.snapshot(i)
	h.valid(fmt.Sprintf("replica %d after %s", i, desc), st)
	h.effective(i, desc, st, mine)
}

// effective fails the history unless every parent and link write in ws is effective in st (for
// tasks that are live there).
func (h *History) effective(i int, desc string, st state, ws []core.GroupWrite) {
	h.T.Helper()
	for _, w := range ws {
		switch {
		case w.Entity == domain.EntityTask && w.Group == domain.GroupPosition:
			x, live := st.tasks[domain.ID(w.ID)]
			if !live {
				continue
			}
			if parent := GroupValue(h.T, w)["parent"]; parent != string(x.ParentID) {
				h.Fatalf("replica %d after %s: %s was written with parent %v but shows parent %q", i, desc, w.ID, parent, x.ParentID)
			}
		case w.Entity == domain.EntityLink && w.Group == domain.GroupLink:
			lo, hi, ok := strings.Cut(w.ID, "/")
			_, liveLo := st.tasks[domain.ID(lo)]
			_, liveHi := st.tasks[domain.ID(hi)]
			if !ok || !liveLo || !liveHi {
				continue
			}
			v := GroupValue(h.T, w)
			var role domain.LinkRole
			found := false
			for _, l := range st.rel[domain.ID(lo)].Links {
				if l.Other == domain.ID(hi) {
					role, found = l.Role, true
				}
			}
			if v["present"] != true {
				if found {
					h.Fatalf("replica %d after %s: link %s was written absent but shows (role %d)", i, desc, w.ID, role)
				}
				continue
			}
			want := map[[2]bool]domain.LinkRole{
				{true, true}: domain.RoleBlocks, {true, false}: domain.RoleBlockedBy,
				{false, true}: domain.RoleNeededBy, {false, false}: domain.RoleDependsOn,
			}[[2]bool{v["kind"] == "blocks", v["prereq"] == lo}]
			if !found || role != want {
				h.Fatalf("replica %d after %s: link %s was written %s but shows role %d on %s (found %v), want %d", i, desc, w.ID, w.Value, role, lo, found, want)
			}
		}
	}
}

// command runs one random local command on replica i, whose state is st.
func (h *History) command(i int, st state) (string, error) {
	ctx := context.Background()
	p := h.Replicas[i].Planner()
	cl := core.ClientID(fmt.Sprintf("client-%d", h.Rng.IntN(2)))
	rng := h.Rng
	day := today().AddDays(rng.IntN(4) - 1)
	target, _ := pick(rng, st.order)
	top := st.filter(func(x domain.Task) bool { return x.ParentID == "" })
	if target.ID == "" {
		return h.add(ctx, p, cl, day)
	}
	switch op := rng.IntN(22); op {
	case 0, 1, 2:
		return h.add(ctx, p, cl, day)
	case 3:
		parent, ok := pick(rng, st.filter(func(x domain.Task) bool { return x.ParentID == "" && !x.Done() }))
		if !ok {
			return h.add(ctx, p, cl, day)
		}
		h.ids++
		id := h.newID()
		_, err := p.AddTask(ctx, core.AddTask{Client: cl, ID: id, Title: fmt.Sprintf("Sub %d", h.ids), Day: parent.Day, Parent: parent.ID})
		return fmt.Sprintf("add subtask %s under %s", id, parent.ID), err
	case 4, 5:
		title := fmt.Sprintf("Renamed %d", rng.IntN(1000))
		_, err := p.UpdateTask(ctx, core.UpdateTask{Client: cl, ID: target.ID, Title: &title})
		return fmt.Sprintf("rename %s to %q", target.ID, title), err
	case 6:
		notes := fmt.Sprintf("Notes %d", rng.IntN(1000))
		_, err := p.UpdateTask(ctx, core.UpdateTask{Client: cl, ID: target.ID, Notes: &notes})
		return fmt.Sprintf("notes of %s", target.ID), err
	case 7:
		pr := domain.Priority(rng.IntN(int(domain.PriorityHigh) + 1)) //nolint:gosec // 0..PriorityHigh fits an int8
		_, err := p.SetPriority(ctx, core.SetPriority{Client: cl, ID: target.ID, Priority: pr})
		return fmt.Sprintf("priority of %s to %d", target.ID, pr), err
	case 8:
		x, _ := pick(rng, top)
		after, before := h.slot(st.filter(func(s domain.Task) bool { return s.ParentID == "" && s.Day == day }), x.ID)
		_, err := p.MoveTask(ctx, core.MoveTask{Client: cl, ID: x.ID, Day: day, After: after, Before: before})
		return fmt.Sprintf("move %s to %s after %q before %q", x.ID, day, after, before), err
	case 9:
		after, before := h.slot(st.filter(func(s domain.Task) bool { return s.ParentID == target.ParentID && s.Day == target.Day }), target.ID)
		_, err := p.MoveTask(ctx, core.MoveTask{Client: cl, ID: target.ID, After: after, Before: before})
		return fmt.Sprintf("reorder %s after %q before %q", target.ID, after, before), err
	case 10, 11:
		x, _ := pick(rng, top)
		parent, _ := pick(rng, top)
		_, err := p.NestTask(ctx, core.NestTask{Client: cl, ID: x.ID, Parent: parent.ID})
		return fmt.Sprintf("nest %s under %s", x.ID, parent.ID), err
	case 12:
		sub, ok := pick(rng, st.filter(func(x domain.Task) bool { return x.ParentID != "" }))
		if !ok {
			sub = target
		}
		_, err := p.UnnestTask(ctx, core.UnnestTask{Client: cl, ID: sub.ID})
		return fmt.Sprintf("unnest %s", sub.ID), err
	case 13, 14:
		prereq, _ := pick(rng, st.order)
		kind := domain.LinkBlocks
		if rng.IntN(4) == 0 {
			kind = domain.LinkDependsOn
		}
		_, err := p.LinkTasks(ctx, core.LinkTasks{Client: cl, Dependent: target.ID, Prereq: prereq.ID, Kind: kind})
		return fmt.Sprintf("link %s to prereq %s (kind %d)", target.ID, prereq.ID, kind), err
	case 15:
		other, ok := pick(rng, st.rel[target.ID].Links)
		if !ok {
			return h.add(ctx, p, cl, day)
		}
		_, err := p.UnlinkTasks(ctx, core.UnlinkTasks{Client: cl, A: target.ID, B: other.Other})
		return fmt.Sprintf("unlink %s and %s", target.ID, other.Other), err
	case 16:
		if target.Done() {
			_, err := p.UncompleteTask(ctx, core.UncompleteTask{Client: cl, ID: target.ID})
			return fmt.Sprintf("reopen %s", target.ID), err
		}
		_, err := p.CompleteTask(ctx, core.CompleteTask{Client: cl, ID: target.ID})
		return fmt.Sprintf("complete %s", target.ID), err
	case 17:
		_, err := p.DeleteTask(ctx, core.DeleteTask{Client: cl, ID: target.ID})
		return fmt.Sprintf("delete %s", target.ID), err
	case 18:
		if rng.IntN(3) == 0 {
			_, err := p.Redo(ctx, cl)
			return fmt.Sprintf("redo by %s", cl), err
		}
		_, err := p.Undo(ctx, cl)
		return fmt.Sprintf("undo by %s", cl), err
	case 19:
		if rng.IntN(3) == 0 {
			_, err := p.ClearReminder(ctx, core.ClearReminder{Client: cl, ID: target.ID})
			return fmt.Sprintf("clear the reminder of %s", target.ID), err
		}
		at := Now.Add(10*24*time.Hour + time.Duration(rng.IntN(1000))*time.Minute)
		_, err := p.SetReminder(ctx, core.SetReminder{Client: cl, ID: target.ID, At: at})
		return fmt.Sprintf("remind %s at %s", target.ID, at.Format(time.RFC3339)), err
	case 20:
		x, _ := pick(rng, top)
		if x.SeriesID != "" && rng.IntN(2) == 0 {
			_, err := p.StopRecurrence(ctx, core.StopRecurrence{Client: cl, ID: x.ID})
			return fmt.Sprintf("stop the series of %s", x.ID), err
		}
		_, err := p.SetRecurrence(ctx, core.SetRecurrence{Client: cl, ID: x.ID, Rule: domain.Rule{Cadence: domain.CadenceDaily}})
		return fmt.Sprintf("repeat %s daily", x.ID), err
	default:
		_, err := p.SetCollapsed(ctx, core.SetCollapsed{Client: cl, ID: target.ID, Collapsed: !target.Collapsed})
		return fmt.Sprintf("collapse %s = %v", target.ID, !target.Collapsed), err
	}
}

// add creates a top-level task on day.
func (h *History) add(ctx context.Context, p core.Planner, cl core.ClientID, day domain.Day) (string, error) {
	h.ids++
	id := h.newID()
	_, err := p.AddTask(ctx, core.AddTask{Client: cl, ID: id, Title: fmt.Sprintf("Task %d", h.ids), Day: day})
	return fmt.Sprintf("add %s on %s", id, day), err
}

// completeSame completes the same open occurrence on two replicas that both hold it open, and
// reports whether it found one.
func (h *History) completeSame() bool {
	h.T.Helper()
	order := h.Rng.Perm(len(h.Replicas))
	for _, a := range order {
		sa := h.snapshot(a)
		for _, b := range order {
			if a == b {
				continue
			}
			sb := h.snapshot(b)
			for _, s := range sa.series {
				xa, okA := sa.tasks[s.Open]
				xb, okB := sb.tasks[s.Open]
				if !okA || !okB || xa.Done() || xb.Done() {
					continue
				}
				for _, i := range []int{a, b} {
					_, err := h.Replicas[i].Planner().CompleteTask(context.Background(), core.CompleteTask{Client: "client-0", ID: s.Open})
					h.done(i, fmt.Sprintf("complete the occurrence %s of series %s (on two replicas)", s.Open, s.ID), err)
				}
				return true
			}
		}
	}
	return false
}

// Converged fails the history unless every replica has the first one's registers and effective
// state (which covers the same occurrence completed on two replicas: one task, one creation time).
func (h *History) Converged() {
	h.T.Helper()
	regs0 := Registers(h.T, h.Replicas[0].Stack)
	lines0 := h.snapshot(0).lines()
	for i := 1; i < len(h.Replicas); i++ {
		if regs := Registers(h.T, h.Replicas[i].Stack); !reflect.DeepEqual(regs, regs0) {
			h.Fatalf("replica %d's registers differ from replica 0's:\n%s\nvs\n%s", i, DescribeWrites(regs), DescribeWrites(regs0))
		}
		if lines := h.snapshot(i).lines(); !slices.Equal(lines, lines0) {
			h.Fatalf("replica %d's effective state differs from replica 0's:\n%s\nvs\n%s", i, strings.Join(lines, "\n"), strings.Join(lines0, "\n"))
		}
	}
}
