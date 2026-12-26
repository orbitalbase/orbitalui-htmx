# Adopting the shared theme

Orbital UI ships a finished look for every class its components emit
(`assets/tokens.css` + `assets/theme.css`; `TestThemeStylesEveryEmittedClass`
keeps it that way). An application looks better when it *stops* overriding
that theme, not when it adds more rules on top of it.

## What belongs where

| Belongs in **orbitalui-htmx** | Belongs in **the application** |
|---|---|
| How a component looks and behaves: buttons, fields, tables, pager, badges, cards, dialogs, drawer, picker, disclosures, empty and loading states | Brand identity, set **only through tokens**: `--oui-brand-*`, `--oui-gray-*`, `--oui-font-sans/-display/-mono`, `--oui-heading-weight/-tracking`, radius, density |
| Layout primitives every page shares: `PageFrame`, `FormGrid`, `FormActions`, `Card`, `SettingsSection`, `ActionList` | Page composition: which content leads a page, grouping, copy, empty-state wording, which width a page uses |
| Responsive and touch-target behaviour of components | The outer shell (sidebar, topbar), routes, domain-specific widgets |

Rule of thumb: if both apps would want the change, make it here. If only one
app wants it, it is identity (a token) or composition (a page).

## Rules for application CSS

1. **Override tokens, not selectors.** Re-point `--oui-*` in one `:root`
   block. Do not write `.ui-card { … }`, `.ui-page-header__title { … }` and
   similar. If a token is missing for what you need, add the token here.
2. **No component restyles inside page scopes.** `.records-settings-card
   .ui-settings-section { padding: … }` is a sign the shared component is
   missing an option; add the option here instead.
3. **Use the component, not a copy of its markup.** Raw `<details>`,
   hand-built tables, pagers, dialogs and form grids drift from the system.
4. **Load order.** Import `tokens.css`, `controls.css`, `theme.css` first,
   then the app's token overrides, then page CSS. Ledger's
   `@import … layer(components)` pattern is a good model: shared rules sit in
   a layer, so an app rule always wins without specificity fights.

## Developing against a local checkout

Ledger and Cosec vendor a snapshot under `third_party/orbitalui-htmx`. To
exercise a local revision, refresh the snapshot in a disposable copy of the
application with `scripts/sync-orbitalui.sh`. The script reads a committed
revision and reapplies Cosec's overlay when run there.

```sh
scripts/sync-orbitalui.sh /path/to/orbitalui-htmx <tag-or-commit>
```

Run the app's UI tests and rebuild its CSS from that snapshot. Ledger uses
`scripts/ui-css.sh`. Cosec uses `scripts/tailwind.sh`, which resolves its
snapshot with `GOWORK=off`. When adopting a published version, refresh the
snapshot by tag and update the module requirement in `go.mod`. Follow the
[v1.14.0 upgrade notes](../releases/v1.14.0.md) for the templ version and
regeneration steps.

Historical adoption checklists are available for [Cosec](cosec-agent.md) and
[Ledger](ledger-agent.md).
