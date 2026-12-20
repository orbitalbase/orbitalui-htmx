# Analysis v1

Load tokens.css, theme.css, analysis.css and deferred analysis.js from the same assets.Files revision. Run `go run ./internal/gallery -out /tmp/oui-gallery` and open default/analysis.html or dark/analysis.html. This standalone Go example renders all four controls.

```go
package main

import (
 "context"
 "os"
 "github.com/a-h/templ"
 c "github.com/orbitalbase/orbitalui-htmx/components"
)

func main() {
 if err:=analysisExamples().Render(context.Background(),os.Stdout);err!=nil{panic(err)}
}
func analysisExamples() templ.Component {
	threshold := 1000.0
	return templ.Join(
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
```

## Worksheet

DataGrid accepts ordered Column keys and labels. A GridCell may also provide Href for a read-only link. Missing trailing cells render as gaps. Give every grid a distinct ID and stable, unique row and column keys.

For client markup use data-oui-grid="1" on the scroller, data-oui-row on each logical row, data-oui-cell on each input, link or focusable span, data-oui-raw on editable text inputs, optional data-oui-display for formatted text, data-oui-missing on gaps, data-oui-override on manual cells and a role="alert" data-oui-grid-error region. Exclude subtotals from logical rows.

Focus reveals raw text and emits oui:grid-focus with {row,column}. Clean arrows navigate. Left/right retain the caret during editing. Enter moves down and Shift+Enter up. Tab wraps, then exits. Escape discards. Delete requests restoration on a clean input. Blur commits. Pasting accepts LF or CRLF and tabs up to 5000 cells and 100000 UTF-16 units. Empty values request restoration. Validate every entry synchronously before accepting any part of the batch.

```js
const grid = document.getElementById("budget");
const ui = window.OrbitalAnalysis;
const history = ui.history(50);
let draft = {};
grid.addEventListener("oui:grid-change", event => {
  const {changes} = event.detail;
  if (changes.some(c => c.row !== "sales" || !["jan","feb"].includes(c.column)
      || (c.value !== "" && !/^\d+$/.test(c.value)))) {
    event.detail.error = "Enter whole sales amounts";
    event.preventDefault();
    return;
  }
  history.push(draft);
  draft = {...draft};
  for (const {column,value} of changes) draft[column] = value;
  // Request host evaluation. Save separately after server validation.
});
function redraw(newTable) {
  const snapshot = ui.capture(grid);
  grid.querySelector("table").replaceWith(newTable);
  ui.restore(grid, snapshot);
}
```

Use immutable snapshots with draft = history.undo(draft) and history.redo(draft). The default capacity is 50, maximum 1000. The host redraw supplies confirmed display values and manual flags. Keep a requestState(statusElement) instance for each editor with a dedicated role="status" element. Call dirty() on changes and retain the token from begin() on save. Only consume a response when finish(token, "saved"), finish(token, "failed") or finish(token, "stale") returns true. New edits invalidate outstanding tokens.

## Charts, graphs and reviews

FinancialChart takes optional Baseline and Threshold pointers, ForecastKey and zero-based Selected. Nonfinite samples show a fallback. Under data-oui-chart="1", pointer movement or tapping data-oui-plot and keyboard range input select a data-oui-point key with data-oui-label and data-oui-value. The data-oui-readout mirrors selection. Listen for oui:chart-select and oui:chart-activate with {index,key}. Enter on the range or the data-oui-trace button activates. OrbitalAnalysis.select(root,index,false) updates without emitting.

DependencyGraph takes optional Active. Inside data-oui-graph="1", data-oui-node buttons emit oui:graph-select with {id}. Directed relationships use data-oui-from and data-oui-to. Cyclic remainders share a level. The list preserves all edges.

ProposalReview exposes data-oui-review="1", data-oui-state and data-oui-revision. Only State "ready" with a nonblank Revision renders Actions. "stale" and the default "pending" keep Recovery available. Supply explicit type="button" controls. Invalidate and replace the review when its inputs change, check request tokens before rendering, and verify revision, permissions and all changes again on the server.
