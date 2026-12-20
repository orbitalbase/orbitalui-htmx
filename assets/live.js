// Optional event transport for authorized, same-origin invalidation endpoints.
(() => {
  'use strict';
  if (window.OrbitalLive) return;
  const mounted = new Map();
  let observer;
  function mount(root, {url, events = ['change'], socket = false}) {
    const endpoint = new URL(url, location.href);
    if (endpoint.origin !== location.origin || !/^https?:$/.test(endpoint.protocol) ||
        endpoint.username || endpoint.password) throw new TypeError('Expected same-origin HTTP URL');
    if (socket) endpoint.protocol = endpoint.protocol === 'https:' ? 'wss:' : 'ws:';
    const names = new Set(['sync', ...events]);
    mounted.get(root)?.close();
    let conn, retry, attempts = 0;
    function emit(message) {
      if (names.has(message.name)) {
        attempts = 0;
        root.dispatchEvent(new CustomEvent('oui:live', {bubbles: true, detail: message}));
      }
    }
    function disconnect() {
      clearTimeout(retry);
      const old = conn;
      conn = null;
      old?.close();
    }
    function connect() {
      if (!root.isConnected) return close();
      disconnect();
      const source = conn = socket ? new WebSocket(endpoint) : new EventSource(endpoint);
      function lost() {
        if (source !== conn) return;
        disconnect();
        retry = setTimeout(connect, Math.min(30000, 500 * 2 ** attempts++));
        root.dispatchEvent(new CustomEvent('oui:offline', {bubbles: true}));
      }
      function receive(event) {
        if (source !== conn) return;
        try {
          const data = JSON.parse(event.data);
          emit(socket ? data : {name: event.type, cursor: Number(event.lastEventId || data?.cursor || 0), data});
        } catch { lost(); }
      }
      if (socket) {
        source.onmessage = receive;
        source.onclose = lost;
      } else {
        for (const name of names) source.addEventListener(name, receive);
        source.onerror = lost;
      }
    }
    function close() {
      disconnect();
      if (mounted.get(root) !== handle) return;
      mounted.delete(root);
      if (!mounted.size) {
        observer?.disconnect();
        observer = null;
      }
    }
    const handle = {close, disconnect, connect, send(data) {
      if (!socket || conn?.readyState !== WebSocket.OPEN) return false;
      conn.send(JSON.stringify(data));
      return true;
    }};
    mounted.set(root, handle);
    if (!observer) {
      observer = new MutationObserver(() => {
        for (const [el, channel] of mounted) if (!el.isConnected) channel.close();
      });
      observer.observe(document.documentElement, {childList:true, subtree:true});
    }
    connect();
    return {close, send:handle.send};
  }
  window.addEventListener('pagehide', () => mounted.forEach(c => c.disconnect()));
  window.addEventListener('pageshow', e => { if (e.persisted) mounted.forEach(c => c.connect()); });
  window.OrbitalLive = Object.freeze({mount});
})();
