// Optional workspace runtime. All hooks survive HTMX swaps.
(function () {
    "use strict";
    const desktop = matchMedia("(min-width: 900px)");
    function toggle(button) {
        if (!desktop.matches) return;
        const panel = document.getElementById(button.getAttribute("aria-controls"));
        if (!panel || !panel.matches(".ui-shell__sidebar")) return;
        if (panel.contains(document.activeElement)) button.focus();
        const collapsed = panel.toggleAttribute("data-oui-collapsed");
        button.setAttribute("aria-expanded", String(!collapsed));
    }
    document.addEventListener("click", function (event) {
        const toggleButton = event.target.closest("[data-oui-collapse]");
        if (toggleButton) toggle(toggleButton);
    });
    document.addEventListener("keydown", function (event) {
        if (event.key !== "[" || event.repeat || event.defaultPrevented || event.isComposing ||
            event.metaKey || event.ctrlKey || event.altKey || !desktop.matches ||
            event.target.closest("input,select,textarea,[contenteditable],[role=textbox]") ||
            document.querySelector("dialog[open]")) return;
        const button = document.querySelector("[data-oui-collapse]");
        if (button) { event.preventDefault(); toggle(button); }
    });
    // A stable key survives an outer swap. For reorderable lists, supply
    // explicit data-oui-value keys on items. Never interpolate financial values.
    const reduce = matchMedia("(prefers-reduced-motion: reduce)");
    let previous = new Map();
    function inspect() {
        const current = new Map();
        document.querySelectorAll("[data-oui-watch]").forEach(function (region) {
            region.querySelectorAll("[data-oui-value], .kpi-tile__value").forEach(function (node, i) {
                const key = JSON.stringify([region.dataset.ouiWatch, node.dataset.ouiValue || i]);
                const text = node.textContent.trim();
                current.set(key, text);
                if (!reduce.matches && previous.has(key) && previous.get(key) !== text && !node.classList.contains("ui-value-changed")) {
                    node.classList.add("ui-value-changed");
                    node.addEventListener("animationend", function () { node.classList.remove("ui-value-changed"); }, {once: true});
                }
            });
        });
        previous = current;
    }
    inspect();
    document.addEventListener("htmx:after:swap", inspect);
    document.addEventListener("oui:refresh-values", inspect);
})();
