package components

// WorkspaceControlsOpts uses the same storage key as the pre-paint theme script.
// Default palette ID and theme name follow TopbarSearch and ThemeSwitch.
type WorkspaceControlsOpts struct {
	SidebarID  string
	PaletteID  string
	StorageKey string
	ThemeName  string
}
