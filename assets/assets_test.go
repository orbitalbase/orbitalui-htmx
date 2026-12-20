package assets

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// The runtime and every stylesheet ship in Files, so a host serving the
// embedded assets gets the whole contract.
func TestFilesShipRuntimeAndStyles(t *testing.T) {
	for _, name := range []string{"analysis.css", "analysis.js", "live.js", "workspace.js", "workspace.css", "tokens.css", "base.css", "motion.css", "theme.css", "controls.css", "inspector.css", "inspector.js", "menu.js", "orbital-ui.js", "shell.js", "shell.css", "theme.js", "agent-chat.css", "agent-chat.js"} {
		if _, err := fs.Stat(Files, name); err != nil {
			t.Errorf("%s is not embedded: %v", name, err)
		}
	}
}

// The runtime implements every helper the component markup calls, and stays
// inert when a host already provides its own LedgerUI runtime.
func TestRuntimeCoversMarkupContract(t *testing.T) {
	raw, err := fs.ReadFile(Files, "orbital-ui.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(raw)
	for _, needle := range []string{
		"UI.dialog = function", "UI.closeDialog = function", "UI.openDialog = function",
		"UI.drawer = function", "UI.closeDrawer = function", "UI.openDrawer = function",
		"UI.picker = function", "window.LedgerUI = UI",
		`"[data-open-dialog]"`, `"[data-close-dialog]"`, `"[data-open-drawer]"`, `"[data-close-drawer]"`, `"[data-drawer-fullscreen]"`,
		`"closeDialog"`, `"drawerClose"`,
		`typeof existing.openDialog === "function"`,
		// CSP-safe markup: factories registered with Alpine, config from data-oui-picker.
		`A.data("ouiDialog"`, `A.data("ouiDrawer"`, `A.data("ouiPicker"`, `"alpine:init"`, `data-oui-picker`,
	} {
		if !strings.Contains(js, needle) {
			t.Errorf("orbital-ui.js is missing %s", needle)
		}
	}
}

// The runtime stays out of a host's way (no click delegation of its own) yet
// still registers the Alpine adapters, and the markup directives it serves are
// bare references only, which is all Alpine's CSP build evaluates.
func TestRuntimeAdaptsToHostRuntime(t *testing.T) {
	raw, err := fs.ReadFile(Files, "orbital-ui.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(raw)
	hosted := strings.Index(js, "registerAlpine(existing);")
	delegation := strings.Index(js, `document.addEventListener("click"`)
	if hosted < 0 || delegation < 0 || hosted > delegation {
		t.Fatal("the host-runtime path must register the adapters and return before the click delegation is installed")
	}
	for _, needle := range []string{"after any host", "alpinejs-csp", "data-oui-picker"} {
		if !strings.Contains(js, needle) {
			t.Errorf("the load-order documentation in orbital-ui.js is missing %q", needle)
		}
	}
}

// The shell runtime ships as its own file and the component runtime carries
// none of it, so a host can take orbital-ui.js without the shell.
func TestShellRuntimeIsSeparate(t *testing.T) {
	raw, err := fs.ReadFile(Files, "shell.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "window.OrbitalShell =") {
		t.Error("shell.js does not define window.OrbitalShell")
	}
	raw, err = fs.ReadFile(Files, "orbital-ui.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{"OrbitalShell", "data-toast-stack", "data-oui-palette"} {
		if strings.Contains(string(raw), needle) {
			t.Errorf("orbital-ui.js still references %s", needle)
		}
	}
}

// agent-chat.css is built only from shared tokens: every custom property it
// reads is defined in tokens.css, and it names no colour of its own.
func TestAgentChatCSSUsesSharedTokens(t *testing.T) {
	css, err := fs.ReadFile(Files, "agent-chat.css")
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := fs.ReadFile(Files, "tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`var\((--[a-z0-9-]+)`).FindAllStringSubmatch(string(css), -1) {
		if !strings.Contains(string(tokens), "\n  "+m[1]+":") && !strings.Contains(string(tokens), "\n    "+m[1]+":") {
			t.Errorf("agent-chat.css reads %s, which tokens.css does not define", m[1])
		}
	}
	if m := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(`).FindString(string(css)); m != "" {
		t.Errorf("agent-chat.css hard-codes a colour: %s", m)
	}
}
