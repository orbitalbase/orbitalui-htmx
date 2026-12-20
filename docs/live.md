# Live updates

Serve assets/live.js only where needed. Create one live.NewHub(16) per process.
After authentication and authorization, derive a scope from the tenant and record.
Use hub.SSE(scope).ServeHTTP(w,r) or hub.WebSocket(scope,live.WebSocketOptions{}).ServeHTTP(w,r).
Time-limit the request context so reconnects check membership again. Keep write deadlines
compatible with streaming. Recheck authorization on every incoming mutation. After a
successful commit call hub.Publish(scope,"change",metadata). Keep private content in
the ordinary authorized read endpoint. A failed notification cannot undo a commit.

```js
panel.addEventListener('oui:live', ({detail: {name, data, cursor}}) => {
  // sync means fetch a fresh snapshot, even after reconnect.
  if (name === 'sync' || name === 'change') checkLatestVersion()
})
panel.addEventListener('oui:offline', showPendingReconnect)
const channel = OrbitalLive.mount(panel, {url:'/my-authorized-stream', events:['change']})
// channel.close() releases resources. Removal and pagehide also disconnect.
// For two-way traffic set socket:true, provide an HTTP(S) URL and use channel.send(jsonValue).
```

One channel per mounted element. Event names should be application-specific, avoiding
native lifecycle names such as error and open. The runtime only accepts same-origin
endpoints. Backoff starts at 500ms and caps at 30s. The cursor is process-local.
Slow clients can miss notifications. Keep optimistic concurrency checks on writes
and fetch current data on sync. Multiple instances require external fanout.
