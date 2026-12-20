package components

import (
	"context"
	"github.com/orbitalbase/orbitalui-htmx/assets"
	"io/fs"
	"strings"
	"testing"
)

func TestWorkspaceControlsAndCommands(t *testing.T) {
	var s strings.Builder
	ctx := context.Background()
	if err := WorkspaceControls(WorkspaceControlsOpts{SidebarID: "my-nav", PaletteID: "quick", StorageKey: "my-theme"}).Render(ctx, &s); err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{`aria-controls="my-nav"`, `data-palette-open="quick"`, `data-storage-key="my-theme"`} {
		if !strings.Contains(s.String(), marker) {
			t.Errorf("missing %q", marker)
		}
	}
	s.Reset()
	if err := TableSkeleton("Updating", 999).Render(ctx, &s); err != nil || strings.Count(s.String(), "ui-table-skeleton__line") != 32 {
		t.Fatal("skeleton must be bounded", err)
	}
	raw := paletteGroupsJSON(CommandPaletteOpts{Groups: []PaletteGroup{{Label: "Actions", Items: []PaletteItem{{Label: "Create", Command: "create"}}}}})
	if !strings.Contains(raw, `"command":"create"`) {
		t.Fatal(raw)
	}
	for _, name := range []string{"workspace.css", "workspace.js"} {
		if _, err := fs.Stat(assets.Files, name); err != nil {
			t.Fatal(err)
		}
	}
}
