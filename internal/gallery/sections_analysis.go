package main

import (
	"github.com/a-h/templ"
	c "github.com/orbitalbase/orbitalui-htmx/components"
)

func init() {
	register(section{ID: "analysis", Title: "Analysis", Note: "Use arrow keys to explore cells. Changes are local. Trace and review buttons are host action examples.", Body: analysisExamples()})
}
func analysisExamples() templ.Component {
	threshold := 1000.0
	return seq(
		c.DataGrid(c.DataGridOpts{ID: "budget", Label: "Cash plan",
			Columns: []c.Column{{Key: "jan", Label: "January"}, {Key: "feb", Label: "February"}},
			Rows: []c.GridRow{
				{Key: "sales", Label: "Sales", Cells: []c.GridCell{
					{Display: "$1,200", Raw: "1200", Editable: true, Override: true}, {Display: "$820", Raw: "820", Editable: true}}},
				{Key: "fees", Label: "Fees", Cells: []c.GridCell{{Display: "$35"}, {Missing: true}}},
			}}),
		c.FinancialChart(c.FinancialChartOpts{ID: "cash", Title: "Cash balance", Threshold: &threshold, ForecastKey: "feb",
			Samples: []c.ChartSample{
				{Key: "jan", Label: "January", Display: "$1,200", Value: 1200},
				{Key: "feb", Label: "February", Display: "$820", Value: 820},
				{Key: "mar", Label: "March", Display: "$1,080", Value: 1080},
			}}),
		c.DependencyGraph(c.DependencyGraphOpts{ID: "drivers", Label: "Cash drivers", Active: "sales",
			Nodes: []c.GraphNode{{ID: "sales", Label: "Sales"}, {ID: "receipts", Label: "Receipts"}, {ID: "balance", Label: "Cash balance"}},
			Edges: []c.GraphEdge{{From: "sales", To: "receipts", Label: "30 days"}, {From: "receipts", To: "balance", Label: "inflow"}}}),
		c.ProposalReview(c.ProposalReviewOpts{ID: "proposal", Title: "Revise sales", Revision: "7", State: "ready",
			Rows:    []c.ProposalRow{{Label: "February", Before: "$820", After: "$920"}},
			Sources: []string{"Order 31 · $100"}, Warnings: []string{"Collection date unconfirmed"},
			Actions:  c.Button(c.ButtonVariantPrimary, "", c.ButtonOpts{Type: "button", Label: "Accept draft"}),
			Recovery: c.Button(c.ButtonVariantSecondary, "", c.ButtonOpts{Type: "button", Label: "Edit"}),
		}),
	)
}
