package components

import (
	"github.com/a-h/templ"
	"math"
	"strings"
	"testing"
)

func TestAnalysisControls(t *testing.T) {
	grid := renderC(t, DataGrid(DataGridOpts{Columns: []Column{{Key: "<key>"}, {Key: "x"}, {Key: "y"}}, Rows: []GridRow{{Label: "<script>", Cells: []GridCell{{Editable: true, Override: true}, {Href: "javascript:alert(1)"}}}}}))
	for _, part := range []string{"&lt;script&gt;", "data-oui-missing", "data-oui-override", "role=\"alert\"", "scope=\"row\"", "data-oui-raw"} {
		want(t, grid, part)
	}
	if strings.Contains(grid, "javascript:") {
		t.Fatal(grid)
	}
	for _, values := range [][]float64{{1}, {-2, -2}, {-math.MaxFloat64, math.MaxFloat64}} {
		var o FinancialChartOpts
		for _, v := range values {
			o.Samples = append(o.Samples, ChartSample{Value: v})
		}
		chart := renderC(t, FinancialChart(o))
		want(t, chart, `type="range"`)
		if strings.Contains(chart, "NaN") || strings.Contains(chart, "Inf") {
			t.Fatal(chart)
		}
	}
	want(t, renderC(t, FinancialChart(FinancialChartOpts{Samples: []ChartSample{{Value: math.NaN()}}})), "No plottable data")
	graph := renderC(t, DependencyGraph(DependencyGraphOpts{Nodes: []GraphNode{{"x", "A"}, {"y", "B"}}, Edges: []GraphEdge{{"x", "y", ""}, {"y", "x", ""}, {"z", "y", ""}}}))
	want(t, graph, "unresolved")
	want(t, graph, `data-oui-node="x"`)
	for _, state := range []string{"pending", "stale", "unknown", "ready"} {
		o := ProposalReviewOpts{State: state, Revision: "1", Actions: templ.Raw("ACCEPT"), Recovery: templ.Raw("EDIT")}
		out := renderC(t, ProposalReview(o))
		want(t, out, "EDIT")
		if strings.Contains(out, "ACCEPT") != (state == "ready") {
			t.Fatal(out)
		}
		o.Revision = ""
		if strings.Contains(renderC(t, ProposalReview(o)), "ACCEPT") {
			t.Fatal("unversioned review unlocked")
		}
	}
}
