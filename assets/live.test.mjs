import test from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import {readFileSync} from 'node:fs';

test('mount, replace, reconnect, socket, and disposal', () => {
  let source, remove, retry, delay;
  class Source extends EventTarget {
    constructor(url) {super(); this.url=url; source=this;}
    close() {this.closed=true;}
    send(data) {this.sent=data;}
  }
  Source.OPEN=1;
  const window = new EventTarget();
  vm.runInNewContext(readFileSync(new URL('live.js',import.meta.url),'utf8'), {
    window, document:{}, location:new URL('https://app.test/'), URL,
    MutationObserver:class {constructor(fn){ remove=fn; } observe(){} disconnect(){}},
    CustomEvent, EventSource:Source, WebSocket:Source,
    clearTimeout(){retry=null;}, setTimeout(fn,ms){retry=fn;delay=ms;}
  });
  const root=new EventTarget();
  root.isConnected=true;
  const received=[];
  root.addEventListener('oui:live',e=>received.push(e.detail.name));
  const mount=window.OrbitalLive.mount;
  assert.throws(()=>mount(root,{url:'https://elsewhere.test/'}));
  const first=mount(root,{url:'/events'});
  source.dispatchEvent(Object.assign(new Event('sync'),{data:'{"cursor":0}'}));
  source.onerror();
  assert.equal(delay,500);
  assert.ok(source.closed);
  retry();
  const old=source;
  const second=mount(root,{url:'/events',socket:true});
  first.close();
  assert.ok(old.closed);
  assert.equal(source.url.protocol,'wss:');
  source.readyState=1;
  assert.ok(second.send({id:1}));
  assert.equal(source.sent,'{"id":1}');
  source.onmessage({data:'{"name":"change","cursor":1}'});
  assert.deepEqual(received,['sync','change']);
  root.isConnected=false;
  remove();
  assert.ok(source.closed);
  assert.equal(second.send({}),false);
});
