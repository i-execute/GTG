import assert from 'node:assert/strict';
import test from 'node:test';
import { render } from './render-readme.mjs';
const m = '# Project\n<!-- gtg:status -->\nold\n<!-- /gtg:status -->\nManual text.\n';
const t = { source:'tdlib/td', layer:238, commit:'f'.repeat(40) };
const l = { source_url:'https://core.telegram.org/bots/api', sha256:'a'.repeat(64), revision:'Test' };
const a = { ...l, methods:[{name:'getMe'}],types:[{name:'User'}] };
test('repeated output is identical and manual material survives', () => {
  const got=render(m,t,a,l);
  assert.deepEqual(render(got.md,t,a,l),got);
  assert.ok(got.md.startsWith('# Project\n')); assert.ok(got.md.endsWith('\nManual text.\n'));
  assert.ok(got.svg.includes('prefers-color-scheme:dark')); assert.match(got.md,/MTProto layer 238/);
});
test('both channels respond to a new snapshot', () => {
  const got=render(m,{...t,layer:239},{...a,methods:[...a.methods,{name:'futureMethod'}]},l);
  assert.match(got.md,/layer 239; Bot API: 2 methods and 1 type\./); assert.match(got.svg,/layer 239/);
});
test('ambiguous or missing regions rejected', () => {
  for (const x of ['',m+m,'<!-- /gtg:status --><!-- gtg:status -->']) assert.throws(()=>render(x,t,a,l));
});
test('unverified or malformed inputs rejected', () => {
  for (const alt of [{...a,sha256:'b'.repeat(64)},{...a,revision:'foreign'},{...a,methods:[]},{...a,types:[{},{}]},{...a,types:[{name:'<script>'}]},{...a,methods:[...a.methods,...a.methods]}]) assert.throws(()=>render(m,t,alt,l));
  assert.throws(()=>render(m,{...t,layer:0},a,l));
});
