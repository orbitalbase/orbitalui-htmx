package components

import (
	"github.com/a-h/templ"
	"math"
	"strconv"
	"strings"
)

type DataGridOpts struct {
	ID, Label string
	Columns   []Column
	Rows      []GridRow
}
type GridRow struct {
	Key, Label string
	Cells      []GridCell
}
type GridCell struct {
	Display, Raw, Href          string
	Editable, Override, Missing bool
}

type FinancialChartOpts struct {
	ID, Title           string
	Samples             []ChartSample
	Baseline, Threshold *float64
	ForecastKey         string
	Selected            int
}
type ChartSample struct {
	Key, Label, Display string
	Value               float64
}
type chartPoint struct {
	ChartSample
	X, Y string
}
type chartLayout struct {
	Points                              []chartPoint
	Path, Baseline, Threshold, Forecast string
	Selected                            int
}

func finiteChartValue(v float64) bool { return !math.IsInf(v, 0) && !math.IsNaN(v) }
func chartNumber(v float64) string    { return strconv.FormatFloat(v, 'f', 2, 64) }
func layoutChart(o FinancialChartOpts) chartLayout {
	var l chartLayout
	if len(o.Samples) == 0 {
		return l
	}
	lo, hi := o.Samples[0].Value, o.Samples[0].Value
	for _, s := range o.Samples {
		if !finiteChartValue(s.Value) {
			return l
		}
		lo, hi = min(lo, s.Value), max(hi, s.Value)
	}
	for _, v := range []*float64{o.Baseline, o.Threshold} {
		if v != nil && finiteChartValue(*v) {
			lo, hi = min(lo, *v), max(hi, *v)
		}
	}
	// Normalise before subtraction to avoid overflow at opposite extremes.
	scale := max(math.Abs(lo), math.Abs(hi))
	y := func(v *float64) string {
		if v == nil || !finiteChartValue(*v) {
			return ""
		}
		if lo == hi {
			return "100"
		}
		return chartNumber(184 - 168*((*v/scale-lo/scale)/(hi/scale-lo/scale)))
	}
	l.Baseline, l.Threshold = y(o.Baseline), y(o.Threshold)
	l.Selected = max(0, min(o.Selected, len(o.Samples)-1))
	var path []string
	for i, s := range o.Samples {
		x := 320.0
		if len(o.Samples) > 1 {
			x = 12 + 616*float64(i)/float64(len(o.Samples)-1)
		}
		p := chartPoint{s, chartNumber(x), y(&s.Value)}
		l.Points = append(l.Points, p)
		path = append(path, p.X+","+p.Y)
		if o.ForecastKey != "" && o.ForecastKey == s.Key {
			l.Forecast = p.X
		}
	}
	l.Path = strings.Join(path, " ")
	return l
}

type DependencyGraphOpts struct {
	ID, Label, Active string
	Nodes             []GraphNode
	Edges             []GraphEdge
}
type GraphNode struct{ ID, Label string }
type GraphEdge struct{ From, To, Label string }

func (o DependencyGraphOpts) nodeLabel(id string) string {
	for _, n := range o.Nodes {
		if n.ID == id {
			return n.Label
		}
	}
	return id + " (unresolved)"
}

// Topological layers in host order. Keep cyclic remainders visible together.
func graphLevels(o DependencyGraphOpts) [][]GraphNode {
	degree := map[string]int{}
	next := map[string][]string{}
	for _, n := range o.Nodes {
		degree[n.ID] = 0
	}
	for _, e := range o.Edges {
		_, a := degree[e.From]
		_, b := degree[e.To]
		if a && b {
			degree[e.To]++
			next[e.From] = append(next[e.From], e.To)
		}
	}
	var levels [][]GraphNode
	remaining := o.Nodes
	for len(remaining) > 0 {
		var level, rest []GraphNode
		for _, n := range remaining {
			if degree[n.ID] == 0 {
				level = append(level, n)
			} else {
				rest = append(rest, n)
			}
		}
		if len(level) == 0 {
			return append(levels, remaining)
		}
		levels = append(levels, level)
		for _, n := range level {
			for _, id := range next[n.ID] {
				degree[id]--
			}
		}
		remaining = rest
	}
	return levels
}

type ProposalReviewOpts struct {
	ID, Title, Revision, State string
	Rows                       []ProposalRow
	Sources, Warnings          []string
	Actions, Recovery          templ.Component
}
type ProposalRow struct{ Label, Before, After string }

func (o ProposalReviewOpts) state() string {
	if o.State == "stale" || o.State == "ready" && strings.TrimSpace(o.Revision) != "" {
		return o.State
	}
	return "pending"
}
