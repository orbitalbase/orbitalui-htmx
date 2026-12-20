# Workspace controls

Load tokens, base, theme, shell, motion and workspace CSS. Load theme.js synchronously before the styles, then shell.js and workspace.js once with defer. Put `data-oui-workspace` on the application wrapper. Workspace helpers only apply to their marked elements. No external packages or network requests are needed.

```go
@components.WorkspaceControls(components.WorkspaceControlsOpts{
    SidebarID:"app-sidebar", PaletteID:"quick", StorageKey:"my-theme",
})
@components.CommandPalette(components.CommandPaletteOpts{
    ID:"quick", Groups: []components.PaletteGroup{
        {Label:"Actions",Items:[]components.PaletteItem{{Label:"Add row",Command:"add-row"}}},
    },
})
```

Render the controls in the topbar and the palette outside the swapped region. Omit SidebarID without an AppShell. Match the theme key to theme.js. The desktop sidebar button also responds to `[` outside editors and dialogs. The existing mobile drawer remains independent.

Each opening dispatches `oui:palette-open`. Push current local groups into `event.detail.groups` synchronously. Local items with a Command dispatch `oui:command` after dismissing the palette. Handle a fixed list of command IDs. Remote results retain their link and form behavior and cannot supply commands. An existing cancelable `oui:palette-submit` still runs first.

```js
document.addEventListener('oui:command', event => {
  if (event.detail.command === 'add-row') document.querySelector('#add-row').click()
})
```

Wrap KPITiles in a region marked `data-oui-watch="summary"` for confirmed value changes. For reorderable or custom values give each node a stable `data-oui-value` key within its region. The optional runtime compares visible text after HTMX 4 swaps or a host-dispatched `oui:refresh-values` event. It never animates through invented intermediate amounts. Load the motion stylesheet for shimmer and use `@components.TableSkeleton("Loading forecasts", 10)` while the first table loads. Replace the entire placeholder on success or failure. Respect reduced-motion preferences and keep previous results during background work.
