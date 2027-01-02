import { readFile, writeFile } from 'node:fs/promises';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const begin = '<!-- gtg:status -->', end = '<!-- /gtg:status -->';
const json = async (path) => JSON.parse(await readFile(path, 'utf8'));
export function render(markdown, tl, api, lock) {
  const count = (rows) => {
    if (!Array.isArray(rows) || rows.length < 1 || rows.some(x => !x || typeof x.name !== 'string' || !/^[A-Za-z][A-Za-z0-9_]*$/.test(x.name)) || new Set(rows.map(x => x.name)).size !== rows.length) throw Error('invalid catalog entries');
    return rows.length;
  };
  if (tl.source !== 'tdlib/td' || !Number.isSafeInteger(tl.layer) || tl.layer < 1 || !/^[0-9a-f]{40}$/.test(tl.commit)) throw Error('invalid TDLib lock');
  if (lock.source_url !== 'https://core.telegram.org/bots/api' || api.source_url !== lock.source_url || !/^[0-9a-f]{64}$/.test(lock.sha256) || api.sha256 !== lock.sha256 || !lock.revision || api.revision !== lock.revision) throw Error('catalog lock mismatch');
  const layer = tl.layer, methods = count(api.methods), types = count(api.types);
  if (markdown.split(begin).length !== 2 || markdown.split(end).length !== 2 || markdown.indexOf(end) < markdown.indexOf(begin)) throw Error('expected exactly one README status region');
  const alt = `Bundled snapshots: MTProto layer ${layer}; Bot API: ${methods} method${methods === 1 ? '' : 's'} and ${types} type${types === 1 ? '' : 's'}.`;
  const block = `${begin}\n\n![${alt}](docs/assets/gtg-status.svg)\n\n${end}`;
  const md = markdown.slice(0,markdown.indexOf(begin)) + block + markdown.slice(markdown.indexOf(end)+end.length);
  const items = [[16, 'MTPROTO LAYER', layer], [168, 'BOT METHODS', methods], [320, 'BOT TYPES', types]];
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="472" height="76" viewBox="0 0 472 76" role="img" aria-labelledby="title">
  <title id="title">${alt}</title>
  <style>.panel{fill:#fff;stroke:#bbb}.rule{stroke:#ccc}.label{fill:#515151;font:10px monospace;letter-spacing:1px}.value{fill:#111;font:bold 24px sans-serif}@media(prefers-color-scheme:dark){.panel{fill:#101010;stroke:#444}.rule{stroke:#444}.label{fill:#aaa}.value{fill:#f4f4f4}}</style>
  <rect class="panel" x=".5" y=".5" width="471" height="75" rx="8"/>
  <path class="rule" d="M151.5 14v48m152-48v48"/>
${items.map(([x, label, value]) => `  <text class="label" x="${x}" y="25">${label}</text><text class="value" x="${x}" y="55">${value}</text>`).join('\n')}
</svg>\n`;
  return { md, svg };
}
if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const args = process.argv.slice(2);
  if (args.length > 1 || (args.length && args[0] !== '--check')) throw Error('usage: node scripts/render-readme.mjs [--check]');
  const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
  const path = (s) => join(root, s);
  const readme = path('README.md'), card = path('docs/assets/gtg-status.svg');
  const markdown = await readFile(readme,'utf8');
  const { md, svg } = render(markdown, await json(path('schema/runtime.lock.json')), await json(path('botapi/spec.json')), await json(path('botapi/botapi.lock.json')));
  let before;
  try { before = await readFile(card,'utf8'); } catch (e) { if (e.code !== 'ENOENT') throw e; }
  if (args.length) {
    if (md !== markdown || svg !== before) throw Error('stale README or status card: run node scripts/render-readme.mjs');
  } else {
    if (svg !== before) await writeFile(card, svg);
    if (md !== markdown) await writeFile(readme, md);
  }
}
