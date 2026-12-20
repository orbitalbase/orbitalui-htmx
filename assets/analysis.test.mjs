import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';

function fixture() {
  const handlers = {}, events = [], window = {};
  const document = { addEventListener(type, fn) { (handlers[type] ??= []).push(fn); } };
  class CustomEvent {
    constructor(type, opts) { Object.assign(this, {type}, opts); }
    preventDefault() { this.defaultPrevented = true; }
  }
  const context = {window, document, CustomEvent};
  for (let i=0;i<2;i++) runInNewContext(readFileSync(new URL('./analysis.js',import.meta.url),'utf8'), context);
  const region = {closest:()=>root};
  const root = {
    contains:()=>true,
    querySelectorAll: sel => sel.includes('error') ? [region] : sel.includes('row') ? rows : cells,
    dispatchEvent(event) {
      events.push(event);
      if (root.reject) { event.detail.error = 'invalid'; event.preventDefault(); }
      return !event.defaultPrevented;
    }
  };
  const rows = ['a"]','b'].map(key => ({
    dataset:{ouiRow:key}, closest:()=>root, querySelectorAll(){return this.cells;}
  }));
  const cells = rows.flatMap(row => row.cells = ['x','y'].map(key=>({
    dataset:{ouiCell:key,ouiRaw:'1'},value:'$1',select(){},
    matches(sel){return sel==='[data-oui-cell]' || sel.startsWith('input');},
    closest(sel){return sel.includes('grid')?root:sel.includes('row')?row:sel.includes('cell')?this:null;},
    focus(){document.activeElement=this; fire('focusin',this);}
  })));
  function fire(type,target,opts={}) {
    const event = new CustomEvent(type,{target,...opts});
    handlers[type].forEach(fn=>fn(event));
    return event.defaultPrevented;
  }
  return {root,region,cells,events,fire,api:window.OrbitalAnalysis};
}
test('focus, keyboard, dirty caret, escape, restore, IME and outside controls',()=>{
  const {cells:[a,b],events,fire,api,root}=fixture();
  a.focus();
  assert.equal(events.length,1);
  assert.equal(a.value,'1');
  a.value='3';
  assert.equal(fire('keydown',a,{key:'ArrowRight'}),undefined);
  const snapshot=api.capture(root);
  a.value='4';
  api.restore(root,snapshot);
  assert.equal(a.value,'3');
  fire('keydown',a,{key:'Escape'});
  fire('keydown',a,{key:'Delete',isComposing:true});
  fire('keydown',{closest:()=>null},{key:'Delete'});
  assert.equal(a.value,'1');
  fire('keydown',a,{key:'Delete'});
  assert.equal(events.at(-1).detail.changes[0].value,'');
  fire('keydown',a,{key:'ArrowRight'});
  assert.equal(b.value,'1');
});
test('atomic rectangles, cancellation, limits and locked cells',()=>{
  const {cells,fire,root,events,region}=fixture();
  const paste=text=>fire('paste',cells[0],{clipboardData:{getData:()=>text}});
  paste('1\t2\n3'); paste('1\t2\t3'); paste('x'.repeat(100001));
  cells[3].readOnly=true;
  paste('a\tb\nc\td');
  assert.equal(events.length,0);
  cells[3].readOnly=false;
  root.reject=true;
  paste('a\tb');
  assert.equal(region.textContent,'invalid');
  assert.equal(cells[0].value,'$1');
  root.reject=false;
  paste('a\tb\r\nc\t=1\r\n');
  assert.equal(events.length,2);
  assert.equal(events.at(-1).detail.changes.length,4);
  assert.equal(cells[3].value,'=1');
});
test('bounded history and stale responses',()=>{
  const {api}=fixture(), h=api.history(1), status={dataset:{}}, s=api.requestState(status);
  h.push(1); h.push(2);
  assert.equal(h.undo(3),2);
  assert.equal(h.undo(2),2);
  assert.equal(h.redo(2),3);
  const first=s.begin(); s.dirty();
  assert.equal(s.finish(first,'saved'),false);
  const latest=s.begin();
  assert.equal(s.finish(latest,'stale'),true);
  assert.equal(s.finish(latest,'saved'),false);
});
