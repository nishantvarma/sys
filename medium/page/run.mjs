// checks a page built on page.html in headless chrome: its nodes, bar,
// folds, keys, box, find, hash, scroll, print, dark and narrow. the oracle
// is the page's own nodes, its <details id>, so any page is checked, not
// only the skeleton: each want is made from them.
// usage: node run.mjs [page]...; the page defaults to the page.html beside
// this folder. screenshots land in $TMPDIR/page, named folder-page-what.
import { launch } from '../shelf/cdp.mjs';
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { basename, dirname, resolve } from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';

const pages = process.argv.slice(2).map(p => resolve(p));
if (!pages.length)
  pages.push(new URL('../page.html', import.meta.url).pathname);
const shots = `${tmpdir()}/page`;
const c = await launch(`${tmpdir()}/pageprofile`);
const json = JSON.stringify;
let failed = 0;
// a rule holds when the page gives its want, whole; a failure says both
const check = (what, got, want = true) => {
  const ok = json(got) === json(want);
  if (!ok) failed++;
  const why = ok ? '' : ` — got ${json(got)}, want ${json(want)}`;
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${what}${why}`);
};
const problems = [];
c.on(({ method, params }) => {
  const e = params.exceptionDetails;
  if (method === 'Runtime.exceptionThrown')
    problems.push(e.exception?.description ?? e.text);
  if (method === 'Runtime.consoleAPICalled' && params.type === 'error')
    problems.push(params.args.map(a => a.value ?? a.description).join(' '));
  if (method === 'Log.entryAdded' && params.entry.level === 'error')
    problems.push(params.entry.url ?? params.entry.text);
});
await c.send('Runtime.enable');
await c.send('Page.enable');
await c.send('Log.enable');
await mkdir(shots, { recursive: true });

const size = (width, height) =>
  c.send('Emulation.setDeviceMetricsOverride', {
    width,
    height,
    deviceScaleFactor: 1,
    mobile: false,
  });
const media = (media, value = 'light') =>
  c.send('Emulation.setEmulatedMedia', {
    media,
    features: [{ name: 'prefers-color-scheme', value }],
  });
// what an expression gives once it gives want, or when the time is up
const settle = async (expression, want, ms = 3000) => {
  for (const end = Date.now() + ms; ; await sleep(30)) {
    const got = await c.evaluate(expression).catch(e => e.message);
    if (json(got) === json(want) || Date.now() > end) return got;
  }
};
// a rule as the page has it once it settles: a key, a click or a hash is
// answered a moment later
const expect = async (what, expression, want) =>
  check(what, await settle(expression, want), want);
// a dialog closes on escape only when it comes with its key code
const press = key =>
  c.send('Input.dispatchKeyEvent', {
    type: 'keyDown',
    key,
    windowsVirtualKeyCode: key === 'Escape' ? 27 : 0,
  });
const nodes = `[...document.querySelectorAll('main details[id]')]`;
const heading = d => `${d}.querySelector(':scope > summary > :first-child')`;
const focused = `document.querySelector('details.focus')`;
const node = id => `document.getElementById(${json(id)})`;
// a step: a key, or what a page is made to do, or a run of them
const act = async step => {
  for (const a of [step].flat())
    await (typeof a === 'string' ? press(a) : a());
};
const run = expression => () => c.evaluate(`${expression}; 1`);
const click = id => run(`${node(id)}.querySelector('summary').click()`);
const scroll = y => run(`scrollTo(0, ${y})`);
const hash = h => run(`location.hash = ${json(h)}`);
// a hash, then the keys on the node it names
const go = id => async () => {
  await hash(id)();
  await settle(`${focused}?.id`, id);
};
// the bar's buttons are the keys e and c, by their names
const button = label =>
  run(`[...document.querySelectorAll('.bar button')]
    .find(b => b.ariaLabel === ${json(label)}).click()`);
// the box is the dialog with an input; the keys, the one with a list of them
const box = `document.querySelector('dialog:has(input)')`;
const help = `document.querySelector('dialog:has(dl)')`;
const rows = `[...${box}.querySelectorAll('li')]`;
// what a step leaves: the hash, the node the keys are on, and each node
// open or not
const state = `({ hash: location.hash, at: ${focused}?.id,
  open: ${nodes}.map(d => d.open) })`;
// the keys page.html's engine binds, in its one table
const keys = [
  ...['j', 'k', '↓', '↑', '→', '←', 'l', 'h', 'enter', '/ t'],
  ...['o', 'z', 'e', 'c', '?', 'esc'],
];

for (const file of pages) {
  const name = `${basename(dirname(file))}-${basename(file, '.html')}`;
  const shot = async what =>
    writeFile(
      `${shots}/${name}-${what}.png`,
      Buffer.from((await c.send('Page.captureScreenshot')).data, 'base64'),
    );
  console.log(`-- ${file}`);
  await size(1440, 900);
  await media('');
  const before = problems.length;
  await c.send('Page.navigate', { url: `file://${file}` });
  await expect(
    'renders',
    `!!document.querySelector('.bar') && document.readyState === 'complete'`,
    true,
  );
  await shot('wide');

  // what the author wrote, read from the file: the ids and open attributes
  const tags = [
    ...(await readFile(file, 'utf8')).matchAll(/<details\b([^>]*)>/g),
  ]
    .map(m => m[1])
    .filter(a => / id="/.test(a));
  const ids = tags.map(a => a.match(/ id="([^"]*)"/)[1]);
  const authored = tags.map(a => /(^|\s)open(\s|$)/.test(a));
  check(
    'the page holds the nodes the file does, in order',
    await c.evaluate(`${nodes}.map(d => d.id)`),
    ids,
  );
  check(
    'the page opens folded as the open attributes say',
    await c.evaluate(`${nodes}.map(d => d.open)`),
    authored,
  );

  // the model the wants are made from: the title, and each node's parent
  // and heading
  const [title, model] = await c.evaluate(`[
    document.querySelector('h1').textContent,
    ${nodes}.map(d => [d.id, d.parentElement.closest('details[id]')?.id,
      ${heading('d')}.textContent])]`);
  const up = Object.fromEntries(model.map(([id, parent]) => [id, parent]));
  const said = Object.fromEntries(model.map(([id, , h]) => [id, h]));
  // a node and each one above it, from the top down
  const way = id => (id ? [...way(up[id]), id] : []);
  const holds = id => ids.some(k => up[k] === id);
  const opened = (...open) => ids.map(id => open.includes(id));
  const none = opened(),
    all = ids.map(() => true),
    outline = ids.map(holds);
  // the nodes the steps go to: the first, the tops, the first top holding
  // a node and its first, and the deepest, under the most folds, its top
  const [first] = ids,
    tops = ids.filter(id => !up[id]),
    parent = tops.find(holds),
    kid = ids.find(id => parent && up[id] === parent),
    deep = ids.reduce((a, d) => (way(d).length >= way(a).length ? d : a)),
    [top] = way(deep);
  const shown = (at, open, h = '') => ({ hash: h, at, open });

  // the bar: at the very top, before the title, a ghost icon for each key
  // it holds, its name and key its title and what a screen reader hears
  check(
    'the bar sits at the very top, before the title: an icon each for e, ' +
      'c and ?, named',
    await c.evaluate(`(b => ({ first: b === document.body.firstElementChild,
      top: b.getBoundingClientRect().top,
      tools: [...b.querySelectorAll('button')].map(t =>
        !!t.querySelector('svg') && t.title === t.ariaLabel && t.ariaLabel)
      }))(document.querySelector('.bar'))`),
    {
      first: true,
      top: 0,
      tools: ['Expand all (e)', 'Collapse all (c)', 'These keys (?)'],
    },
  );
  check(
    'a view starts at the top: grown, the page keeps its first node put',
    await c.evaluate(`(() => {
      const first = () => ${nodes}[0].getBoundingClientRect().top;
      const was = first();
      const grown = document.body.appendChild(document.createElement('div'));
      grown.style.blockSize = '3000px';
      const now = first();
      grown.remove();
      return now - was; })()`),
    0,
  );

  // the keys and clicks, a step a row: what is done, the rule it shows,
  // then the node the keys are on and the nodes open after it
  const flip = (open, id) => open.map((o, i) => (ids[i] === id ? !o : o));
  const steps = [
    [click(first), 'a heading clicked folds', first, flip(authored, first)],
    [
      click(first),
      'and clicked again unfolds, and goes nowhere',
      first,
      authored,
    ],
    [[scroll(0), 'c'], 'c folds every node', first, none],
    ['k', 'the keys start on the first node', first, none],
    ['j', 'j moves to the next heading shown', tops[1] ?? first, none],
    ['k', 'k moves back', first, none],
  ];
  for (const [step, what, at, open] of steps) {
    await act(step);
    await expect(what, state, shown(at, open));
  }

  // tiles: one open is the page, the grid out of sight; esc comes back. a
  // step a row, as above, and how many tiles are in sight after it
  if (await c.evaluate(`!!document.querySelector('main.tiles')`)) {
    const inner = ids.find(id => up[id] === first),
      leaf = tops.find(id => !holds(id)),
      next = tops[tops.indexOf(leaf) + 1] ?? leaf;
    const tiled = [
      ['l', 'tiles: l goes in, the grid is out', first, opened(first), 1],
      ...(inner
        ? [
            [
              'j',
              "tiles: j steps into the node's nodes",
              inner,
              opened(first),
              1,
            ],
          ]
        : []),
      [
        'Escape',
        'tiles: esc comes back to the grid',
        first,
        none,
        tops.length,
      ],
      // from a leaf page, j comes out and moves on
      ...(leaf
        ? [
            [
              [go(leaf), 'l', 'j'],
              'tiles: j on a leaf page comes out and moves on',
              next,
              none,
              tops.length,
              `#${leaf}`,
            ],
          ]
        : []),
    ];
    const seen = `({ ...${state}, tiles: [...document.querySelectorAll(
      'main > .tile')].filter(t => t.getClientRects().length).length })`;
    for (const [step, what, at, open, tiles, h] of tiled) {
      await act(step);
      const want = { ...shown(at, open, h), tiles };
      await expect(what, seen, want);
    }
    // back to the first node, the hash cleared: the steps below start
    // there. the hash may already name it, so the event is fired by hand
    await c.evaluate(`location.hash = ${json(first)};
      dispatchEvent(new HashChangeEvent('hashchange')); 1`);
    await settle(`${focused}?.id`, first);
    await c.evaluate(`history.replaceState(null, '', location.pathname); 1`);
  }

  const folds = [
    ...(tops[1]
      ? [
          [
            ['j', 'h'],
            'h on a folded top node goes to the row before',
            first,
            none,
          ],
        ]
      : []),
    ...(parent
      ? [
          [[click(parent), 'h'], 'h folds the node', parent, none],
          ['l', 'l unfolds a folded node', parent, opened(parent)],
          ['l', 'l on an unfolded node steps into it', kid, opened(parent)],
          [
            'h',
            'h on a folded node goes to its parent and folds it',
            parent,
            none,
          ],
        ]
      : []),
    [
      'o',
      'o folds to the outline: a node is open where it holds nodes',
      parent ?? first,
      outline,
    ],
    ['e', 'e unfolds every node', parent ?? first, all],
    [
      [click(deep), click(deep), 'z'],
      'z folds every node but the current, its parents and its own',
      deep,
      opened(...way(deep)),
    ],
    ['c', 'a fold that hides the keys takes them', top, none],
    [button('Expand all (e)'), 'expand all unfolds all', top, all],
    ['o', 'o folds to the outline', top, outline],
    [button('Collapse all (c)'), 'collapse all folds all', top, none],
  ];
  for (const [step, what, at, open] of folds) {
    await act(step);
    await expect(what, state, shown(at, open));
  }

  // ? lists the one table of keys, and shows each of the bar's icons
  // beside its key
  await press('?');
  await expect(
    '? lists the keys',
    `${help}.open && [...${help}.querySelectorAll('kbd')]
      .map(k => k.textContent)`,
    keys,
  );
  const icon = e => `${e}?.querySelector('path')?.getAttribute('d')`;
  check(
    "? shows each of the bar's icons beside its key",
    await c.evaluate(`[...document.querySelectorAll('.bar button')]
      .map(b => [b.ariaLabel, ${icon(`[...${help}.querySelectorAll('dt')]
        .find(dt => b.ariaLabel.endsWith(
          '(' + dt.querySelector('kbd').textContent + ')'))`)}])`),
    await c.evaluate(`[...document.querySelectorAll('.bar button')]
      .map(b => [b.ariaLabel, ${icon('b')}])`),
  );
  await press('?');
  await expect('and ? again closes it', `${help}.open`, false);

  // the box. empty, it is the outline, the node being read selected and
  // current, by the page's own keys; → selects the next; esc leaves the
  // page as it was
  const [left, read] = await c.evaluate(`[[${state}, scrollY],
    ${focused}.id]`);
  await press('t');
  await expect(
    't opens the box: every heading, in order',
    `${box}.open && ${rows}.map(li => li.firstElementChild.textContent)`,
    ids.map(id => said[id]),
  );
  const picked = `[${rows}.findIndex(li => li.ariaSelected === 'true'),
    ${rows}.findIndex(li => li.ariaCurrent === 'true')]`;
  const at = ids.indexOf(read),
    after = Math.min(at + 1, ids.length - 1);
  check('the box opens on the node being read', await c.evaluate(picked), [
    at,
    at,
  ]);
  await press('ArrowRight');
  await expect('and → selects the next heading', picked, [after, at]);
  await press('Escape');
  const closed = `({ open: ${box}.open, page: [${state}, scrollY],
    inside: ${box}.contains(document.activeElement) })`;
  await expect('esc leaves the page as it was', closed, {
    open: false,
    page: left,
    inside: false,
  });

  // find, and the hash. the box selects the first heading that matches,
  // which need not be deep's own. the hash names it already, folded: a pick
  // then fires no hashchange and the browser opens nothing, so the way to
  // it is the engine's to open
  const says = said[deep];
  const words = says.toLowerCase().split(/\s+/).filter(Boolean);
  const hits = ids.filter(id =>
    words.every(w => said[id].toLowerCase().includes(w)),
  );
  const [hit] = hits;
  await act([go(hit), 'c', '/']);
  await c.send('Input.insertText', { text: says });
  const found = `({ rows: ${rows}.map(li => li.firstElementChild.textContent),
    selected: ${rows}.findIndex(li => li.ariaSelected === 'true') })`;
  await expect(
    'typed, the box lists the headings that match, the first selected',
    found,
    { rows: hits.map(id => said[id]), selected: 0 },
  );
  // a step a row: what is done, the rule, and the want, read whole once it
  // settles: a fold moves the keys from its toggle event, which is queued,
  // and the scroll after it can move them again. in view, as the engine's
  // inview says: scroll is whole pixels and a node need not be, so a node
  // scrolled to the top can sit at -0.2
  const inview = `({ ...${state}, seen: (r => r.bottom > 0
    && r.top < innerHeight)(${focused}.firstElementChild
      .getBoundingClientRect()) })`;
  const hashes = [
    [
      'Enter',
      'enter on a find opens the way to it and puts the keys on it',
      shown(hit, opened(...way(hit)), `#${hit}`),
    ],
    [
      hash(top),
      'a hash puts the keys on its node',
      shown(top, opened(...way(hit), top), `#${top}`),
    ],
    [
      ['c', 'Enter'],
      'enter on the hash already shown opens it again, in view',
      { ...shown(top, opened(top), `#${top}`), seen: true },
      inview,
    ],
    [
      ['c', hash(''), hash(deep)],
      'a hash reveals its target through closed folds',
      shown(deep, opened(...way(deep)), `#${deep}`),
    ],
    [
      [],
      'the bar holds the trail to the node being read: the title, then ' +
        'each node down to it',
      [title, ...way(deep).map(id => said[id])].join(' › '),
      `document.querySelector('.crumb').textContent`,
    ],
    [
      async () => {
        await c.send('Page.navigate', { url: 'about:blank' });
        await c.send('Page.navigate', { url: `file://${file}#${deep}` });
      },
      'and so does a page opened at it',
      shown(
        deep,
        ids.map((id, i) => authored[i] || way(deep).includes(id)),
        `#${deep}`,
      ),
    ],
  ];
  for (const [step, what, want, read = state] of hashes) {
    await act(step);
    await expect(what, read, want);
  }
  await shot('hash');

  // a scroll away takes the keys to what is read. short, so it can
  await size(1440, 240);
  await act(['e', run(`${node(deep)}.scrollIntoView()`)]);
  await sleep(100);
  await act(scroll(0));
  await expect(
    'the keys follow a scroll that leaves them',
    state,
    shown(first, all, `#${deep}`),
  );
  // and a scroll moves only the text, wide and narrow: the bar's top, then
  // scrolled 100 the bar's top, whether it scrolled, and how far the first
  // node went past the scroll
  const place = `[document.querySelector('.bar').getBoundingClientRect().top,
    ${nodes}[0].getBoundingClientRect().top, scrollY]`;
  for (const width of [1440, 390]) {
    await size(width, 240);
    await act(scroll(0));
    const [bar, was] = await c.evaluate(place);
    await act(scroll(100));
    const [still, now, by] = await c.evaluate(place);
    check(
      `${width} wide: a scroll moves only the text, the bar at the very top`,
      [bar, still, by > 0, Math.round(was - by - now)],
      [0, 0, true, 0],
    );
  }
  await size(1440, 900);

  await press('c');
  await c.send('Page.printToPDF');
  await expect('print unfolds every node', `${nodes}.map(d => d.open)`, all);
  await media('print');
  check(
    'print leaves the bar out',
    await c.evaluate(`getComputedStyle(document.querySelector('.bar'))
      .display`),
    'none',
  );

  await media('', 'dark');
  check(
    'dark: the page is dark',
    await c.evaluate(`getComputedStyle(document.body).backgroundColor
      .match(/\\d+/g).slice(0, 3).map(v => v < 64)`),
    [true, true, true],
  );
  await act(scroll(0));
  await shot('dark');
  await media('');
  await size(390, 844);
  await press('e');
  await settle(`${nodes}.map(d => d.open)`, all);
  check(
    'narrow, every node open: no sideways scroll',
    await c.evaluate(`document.documentElement.scrollWidth
      - document.documentElement.clientWidth`),
    0,
  );
  await act(['c', 'k', scroll(0)]);
  await shot('narrow');
  await press('j');
  await expect(
    'narrow: the keys move over the headings',
    state,
    shown(tops[1] ?? first, none, `#${deep}`),
  );

  // the box on the page 160 nodes longer, built before the engine reads
  // them, in a document of its own: a hash alone would keep this one. it
  // opens on the node being read scrolled into sight and no further, at
  // the list's end, not in its middle: the row's text, whether its top is
  // in the list, and how far its bottom is from the list's
  await size(1440, 900);
  await c.send('Page.navigate', { url: 'about:blank' });
  const longer = await c.send('Page.addScriptToEvaluateOnNewDocument', {
    source: `document.addEventListener('readystatechange', () => {
      if (document.readyState === 'interactive')
        for (let i = 0; i < 160; i++)
          document.querySelector('main').insertAdjacentHTML('beforeend',
            '<details id="more' + i + '"><summary><h2>More ' + i +
            '</h2></summary><div><p>Text.</p></div></details>');
    });`,
  });
  await c.send('Page.navigate', { url: `file://${file}#more150` });
  await settle(`${focused}?.id`, 'more150');
  await press('t');
  await settle(`${box}.open`, true);
  const sight = await c.evaluate(`(([ol, li]) => [
    ${box}.querySelector('[aria-selected=true]').firstElementChild
      .textContent, li.top >= ol.top, Math.round(ol.bottom - li.bottom)])(
    [${box}.querySelector('ol'), ${box}.querySelector('[aria-selected=true]')]
      .map(e => e.getBoundingClientRect()))`);
  await press('Escape');
  await c.send('Page.removeScriptToEvaluateOnNewDocument', longer);
  check(
    'the box opens on the node being read, scrolled into sight, no further',
    sight,
    ['More 150', true, 0],
  );
  check('no errors or exceptions', problems.slice(before), []);
}
console.log(`shots in ${shots}`);
await c.close();
process.exit(failed ? 1 : 0);
