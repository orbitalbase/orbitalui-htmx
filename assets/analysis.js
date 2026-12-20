// OrbitalUI analysis contract v1. All listeners opt in through a versioned root.
(() => {
  if (window.OrbitalAnalysis) return;
  const grid = '[data-oui-grid="1"]', chart = '[data-oui-chart="1"]', graph = '[data-oui-graph="1"]';
  const all = (root, selector, scope) =>
    Array.from(root.querySelectorAll(selector)).filter(el => el.closest(scope) === root);
  const emit = (root, name, detail, cancelable = false) =>
    root.dispatchEvent(new CustomEvent('oui:' + name, { bubbles: true, cancelable, detail }));
  const editable = el => el?.matches('input[data-oui-raw]') && !el.readOnly && !el.disabled;
  const dirty = el => editable(el) && el.value !== el.dataset.ouiRaw;
  const coordinate = el => ({ row: el.closest('[data-oui-row]').dataset.ouiRow, column: el.dataset.ouiCell });
  const active = new WeakMap();
  const rows = root => all(root, '[data-oui-row]', grid).map(row =>
    Array.from(row.querySelectorAll('[data-oui-cell],[data-oui-missing]'))
      .filter(el => el.closest(grid) === root && el.closest('[data-oui-row]') === row));
  const focusable = el => el?.matches('[data-oui-cell]') && !el.disabled;
  function error(root, message) {
    const region = all(root, '[data-oui-grid-error]', grid)[0];
    if (region) region.textContent = message;
  }
  function capture(root) {
    const el = document.activeElement;
    const focused = el?.closest(grid) === root && focusable(el);
    return { left: root.scrollLeft, top: root.scrollTop, focused,
      selected: focused ? coordinate(el) : active.get(root),
      draft: focused && dirty(el) ? el.value : undefined };
  }
  function restore(root, state) {
    if (!state) return;
    if (state.selected) {
      const el = all(root, '[data-oui-cell]', grid).find(cell =>
        coordinate(cell).row === state.selected.row && cell.dataset.ouiCell === state.selected.column);
      if (focusable(el)) {
        active.set(root, state.selected);
        if (state.focused && (document.activeElement === document.body || root.contains(document.activeElement))) {
          el.focus({ preventScroll: true });
          if (editable(el) && state.draft !== undefined) el.value = state.draft;
        }
      }
    }
    root.scrollLeft = state.left;
    root.scrollTop = state.top;
  }
  function change(root, entries) {
    const detail = { changes: entries.map(([el, value]) => ({ ...coordinate(el), value })) };
    error(root, '');
    if (!emit(root, 'grid-change', detail, true)) {
      error(root, detail.error || 'Edit rejected');
      return false;
    }
    // Only update surviving controls. A synchronous host redraw owns its new markup.
    for (const [el, value] of entries) {
      if (!root.contains(el)) continue;
      el.dataset.ouiRaw = el.dataset.ouiDisplay = el.value = value;
    }
    return true;
  }
  function paste(event, root, el) {
    event.preventDefault();
    const text = event.clipboardData?.getData('text/plain');
    if (text == null || text.length > 100000) return error(root, 'Clipboard unavailable or too large');
    const lines = text.replace(/\r\n/g, '\n').replace(/\n$/, '').split('\n');
    const matrix = rows(root), r = matrix.findIndex(row => row.includes(el)), c = matrix[r].indexOf(el);
    const entries = [];
    const width = lines[0].split('\t').length;
    if (width * lines.length > 5000) return error(root, 'Paste exceeds 5000 cells');
    for (const [i, line] of lines.entries()) {
      const fields = line.split('\t');
      if (fields.length !== width || line.includes('\r')) return error(root, 'Paste a rectangular range');
      for (const [j, value] of fields.entries()) {
        const target = matrix[r + i]?.[c + j];
        if (!editable(target) || target.dataset.ouiCell !== matrix[r][c + j]?.dataset.ouiCell)
          return error(root, 'Range includes a locked or missing cell');
        entries.push([target, value]);
      }
    }
    change(root, entries);
  }
  function keydown(event, root, el) {
    const { key, shiftKey } = event;
    if (event.ctrlKey || event.altKey || event.metaKey) return;
    if (key === 'Escape' && editable(el)) {
      event.preventDefault();
      el.value = el.dataset.ouiRaw;
      el.select();
      error(root, '');
      return;
    }
    if (key === 'Delete' && editable(el) && !dirty(el)) {
      event.preventDefault();
      change(root, [[el, '']]);
      return;
    }
    if (!['Tab', 'Enter', 'ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(key)) return;
    if (key === 'Enter' && el.matches('a')) return;
    if (dirty(el) && (key === 'ArrowLeft' || key === 'ArrowRight')) return;
    const matrix = rows(root), r = matrix.findIndex(row => row.includes(el));
    const step = shiftKey ? -1 : 1;
    let target;
    if (key === 'Tab') {
      const cells = matrix.flat().filter(focusable);
      target = cells[cells.indexOf(el) + step];
    } else if (key === 'ArrowLeft' || key === 'ArrowRight') {
      const cells = matrix[r].filter(focusable);
      target = cells[cells.indexOf(el) + (key === 'ArrowLeft' ? -1 : 1)];
    } else {
      const row = matrix[r + (key === 'Enter' ? step : key === 'ArrowUp' ? -1 : 1)];
      target = row?.find(cell => focusable(cell) && cell.dataset.ouiCell === el.dataset.ouiCell);
    }
    if (dirty(el) && !change(root, [[el, el.value]])) return event.preventDefault();
    if (!target && key === 'Tab') return;
    event.preventDefault();
    target?.focus();
  }
  function worksheet(event) {
    const el = event.target.closest?.('[data-oui-cell]');
    const root = el?.closest(grid);
    if (!root || el.closest('[data-oui-row]')?.closest(grid) !== root || event.isComposing || event.keyCode === 229) return;
    switch (event.type) {
      case 'focusin':
        active.set(root, coordinate(el));
        if (editable(el)) {
          el.dataset.ouiDisplay ??= el.value;
          el.value = el.dataset.ouiRaw;
          el.select();
        }
        emit(root, 'grid-focus', coordinate(el));
        break;
      case 'focusout':
        if (editable(el)) {
          if (dirty(el)) change(root, [[el, el.value]]);
          el.value = el.dataset.ouiDisplay;
        }
        break;
      case 'keydown': keydown(event, root, el); break;
      case 'paste': paste(event, root, el); break;
    }
  }
  for (const type of ['focusin','focusout','keydown','paste']) document.addEventListener(type, worksheet);

  function select(root, index, notify = true) {
    const points = all(root, '[data-oui-point]', chart);
    const point = points[index];
    if (!point) return;
    const { ouiLabel, ouiValue, ouiPoint: key } = point.dataset;
    const text = ouiLabel + ' · ' + ouiValue;
    const readout = all(root, '[data-oui-readout]', chart)[0];
    if (readout) readout.textContent = text;
    const range = all(root, 'input[type="range"]', chart)[0];
    if (range) {
      range.value = String(index);
      range.setAttribute('aria-valuetext', text);
    }
    for (const el of points) el.toggleAttribute('data-oui-selected', el === point);
    if (notify) emit(root, 'chart-select', { index, key });
  }
  function chartEvent(event) {
    const root = event.target.closest?.(chart);
    if (!root) return;
    const range = all(root, 'input[type="range"]', chart)[0];
    if (!range) return;
    const index = Number(range.value);
    if (event.type === 'input' && event.target === range) return select(root, index);
    if (event.type === 'click' && event.target.closest('[data-oui-trace]') ||
        event.type === 'keydown' && event.target === range && event.key === 'Enter') {
      event.preventDefault();
      const point = all(root, '[data-oui-point]', chart)[index];
      if (point) emit(root, 'chart-activate', { index, key: point.dataset.ouiPoint });
      return;
    }
    const plot = event.target.closest('[data-oui-plot]');
    if (!plot || !['pointermove','click'].includes(event.type)) return;
    const bounds = plot.getBoundingClientRect();
    if (!bounds.width) return;
    const last = all(root, '[data-oui-point]', chart).length - 1;
    const next = Math.max(0, Math.min(last, Math.round(last * ((event.clientX - bounds.left) / bounds.width * 640 - 12) / 616)));
    if (next !== index) select(root, next);
  }
  for (const type of ['input','keydown','pointermove','click']) document.addEventListener(type, chartEvent);
  document.addEventListener('click', event => {
    const button = event.target.closest?.('[data-oui-node]');
    const root = button?.closest(graph);
    if (!root) return;
    const id = button.dataset.ouiNode;
    const neighbors = new Set();
    for (const edge of all(root, '[data-oui-from][data-oui-to]', graph)) {
      const { ouiFrom: from, ouiTo: to } = edge.dataset;
      if (from === id) neighbors.add(to);
      if (to === id) neighbors.add(from);
      edge.toggleAttribute('data-oui-neighbor', from === id || to === id);
    }
    for (const node of all(root, '[data-oui-node]', graph)) {
      node.setAttribute('aria-pressed', String(node === button));
      node.toggleAttribute('data-oui-neighbor', neighbors.has(node.dataset.ouiNode));
    }
    emit(root, 'graph-select', { id });
  });

  function history(limit = 50) {
    const past = [], future = [];
    const capacity = Number.isInteger(limit) ? Math.max(1, Math.min(limit, 1000)) : 50;
    function move(from, to, current) {
      if (!from.length) return current;
      to.push(current);
      return from.pop();
    }
    return {
      push(before) {
        past.push(before);
        if (past.length > capacity) past.shift();
        future.length = 0;
      },
      undo: current => move(past, future, current),
      redo: current => move(future, past, current)
    };
  }
  function requestState(status) {
    let version = 0;
    function set(value) {
      status.dataset.ouiState = value;
      status.textContent = value;
      return ++version;
    }
    set('idle');
    return {
      dirty: () => set('dirty'),
      begin: () => set('saving'),
      finish(token, state) {
        if (version !== token || status.dataset.ouiState !== 'saving' || !['saved','failed','stale'].includes(state)) return false;
        set(state);
        return true;
      }
    };
  }
  window.OrbitalAnalysis = { capture, restore, select, history, requestState };
})();

