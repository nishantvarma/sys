// checks shelf.html in headless chrome. first on a library, both ways it is
// read: opened as a file, the folder chosen in the picker, and served over
// http by a stand-in for quark; the oracle is the disk, its listings, each
// README.md's stages and spans, fs.stat of every path. then the steps the
// page was built in, on a tree written here in sys's own words: a rule a
// row, each want whole.
// usage: node run.mjs [library] [page]. the library defaults to ~/Data, the
// page to the shelf.html beside this folder. screenshots land in
// $TMPDIR/shelf.
import { launch } from './cdp.mjs';
import { quark, types } from './quark.mjs';
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs';
import { once } from 'node:events';
import {
  mkdir,
  readFile,
  readdir,
  rm,
  stat,
  writeFile,
} from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { posix } from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';

const library = process.argv[2] ?? `${process.env.HOME}/Data`;
const page =
  process.argv[3] ?? new URL('../shelf.html', import.meta.url).pathname;
const shots = `${tmpdir()}/shelf`;
const json = JSON.stringify;
const collate = new Intl.Collator(undefined, { numeric: true }).compare;
const ls = async dir => (await readdir(`${library}/${dir}`)).sort(collate);
const present = path =>
  stat(`${library}/${path}`).then(
    s => s.isDirectory() || s.size > 0,
    () => false,
  );

// the root as the disk has it, the page aside, and the subjects in it:
// every folder holding a README.md
const top = (await ls('')).filter(n => n !== posix.basename(page));
const subjects = [];
for (const dir of top) {
  const md = await readFile(`${library}/${dir}/README.md`, 'utf8').catch(
    () => null,
  );
  if (md !== null) subjects.push({ dir, md });
}
const subject = dir => subjects.find(s => s.dir === dir);
const stages = ({ md }) => md.split(/^## /m).slice(1);
// an entry is a list item under a stage that names a path or has a title
const entries = ({ md }) =>
  md.slice(md.search(/^## /m)).match(/^(?:\d+\.|-) (?:.*`|\*\*).*$/gm)
    ?.length ?? 0;
// the paths in backticks under the stages, as written
const spans = ({ md }) =>
  [...md.slice(md.search(/^## /m)).matchAll(/`([^`]+)`/g)].map(m => m[1]);
// cs's first stage that holds an entry with no title, a bare path: it
// ticks under its path from the root
const bare = stages(subject('cs')).findIndex(stage =>
  /^(?:\d+\.|-) `[^`*]+`\s*$/m.test(stage),
);

// a want is a value, matched whole; where no value is exact, a place in
// pixels or a time, it is the rule the value keeps
const holds = (got, want) =>
  typeof want === 'function' ? want(got) : json(got) === json(want);
let failed = 0;
// a failure says what the page gave and what it should
const check = (what, got, want = true) => {
  const ok = holds(got, want);
  if (!ok) failed++;
  const said = typeof want === 'function' ? want : json(want);
  const why = ok ? '' : ` — got ${json(got)}, want ${said}`;
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${what}${why}`);
};

// the installed quark sends a pdf as application/x-pdf, which chrome
// downloads; this assumes the one-line fix in its config.h. each server
// is kept with its root, to look a path up on disk
const served = [];
const serve = async root => {
  const s = quark(root, page, { ...types, pdf: 'application/pdf' });
  await once(s.listen(0, '127.0.0.1'), 'listening');
  served.push([s, root]);
  return `http://127.0.0.1:${s.address().port}/shelf.html`;
};
const shelf = await serve(library);
const c = await launch(`${tmpdir()}/shelfprofile`);
const problems = [];
c.on(({ method, params }) => {
  const e = params.exceptionDetails;
  if (method === 'Runtime.exceptionThrown')
    problems.push(e.exception?.description ?? e.text);
  if (method === 'Runtime.consoleAPICalled' && params.type === 'error')
    problems.push(params.args.map(a => a.value ?? a.description).join(' '));
  // over http, a path the disk lacks is a 404 that chrome logs. it is a
  // problem only if the disk has the path
  if (method === 'Log.entryAdded' && params.entry.level === 'error') {
    const { text, url } = params.entry;
    if (!/\b404\b/.test(text)) return problems.push(url ?? text);
    const { port, pathname } = new URL(url);
    const [, root] = served.find(([s]) => s.address().port === +port);
    const path = root + decodeURIComponent(pathname);
    if (existsSync(path)) problems.push(`404 for ${path}, which is on disk`);
  }
  if (method === 'Page.downloadWillBegin')
    problems.push(`downloaded ${params.suggestedFilename}, not shown`);
});
await c.send('Runtime.enable');
await c.send('Page.enable');
await c.send('Log.enable');
await c.send('Browser.setDownloadBehavior', {
  behavior: 'deny',
  eventsEnabled: true,
});
await mkdir(shots, { recursive: true });

const size = (width, height) =>
  c.send('Emulation.setDeviceMetricsOverride', {
    width,
    height,
    deviceScaleFactor: 1,
    mobile: false,
  });
const theme = value =>
  c.send('Emulation.setEmulatedMedia', {
    features: [{ name: 'prefers-color-scheme', value }],
  });
// chrome's own pdf viewer. off, the page is chrome on android: pdf.js
// draws a pdf
const builtin = on =>
  c.evaluate(
    on
      ? `delete navigator.pdfViewerEnabled; 1`
      : `Object.defineProperty(navigator, 'pdfViewerEnabled',
    { value: false, configurable: true }); 1`,
  );
// the page, or another reached by its session
const shot = async (name, session) =>
  writeFile(
    `${shots}/${name}.png`,
    Buffer.from(
      (await c.send('Page.captureScreenshot', {}, session)).data,
      'base64',
    ),
  );
// what a read gives once it gives want, or when the time is up: a string
// is read in the page, a function as it is
const settle = async (read, want, ms = 15000) => {
  const get = typeof read === 'string' ? () => c.evaluate(read) : read;
  for (const end = Date.now() + ms; ; await sleep(50)) {
    const got = await get().catch(e => e.message);
    if (holds(got, want) || Date.now() > end) return got;
  }
};
// a rule as the page has it once it settles: a key, a tap or a hash is
// answered a moment later
const expect = async (what, read, want) =>
  check(what, await settle(read, want), want);
// the sandboxed frame open, which chrome runs in a process of its own:
// devtools reaches it by attaching to it
const framed = async expression => {
  const { targetInfos } = await c.send('Target.getTargets');
  const { targetId } = targetInfos.find(
    t => t.type === 'iframe' && t.url === 'about:srcdoc',
  );
  const { sessionId } = await c.send('Target.attachToTarget', {
    targetId,
    flatten: true,
  });
  try {
    return await c.evaluate(expression, false, sessionId);
  } finally {
    await c.send('Target.detachFromTarget', { sessionId });
  }
};
// a key as the page's table spells it, a name or a character, shift+ in
// front, down and up; then a moment for the page to answer
const codes = {
  Tab: 9,
  Enter: 13,
  Escape: 27,
  ArrowLeft: 37,
  ArrowUp: 38,
  ArrowRight: 39,
  ArrowDown: 40,
};
const press = async (name, session) => {
  const [, shift, key] = name.match(/^(Shift\+)?(.+)/);
  const text = key.length === 1 ? key : undefined;
  const event = {
    key,
    windowsVirtualKeyCode: codes[key] ?? key.toUpperCase().charCodeAt(0),
    modifiers: shift ? 8 : 0,
  };
  const down = { type: text ? 'keyDown' : 'rawKeyDown', text, ...event };
  await c.send('Input.dispatchKeyEvent', down, session);
  await c.send('Input.dispatchKeyEvent', { type: 'keyUp', ...event }, session);
  await sleep(60);
};
// a tap on what an expression finds, or at a point: a finger's, else a
// mouse's click. in a page in a frame too. what is not shown has none, so
// the checks after it fail, as they should
const poke = async (at, finger) => {
  const point = Array.isArray(at)
    ? at
    : await c.evaluate(`(e => {
      if (!e?.checkVisibility()) return null;
      e.scrollIntoViewIfNeeded();
      const r = e.getBoundingClientRect();
      let x = r.x + r.width / 2, y = r.y + r.height / 2;
      for (let f = e.ownerDocument.defaultView.frameElement; f;
        f = f.ownerDocument.defaultView.frameElement) {
        const o = f.getBoundingClientRect();
        x += o.x + f.clientLeft;
        y += o.y + f.clientTop;
      }
      return [x, y]; })(${at})`);
  if (!point) return;
  const [x, y] = point;
  if (finger)
    for (const [type, touchPoints] of [
      ['touchStart', [{ x, y }]],
      ['touchEnd', []],
    ])
      await c.send('Input.dispatchTouchEvent', { type, touchPoints });
  else
    for (const type of ['mouseMoved', 'mousePressed', 'mouseReleased'])
      await c.send('Input.dispatchMouseEvent', {
        type,
        x,
        y,
        button: 'left',
        clickCount: 1,
      });
};
// a url loaded, else the page again. a hash moved within the page loads
// nothing
let loaded;
c.on(({ method }) => method === 'Page.loadEventFired' && loaded?.());
const navigate = async url => {
  const load = new Promise(ok => (loaded = ok));
  if (!url) await c.send('Page.reload');
  else if (!(await c.send('Page.navigate', { url })).loaderId) return;
  await load;
};
// a page in a window of its own beside this one, as wide: an oracle
const beside = async (url, width) => {
  const { targetId } = await c.send('Target.createTarget', {
    url,
    newWindow: true,
  });
  const { sessionId: id } = await c.send('Target.attachToTarget', {
    targetId,
    flatten: true,
  });
  await c.send(
    'Emulation.setDeviceMetricsOverride',
    { width, height: 900, deviceScaleFactor: 1, mobile: false },
    id,
  );
  await settle(() => c.evaluate(`document.readyState`, false, id), 'complete');
  await sleep(300);
  return { id, close: () => c.send('Target.closeTarget', { targetId }) };
};
const stored = async name =>
  JSON.parse(await c.evaluate(`localStorage.getItem(${json(name)})`));
// a row of the pane, by the path of what it names
const node = path => `[...document.querySelectorAll('main li')]
  .find(li => li.node?.path === ${json(path)})`;
const focused = `document.querySelector('.focus')?.parentElement`;
const viewing = `document.body.classList.contains('viewing')`;
const view = `document.querySelector('aside > :last-child')`;
const hidden = q => `!document.querySelector('${q}').checkVisibility()`;

// the pane drawn, and the aside showing the row under the cursor
const rendered = () =>
  settle(
    `!!document.querySelector('main ul')
    && document.querySelector('aside').childElementCount > 0`,
    true,
  );
// a folder is the place shown once the header names it last, nothing open
const place = async hash => {
  await c.evaluate(`location.hash = ${json(hash)}; 1`);
  const name = posix.basename(hash.slice(1));
  return settle(
    `(h => !${viewing} && (${json(name)}
    ? h.querySelector('b:last-child')?.textContent === ${json(name)}
    : !h.querySelector('a')))(document.querySelector('main header h1'))`,
    true,
  );
};
// a stage unfolds in place as on the tablet: a tap, and a second if the
// first folded it. it is shown once its links are looked up
const stage = async i => {
  await c.evaluate(`(li => { li.firstChild.click();
    if (!li.querySelector(':scope > ul')) li.firstChild.click(); })(
    document.querySelectorAll('main .stage')[${i}]); 1`);
  return settle(
    `(li => !!li.querySelector(':scope > ul')
    && [...li.querySelectorAll('ul a')].every(a => a.title))(
    document.querySelectorAll('main .stage')[${i}])`,
    true,
  );
};
// a hash opened: the bar names it, and it is no longer opening
const open = async hash => {
  await c.evaluate(`location.hash = ${json(hash)}; 1`);
  await settle(
    `(v => decodeURIComponent(location.hash) === ${json(hash)}
    && document.querySelector('aside nav b')?.textContent
      === ${json(posix.basename(hash.slice(1)))}
    && !!v && v.textContent !== 'Opening…')(${view})`,
    true,
  );
};
// what an expression on the view gives, the view named view in it
const seen = read => `(view => ${read})(${view})`;

// the picker cannot be driven, but a dropped folder yields the same kind of
// handle. headless cannot answer a permission prompt, so it is refused, and
// the click always reaches the picker
const drop = async dirs => {
  await c.evaluate(`window.dropped = null;
    addEventListener('dragover', e => e.preventDefault());
    addEventListener('drop', async e => {
      e.preventDefault();
      window.dropped = await Promise.all([...e.dataTransfer.items]
        .map(item => item.getAsFileSystemHandle()));
    }); 1`);
  const data = { items: [], files: dirs, dragOperationsMask: 1 };
  for (const type of ['dragEnter', 'dragOver', 'drop'])
    await c.send('Input.dispatchDragEvent', { type, x: 9, y: 9, data });
  await settle('!!window.dropped', true);
};
const choose = async () => {
  await settle(
    `!!document.querySelector('main ul')
    || !document.querySelector('main button').hidden`,
    true,
  );
  if (await c.evaluate(`!document.querySelector('main ul')`)) {
    await drop([library]);
    await c.evaluate(
      `showDirectoryPicker = async () => dropped[0];
      FileSystemHandle.prototype.requestPermission = async () => 'denied';
      document.querySelector('main button').click(); 1`,
      true,
    );
  }
  return rendered();
};

// a step: a key, or what the page is made to do, an expression run or a
// shot taken, or a run of them
const act = async step => {
  for (const a of [step].flat())
    await (typeof a === 'string' ? press(a) : a());
};
const run = expression => () => c.evaluate(`${expression}; 1`);
const snap = name => () => shot(name);

// the library's files the checks open, by what each shows
const loney = 'math/elem/plane-trigonometry-sydney-loney.pdf';
const lament = 'math/elem/a-mathematicians-lament-paul-lockhart.pdf';
const polya = 'math/elem/how-to-solve-it-george-polya.epub';
const course = 'math/calc/the-essence-of-calculus-grant-sanderson';
const lecture = `${course}/05-derivatives-of-exponentials.mp4`;

// -- library --
// what path.html kept, under pathreader: and with ~/Data/math as its root
const watched =
  'calc/mit-highlights-of-calculus/' + '01-big-picture-of-calculus.mp4';
const old = {
  'pathreader:open': json([
    'stage:2 — After Algebra and Trig Are Solid',
    'calc/mit-highlights-of-calculus',
  ]),
  'pathreader:done': json([
    'SL Loney Plane Trigonometry',
    'elem/gateways-to-mathematics-herbert-gross',
  ]),
  [`pathreader:at:${watched}`]: '125',
};
const routes = {
  async file(reload) {
    if (!reload) {
      await c.send('Page.navigate', { url: `file://${page}` });
      await settle(`!document.querySelector('main button').hidden`, true);
      await drop([`${library}/math`]);
      await c.evaluate(`new Promise(ok => {
        const r = indexedDB.open('pathreader');
        r.onupgradeneeded = () => r.result.createObjectStore('folders');
        r.onsuccess = () => {
          const t = r.result.transaction('folders', 'readwrite');
          t.objectStore('folders').put(dropped[0], 'root');
          t.oncomplete = ok;
        };
      })`);
      await c.evaluate(`Object.entries(${json(old)})
        .forEach(([k, v]) => localStorage.setItem(k, v)); 1`);
    }
    await c.send('Page.reload');
    return choose();
  },
  async http(reload) {
    if (reload) await c.send('Page.reload');
    else await c.send('Page.navigate', { url: shelf });
    return rendered();
  },
};
// an epub's chapters, its spine's itemrefs, as python's zipfile reads it
const spine = path =>
  +execFileSync(
    'python3',
    [
      '-c',
      `import re, sys, zipfile
z = zipfile.ZipFile(sys.argv[1])
opf = next(n for n in z.namelist() if n.endswith('.opf'))
print(len(re.findall(r'<itemref\\b', z.read(opf).decode())))`,
      `${library}/${path}`,
    ],
    { encoding: 'utf8' },
  );
// a kind a row: its name, the file, what its view gives and the want, the
// file's own where the disk says it: a png's width, a text's text
const kinds = [
  ['pdf', loney, '[view.localName, view.className]', ['iframe', 'pdf']],
  [
    'djvu',
    'math/anal/elliptic-functions-and-elliptic-integrals-' +
      'prasolov-and-solovyev.djvu',
    '[view.localName, view.sandbox.value]',
    ['iframe', 'allow-scripts'],
  ],
  [
    'epub',
    polya,
    `[view.localName, view.shadowRoot?.querySelectorAll('section').length,
      !!view.shadowRoot?.querySelector('parsererror')]`,
    ['article', spine(polya), false],
  ],
  [
    'video',
    'math/elem/project-mathematics-tom-apostol/01-similarity.mkv',
    '[view.localName, view.videoWidth > 0]',
    ['video', true],
  ],
  [
    'audio',
    'math/bio/john-milnor-abel-prize.mp3',
    '[view.localName, view.duration > 0]',
    ['audio', true],
  ],
  [
    'image',
    'math/bio/srinivasa-ramanujan/timeline-illustration.png',
    '[view.localName, view.naturalWidth]',
    [
      'img',
      readFileSync(
        `${library}/math/bio/srinivasa-ramanujan/timeline-illustration.png`,
      ).readUInt32BE(16),
    ],
  ],
  [
    'text',
    'math/notes/exp.txt',
    '[view.localName, view.textContent]',
    ['pre', readFileSync(`${library}/math/notes/exp.txt`, 'utf8')],
  ],
  [
    'empty',
    'math/calc/infinite-powers-steven-strogatz',
    '[view.localName, view.textContent]',
    ['p', 'This file is empty'],
  ],
  [
    'missing',
    'math/anal/a-radical-approach-to-real-analysis-david-' + 'bressoud.pdf',
    '[view.localName, view.textContent]',
    ['p', 'Nothing is at this path'],
  ],
  [
    'nowhere',
    'no/such/folder',
    '[view.localName, view.textContent]',
    ['p', 'Nothing is at this path'],
  ],
];
// the paths a title naming a folder resolves to: the one file there whose
// name holds every word of it
const ramanujan = 'math/bio/srinivasa-ramanujan';
const titled = [
  'the-man-who-knew-infinity-a-life-of-the-genius-ramanujan-robert-' +
    'kanigel.pdf',
  'ramanujan-twelve-lectures-on-subjects-suggested-by-his-life-and-work-' +
    'godfrey-hardy.pdf',
  'collected-papers-of-ramanujan-aiyar-hardy-and-wilson.pdf',
].map(name => ['bio/srinivasa-ramanujan/', `${ramanujan}/${name}`]);
const rows = `[...document.querySelectorAll('main li')]`;

await size(1440, 900);
for (const [how, start] of Object.entries(routes)) {
  console.log(`-- ${how}`);
  check('renders the root', await start());
  await sleep(500);
  await shot(`${how}-root`);
  check(
    "the root is the library's listing, this page aside",
    await c.evaluate(`${rows}.filter(li => li.node).map(li => li.node.path)`),
    top,
  );
  // the file route's two ticks were moved with it from path.html's
  const ticked = { file: { math: 2 }, http: {} }[how];
  check(
    'a folder holding a README.md shows its ticks beside it, of every ' +
      'entry: the ticks moved from path.html counted',
    await c.evaluate(`Object.fromEntries(${rows}
      .filter(li => li.firstChild.dataset.count)
      .map(li => [li.node.path, li.firstChild.dataset.count]))`),
    Object.fromEntries(
      subjects.map(s => [s.dir, `${ticked[s.dir] ?? 0}/${entries(s)}`]),
    ),
  );
  const [first] = subjects;
  await c.evaluate(`${node(first.dir)}.firstChild.click(); 1`);
  await expect(
    'a tap on a subject unfolds it in place, and the right shows its summary',
    `(v => [v.localName, v.path,
      ${node(first.dir)}.node.list?.parentNode === ${node(first.dir)}])(
      ${view})`,
    ['section', first.dir, true],
  );
  await c.evaluate(`${node(first.dir)}.firstChild.click(); 1`);

  if (how === 'file') {
    check(
      'what path.html kept under pathreader moves under shelf',
      await c.evaluate(`indexedDB.databases().then(dbs => [
        ...dbs.map(db => db.name), ...Object.keys(localStorage)]
        .filter(k => k.startsWith('pathreader')))`),
      [],
    );
    check(
      'choosing ~/Data over ~/Data/math moves lecture places under math/',
      await c.evaluate(`[localStorage.getItem('shelf:at:math/${watched}'),
        Object.keys(localStorage)
          .filter(k => k.startsWith('shelf:at:calc/')).length]`),
      ['125', 0],
    );
    check('and the ticks, a title as it was', await stored('shelf:done'), [
      'SL Loney Plane Trigonometry',
      'math/elem/gateways-to-mathematics-herbert-gross',
    ]);
  }

  for (const s of subjects) {
    check(`goes into ${s.dir}`, await place(`#${s.dir}`));
    const files = (await ls(s.dir)).filter(n => n !== 'README.md');
    check(
      `${s.dir} lists its stages, then a rule, then its files`,
      await c.evaluate(`${rows}.map(li => li.node?.path ?? li.className)`),
      [
        ...stages(s).map(() => 'stage'),
        ...(files.length ? ['group'] : []),
        ...files.map(n => `${s.dir}/${n}`),
      ],
    );
    if (how === 'file') await shot(s.dir);
  }

  // every stage of every subject gone into, and each link it makes looked
  // up: its text, where it goes, and whether it is struck
  const links = {};
  for (const s of subjects) {
    await place(`#${s.dir}`);
    links[s.dir] = [];
    for (let i = 0; i < stages(s).length; i++) {
      await stage(i);
      links[s.dir].push(
        ...(await c.evaluate(`[...document.querySelectorAll(
          'main .stage')[${i}].querySelectorAll(':scope > ul a')]
          .map(a => ({ text: a.textContent, absent: 'absent' in a.dataset,
            to: decodeURIComponent(a.hash.slice(1)) }))`)),
      );
      if (how === 'file' && s.dir === 'cs' && i === stages(s).length - 1)
        await shot('map');
      await press('h');
      await settle(`!!document.querySelector('main .stage')`, true);
    }
    check(
      `every path in ${s.dir}/README.md is a link`,
      links[s.dir].map(l => l.text),
      spans(s),
    );
  }
  const all = Object.values(links).flat();
  check(
    'a link is struck through when its path is missing or empty',
    all.map(l => [l.to, l.absent]),
    await Promise.all(all.map(async l => [l.to, !(await present(l.to))])),
  );
  check(
    'a path from cs/ reaches ../math/dm',
    links.cs.filter(l => l.text === '../math/dm').map(l => l.to),
    ['math/dm'],
  );
  check(
    'a title naming a folder opens the one file there holding its every ' +
      'word: kanigel, hardy, the collected papers',
    Object.entries(links).flatMap(([dir, list]) =>
      list
        .filter(l => l.to !== posix.join(dir, l.text).replace(/\/$/, ''))
        .map(l => [l.text, l.to]),
    ),
    titled,
  );

  for (const [name, path, read, want] of kinds) {
    await open(`#${path}`);
    await expect(`opens ${name}: ${path}`, seen(read), want);
    await sleep({ djvu: 6000, pdf: 3000 }[name] ?? 800);
    if (how === 'file' || name === 'pdf')
      await shot(how === 'file' ? name : `${how}-${name}`);
  }

  // chrome on android has no pdf viewer, so pdf.js draws the pdf. the
  // oracle is pdfinfo: a canvas a page, and the first one inked
  const pages = +execFileSync('pdfinfo', [`${library}/${lament}`], {
    encoding: 'utf8',
  }).match(/^Pages: +(\d+)/m)[1];
  await builtin(false);
  await open(`#${lament}`);
  await expect(
    `opens pdf.js: ${lament}`,
    seen('[view.localName, view.sandbox.value]'),
    ['iframe', 'allow-scripts'],
  );
  await expect(
    'pdf.js draws a canvas a page, the first inked',
    () =>
      framed(`(() => {
    const all = document.querySelectorAll('canvas'), [one] = all;
    if (!one?.width) return [all.length, false];
    const { data } = one.getContext('2d')
      .getImageData(0, 0, one.width, one.height);
    return [all.length, data.some((v, i) => i % 4 !== 3 && v < 128)]; })()`),
    [pages, true],
  );
  await shot(`${how}-pdfjs`);
  await builtin(true);

  const files = (await ls(course)).map(n => `${course}/${n}`);
  await place(`#${course}`);
  check(
    'a folder lists what is on disk, in its order',
    await c.evaluate(`${rows}.map(li => li.node.path)`),
    files,
  );
  await expect(
    'nothing open, the aside previews the row under the cursor',
    `[${view}.path, ${focused}.node.path]`,
    [files[0], files[0]],
  );
  await shot(how === 'file' ? 'folder' : `${how}-folder`);
  await open(`#${files[0]}`);
  await expect(
    `opens a lecture: ${files[0]}`,
    seen('view.localName'),
    'video',
  );
  await c.evaluate(`document.querySelector('[rel=next]').click(); 1`);
  await expect(
    'next opens the next file in the same folder',
    `decodeURIComponent(location.hash)`,
    `#${files[1]}`,
  );
  await c.evaluate(`localStorage.setItem('shelf:at:${lecture}', '100'); 1`);
  await open(`#${lecture}`);
  await expect(
    'a lecture resumes where it was left',
    seen('[view.localName, view.currentTime >= 100]'),
    ['video', true],
  );

  // a book of thousands of images: the images of the chapters in view are
  // inflated, and its links scroll the book, not the page
  const kline =
    'math/calc/calculus-an-intuitive-and-physical-approach-morris-kline/' +
    'book.epub';
  await open(`#${kline}`);
  await expect(
    'a 39 MB epub of 4800 images opens',
    seen(`[view.localName, !!view.shadowRoot?.querySelector('img[src]')]`),
    ['article', true],
  );
  check(
    'and inflates only the images of the chapters in view',
    await c.evaluate(
      seen(`(r => [r?.querySelectorAll('img[src]').length,
        r?.querySelectorAll('img').length])(view.shadowRoot)`),
    ),
    ([inflated, images]) => images > 0 && inflated < images / 20,
  );
  check(
    'a link inside a book scrolls the book, not the page',
    await c.evaluate(
      seen(`(() => {
        const before = view.scrollTop;
        view.shadowRoot?.querySelectorAll('a[data-to]')[12]?.click();
        return [view.scrollTop > before, location.hash.includes('book.epub')];
      })()`),
    ),
    [true, true],
  );

  // ticked by hand: loney's entry under its title, an entry with no title
  // under its path from the root, as the oracle reads cs's README.md
  await place('#math');
  await stage(0);
  const tick = `document.querySelector('[href="#${loney}"]')
    .closest('.entry').querySelector('input')`;
  // cleared, then ticked: the file route planted loney's tick
  await c.evaluate(`(t => { if (t.checked) t.click(); t.click(); })(${tick});
    1`);
  const loneys = {
    file: [
      'math/elem/gateways-to-mathematics-herbert-gross',
      'SL Loney Plane Trigonometry',
    ],
    http: ['SL Loney Plane Trigonometry'],
  }[how];
  check(
    'ticking an entry keeps it under its title',
    await stored('shelf:done'),
    loneys,
  );
  await place('#cs');
  await stage(bare);
  const path = posix.join(
    'cs',
    stages(subject('cs'))[bare].match(/^(?:\d+\.|-) `([^`*]+)`\s*$/m)[1],
  );
  await c.evaluate(`document.querySelector('input[name^="cs/"]').click(); 1`);
  check(
    'and an entry with no title under its path from the root',
    await stored('shelf:done'),
    [...loneys, path],
  );
  await start(true);
  await expect(
    'a reload lands on the row the cursor was left on',
    `[...document.querySelectorAll('main .stage')].indexOf(${focused})`,
    bare,
  );
  await press('l');
  await expect(
    'ticks survive a reload',
    `[...document.querySelectorAll('main .stage')[${bare}]
      .querySelectorAll('input:checked')].map(t => t.name)`,
    [path],
  );
}

// the keys in the library, from where the http route left them: in cs's
// stage with a bare path. a step a row: what is done, the rule, and what
// holds after it, the hash, the row under the cursor and the rows
// unfolded, each named by its path, or a stage by its folder's and its
// number, and what the viewer shows while a file is open
console.log('-- keys');
const named = `li => li.node.kind === 'stage'
  ? li.node.up.path + ' ' + li.node.up.stages.indexOf(li.node)
  : li.node.name ?? li.node.path`;
const where = `({ hash: decodeURIComponent(location.hash),
  at: (${named})(${focused}),
  open: [...document.querySelectorAll('main li > ul')]
    .map(ul => (${named})(ul.parentElement)),
  view: ${viewing} && ${view}.localName })`;
const walk =
  (to, by = 'j') =>
  async () => {
    for (let i = 0; i < 60; i++) {
      if (await c.evaluate(`${focused} === ${to}`)) return;
      await press(by);
    }
  };
const find = text => async () => {
  await press('/');
  await c.send('Input.insertText', { text });
  await sleep(150);
  await press('Enter');
};
await place('');
// cs's stages as the page read them, for the rows after bare: the next
// stage's first two rows
const [next, after] = await c.evaluate(`(([a, b]) => [a, b].map(li =>
  (${named})(li)))([...${node('cs')}.node.stages[${bare + 1}].kids]
  .slice(0, 2).map(k => k.li ?? { node: k }))`);
const state = (hash, row, open, view = false) => ({
  hash,
  at: row,
  open,
  view,
});
const done = await stored('shelf:done');
const [one, two] = (await ls(course)).map(n => `${course}/${n}`);
for (const [step, what, want, read = where] of [
  [
    walk(node('cs')),
    'j walks to cs, and unfolds nothing it passes',
    state('', 'cs', []),
  ],
  [
    'l',
    'l unfolds a folder in place, the stage left unfolded in it too',
    state('', 'cs', ['cs', `cs ${bare}`]),
  ],
  [
    [],
    'a subject unfolds its stages first',
    stages(subject('cs')).map(() => 'stage'),
    `[...${node('cs')}.querySelectorAll(':scope > ul > .stage')]
      .map(li => li.className)`,
  ],
  [
    'l',
    'l steps in, onto the row it was left on: that stage',
    state('', `cs ${bare}`, ['cs', `cs ${bare}`]),
  ],
  [
    ['h', 'j', 'l', 'l'],
    'l unfolds the next stage, and steps in onto an entry',
    state('', next, ['cs', `cs ${bare + 1}`]),
  ],
  [
    'x',
    'x ticks the entry under the cursor',
    [true, [...done, next]],
    `[${focused}.querySelector('input').checked,
      JSON.parse(localStorage.getItem('shelf:done'))]`,
  ],
  ['j', 'j moves down one row', state('', after, ['cs', `cs ${bare + 1}`])],
  [
    'h',
    'h on an entry goes up onto its stage, and folds it',
    state('', `cs ${bare + 1}`, ['cs']),
  ],
  [
    'h',
    'h on a folded stage goes up onto its folder, and folds that',
    state('', 'cs', []),
  ],
  [
    ['l', 'l'],
    'the cursor is kept per folder: back in cs, it is where it was left',
    state('', `cs ${bare + 1}`, ['cs']),
  ],
  [
    find('essence calculus'),
    'find, then enter, goes where the hit names: into its folder',
    [`#${course}`, posix.basename(course)],
    `[decodeURIComponent(location.hash),
      document.querySelector('main header h1 b')?.textContent]`,
  ],
  [
    [walk(node(one), 'k'), 'l'],
    'l on a file opens it',
    state(`#${one}`, one, [], 'video'),
  ],
  [
    'n',
    'n opens the next file in the folder, the cursor with it',
    state(`#${two}`, two, [], 'video'),
  ],
  ['h', 'h closes it, the cursor on it', state(`#${course}`, two, [])],
]) {
  await act(step);
  await expect(what, read, want);
}

// a book under the cursor, opened: the preview is the viewer, kept. a row:
// what is done, the rule, and whether a file is open, the bar shows, and
// the book is the one that was previewed
await place('#math');
await stage(0);
await act(walk(`document.querySelector('[href="#${polya}"]').closest('li')`));
await settle(`!!${view}.shadowRoot?.querySelector('section')`, true);
await c.evaluate(`${view}.kept = true; 1`);
const book = `[${viewing}, !!document.querySelector('aside nav'),
  ${view}.kept === true]`;
for (const [step, what, want] of [
  [
    'l',
    'a file opened under the cursor is its preview, become the viewer',
    [true, true, true],
  ],
  ['Escape', 'escape closes it, back to the preview', [false, false, true]],
]) {
  await act(step);
  await expect(what, book, want);
}

// dark, then a phone, then a tablet either way up: a step a row, what is
// done, the rule, what is read and the want. dark, a pdf is inverted, and
// i turns it back to paper; on a phone a folder is the pane alone and a
// file the viewer alone; the viewer gets most of a tablet's screen
const inverted = `getComputedStyle(document.querySelector('aside .pdf'))
  .filter.includes('invert')`;
const box = q => `(b => [b.x, b.y, b.width, b.height])(
  document.querySelector('${q}').getBoundingClientRect())`;
const boxes = `({ pane: ${box('main')}, viewer: ${box('aside')} })`;
const wait = ms => () => sleep(ms);
for (const [step, what, read, want] of [
  [
    [() => theme('dark'), () => open(`#${polya}`)],
    'dark: an epub',
    seen(`!!view.shadowRoot?.querySelector('section')`),
    true,
  ],
  [
    [
      run(`${view}.scrollTop = 2400`),
      wait(500),
      snap('dark-epub'),
      () => open(`#${loney}`),
    ],
    'dark: a pdf is inverted',
    inverted,
    true,
  ],
  [
    [wait(3000), snap('dark-pdf'), 'i'],
    'i turns the pdf back to paper',
    inverted,
    false,
  ],
  [
    [() => builtin(false), () => open(`#${lament}`)],
    'dark: a pdf drawn by pdf.js is inverted',
    inverted,
    true,
  ],
  [
    [
      wait(3000),
      snap('dark-pdfjs'),
      () => builtin(true),
      () => place('#math'),
    ],
    'closed, the bar goes with what was open',
    `!!document.querySelector('aside nav')`,
    false,
  ],
  [
    [
      wait(500),
      snap('dark-pane'),
      () => theme('light'),
      () => size(390, 844),
      snap('narrow-pane'),
      () => place(`#${course}`),
    ],
    'narrow: a folder is the pane alone',
    hidden('aside'),
    true,
  ],
  [
    [],
    'narrow: the row under the cursor is in view',
    `(r => r.top >= 0 && r.bottom <= innerHeight)(
      document.querySelector('.focus').getBoundingClientRect())`,
    true,
  ],
  [
    [snap('narrow-folder'), () => open(`#${loney}`)],
    'narrow: a file is the viewer alone',
    `[${view}.localName, ${hidden('main')}]`,
    ['iframe', true],
  ],
  [
    [],
    'narrow: the viewer bar fits',
    `document.querySelector('nav').scrollWidth <= innerWidth`,
    true,
  ],
  [
    [wait(3000), snap('narrow-file'), () => size(1333, 800), wait(300)],
    'landscape: the viewer is beside the pane, and wider',
    boxes,
    ({ pane, viewer }) => viewer[2] > 1.5 * pane[2],
  ],
  [
    [() => size(800, 1333), wait(300)],
    'portrait: the viewer is on top, and taller than the pane below',
    boxes,
    ({ pane, viewer }) =>
      viewer[1] === 0 && pane[1] >= viewer[3] && viewer[3] > pane[3],
  ],
]) {
  await act(step);
  await expect(what, read, want);
}
await shot('portrait');
check(
  'no errors, exceptions or downloads; each 404 is a path not on disk',
  problems,
  [],
);

// -- steps --
// the tree the steps walk, in sys's own words: a folder an object, a file
// its text. each part is there for a rule the steps name where they use it
const rules =
  'abstraction addressability beauty canonical check clean cloning ' +
  'consistency core entrypoint example explicit grammar human ' +
  'interoperability jargon loop measurefirst medium metacircular metaphor ' +
  'model modifiability naming onechange outline pyramid readable reader ' +
  'reference revisit rewrite root simple smooth structure symmetry terse ' +
  'understand visualization';
const terse =
  'suckless: perfection is reached by removing, not adding.\n' +
  'the test: delete the line. if the meaning survives, it was noise.\n';
const lines = (...all) => all.join('\n') + '\n';
const tree = {
  sys: {
    book: {
      'book.epub': readFileSync(`${library}/${polya}`),
      'book.md': lines('# Book', '', 'The browser shows, the terminal does.'),
    },
    build: lines('#!/usr/bin/env bash', '', 'cd "$(dirname "$0")"'),
    design: {
      'page.md': lines(
        '# page',
        '',
        'The browser shows, the terminal does, and a page keeps no state;',
        'the shelf only reads, on purpose. A server that speaks the file',
        'verbs was not taken: it needs writes off unless asked, localhost',
        'only, and a header only the shelf sends. Wait for an app only for',
        'meaning across files, who uses this field or where it is defined.',
        '',
        '## node',
        '',
        "The node is the contract, page.html's, frozen; its checker is the",
        'oracle. Look comes from nesting alone: a node holding nodes is a',
        'card, one holding none a row.',
        '',
        '### heading',
        '',
        'The first child: what find and the box list read.',
        '',
        '### edge',
        '',
        'A glyph.',
        '',
        '### edge',
        '',
        'A count.',
        '',
        '## renderer',
        '',
        'A renderer is a function from one file to nodes; the engine, keys,',
        'folds, find and the address, knows no kind. A kind that needs a',
        'parser gets a generator and a page of its own, as page/py,',
        'page/diff and page/todo do; a kind that is only text stays in the',
        "shelf's outline. Each page stays one file and carries its parts by",
        'assembly, as tangle stitches go, not by a runtime library.',
        '',
        '```sh',
        '# the map of a page: its parts, by their marks',
        "grep -n -- '-- [a-z]* --' page.html",
        '```',
        '',
        'the refactor',
        '------------',
        '',
        '    1  node contract              built in the shelf',
        '    2  node shape                 built in the shelf',
        '    3  python heading             built in the shelf',
        '    4  python edge                built in page/py',
        '    5  python folds               dropped, for a page hides nothing',
        '    6  python body                built in page/py',
        '    7  retire the ring            open',
        '',
        'Not taken, for each hides code the reader wants whole or puts a',
        'second structure beside the outline: structograms, skeletons, exit',
        'tables, treemaps, call graphs, arcs, a pill on every row.',
      ),
      studio: lines(
        'studio: the idea, in six lines',
        '',
        'The goal, first: one outline, two renderers',
        '  sys has grown pieces that each read and draw notes their own way.',
        '  The first goal is fewer.',
        '',
        'Built on sys, not beside it',
        '  The studio is ed, fm and the rest of sys; studio, the program,',
        '  only lays them out.',
        '',
        'A new idea fits if it is a lens on a thing, or a verb the terminal',
        'runs.',
        '',
        'Open',
        '  - may the shelf start a run itself, or does that stay in the',
        '    terminal?',
      ),
      view: lines(
        'view',
        '====',
        '',
        'A program says what to show as nodes; a view draws them and hands',
        'back what the person did.',
        '',
        'Messages, not calls',
        '-------------------',
        '',
        'A program and its view pass only plain data: in one process a call',
        'whose arguments are data, down a pipe or a socket a JSON line each.',
        '',
        'Who holds what',
        '--------------',
        '',
        'program  the data, the cursor and the selection.',
        'view     how it shows: a folder as rows or as thumbs.',
      ),
    },
    medium: {
      'deck.html': lines('<!doctype html>', '<title>deck</title>'),
      page: {
        'change.diff': lines(
          'diff --git a/medium/page/README b/medium/page/README',
          'index 1111111..2222222 100644',
          '--- a/medium/page/README',
          '+++ b/medium/page/README',
          '@@ -1,2 +1,3 @@',
          ' # page',
          '-the lens makers.',
          "+the studio's lens makers. Each reads a file and writes a page",
          '+of nodes.',
          'diff --git a/design/view b/design/view',
          'new file mode 100644',
          'index 0000000..3333333',
          '--- /dev/null',
          '+++ b/design/view',
          '@@ -0,0 +1 @@',
          '+view: a program and its view, and the messages between them',
        ),
        'diff.html': lines('<!doctype html>', '<title>diff</title>'),
        'diff.md': lines('# what changed, in a line'),
        'engine.js': lines(
          '// -- engine --',
          "const up = d => d.parentElement.closest('details[id]');",
        ),
        'looks.toml': lines(
          "# how each kind looks, the view's own table",
          '[looks]',
          'title = "bold"',
          'addr = "underline"',
        ),
        'node.py': lines(
          '"""a page of a python file: its classes and defs as page.html\'s ' +
            'nodes."""',
          'import ast',
          '',
          'TAB = 4',
          '',
          '',
          '# -- read --',
          'class Def:',
          '    """a class or a def, and what it holds."""',
          '',
          '    def __init__(self, node: ast.AST,',
          '                 id: str):',
          '        self.node = node',
          '        self.id = id',
          '',
          '    @property',
          '    def lines(self):',
          '        return self.node.end_lineno - self.node.lineno + 1',
          '',
          '    @lines.setter',
          '    def lines(self, value):',
          '        self.node.end_lineno = self.node.lineno + value - 1',
          '',
          '',
          'def outline(tree: ast.Module) -> list[Def]:',
          '    def walk(owner, prefix: str) -> list[Def]:',
          '        return []',
          '',
          "    return walk(tree, '')",
          '',
          '',
          'def new_id(name: str, taken: set[str]) -> str:',
          '    """the name, or with -2, -3 if it is taken."""',
          '    return name',
          '',
          '',
          '# -- draw --',
          'def page(',
          '    path,',
          '    source: str,',
          "    template='page.html, the medium\\'s',",
          '    *marks,',
          '    key=lambda d: d.id,',
          '    **found,',
          ') -> str:',
          '    return template',
          '',
          '',
          '@cached(',
          "    'held',",
          '    size=2,',
          ')',
          'def held(defs, owner, end: str, lines, marks) -> str:',
          '    return end',
          '',
          '',
          'async def node(d: Def, lines, marks) -> str:',
          '    """the node of a def: its heading, edge and body."""',
          '    return d.id',
          '',
          '',
          'def heading(n) -> str:',
          '    return n.name',
          '',
          '',
          'def hover(n, lines) -> str:',
          '    return lines[n.lineno - 1]',
          '',
          '',
          'def skyline(n, lines) -> str:',
          "    return ''",
          '',
          '',
          'def esc(text: str) -> str:',
          '    return text',
          '',
          '',
          '# -- lens --',
          'def tree(name: str, source: str) -> list:',
          '    def part(d: Def) -> dict:',
          "        return {'id': d.id}",
          '',
          '    return []',
        ),
        README: lines(
          '# page',
          '',
          "the studio's lens makers. Each reads a file and writes a page of",
          'nodes.',
          '',
          '## list',
          '',
          'a note, a folder or a page, read into the one list: lisp, ' +
            'or --json',
          '',
          '## py',
          '',
          'a python file: its classes and defs, the source as written; -t,',
          'its tree, which the lens reads',
          '',
          '## diff',
          '',
          'a diff: its files and hunks',
          '',
          '## run.mjs',
          '',
          'the check, for any page made on page.html',
        ),
        shots: { 'page-wide.png': '' },
        'tree.py': lines(
          'class Tree:',
          "\tdef part(self, d, owner=''):",
          '\t\t"""a def as the lens reads it."""',
          '\t\treturn d',
        ),
      },
      // the page's own style, as a file of its own
      'style.css': lines(
        ...readFileSync(page, 'utf8')
          .split('\n')
          .filter((l, i, all) => {
            const from = all.findIndex(l => l.trim() === '<style>');
            return i > from && i < all.findIndex(l => l.trim() === '</style>');
          }),
      ),
      'todo.html': lines('<!doctype html>', '<title>todo</title>'),
    },
    'page.html': readFileSync(new URL('../page.html', import.meta.url)),
    rule: {
      general: Object.fromEntries(
        rules.split(' ').map(r => [r, r === 'terse' ? terse : '']),
      ),
    },
  },
};
// the tree listed, a path a line, as git ls-files has it: a text longer
// than the screen
const listed = (folder, at = '') =>
  Object.entries(folder).flatMap(([name, part]) =>
    part.constructor === Object
      ? listed(part, `${at}${name}/`)
      : [`${at}${name}`],
  );
// a pdf, page.html printed
await navigate(`file://${new URL('../page.html', import.meta.url).pathname}`);
tree.sys.medium.page['page.pdf'] = Buffer.from(
  (await c.send('Page.printToPDF')).data,
  'base64',
);
tree.sys['files.txt'] = lines(...listed(tree));
// written under dir, a folder an object and a file its text
const write = async (dir, folder) => {
  await mkdir(dir, { recursive: true });
  for (const [name, part] of Object.entries(folder))
    await (part.constructor === Object
      ? write(`${dir}/${name}`, part)
      : writeFile(`${dir}/${name}`, part));
};
const written = `${tmpdir()}/shelfsteps`;
await rm(written, { recursive: true, force: true });
await write(written, tree);
const fixture = await serve(written);
// the medium, read only, for page.html's own ? and the sources
const med = await serve(new URL('..', import.meta.url).pathname);
// the parts of the tree the steps name: the place; a folder of folders;
// the page's kinds under it, among them a leaf headed by #, python, a diff
// and a folder in a folder; md; a short folder; a text longer than the
// screen; a page in a frame; a script; a folder of over 30 rows
const home = 'sys',
  medium = 'sys/medium',
  makers = 'sys/medium/page',
  readme = 'sys/medium/page/README',
  nodepy = 'sys/medium/page/node.py',
  treepy = 'sys/medium/page/tree.py',
  diff = 'sys/medium/page/change.diff',
  shotsdir = 'sys/medium/page/shots',
  design = 'sys/design',
  pagemd = 'sys/design/page.md',
  listing = 'sys/files.txt',
  pagehtml = 'sys/page.html',
  build = 'sys/build',
  rule = 'sys/rule',
  general = 'sys/rule/general';
const url = path => `${fixture}#${path}`;
// page.md's headings, in order: a duplicate, and a line underlined last
const pageheads = [
  'page',
  'node',
  'heading',
  'edge',
  'edge',
  'renderer',
  'the refactor',
];
// a frame handed the keys, and the keys box, ask for focus: the page has
// it, as a page in front does, though a window opens beside it
await c.send('Emulation.setFocusEmulationEnabled', { enabled: true });

// a page of its own: nothing kept from the last, the screen this wide,
// with touch or a mouse. a file's or a folder's row is found by its path;
// an entry naming the same path is not
async function session(width, touch, tall = width < 600 ? 844 : 900) {
  await navigate('about:blank');
  for (const [s] of served)
    await c.send('Storage.clearDataForOrigin', {
      origin: `http://127.0.0.1:${s.address().port}`,
      storageTypes: 'all',
    });
  await c.send('Emulation.setDeviceMetricsOverride', {
    width,
    height: tall,
    deviceScaleFactor: width < 600 ? 2 : 1,
    mobile: touch,
  });
  await c.send('Emulation.setTouchEmulationEnabled', { enabled: touch });
  // its errors are the problems since it began
  problems.length = 0;
  const js = (f, ...a) => c.evaluate(`(${f})(...${json(a)})`);
  const li = `p => [...document.querySelectorAll('main li.file')]
    .find(li => li.node.path === p)`;
  const cursor = () =>
    js(`() => document.querySelector('.focus')?.parentElement.node?.path`);
  const unfolded = p =>
    js(`p => (li => !!li && li.node.list?.parentNode === li)((${li})(p))`, p);
  // what a step leaves: the hash, the row under the cursor, the folders
  // unfolded and whether a file is open
  const state = () =>
    js(`() => ({ hash: decodeURIComponent(location.hash),
      at: document.querySelector('.focus')?.parentElement.node?.path,
      open: [...document.querySelectorAll('main li.file > ul')]
        .map(ul => ul.parentElement.node.path),
      view: document.body.classList.contains('viewing') })`);
  // j or k until the cursor is on p, once p is a row, as a tap may still
  // be unfolding its folder; it never unfolds what it passes
  const walk = async p => {
    await settle(() => js(`p => !!(${li})(p)`, p), true);
    for (let i = 0; i < 80 && (await cursor()) !== p; i++)
      await press(
        (await js(
          `p => (rows => rows.indexOf((${li})(p).firstChild)
          > rows.indexOf(document.querySelector('.focus')))(
          [...document.querySelectorAll('main .row')])`,
          p,
        ))
          ? 'j'
          : 'k',
      );
  };
  // a tap on what an expression finds, with touch, else a click
  const hit = async at => {
    await poke(at, touch);
    await sleep(120);
  };
  // a tap on a row, or on a part of it
  const tap = (p, part) =>
    hit(
      `(${li})(${json(p)})?.firstChild` +
        (part ? `?.querySelector(${json(part)})` : ''),
    );
  const shown = () =>
    js(`() => document.querySelector('aside > :last-child')?.path`);
  const viewing = () =>
    js(`() => document.body.classList.contains('viewing')`);
  const height = p =>
    js(`p => (${li})(p).firstChild.getBoundingClientRect().height`, p);
  // a url, else the page again: done once the header names the hash's
  // place last, the root's no folder above it
  const load = async url => {
    const at = url ?? (await c.evaluate('location.href'));
    await navigate(url);
    const name = decodeURIComponent(at.split('#')[1] ?? '')
      .split('/')
      .at(-1);
    await settle(
      () =>
        js(`() => (h => h && (${json(name)}
          ? h.querySelector('b')?.textContent === ${json(name)}
          : !h.querySelector('a')))(document.querySelector('main header h1'))
          && document.querySelectorAll('main .row').length > 0`),
      true,
    );
  };
  const find = async text => {
    await press('/');
    await c.send('Input.insertText', { text });
    await sleep(150);
    await press('Enter');
  };
  // a row's tick as it is drawn: shown or not, ticked or not, its glyph
  // and how far from the row's end while shown, where the row's name
  // starts, and whether the path is kept as done
  const mark = p =>
    js(
      `p => {
      const row = (${li})(p).firstChild, r = row.getBoundingClientRect();
      const tick = row.querySelector(':scope > .tick');
      const text = row.querySelector(':scope > .text');
      const shown = getComputedStyle(tick).display !== 'none';
      return { shown, checked: tick.querySelector('input').checked,
        ...(shown ? { glyph: getComputedStyle(tick, '::before').content,
          end: Math.round(r.right - tick.getBoundingClientRect().right) }
          : {}),
        start: Math.round(text.getBoundingClientRect().left - r.left),
        done: JSON.parse(localStorage.getItem('shelf:done') ?? '[]')
          .includes(p) }; }`,
      p,
    );
  // the aside and its view as drawn: what it is, whether it fills the
  // aside under the bar, whether it scrolls, and whether the page does
  const fits = () =>
    js(`() => {
      const aside = document.querySelector('aside').getBoundingClientRect();
      const nav = document.querySelector('aside > nav');
      const bar = nav ? Math.round(nav.getBoundingClientRect().height) : 0;
      const view = document.querySelector('aside > :last-child');
      const r = view.getBoundingClientRect();
      return { path: view.path, kind: view.localName,
        fills: Math.round(r.height) === Math.round(aside.height) - bar,
        under: Math.round(r.top - aside.top) === bar,
        scrolls: view.scrollHeight > view.clientHeight,
        page: document.scrollingElement.scrollHeight <= innerHeight }; }`);
  // opened by its hash: the viewer shows it, done opening
  const open = async url => {
    await navigate(url);
    const name = decodeURIComponent(url.split('#')[1]).split('/').at(-1);
    await settle(
      async () =>
        (await viewing()) &&
        (await js(`() => document.querySelector('aside nav b')
          ?.textContent`)) === name &&
        (await js(`() => document.querySelector('aside > :last-child')
          .textContent`)) !== 'Opening…',
      true,
    );
  };
  // the view's outline: the headings in sight, each open or not, its bullet
  // ringed or not, how many bodies show, and a heading's height. a view
  // with no outline, what it is and its text
  const outlined = () =>
    js(`() => {
      const view = document.querySelector('aside > :last-child');
      if (!view.matches('.outline')) return [view.localName, view.textContent];
      const seen = [...view.querySelectorAll('summary')]
        .filter(s => s.checkVisibility());
      return {
        heads: seen.map(s => s.textContent),
        open: seen.map(s => s.parentElement.open),
        ringed: seen.map(s =>
          getComputedStyle(s, '::before').boxShadow !== 'none'),
        bodies: [...view.querySelectorAll('pre')]
          .filter(p => p.checkVisibility()).length,
        height: Math.round(seen[0].getBoundingClientRect().height),
      }; }`);
  // a tap on a heading of the view; no such heading has none, so the
  // checks after it fail, as they should
  const head = text =>
    hit(`[...document.querySelectorAll('aside summary')]
      .find(s => s.textContent === ${json(text)})`);
  // a scenario: a step a row, what is done, the rule it shows, and what
  // holds after it, the state unless the row reads another
  const rows = async (name, table) => {
    for (const [step, what, want, read = state] of table) {
      await act(step);
      await expect(`${name}: ${what}`, read, want);
    }
  };
  return {
    touch,
    width,
    errors: problems,
    js,
    li,
    cursor,
    unfolded,
    state,
    walk,
    hit,
    tap,
    shown,
    viewing,
    height,
    load,
    mark,
    fits,
    open,
    outlined,
    act,
    rows,
    // the steps a row names
    to: p => () => walk(p),
    on: (p, part) => () => tap(p, part),
    seek: text => () => find(text),
    loading: url => () => load(url),
    opening: url => () => open(url),
    heading: text => () => head(text),
    tool: key => () =>
      hit(`document.querySelector('aside nav [data-key=${key}]')`),
    close: () => hit(`document.querySelector('aside nav > a:not([rel])')`),
  };
}
// the state a step leaves: the row under the cursor, the folders unfolded
// and the hash, the place unless a file is open
const at = (row, open, hash = `#${home}`, view = false) => ({
  hash,
  at: row,
  open,
  view,
});

// the tree by keys: a folder unfolds in place, the cursor kept per folder,
// a file opens, find reveals a hit, and h at the top goes up
async function bykeys(s, tag) {
  const wide = s.width >= 800;
  await s.load(url(home));
  check(
    `${tag}: pointer is ${s.touch ? 'coarse' : 'fine'}`,
    await s.js(`() => matchMedia('(pointer: coarse)').matches`),
    s.touch,
  );
  const preview = (what, path) => (wide ? [[[], what, path, s.shown]] : []);
  await s.rows(`${tag} keys`, [
    [
      s.to(medium),
      'j walks to medium, and unfolds nothing it passes',
      at(medium, []),
    ],
    ['l', 'l unfolds medium in place, the cursor on it', at(medium, [medium])],
    ...preview(
      'the right shows the folder under the cursor, its card',
      medium,
    ),
    [
      'l',
      'l on an unfolded folder steps in, onto its first row',
      at(`${medium}/deck.html`, [medium]),
    ],
    [s.to(makers), 'j walks to page', at(makers, [medium])],
    ['l', 'l unfolds page inside medium', at(makers, [medium, makers])],
    [
      ['l', s.to(readme)],
      'l steps in, and j walks to its README',
      at(readme, [medium, makers]),
    ],
    ...preview('the right previews the file under the cursor', readme),
    [
      [],
      `a row is ${s.touch ? 40 : 30}px`,
      s.touch ? 40 : 30,
      () => s.height(readme),
    ],
    [
      [snap(`${s.width}-keys-unfolded`), 'h'],
      'h on a file goes up onto page, and folds it',
      at(makers, [medium]),
    ],
    [
      'h',
      'h on a folded folder goes up onto medium, and folds it',
      at(medium, []),
    ],
    ['Enter', 'enter unfolds', at(medium, [medium])],
    ['Enter', 'enter folds', at(medium, [])],
    [
      ['l', 'l'],
      'stepping back in lands on the row it was left on',
      at(makers, [medium]),
    ],
    [['l', 'l'], 'and so on down', at(readme, [medium, makers])],
    [
      'l',
      'l on a file opens it',
      at(readme, [medium, makers], `#${readme}`, true),
    ],
    [
      [snap(`${s.width}-keys-open`), 'h'],
      'h closes it, the tree as it was, the cursor on it',
      at(readme, [medium, makers]),
    ],
    [
      ['h', 'h', s.seek('shots')],
      'find: a folder hit is unfolded where it is, the place kept',
      at(shotsdir, [medium, makers, shotsdir]),
    ],
    [
      ['h', 'h', 'h', s.seek('node.py')],
      'find: a file hit under folded folders unfolds them, and opens',
      at(nodepy, [medium, makers], `#${nodepy}`, true),
    ],
    [
      'h',
      'find: closed, the place is still sys',
      at(nodepy, [medium, makers]),
    ],
    [
      ['h', 'h', 'k', 'h', 'h', 'h'],
      'h at the top goes to the folder above, onto its row',
      at(home, [], ''),
    ],
  ]);
  check(`${tag} keys: no page errors`, s.errors, []);
}

// the tree by taps: a folder unfolds and folds, and a file opens at the
// first tap, at every width
async function bytaps(s, tag) {
  await s.load(url(home));
  await s.rows(`${tag} taps`, [
    [
      s.on(medium),
      'a tap unfolds medium, the cursor on it',
      at(medium, [medium]),
    ],
    [s.on(makers), 'a tap unfolds page', at(makers, [medium, makers])],
    [
      [snap(`${s.width}-taps-unfolded`), s.on(readme)],
      'the first tap on a file opens it, the cursor there',
      at(readme, [medium, makers], `#${readme}`, true),
    ],
    ...(s.width < 800
      ? [
          [
            [],
            'open, the viewer is the screen',
            [false, true],
            `['main', 'aside'].map(q =>
                document.querySelector(q).checkVisibility())`,
          ],
        ]
      : []),
    [
      [snap(`${s.width}-taps-open`), s.close],
      'close leaves the cursor on it',
      at(readme, [medium, makers]),
    ],
    [['h', 'h'], 'h h folds page, then medium', at(medium, [])],
    [
      s.on(medium),
      'a tap on a folded folder unfolds it',
      at(medium, [medium]),
    ],
    [s.on(medium), 'a tap on an unfolded folder folds it', at(medium, [])],
  ]);
  check(`${tag} taps: no page errors`, s.errors, []);
}

// a subject's stages unfold in place, and h on an entry folds its stage
async function staged(s, tag) {
  await s.load(`${shelf}#math`);
  await s.rows(`${tag} subject`, [
    [
      [],
      'math lists its stages',
      stages(subject('math')).length,
      `document.querySelectorAll('main li.stage').length`,
    ],
    [
      run(`document.querySelector('main li.stage > .row').click()`),
      'a tap unfolds a stage in place',
      true,
      `!!document.querySelector('main li.stage > ul li.entry')`,
    ],
    [
      ['j', 'h'],
      'h on an entry goes up onto its stage and folds it',
      [true, false],
      `[!!${focused}?.matches('li.stage'),
        !!document.querySelector('main li.stage > ul')]`,
    ],
  ]);
  check(`${tag} subject: no page errors`, s.errors, []);
}

// a file outside a subject has no tick column; x ticks it and a ✓ shows at
// its edge, only while it is ticked; a tap on the ✓ unticks it. in a
// subject an entry keeps its tick in a column, its ticks counted t/n, and
// an entry with no title ticks under its path, as the file it names does
async function ticks(s, tag) {
  await s.load(url(home));
  // the cursor goes there by keys, as a tap opens it
  await s.act([s.on(medium), s.on(makers), s.to(readme)]);
  const up = { shown: false, checked: false, start: 10, done: false };
  const ticked = {
    shown: true,
    checked: true,
    glyph: '"✓"',
    end: 10,
    start: 10,
    done: true,
  };
  const mark = () => s.mark(readme);
  await s.rows(`${tag} tick`, [
    [[], 'a file has no tick column; its name starts the row', up, mark],
    ['x', "x ticks it, and a ✓ shows at the row's edge", ticked, mark],
    [
      [snap(`${s.width}-tick-file`), 'x'],
      'x again unticks it, and the ✓ goes',
      up,
      mark,
    ],
    [
      ['x', s.on(readme, ':scope > .tick')],
      'a tap on the ✓ unticks it, and opens nothing',
      [up, false],
      async () => [await mark(), await s.viewing()],
    ],
    [['x', s.loading()], 'the ✓ survives a reload', ticked, mark],
  ]);
  check(`${tag} tick: no page errors`, s.errors, []);

  // cs's entry with no title naming a file two folders down, the stage it
  // is under, and the folder its file is in
  await s.load(`${shelf}#cs`);
  const pair = (
    await s.js(`() => [...document.querySelectorAll('main li.stage')]
    .flatMap((li, i) => li.node.kids.filter(k => k.kind === 'entry'
      && !k.title && k.name?.startsWith('cs/')).map(k => [i, k.name]))`)
  ).find(
    ([, p]) =>
      p.split('/').length === 3 &&
      existsSync(`${library}/${p}`) &&
      statSync(`${library}/${p}`).isFile(),
  );
  check(`${tag} tick: cs has an entry with no title, naming a file`, !!pair);
  if (!pair) return;
  const [i, name] = pair;
  const stage = `document.querySelectorAll('main li.stage')[${i}]`;
  const entry = `${stage}.querySelector('li.entry input[name="${name}"]')`;
  const count = `${stage}.firstChild.dataset.count`;
  // the file's row drawn first, so the entry's tick must reach a row
  // already shown
  await s.act([
    s.on(name.split('/').slice(0, 2).join('/')),
    run(`${stage}.firstChild.click()`),
  ]);
  await settle(`!!${entry}`, true);
  const before = await c.evaluate(count);
  const [t, n] = before.split('/').map(Number);
  await s.rows(`${tag} tick`, [
    [
      [],
      "an entry keeps its tick in a column, at the row's start",
      [10, 24],
      `(r => [Math.round(r.tick.left - r.row.left),
          Math.round(r.tick.width)])({
          row: ${entry}.closest('.row').getBoundingClientRect(),
          tick: ${entry}.closest('.tick').getBoundingClientRect() })`,
    ],
    [
      () => s.hit(`${entry}.closest('.tick')`),
      `a tap on it ticks it, and its stage counts ${t + 1}/${n}`,
      `${t + 1}/${n}`,
      count,
    ],
    [
      [],
      'the file it names, in its folder, shows the ✓',
      { ...ticked, start: 10 },
      () => s.mark(name),
    ],
    [
      [snap(`${s.width}-tick-subject`), s.on(name, ':scope > .tick')],
      'a tap on that ✓ unticks both',
      [before, false, false],
      async () => [
        await c.evaluate(count),
        await s.js(`() => ${entry}.checked`),
        (await s.mark(name)).done,
      ],
    ],
  ]);
  check(`${tag} tick: no page errors`, s.errors, []);
}

// the view fills the aside under the bar, the bar there or not: a page's
// frame previewed is as tall as the aside, a long text scrolls in it, not
// the page, where a preview fits; and a page opened fills the aside under
// its bar
async function frames(s, tag) {
  const previews = s.width >= 800;
  await s.load(url(home));
  const fit = (path, kind, scrolls) => ({
    path,
    kind,
    fills: true,
    under: true,
    scrolls,
    page: true,
  });
  await s.rows(`${tag} frame`, [
    ...(previews
      ? [
          [
            s.to(pagehtml),
            "previewed, a page's frame is as tall as the aside",
            fit(pagehtml, 'iframe', false),
            s.fits,
          ],
          [
            [snap(`${tag}-frame-preview`), s.to(listing)],
            'previewed, a long text scrolls in the aside, not the page',
            fit(listing, 'pre', true),
            s.fits,
          ],
        ]
      : []),
    [
      s.on(pagehtml),
      'opened, it fills the aside under the bar',
      fit(pagehtml, 'iframe', false),
      async () => ((await s.viewing()) ? s.fits() : null),
    ],
  ]);
  await shot(`${tag}-frame-open`);
  check(`${tag} frame: no page errors`, s.errors, []);
}

// a folder's card under the cursor: math/elem's, longer than the aside,
// scrolls in it, its top in view
async function card(s, tag) {
  await s.load(`${shelf}#math`);
  await c.evaluate(`document.querySelector('main li.stage > .row').click()`);
  // each row is typed as its lookup comes back, in no set order: the
  // first folder is known once the stage's lookups are done
  await settle(
    `document.querySelector('main li.stage')
      .node.marked?.then(() => true)`,
    true,
  );
  const folder = await s.js(`() => [...document.querySelectorAll(
    'li.stage li.entry > .row')].find(r => r.dataset.type === 'folder')
    .parentElement.node.path`);
  await s.rows(`${tag} card`, [
    [
      s.to(folder),
      'previewed, a long card scrolls in the aside, its top in view',
      {
        path: folder,
        kind: 'div',
        fills: true,
        under: true,
        scrolls: true,
        page: true,
      },
      s.fits,
    ],
  ]);
  await shot(`${tag}-card`);
  check(`${tag} card: no page errors`, s.errors, []);
}

// a text with headings opens as an outline, folded at first to its
// headings: the top open, the rest shut and ringed; a tap unfolds one and
// folds it again; the file's bar folds the whole
async function outlines(s, tag) {
  await s.open(url(readme));
  const heads = ['page', 'list', 'py', 'diff', 'run.mjs'];
  const row = s.touch ? 40 : 30;
  const folded = open => ({
    heads,
    open,
    ringed: open.map(o => !o),
    bodies: open.filter(Boolean).length,
    height: row,
  });
  const phone = s.width < 800;
  const bar = async () => ({
    own: await s.js(`() => !!document.querySelector(
      'aside .outline :is(button, .folds)')`),
    open: (await s.outlined()).open,
  });
  await s.rows(`${tag} outline`, [
    [
      [],
      'a leaf headed by # opens as an outline, folded at first: the top ' +
        'open, the rest shut and ringed, one body shown, a heading a row',
      folded([true, false, false, false, false]),
      s.outlined,
    ],
    [
      s.heading('list'),
      'a tap unfolds a heading: its lines show, its ring goes',
      folded([true, true, false, false, false]),
      s.outlined,
    ],
    [
      [],
      phone
        ? 'on a phone a block keeps its columns, and scrolls across'
        : 'wide, a block wraps',
      phone ? ['pre', true] : ['pre-wrap', false],
      `(p => p && [getComputedStyle(p).whiteSpace,
        p.scrollWidth > p.clientWidth])([...document.querySelectorAll(
        'aside .outline summary')].find(s => s.textContent === 'list')
        ?.parentElement.querySelector(':scope > div > pre'))`,
    ],
    [
      [snap(`${tag}-outline`), s.heading('list')],
      'a tap again folds it',
      folded([true, false, false, false, false]),
      s.outlined,
    ],
    [
      s.tool('e'),
      "the file's bar expands all; the outline holds no bar of its own",
      { own: false, open: [true, true, true, true, true] },
      bar,
    ],
    [
      s.tool('c'),
      "and the file's bar collapses all",
      { own: false, open: [false] },
      bar,
    ],
  ]);
  check(`${tag} outline: no page errors`, s.errors, []);
}

// the other headings: underlined, bare lines, md's # with a fence; a
// script and a leaf with no headings stay text; and the preview is the
// viewer, its folds kept when it opens
async function others(s, tag) {
  const outline = `(v => v.matches('.outline')
      ? (seen => ({ heads: seen.map(s => s.textContent),
        open: seen.map(s => s.parentElement.open) }))(
        [...v.querySelectorAll('summary')].filter(s => s.checkVisibility()))
      : [v.localName, v.textContent])(
      document.querySelector('aside > :last-child'))`;
  await s.rows(`${tag} outline`, [
    [
      s.opening(url(`${design}/view`)),
      'a leaf with underlined headings, by them',
      {
        heads: ['view', 'Messages, not calls', 'Who holds what'],
        open: [true, false, false],
      },
      outline,
    ],
    [
      s.opening(url(`${design}/studio`)),
      'a leaf with bare lines for headings, by them; a line with a stop ' +
        'at its end is none',
      {
        heads: [
          'studio: the idea, in six lines',
          'The goal, first: one outline, two renderers',
          'Built on sys, not beside it',
          'Open',
        ],
        open: [false, false, false, false],
      },
      outline,
    ],
    [
      s.opening(url(pagemd)),
      'md by its # levels, a line underlined a heading',
      {
        heads: pageheads,
        open: [true, true, false, false, false, false, false],
      },
      outline,
    ],
    [
      [],
      'a # in a fenced block is a line, no heading',
      [true, false],
      `[[...document.querySelectorAll('aside .outline pre')]
          .some(p => p.textContent.includes('# the map of a page')),
          [...document.querySelectorAll('aside summary')]
          .some(s => s.textContent.includes('the map of a page'))]`,
    ],
    [
      s.opening(url(build)),
      'a script, #! first, stays text',
      ['pre', tree.sys.build],
      outline,
    ],
    [
      s.opening(url(`${general}/terse`)),
      'a leaf with no headings stays text',
      ['pre', terse],
      outline,
    ],
    [
      [
        s.loading(url(home)),
        s.on(medium),
        s.on(makers),
        s.to(readme),
        () => settle(`!!document.querySelector('aside .outline')`, true),
        s.heading('list'),
        run(`document.querySelector('aside > :last-child').mine = 1`),
        s.on(readme),
        () => settle(s.viewing, true),
      ],
      'previewed, opened: the same view, its folds kept',
      [true, 1],
      `(v => [[...v.querySelectorAll('details')][1].open,
          v.mine])(document.querySelector('aside > :last-child'))`,
    ],
  ]);
  check(`${tag} others: no page errors`, s.errors, []);
}

// md's nodes, design/page's refactor, step 1: each heading a page's node,
// its id the path of the headings down to it, a duplicate -2. the keys
// reach each and nothing else: a component's own details has no id, and
// is passed by. the heading is the summary's first child, what the box
// lists, and a figure after it sits at the edge. an id leaves the shelf's
// own alone
async function nodes(s, tag) {
  const ids = [
    'page',
    'page/node',
    'page/node/heading',
    'page/node/edge',
    'page/node/edge-2',
    'page/renderer',
    'page/the-refactor',
  ];
  const heads = pageheads;
  const focus = `document.querySelector('aside .outline details.focus')?.id`;
  await s.rows(`${tag} node`, [
    [
      s.opening(url(pagemd)),
      "md's ids, each the path of its headings, a duplicate -2; each " +
        "heading the summary's first child",
      { ids, heads },
      `(nodes => ({ ids: nodes.map(d => d.id),
          heads: nodes.map(d => d.querySelector(
            ':scope > summary > :first-child')?.textContent) }))(
          [...document.querySelectorAll('aside > :last-child details[id]')])`,
    ],
    // a details with no id put in the first node's lines is no node: the
    // keys pass it by
    [
      [
        run(`document.querySelector('aside .outline details[id] > div')
          .prepend(Object.assign(document.createElement('details'),
            { innerHTML: '<summary>own</summary>' }))`),
        'Tab',
        'e',
      ],
      'tab, then e: the keys on the first heading',
      ids[0],
      focus,
    ],
    ...ids
      .slice(1)
      .map(id => [
        'j',
        `j reaches ${id}, past a component's own details`,
        id,
        focus,
      ]),
    // a figure after the heading sits at the summary's right, and the box
    // lists the headings without it
    [
      run(`document.querySelector('aside .outline summary')
        .appendChild(document.createElement('small')).textContent = '9'`),
      'a figure after the heading sits at the edge',
      0,
      `(summary => Math.round(summary.getBoundingClientRect()
          .right - summary.lastChild.getBoundingClientRect().right))(
          document.querySelector('aside .outline summary'))`,
    ],
    [
      '/',
      'the box lists the headings, not what is at the edge',
      heads,
      `[...document.querySelectorAll('dialog[open] li > span')]
          .map(e => e.textContent)`,
    ],
    // a heading Book is #book, as the template an epub is drawn in is: an
    // epub previewed after it opens
    [
      [
        'Escape',
        s.loading(url('sys/book')),
        s.to('sys/book/book.md'),
        () => settle(`!!document.querySelector('aside .outline')`, true),
        s.to('sys/book/book.epub'),
      ],
      'an epub previewed after a heading Book opens: an id leaves the ' +
        "shelf's own alone",
      'article',
      `document.querySelector('aside > :last-child').localName`,
    ],
  ]);
  check(`${tag} node: no page errors`, s.errors, []);
}

// every kind's node one shape, design/page's refactor, step 2: a diff's
// file is headed by its path, its status and +n −m the figures at its
// edge, a gap apart, its id its path's, no count in it
async function shapes(s, tag) {
  await s.rows(`${tag} shape`, [
    [
      s.opening(url(diff)),
      "a diff's file is headed by its path, its status and +n −m at its " +
        "edge; its id its path's, no count in it; a hunk under it",
      [
        ['medium-page-readme', 'medium/page/README', 'M', '+2', '−1'],
        ['medium-page-readme/1-2-1-3', '@@ -1,2 +1,3 @@'],
        ['design-view', 'design/view', 'A', '+1', '−0'],
        ['design-view/0-0-1', '@@ -0,0 +1 @@'],
      ],
      `[...document.querySelectorAll(
          'aside > :last-child details[id]')].map(d => [d.id,
          ...[...d.querySelector(':scope > summary').children].map(e =>
            e.textContent)])`,
    ],
    // the last figure at the summary's right, each a gap from the one
    // before it
    [
      [],
      "a diff's figures sit at the edge, a gap apart",
      gaps =>
        gaps?.length === 4 && gaps[0] === 0 && gaps.slice(1).every(g => g > 0),
      `(boxes => [boxes[0].right - boxes.at(-1).right,
          ...boxes.slice(2).map((b, i) => b.left - boxes[i + 1].right)]
          .map(Math.round))([document.querySelector(
          'aside .outline summary'), ...document.querySelector(
          'aside .outline summary').children].map(e =>
          e.getBoundingClientRect()))`,
    ],
  ]);
  check(`${tag} shape: no page errors`, s.errors, []);
}

// python, as page/py reads it, design/page's refactor, step 3: its
// preamble, marks, classes and defs nested as python nests them, each id
// its qualified name, a duplicate -2, all in sight at first; the code
// before the first def one node, shut; each heading as its code says it,
// hovered as written, then its docstring; a tap opens a def's body,
// dedented. python's own ast heads them so
async function python(s, tag) {
  const preamble =
    '"""a page of a python file: its classes and defs as page.html\'s ' +
    'nodes."""';
  // each node: its depth, its id, and whether it is in sight
  const outline = [
    [0, 'a-page-of-a-python-file-its-classes-and-defs-as-page-html-s-nodes'],
    [0, 'read'],
    [1, 'Def'],
    [2, 'Def.__init__'],
    [2, 'Def.lines'],
    [2, 'Def.lines-2'],
    [1, 'outline'],
    [2, 'outline.walk'],
    [1, 'new_id'],
    [0, 'draw'],
    [1, 'page'],
    [1, 'held'],
    [1, 'node'],
    [1, 'heading'],
    [1, 'hover'],
    [1, 'skyline'],
    [1, 'esc'],
    [0, 'lens'],
    [1, 'tree'],
    [2, 'tree.part'],
  ];
  // a rule a row: the node it shows on, its heading and its hover
  const signs = [
    [
      'Def',
      'a class by its name; hovered, its docstring',
      'class Def',
      'class Def:\n\na class or a def, and what it holds.',
    ],
    [
      'Def.__init__',
      'a signature over two lines is one line, self let go',
      'def __init__(node, id)',
      'def __init__(self, node: ast.AST,\n             id: str):',
    ],
    [
      'Def.lines',
      'a decorator keeps to its heading, inline',
      '@property def lines()',
      '@property\ndef lines(self):',
    ],
    [
      'Def.lines-2',
      'a def named twice, a property and its setter',
      '@lines.setter def lines(value)',
      '@lines.setter\ndef lines(self, value):',
    ],
    [
      'outline.walk',
      'a def in a def',
      'def walk(owner, prefix)',
      'def walk(owner, prefix: str) -> list[Def]:',
    ],
    [
      'new_id',
      'a def, hovered: its signature as written, then its docstring',
      'def new_id(name, taken)',
      'def new_id(name: str, taken: set[str]) -> str:\n\n' +
        'the name, or with -2, -3 if it is taken.',
    ],
    [
      'page',
      'a signature over lines is one line, its annotations let go, a ' +
        'default over 10 characters =…',
      'def page(path, source, template=…, *marks, key=…, **found)',
      [
        'def page(',
        '    path,',
        '    source: str,',
        "    template='page.html, the medium\\'s',",
        '    *marks,',
        '    key=lambda d: d.id,',
        '    **found,',
        ') -> str:',
      ].join('\n'),
    ],
    [
      'held',
      'a decorator over lines is inline, on one line',
      "@cached('held', size=2) def held(defs, owner, end, lines, marks)",
      [
        '@cached(',
        "    'held',",
        '    size=2,',
        ')',
        'def held(defs, owner, end: str, lines, marks) -> str:',
      ].join('\n'),
    ],
    [
      'node',
      'an async def is headed async def',
      'async def node(d, lines, marks)',
      'async def node(d: Def, lines, marks) -> str:\n\n' +
        'the node of a def: its heading, edge and body.',
    ],
  ];
  await s.open(url(nodepy));
  const read = `[...document.querySelectorAll('aside > :last-child summary')]
      .map(s => { let d = 0;
        for (let p = s.parentElement.parentElement.closest('details');
          p; p = p.parentElement.closest('details')) d++;
        return [d, s.parentElement.id, s.checkVisibility(),
          s.textContent.split('\\n')[0].trim(),
          s.firstElementChild.title]; })`;
  const got = await settle(read, all => all.length === outline.length);
  check(
    `${tag} python: its preamble, marks, classes and defs nested as ` +
      'python nests them, each id its qualified name, a duplicate -2, all ' +
      'in sight at first',
    got.map(([d, id, seen]) => [d, id, seen]),
    outline.map(o => [...o, true]),
  );
  for (const [id, rule, heading, hover] of signs)
    check(
      `${tag} python: ${rule}`,
      got.filter(g => g[1] === id).map(g => g.slice(3)),
      [[heading, hover]],
    );
  await s.rows(`${tag} python`, [
    [
      [],
      'the code before the first def is one node, shut, its first line ' +
        'the heading',
      [preamble, 'import ast\n\nTAB = 4', false],
      `(d => [d.firstElementChild.textContent,
          d.querySelector(':scope > div').textContent, d.open])(
          document.querySelector('aside > :last-child > details'))`,
    ],
    [
      [],
      `a one-line heading is a row, ${s.touch ? 40 : 30}px`,
      s.touch ? 40 : 30,
      `Math.round([...document.querySelectorAll('aside summary')]
          .find(s => s.textContent === 'def esc(text)')
          .getBoundingClientRect().height)`,
    ],
    [
      s.heading('@property def lines()'),
      "a tap opens a def's body, dedented",
      'return self.node.end_lineno - self.node.lineno + 1',
      `[...document.querySelectorAll('aside summary')]
          .find(s => s.textContent === '@property def lines()')
          ?.parentElement.querySelector(':scope > div > pre')?.textContent`,
    ],
    [
      [snap(`${tag}-python`), s.opening(url(treepy))],
      'a file indented by tabs nests and reads as one by spaces',
      [
        [0, 'Tree', 'class Tree', 'class Tree:'],
        [
          1,
          'Tree.part',
          "def part(d, owner='')",
          "def part(self, d, owner=''):\n\na def as the lens reads it.",
        ],
      ],
      async () =>
        (await c.evaluate(read)).map(([d, id, , h, hover]) => [
          d,
          id,
          h,
          hover,
        ]),
    ],
  ]);
  check(`${tag} python: no page errors`, s.errors, []);
}

// the keys in the view, wide: an outline's, as page.html's engine has
// them, then a page's own in a frame. the state: whether the view has the
// keys, the heading under its cursor, and each heading open or not
async function keyed(s, tag) {
  const outline = `({ keys: document.querySelector('aside')
      .classList.contains('keys'),
      at: document.querySelector('aside .outline details.focus > summary')
        ?.textContent,
      open: [...document.querySelectorAll('aside .outline details')]
        .map(d => d.open) })`;
  const view = (keys, at, open) => ({ keys, at, open });
  const [t, f] = [true, false];
  await s.open(url(readme));
  await s.rows(`${tag} keys`, [
    [
      'Tab',
      'tab hands the outline the keys, on its first heading',
      view(t, 'page', [t, f, f, f, f]),
      outline,
    ],
    [
      'j',
      'j the next heading in sight',
      view(t, 'list', [t, f, f, f, f]),
      outline,
    ],
    ['k', 'k the one before', view(t, 'page', [t, f, f, f, f]), outline],
    [['j', 'l'], 'l unfolds', view(t, 'list', [t, t, f, f, f]), outline],
    [
      'l',
      'and on an open one steps on',
      view(t, 'py', [t, t, f, f, f]),
      outline,
    ],
    [
      'h',
      'h on a shut one goes up, and folds that',
      view(t, 'page', [f, t, f, f, f]),
      outline,
    ],
    [
      'o',
      'o folds to the outline, as at first',
      view(t, 'page', [t, f, f, f, f]),
      outline,
    ],
    ['e', 'e expands all', view(t, 'page', [t, t, t, t, t]), outline],
    [
      ['j', 'j', 'j', 'z'],
      'z folds the rest',
      view(t, 'diff', [t, f, f, t, f]),
      outline,
    ],
    [
      'c',
      'c collapses all, the cursor up to what shows',
      view(t, 'page', [f, f, f, f, f]),
      outline,
    ],
    [
      ['/', () => c.send('Input.insertText', { text: 'diff' })],
      '/ lists the headings found',
      ['diff'],
      `[...document.querySelectorAll('dialog li')].map(li => li.textContent)`,
    ],
    [
      'Enter',
      'enter goes to one, shown',
      view(t, 'diff', [t, f, f, f, f]),
      outline,
    ],
    [
      'Escape',
      'esc hands them back',
      view(f, 'diff', [t, f, f, f, f]),
      outline,
    ],
    ['j', 'and j moves the tree again', `${makers}/shots`, s.cursor],
    [
      ['k', 'Tab', 'c', 'h'],
      'h at the first heading hands them back, not stuck',
      view(f, 'page', [f, f, f, f, f]),
      outline,
    ],
    [
      ['Tab', 'Shift+Tab'],
      'shift+tab hands them back',
      view(f, 'page', [f, f, f, f, f]),
      outline,
    ],
  ]);
  // the box opens on the heading under the cursor, in sight: python's
  // outline, all open, the cursor on its last heading
  await s.open(url(nodepy));
  await s.rows(`${tag} keys`, [
    [
      [s.tool('e'), 'Tab', ...Array(19).fill('j'), '/'],
      '/ opens on the heading under the cursor, in sight',
      ['def part(d)', true, true],
      `(ol => (li => (([a, b]) => [li.textContent,
          b.top >= a.top, b.bottom <= a.bottom])([ol, li].map(e =>
          e.getBoundingClientRect())))(
          ol.querySelector('[aria-selected=true]')))(
          document.querySelector('dialog[open] ol'))`,
    ],
  ]);
  await s.act('Escape');
  // a page in a frame: the focus handed in, its own keys run. the state:
  // whether the frame has the focus, whether the view has the keys, the
  // page's node under its keys and each node open or not
  await s.open(url(pagehtml));
  const frame = `document.querySelector('aside iframe').contentDocument`;
  await settle(`!!${frame}?.querySelector('details.focus')`, true);
  const page = `({ inside: document.activeElement?.localName === 'iframe',
      keys: document.querySelector('aside').classList.contains('keys'),
      at: ${frame}.querySelector('details.focus > summary').textContent,
      open: [...${frame}.querySelectorAll('details[id]')].map(d => d.open) })`;
  const framed = (inside, at, open) => ({ inside, keys: inside, at, open });
  await s.rows(`${tag} keys`, [
    [
      'Tab',
      'tab hands a page in a frame the focus',
      framed(t, 'What it is', [t, t, f]),
      page,
    ],
    ['j', 'j is its own', framed(t, 'An example', [t, t, f]), page],
    [
      'c',
      "c is the page's own too: all shut",
      framed(t, 'What it is', [f, f, f]),
      page,
    ],
    [
      'Escape',
      'esc hands them back out of the frame',
      framed(f, 'What it is', [f, f, f]),
      page,
    ],
    [
      ['Tab', 'Shift+Tab'],
      'shift+tab out of the frame',
      framed(f, 'What it is', [f, f, f]),
      page,
    ],
    [
      ['Tab', ...Array(20).fill('k'), 'h'],
      "h at a page's first node hands them back, not stuck",
      framed(f, 'What it is', [f, f, f]),
      page,
    ],
  ]);
  check(`${tag} keys: no page errors`, s.errors, []);
}
// on touch, no tab: a tap goes to the pane it lands in. a tap on a heading
// hands the outline the keys, closing gives them back, and a tap in a
// page's frame is the page's own
async function tapped(s, tag) {
  const keys = `[document.querySelector('aside').classList.contains('keys'),
      document.querySelector('aside .outline details.focus > summary')
        ?.textContent]`;
  const first = `document.querySelector('aside iframe').contentDocument
    ?.querySelector('details[id]')`;
  await s.open(url(readme));
  await s.rows(`${tag} keys`, [
    [
      s.heading('list'),
      'a tap on a heading hands the outline the keys, there',
      [true, 'list'],
      keys,
    ],
    [
      [s.close, () => settle(s.viewing, false)],
      "closed, the keys are the tree's",
      false,
      async () => (await c.evaluate(keys))[0],
    ],
    [
      [
        s.opening(url(pagehtml)),
        () => settle(`!!${first}`, true),
        () => s.hit(`${first}.querySelector(':scope > summary')`),
      ],
      "a tap in a page's frame is the page's own: it folds",
      false,
      `${first}.open`,
    ],
  ]);
  check(`${tag} taps: no page errors`, s.errors, []);
}

// what is unfolded is kept across a reload, beside the cursor: folders,
// and a subject's stages; h at the top leaves what it folded folded
async function kept(s, tag) {
  await s.load(url(home));
  await s.rows(`${tag} kept`, [
    [
      [s.on(medium), s.on(makers), s.to(readme), s.loading()],
      'after a reload, medium and page unfolded, the cursor on README',
      at(readme, [medium, makers]),
    ],
    [
      ['h', s.loading()],
      'h folded page; after a reload it is folded, the cursor on it',
      at(makers, [medium]),
    ],
    [
      [s.on(makers), s.on(medium), s.loading()],
      'a folder folded stays folded after a reload',
      at(medium, []),
    ],
    [
      s.on(medium),
      'and keeps what was unfolded under it',
      at(medium, [medium, makers]),
    ],
    [
      [
        s.loading(`${shelf}#math`),
        run(`document.querySelector('main li.stage > .row').click()`),
        s.loading(),
      ],
      'a stage unfolded is unfolded after a reload',
      true,
      `!!document.querySelector('main li.stage > ul')`,
    ],
    [
      [
        s.loading(`${shelf}#`),
        s.on('math'),
        () => place('#math'),
        async () => {
          for (let i = 0; i < 40 && (await s.js(`() => location.hash`)); i++)
            await press('h');
        },
        s.loading(),
      ],
      'h at the top folds the place it leaves, after a reload too',
      ['math', false],
      async () => [await s.cursor(), await s.unfolded('math')],
    ],
  ]);
  check(`${tag} kept: no page errors`, s.errors, []);
}

// what was asked for once a page was in use: no hover tint left by a tap;
// a subject's title atop the tree; a folder's name medium and a file's
// regular, in the ink; a ✓ in an open file's bar; a reload keeps the place
async function answers(s, tag) {
  await s.load(`${shelf}#math`);
  const row = `document.querySelector('main li.stage > ul li.entry > .row')`;
  await s.act([
    run(`document.querySelector('main li.stage > .row').click()`),
    () => settle(`!!${row}?.querySelector('.tick')`, true),
  ]);
  if (s.touch)
    await s.act([
      () => s.hit(`${row}.querySelector('.tick')`),
      () => s.hit(`${row}.querySelector('.tick')`),
    ]);
  else {
    const [x, y] = await s.js(`() => (r => [r.x + r.width / 2,
      r.y + r.height / 2])(${row}.getBoundingClientRect())`);
    await c.send('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y });
  }
  await sleep(150);
  check(
    s.touch
      ? `${tag} hover: a tap leaves no tint behind`
      : `${tag} hover: a pointer over a row tints it`,
    await s.js(`() => (r => !r.classList.contains('focus')
      && getComputedStyle(r).backgroundColor !== 'rgba(0, 0, 0, 0)')(${row})`),
    !s.touch,
  );
  const title = `document.querySelector('main header p')?.textContent ?? null`;
  const pressed = `[document.querySelector('aside nav [data-key=x]')
      ?.getAttribute('aria-pressed'), JSON.parse(localStorage
      .getItem('shelf:done') ?? '[]').includes(${json(readme)})]`;
  await s.rows(`${tag} answers`, [
    [
      s.loading(`${shelf}#cs`),
      "a subject's # title atop the tree",
      subject('cs').md.match(/^# (.*)/m)[1],
      title,
    ],
    [s.loading(url(home)), 'none for a folder', null, title],
    [
      [],
      "a folder's name medium, a file's regular, both in the ink",
      [
        ['500', true],
        ['400', true],
      ],
      () =>
        s.js(`() => {
          const i = document.body.appendChild(document.createElement('i'));
          i.style.color = 'var(--ink)';
          const ink = getComputedStyle(i).color;
          i.remove();
          return ['li.folder', 'li.file:not(.folder)'].map(li => (t =>
            [t.fontWeight, t.color === ink])(getComputedStyle(
            document.querySelector('main ' + li + ' > .row > .text'))));
        }`),
    ],
    [
      s.opening(url(readme)),
      "an open file's bar has a ✓, up",
      ['false', false],
      pressed,
    ],
    [s.tool('x'), 'a tap on it ticks the file open', ['true', true], pressed],
    [s.tool('x'), 'and again unticks it', ['false', false], pressed],
    // the way to it may be open already, kept from before: it is opened
    // where shut
    [
      [
        s.loading(url(home)),
        async () => {
          for (const folder of [medium, makers])
            if (!(await s.unfolded(folder))) await s.tap(folder);
        },
        s.on(readme),
        () => settle(s.viewing, true),
        s.loading(),
      ],
      'a reload with a file open keeps the place, and the tree',
      { ...at(readme, [medium, makers], `#${readme}`, true), place: 'sys' },
      async () => ({
        ...(await s.state()),
        place: await s.js(`() => document.querySelector('main header h1 b')
          ?.textContent`),
      }),
    ],
  ]);
  check(`${tag} answers: no page errors`, s.errors, []);
}

// cs/README.md, one path an entry: each has its title, the second path a
// link in its note
async function pathed(s, tag) {
  await s.load(`${shelf}#cs`);
  await s.rows(`${tag} path`, [
    [
      [
        run(`document.querySelectorAll('main li.stage > .row')[1].click()`),
        () =>
          settle(
            `!!document.querySelector('main li.stage > ul li.entry')`,
            true,
          ),
      ],
      'cs/README.md one path an entry: its title read, the second a link',
      [null, true],
      `[${json(subject('cs').md)}
          .match(/^\\s*(\\d+\\.|-) .*\`[^\`]+\` \\+ \`.*$/gm),
          (i => !!i?.closest('.row').querySelector('.note a'))(
          document.querySelector('main li.stage > ul input[name^="' +
          'Structure and Interpretation of Computer Programs"]'))]`,
    ],
  ]);
}

// ? as page.html has it: one table, each key bound from it and listed as a
// dl of kbd and what it does. the oracle for its look is page.html's own ?
// box, served here read only from the medium
async function helped(s, tag) {
  // the shelf's one table: a key, and what it does
  const table = [
    ['j ↓', 'Next'],
    ['k ↑', 'Previous'],
    ['l →', 'Unfold, or step in; a file opens'],
    ['h ←', 'Fold, or go up and fold that; a file open closes'],
    ['enter', 'Unfold or fold; a file opens'],
    ['tap', 'Unfold or fold; a file opens'],
    ['.', 'Show or hide names that start with a dot'],
    ['o', 'An outline: fold to its outline'],
    ['z', 'An outline: fold the rest'],
    ['e', 'An outline: expand all'],
    ['c', 'An outline: collapse all'],
    ['/', 'Find; in an outline, a heading'],
    ['x', 'Tick; ✓ in an open file’s bar ticks the file open'],
    ['n', 'The next file'],
    ['p', 'The previous file'],
    ['f', 'Full width'],
    ['i', 'A pdf: paper or dark'],
    ['u', 'A page: its source, or the page again'],
    ['tab', 'The keys to the view, if it has its own; shift+tab, back'],
    ['?', 'These keys'],
    ['esc', 'Close: a box, the view’s keys, the file open'],
  ];
  const looks = `() => {
    const box = [...document.querySelectorAll('dialog')]
      .find(d => d.open && d.querySelector('dl'));
    if (!box) return null;
    const css = (e, ...names) => names.map(n => getComputedStyle(e)[n]);
    const dl = box.querySelector('dl');
    return {
      box: css(box, 'width', 'borderRadius', 'padding', 'marginTop'),
      dl: css(dl, 'display', 'rowGap', 'columnGap', 'padding', 'margin'),
      dt: css(box.querySelector('dt'), 'margin'),
      dd: css(box.querySelector('dd'), 'margin', 'fontSize'),
      kbd: css(box.querySelector('kbd'), 'fontSize'),
      rows: [...dl.querySelectorAll('dt')].map(dt =>
        [dt.textContent, dt.nextElementSibling.textContent]),
      pre: !!document.querySelector('dialog pre'),
    }; }`;
  const open = `[...document.querySelectorAll('dialog')]
      .some(d => d.open && d.querySelector('dl'))`;
  await s.load(url(home));
  if (s.touch) {
    const button = `document.querySelector('main header button')`;
    await s.rows(`${tag} help`, [
      [
        [],
        'atop the tree, a button labelled ? keys',
        '? keys',
        `${button}?.textContent`,
      ],
      [
        () => s.hit(button),
        'a tap on it opens the keys, and they fit',
        [true, true],
        async () => [
          await c.evaluate(open),
          await s.js(`() => (r => !!r && r.left >= 0 && r.right <= innerWidth
            && document.scrollingElement.scrollWidth <= innerWidth)(
            [...document.querySelectorAll('dialog')].find(d => d.open)
            ?.getBoundingClientRect())`),
        ],
      ],
      [
        [],
        'they say what a tap does: a file opens',
        'Unfold or fold; a file opens',
        async () => (await s.js(looks))?.rows.find(([n]) => n === 'tap')?.[1],
      ],
      [
        [snap(`${tag}-help`), () => poke([8, 836], true)],
        'a tap outside closes it',
        false,
        open,
      ],
    ]);
  } else {
    // page.html's own ? box, and its find box, the same width of screen
    const theirs = async key => {
      const page = await beside(new URL('page.html', med).href, s.width);
      await press(key, page.id);
      const got = await c.evaluate(
        key === '?'
          ? `(${looks})()`
          : `(d => [getComputedStyle(d).width, getComputedStyle(d)
            .borderRadius])(document.querySelector('dialog[open]'))`,
        false,
        page.id,
      );
      if (key === '?') await shot(`${tag}-help-page`, page.id);
      await page.close();
      return got;
    };
    const shape = o => o && [o.box, o.dl, o.dt, o.dd, o.kbd];
    const help = await theirs('?');
    const find = await theirs('/');
    const frame = `document.querySelector('aside iframe')?.contentDocument`;
    await s.rows(`${tag} help`, [
      [
        '?',
        '? lists one table as a dl: every key and what it does, a ' +
          "file's way too",
        table,
        async () => (await s.js(looks))?.rows,
      ],
      [
        [],
        'no block of text in it',
        false,
        async () => (await s.js(looks))?.pre,
      ],
      [
        snap(`${tag}-help`),
        "its box, dl and kbd as page.html's own ? box has them",
        shape(help),
        async () => shape(await s.js(looks)),
      ],
      [
        ['?', '/'],
        "find: its box as page.html's, rounded, as wide",
        find,
        `(d => d && [getComputedStyle(d).width,
            getComputedStyle(d).borderRadius])(
            document.querySelector('dialog[open]'))`,
      ],
      [
        ['Escape', '?', 'j'],
        'the keys do nothing behind it',
        [`${home}/book`, true],
        async () => [await s.cursor(), await c.evaluate(open)],
      ],
      ['?', '? closes it', false, open],
      [
        ['?', 'Escape'],
        'esc closes it, and nothing else',
        [false, `#${home}`],
        async () => [await c.evaluate(open), (await s.state()).hash],
      ],
      [
        [
          s.opening(url(pagehtml)),
          () => settle(`!!${frame}?.querySelector('details.focus')`, true),
          'Tab',
          '?',
        ],
        "in a page's frame, ? is the page's own",
        [true, false],
        async () => [
          await s.js(
            `() => [...${frame}.querySelectorAll('dialog')].some(d => d.open)`,
          ),
          await c.evaluate(open),
        ],
      ],
      [
        ['Escape', 'Escape', s.opening(url(readme)), 'Tab', '?'],
        "in an outline, ? is this page's: its keys are here",
        true,
        open,
      ],
    ]);
    await s.act('Escape');
  }
  check(`${tag} help: no page errors`, s.errors, []);
}

// a file's kind: its extension as a tag right after its name, html py md
// js pdf each in its hue on a 12% tint of it, any other muted, a leaf and a
// folder none. the name stays whole in the dom; a long one is cut before
// the tag; the edge keeps a subject's t/n and a lecture's clock
async function tagged(s, tag) {
  const aiml =
    'cs/aiml/introduction-to-neural-networks-and-backpropagation-' +
    'building-micrograd-andrej-karpathy.mp4';
  // the rows in sight: each one's kind, the tag it shows and whether it
  // is in its paint, and where its name, tag, side and edge are
  const rows = () =>
    s.js(`() => {
      const hued = ['html', 'py', 'md', 'js', 'pdf'];
      const paint = hue => {
        const i = document.body.appendChild(document.createElement('i'));
        i.style.color = hue;
        i.style.background =
          'color-mix(in oklab, ' + hue + ' 12%, transparent)';
        const { color, backgroundColor } = getComputedStyle(i);
        i.remove();
        return color + ' on ' + backgroundColor;
      };
      const box = e => e && (b => ({ left: b.left, right: b.right,
        middle: (b.top + b.bottom) / 2 }))(e.getBoundingClientRect());
      return [...document.querySelectorAll('main li.file > .row')]
        .filter(row => row.checkVisibility())
        .map(row => {
          const li = row.parentElement, name = li.node.path.split('/').at(-1);
          const folder = li.matches('.folder');
          const ext = !folder && /[^/.]\\.\\w+$/.test(name)
            ? name.split('.').at(-1).toLowerCase() : null;
          const text = row.querySelector(':scope > .text');
          const tag = row.querySelector(':scope > .kind');
          const side = row.querySelector(':scope > small');
          const k = tag && getComputedStyle(tag), r = getComputedStyle(row);
          return {
            path: li.node.path, folder, ext,
            kind: tag?.dataset.kind ?? null,
            painted: !tag || k.color + ' on ' + k.backgroundColor ===
              paint(hued.includes(ext) ? 'var(--' + ext + ')'
                : 'var(--muted)'),
            text: box(text), tag: box(tag), side: box(side),
            clock: side?.textContent,
            cut: text.scrollWidth > text.clientWidth,
            whole: !tag || tag.scrollWidth <= tag.clientWidth,
            edge: row.getBoundingClientRect().right -
              parseFloat(r.paddingRight) - parseFloat(r.columnGap),
          };
        });
    }`);
  // the library's root: subjects with their t/n, md txt html files, a leaf
  await s.load(shelf);
  const root = await rows();
  // a t/n is a row's ::after, which has no box in the dom: cdp has it, and
  // a span set in its font has its width
  const { root: doc } = await c.send('DOM.getDocument', { depth: -1 });
  const counted = [];
  const walk = n => {
    const after = n.pseudoElements?.find(p => p.pseudoType === 'after');
    if (n.attributes?.includes('data-count') && after) counted.push(after);
    n.children?.forEach(walk);
  };
  walk(doc);
  const counts = [];
  for (const after of counted) {
    const { model } = await c.send('DOM.getBoxModel', {
      nodeId: after.nodeId,
    });
    counts.push({ left: model.content[0], right: model.content[2] });
  }
  const sized = await s.js(`() => [...document.querySelectorAll(
    'main li.file > .row[data-count]')].map(row => {
      const after = getComputedStyle(row, '::after'),
        r = getComputedStyle(row);
      const i = document.body.appendChild(document.createElement('span'));
      for (const p of
        ['fontFamily', 'fontSize', 'fontWeight', 'letterSpacing'])
        i.style[p] = after[p];
      // out of the body's grid, so as wide as its text
      i.style.position = 'fixed';
      i.textContent = row.dataset.count;
      const width = i.getBoundingClientRect().width;
      i.remove();
      return { width, edge: row.getBoundingClientRect().right -
        parseFloat(r.paddingRight) - parseFloat(r.columnGap) };
    })`);
  // cs/aiml: long names, and a lecture left at 10:00
  await s.js(`p => localStorage.setItem('shelf:at:' + p, '600')`, aiml);
  await s.load(`${shelf}#cs/aiml`);
  const long = await rows();
  // the page's kinds: py js html pdf md, toml, a leaf and a folder
  await s.load(url(makers));
  const here = await rows();
  const all = [...root, ...here];
  check(
    `${tag} kind: a file's tag is its extension, in its hue or muted; a ` +
      'leaf and a folder show none',
    all.map(r => [r.path, r.kind, r.painted]),
    all.map(r => [r.path, r.ext, true]),
  );
  // the tags in sight, and those not right after their names
  const tags = here.filter(r => r.tag && !r.cut);
  check(
    `${tag} kind: the tag sits right after the name, on its line`,
    [
      tags.length > 0,
      tags
        .filter(
          r =>
            r.tag.left < r.text.right ||
            r.tag.left > r.text.right + 12 ||
            Math.abs(r.tag.middle - r.text.middle) > 2,
        )
        .map(r => r.path),
    ],
    [true, []],
  );
  check(
    `${tag} kind: the tag is exts.html's: 9.5px mono, 600, upper case, ` +
      'radius 4px',
    await s.js(
      `p => (k => k && [k.fontSize, k.fontWeight,
        k.fontFamily.includes('Mono'), k.textTransform, k.borderRadius,
        k.fontStyle])((t => t &&
        getComputedStyle(t))((${s.li})(p)?.querySelector('.kind')))`,
      nodepy,
    ),
    ['9.5px', '600', true, 'uppercase', '4px', 'normal'],
  );
  // the name whole in the dom, its extension not shown, the tag no text
  // but drawn; x ticks the file under its path, the ✓ at the edge, the
  // tag in place
  const name = await s.js(
    `p => (row => ({ dom: row.querySelector('.text').textContent,
      shown: row.querySelector('.text').innerText,
      nodes: row.querySelector('.kind').childNodes.length,
      drawn: getComputedStyle(row.querySelector('.kind'), '::before')
        .content }))((${s.li})(p).firstChild)`,
    nodepy,
  );
  await s.act([s.to(nodepy), 'x']);
  const mark = await s.mark(nodepy);
  const after = (await rows()).find(r => r.path === nodepy);
  check(
    `${tag} kind: the name stays whole for find and the tick; the tag is ` +
      'drawn',
    { name, mark, clear: after.tag.left >= after.text.right },
    {
      name: { dom: 'node.py', shown: 'node', nodes: 0, drawn: '"py"' },
      mark: {
        shown: true,
        checked: true,
        glyph: '"✓"',
        end: 10,
        start: 10,
        done: true,
      },
      clear: true,
    },
  );
  // a long name is cut before its tag, which shows whole
  check(
    `${tag} kind: a long name is cut before its tag, which shows whole`,
    long
      .filter(r => r.tag && r.cut)
      .map(r => [
        r.path,
        r.whole && r.tag.left >= r.text.right && r.tag.right <= r.edge,
      ]),
    cut => cut.length > 0 && cut.every(([, ok]) => ok),
  );
  // the edge keeps a subject's t/n and a lecture's clock, clear of the tag
  const near = (a, b) => Math.abs(a - b) < 1;
  const lectured = long.find(r => r.path === aiml);
  check(
    `${tag} kind: the edge keeps a subject's t/n and a lecture's clock, ` +
      'clear of the tag',
    {
      counts: counts.map(
        (c, i) =>
          near(c.right, sized[i].edge) &&
          near(c.right - c.left, sized[i].width),
      ),
      clock: lectured?.clock,
      side: !!lectured && near(lectured.side.right, lectured.edge),
      clear: !lectured?.tag || lectured.side.left >= lectured.tag.right,
    },
    {
      counts: sized.map(() => true),
      clock: '10:00',
      side: true,
      clear: true,
    },
  );
  check(`${tag} kind: no page errors`, s.errors, []);
}

// a folder on the right: its card, its count over its tree drawn as the
// tree draws it. two levels at first: a folder in a folder folded, as is
// one of over 30 rows or named with a dot, a folded one's count beside it.
// its keys are an outline's; a file in it opens in the tree, so the right
// opens no right of its own. a subject keeps its summary; only a folder a
// README.md names offers the file to resume, as a line; its title is a
// heading. where no preview fits, a folder unfolds in place and the right
// stays shut. the oracle is the disk
async function cards(s, tag) {
  await s.load(url(home));
  if (s.width < 800) {
    await s.rows(`${tag} folder`, [
      [
        s.on(medium),
        'no preview fits, so a tap unfolds a folder in place, the right shut',
        [true, true],
        async () => [
          await s.unfolded(medium),
          await s.js(
            `() => !document.querySelector('aside').checkVisibility()`,
          ),
        ],
      ],
    ]);
    await shot(`${tag}-folder`);
    check(`${tag} folder: no page errors`, s.errors, []);
    return;
  }
  const disk = dir =>
    readdirSync(`${written}/${dir}`, { withFileTypes: true }).sort((a, b) =>
      collate(a.name, b.name),
    );
  // the disk's shape for a card: its rows, and under each folder of 30 rows
  // or fewer, its name not a dot one, its rows, each folder there folded
  // with its count. page's shots is light, so it is folded by weight too
  const shape = dir =>
    disk(dir).flatMap(e => {
      const p = `${dir}/${e.name}`;
      if (!e.isDirectory()) return [[p, 0, 'file']];
      const kids = disk(p),
        open = kids.length <= 30 && !e.name.startsWith('.');
      return [
        [p, 0, open ? 'open' : kids.length],
        ...(open
          ? kids.map(k => [
              `${p}/${k.name}`,
              1,
              k.isDirectory() ? disk(`${p}/${k.name}`).length : 'file',
            ])
          : []),
      ];
    });
  // the card's rows in sight: each one's path, depth, and open, folded with
  // its count as drawn, or a file
  const rows = `[...document.querySelectorAll('aside details')]
      .filter(d => d.firstChild.checkVisibility())
      .map(d => {
        let depth = 0;
        for (let up = d; (up = up.parentElement.closest('details')); depth++);
        const count = getComputedStyle(d.firstChild, '::after').content;
        return [d.node.path, depth,
          d.open ? 'open' : count === 'none' ? 'file' : +JSON.parse(count)];
      })`;
  const card = `(v => v.matches('.card') && v.path)(
      document.querySelector('aside > :last-child'))`;
  const right = `p => [...document.querySelectorAll('aside details')]
    .find(d => d.node.path === p)`;
  // a row's look either side: its name's and its tag's font, weight, ink
  // and ground, and its height
  const drawn = p =>
    s.js(
      `p => [(${s.li})(p), (${right})(p)].map(at => {
        if (!at) return null;
        const row = at.firstChild, look = e => e && (t => [t.fontSize,
          t.fontWeight, t.color, t.backgroundColor, t.fontFamily])(
          getComputedStyle(e));
        return [look(row.querySelector('.text')), look(row.querySelector(
          '.kind')), Math.round(row.getBoundingClientRect().height)];
      })`,
      p,
    );
  await s.act(s.touch ? s.on(medium) : s.to(medium));
  await s.rows(`${tag} folder`, [
    [
      [],
      'the right shows the folder under the cursor, its card',
      medium,
      card,
    ],
    [
      [],
      "its head counts its files; a plain folder's has no go",
      [`${disk(medium).filter(e => !e.isDirectory()).length} files`],
      `[...document.querySelectorAll('aside .kicker, aside .go')]
        .map(e => e.textContent)`,
    ],
    [
      [],
      'two levels show at first, what is on disk, in order: a folder in a ' +
        'folder folded, its count beside it',
      shape(medium),
      rows,
    ],
    // its rows as the tree's: the left unfolds medium, and a folder's and a
    // file's paint, and a row's height, are the same either side
    ...[makers, `${medium}/deck.html`].map(p => [
      async () => {
        if (!(await s.unfolded(medium))) await press('l');
        await settle(() => s.unfolded(medium), true);
      },
      `${p.split('/').at(-1)} drawn as the tree draws it`,
      ([left, here]) => json(left) === json(here),
      () => drawn(p),
    ]),
    // so is the guide an open folder's rows hang on, and how far in they sit
    [
      snap(`${tag}-folder`),
      "an open folder's rows hang on the tree's guide, as far in",
      ([tree, here]) => !!tree && json(tree) === json(here),
      () =>
        s.js(
          `([folder, kid]) => [[(${s.li})(folder), 'ul'], [(${right})(kid),
            'div']].map(([at, under]) => {
            if (!at) return null;
            const guide = getComputedStyle(
              at.querySelector(':scope > ' + under));
            const x = row =>
              row.querySelector('.text').getBoundingClientRect().x;
            return [guide.borderInlineStart, Math.round(x(at.querySelector(
              ':scope > ' + under + ' .row')) - x(at.firstChild))];
          })`,
          [medium, makers],
        ),
    ],
  ]);
  const keys = `document.querySelector('aside').classList.contains('keys')`;
  const cursor = `document.querySelector('aside details.focus')?.node.path`;
  // the card's keys: tab, then j to a file, which leaves the card as it
  // is, and enter opens it in the tree
  const to = p => async () => {
    for (let i = 0; i < 80 && (await c.evaluate(cursor)) !== p; i++)
      await press('j');
  };
  if (!s.touch)
    await s.rows(`${tag} folder`, [
      [
        'Tab',
        'tab hands the card the keys, on its first row',
        [true, `${medium}/deck.html`],
        async () => [await c.evaluate(keys), await c.evaluate(cursor)],
      ],
      [
        [to(nodepy), () => sleep(400)],
        "j walks the card's rows; a file under its cursor leaves the card: " +
          'the right opens no right of its own',
        [true, nodepy, medium],
        async () => [
          await c.evaluate(keys),
          await c.evaluate(cursor),
          await c.evaluate(card),
        ],
      ],
      [
        'Enter',
        'enter on a file in it opens it in the tree, the cursor there, its ' +
          "folders unfolded, the keys the tree's again",
        [at(nodepy, [medium, makers], `#${nodepy}`, true), nodepy, false],
        async () => [await s.state(), await s.shown(), await c.evaluate(keys)],
      ],
      ['Escape', 'esc closes it', false, s.viewing],
    ]);
  // a folder of over 30 rows starts folded, its count beside it: its rows
  // are read when it unfolds, its count gone, and folded its count is back
  await s.act([s.loading(url(home)), s.touch ? s.on(rule) : s.to(rule)]);
  const many = disk(general).length;
  await s.rows(`${tag} folder`, [
    [
      [],
      'a folder of over 30 rows starts folded, its count beside it',
      [[general, 0, many]],
      rows,
    ],
    ...(s.touch
      ? []
      : [
          [
            ['Tab', 'l'],
            'l unfolds a folded folder, its rows read then, its count gone',
            [
              [general, 0, 'open'],
              ...disk(general).map(e => [`${general}/${e.name}`, 1, 'file']),
            ],
            rows,
          ],
          ['h', 'h folds it, its count back', [[general, 0, many]], rows],
          ['Escape', 'esc hands the keys back', false, keys],
        ]),
  ]);
  // a tap on a file in the card opens it in the tree
  const todo = `${medium}/todo.html`;
  await s.rows(`${tag} folder`, [
    [
      [
        s.loading(url(home)),
        s.on(medium),
        () => settle(card, medium),
        () => s.hit(`(${right})(${json(todo)})?.firstChild`),
      ],
      'a tap on a file in it opens it in the tree',
      [true, todo, todo],
      async () => [await s.viewing(), await s.cursor(), await s.shown()],
    ],
  ]);
  // a subject keeps its summary: its stages, as README.md has them
  await s.act([s.loading(shelf), s.touch ? s.on('cs') : s.to('cs')]);
  await s.rows(`${tag} folder`, [
    [
      [],
      'a subject keeps its summary, its stages',
      ['section', 'cs', stages(subject('cs')).length],
      `(v => [v.localName, v.path,
          v.querySelectorAll('.lines > li').length])(
          document.querySelector('aside > :last-child'))`,
    ],
  ]);
  // a folder a README.md names is reading. its card offers the file left
  // part way, else its first, as a line of text in the accent: no fill,
  // one line high. a folder none names offers none, though it sits in a
  // subject's folder. the oracle: each entry's paths, a list item under a
  // stage, from its subject's folder; the lecture left at 1:40
  const named = new Set(
    subjects.flatMap(({ dir, md }) =>
      (md.slice(md.search(/^## /m)).match(/^(?:\d+\.|-) .*$/gm) ?? [])
        .flatMap(item => [...item.matchAll(/`([^`]+)`/g)])
        .map(m => posix.join(dir, m[1]).replace(/\/$/, '')),
    ),
  );
  const calc = 'math/calc';
  const dirs = (await ls(calc))
    .map(n => `${calc}/${n}`)
    .filter(p => statSync(`${library}/${p}`).isDirectory());
  const begun = dirs.find(p => named.has(p) && p !== course),
    plain = dirs.find(p => !named.has(p));
  const first = (await ls(begun)).find(
    n => !n.startsWith('.') && statSync(`${library}/${begun}/${n}`).isFile(),
  );
  // a folder's go: its text, fill, lines and whether it is the accent
  const go = p => [
    [s.on(p), () => settle(card, p)],
    () =>
      s.js(`() => {
        const a = document.querySelector('aside .go');
        const i = document.body.appendChild(document.createElement('i'));
        i.style.color = 'var(--accent)';
        const accent = getComputedStyle(i).color;
        i.remove();
        if (!a) return null;
        const css = getComputedStyle(a);
        return [a.textContent, css.backgroundColor,
          Math.round(a.offsetHeight / parseFloat(css.lineHeight)),
          css.color === accent]; }`),
  ];
  const line = text => [text, 'rgba(0, 0, 0, 0)', 1, true];
  // its title a heading, a page's h1 in size, as page.html sets it
  const h1 = readFileSync(
    new URL('../page.html', import.meta.url),
    'utf8',
  ).match(/^ {4}h1 \{[^}]*?font-size: ([\d.]+)rem/m)[1];
  await s.act([
    s.loading(`${shelf}#${calc}`),
    run(
      `localStorage.setItem('shelf:at:${course}/05-derivatives-of-` +
        `exponentials.mp4', '100')`,
    ),
  ]);
  await s.rows(`${tag} folder`, [
    [
      go(plain)[0],
      'a folder no README.md names has no go, in a subject too',
      null,
      go(plain)[1],
    ],
    [
      go(begun)[0],
      'a folder a README.md names has its go, a line of text in the ' +
        'accent, no block: its first file',
      line(`Start → ${first.replace(/\.\w+$/, '')}`),
      go(begun)[1],
    ],
    [
      go(course)[0],
      'or the one left part way',
      line('Resume → 05-derivatives-of-exponentials · 1:40'),
      go(course)[1],
    ],
    [
      [],
      "a card's title is a heading, a page's h1 in size",
      `${h1 * 16}px`,
      `getComputedStyle(document.querySelector('aside .card h1')).fontSize`,
    ],
    // a folder's hash roots the tree there
    [
      s.loading(url(medium)),
      "a folder's hash roots the tree there",
      disk(medium).map(e => `${medium}/${e.name}`),
      `[...document.querySelectorAll('main > ul > li')]
        .map(li => li.node.path)`,
    ],
  ]);
  check(`${tag} folder: no page errors`, s.errors, []);
}

// the source view: js and css open as an outline, a page as the page, u
// flipping it to its source and back; each section mark heads what
// follows, css by its rules under it, js by its functions; with no marks,
// functions alone. the oracle is each file's own lines: a full-line mark
// in its comment, and under it, at its indent, a css rule's selectors to
// its {, or a js function's signature
async function sources(s, tag) {
  const marks = /^\s*(# |\/\/ |\/\* |<!-- )-- [a-z]+ --( \*\/| -->)?$/;
  const lines = file => readFileSync(file, 'utf8').split('\n');
  const named = line => line.match(/-- ([a-z]+) --/)[1];
  // the outline's nodes under a heading, or its top: each heading's first
  // line, as written. no such heading has none: the check then fails
  const under = title => () =>
    s.js(
      `t => (v => (at => at && [...at.querySelectorAll(':scope > details')]
        .map(d => d.firstChild.textContent.split('\\n')[0].trim()))(
        t === null ? v : [...v.querySelectorAll('details')]
          .find(d => d.firstChild.textContent.trim() === t)?.lastChild))(
        document.querySelector('aside > :last-child'))`,
      title,
    );
  // a section's headings by the oracle: from its mark to the next, the
  // lines at the indent of the code after it that open a node, less the
  // brace that opens it
  const heads = (all, name, opens) => {
    const from = all.findIndex(l => marks.test(l) && named(l) === name) + 1;
    const to = all.findIndex((l, i) => i >= from && marks.test(l));
    const body = all.slice(from, to < 0 ? undefined : to);
    const at = body.find(l => l.trim()).search(/\S/);
    return body
      .filter(l => l.search(/\S/) === at && opens.test(l))
      .map(l => l.trim().replace(/\s*\{$/, ''));
  };
  const fn = /^(async )?function\b/;
  if (!s.touch) {
    // this file, js: its first line and its marks at the top, its
    // functions under each mark
    const js = lines(new URL('run.mjs', import.meta.url).pathname);
    const top = js.filter(l => marks.test(l)).map(named);
    const cdp = lines(new URL('cdp.mjs', import.meta.url).pathname);
    const css = tree.sys.medium['style.css'].split('\n');
    await s.rows(`${tag} source`, [
      [
        s.opening(`${med}#shelf/run.mjs`),
        'js opens as an outline: its first line, then its marks',
        [js[0], ...top],
        under(null),
      ],
      ...top.map(mark => [
        [],
        `under the js mark ${mark}, its functions`,
        heads(js, mark, fn),
        under(mark),
      ]),
      [
        s.opening(`${med}#shelf/cdp.mjs`),
        'a js with no marks, by its functions alone',
        [
          cdp[0],
          ...cdp
            .filter(l => /^export async function/.test(l))
            .map(l => l.replace(/\s*\{$/, '')),
        ],
        under(null),
      ],
      // the page's own style, as a file of its own
      [
        s.opening(url(`${medium}/style.css`)),
        'css opens as an outline, its marks at the top',
        css.filter(l => marks.test(l)).map(named),
        under(null),
      ],
      [
        [],
        'under a css mark its rules',
        heads(css, 'style', /[{,]$/).filter(
          (l, i, all) => !/,$/.test(all[i - 1] ?? ''),
        ),
        under('style'),
      ],
    ]);
  }
  // the page: itself first, then its source, and back, its frame kept
  const shows = `(v => v.matches('iframe') ? 'page' : v.className)(
      document.querySelector('aside > :last-child'))`;
  const flip = to =>
    s.touch
      ? () =>
          s.hit(`[...document.querySelectorAll('aside nav [data-key=u]')]
          .find(b => b.value === ${json(to)})`)
      : 'u';
  const pressed = `[...document.querySelectorAll('aside nav [data-key=u]')]
      .map(b => b.value + ' ' + b.ariaPressed).join()`;
  const all = lines(page);
  const deck = lines(new URL('../deck.html', import.meta.url).pathname);
  await s.rows(`${tag} source`, [
    [
      s.opening(`${med}#shelf.html`),
      'a page opens as the page',
      'page',
      shows,
    ],
    [
      [
        run(`document.querySelector('aside iframe').contentWindow.kept = 1`),
        flip('source'),
      ],
      s.touch
        ? 'source in its bar flips it for a finger'
        : 'u flips a page to its source',
      'outline html',
      shows,
    ],
    [
      [],
      'page | source in the bar says which shows',
      'page false,source true',
      pressed,
    ],
    ...(s.touch
      ? []
      : [
          [
            [],
            "a page's source, its marks at the top, as the map has them",
            all.filter(l => marks.test(l)).map(named),
            under(null),
          ],
          [
            [],
            'under a css mark its rules, under a js mark its functions',
            [
              heads(all, 'tokens', /\{$/),
              heads(all, 'engine', /^\s*(async )?function\b/),
            ],
            async () => [await under('tokens')(), await under('engine')()],
          ],
        ]),
    [
      flip('page'),
      'and back to the page, its frame as it was',
      ['page', 1],
      async () => [
        await c.evaluate(shows),
        await c.evaluate(`${view}.contentWindow.kept`),
      ],
    ],
    // deck.html's source: each mark by its bare name, no doctype, no lone
    // closer, no brace on a heading
    [
      [
        s.opening(`${med}#deck.html`),
        flip('source'),
        () => settle(shows, 'outline html'),
      ],
      "a mark's node reads its bare name",
      deck.filter(l => marks.test(l)).map(named),
      under(null),
    ],
    [
      [],
      'no doctype, no lone closer, no brace on a heading',
      [],
      () =>
        s.js(`() => {
          const shown = q => [...document.querySelectorAll(
            'aside .outline ' + q)].map(e => e.textContent.trim());
          return [...shown('summary, pre').filter(t =>
            /^(}|<\\/(style|script)>|<!doctype html>)$/i.test(t)),
            ...shown('summary').filter(t => /\\{$/.test(t))]; }`),
    ],
  ]);
  check(`${tag} source: no page errors`, s.errors, []);
}

// the file's bar: one bar, nothing between it and the text. a leaf's,
// md's, python's and a page's source's first line sits under it at the
// view's top padding, and is there again after a scroll and a collapse; a
// scroll moves nothing but the text. each tool an icon, named with its
// key, its icon beside that key in ?; on a phone too the tools sit on one
// line, none cut
async function scrolled(s, tag) {
  // the first line from the bar, less the view's top padding; whether the
  // view's first element holds it; the bar's top; the line's top
  const where = () =>
    s.js(`() => {
      const nav = document.querySelector('aside > nav')
        .getBoundingClientRect();
      const v = document.querySelector('aside > :last-child');
      const first = v.querySelector('summary');
      const top = first.getBoundingClientRect().top;
      return [Math.round(top - nav.bottom
        - parseFloat(getComputedStyle(v).paddingTop)),
        v.firstElementChild.contains(first), Math.round(nav.top),
        Math.round(top)]; }`);
  // the tools at fault: unnamed, or not beside their key in ?; and the bar
  // on two lines, or cut
  const odd = () =>
    s.js(`() => {
      const nav = document.querySelector('aside > nav');
      const tools = [...nav.querySelectorAll('.tool')]
        .filter(t => t.checkVisibility());
      const keys = [...document.querySelectorAll('dialog dt')];
      const d = e => e?.querySelector('path')?.getAttribute('d');
      const odd = tools.filter(t => {
        const dt = keys.find(dt =>
          dt.querySelector('kbd').textContent === t.dataset.key);
        return !(d(t) && t.title === t.ariaLabel
          && t.ariaLabel.endsWith('(' + t.dataset.key + ')')
          && d(dt) === d(t));
      }).map(t => t.dataset.key);
      const lines = new Set(tools.map(t =>
        Math.round(t.getBoundingClientRect().top))).size;
      if (lines !== 1) odd.push(lines + ' lines');
      if (nav.scrollWidth > nav.clientWidth
        || document.scrollingElement.scrollWidth > innerWidth) odd.push('cut');
      return odd; }`);
  for (const [name, at, source] of [
    ['a leaf', url(readme)],
    ['md', url(pagemd)],
    ['python', url(nodepy)],
    ["a page's source", `${med}#deck.html`, true],
  ]) {
    await s.open(at);
    if (source)
      await s.act([
        s.touch
          ? () => s.hit(`document.querySelector('aside nav [value=source]')`)
          : 'u',
        () => settle(`${view}.matches('.outline')`, true),
      ]);
    const was = await where();
    await s.act([
      s.tool('e'),
      run(`document.querySelector('aside > :last-child').scrollTop = 400`),
    ]);
    const scrolled = await where();
    await s.act(s.tool('c'));
    const after = await where();
    check(
      `${tag} bar: ${name}: nothing between the bar and its first line, ` +
        'which a scroll and a collapse leave where it was',
      [was[0], was[1], scrolled[2] - was[2], after[3] - was[3]],
      [0, true, 0, 0],
    );
    check(
      `${tag} bar: ${name}: each tool an icon named with its key, beside ` +
        'it in ?, the bar one line',
      await odd(),
      [],
    );
  }
}

// where the right's rows start: side by side, a folder's card, python, md
// and a page's source start at the aside's left, a row in the gutter the
// tree's rows have; on a phone each keeps the margin it had, 1.5rem
async function edges(s, tag) {
  const wide = s.width >= 800;
  // the first row's left edge from the aside's, and the tree's from main's
  const edge = () =>
    s.js(`() => {
      const left = q => document.querySelector(q)?.getBoundingClientRect()
        .left;
      return [left('aside > :last-child summary') - left('aside'),
        left('main .row') - left('main')].map(Math.round); }`);
  for (const [name, at, source] of [
    ['python', url(nodepy)],
    ['md', url(pagemd)],
    ["a page's source", `${med}#deck.html`, true],
    ...(wide ? [["a folder's card", null]] : []),
  ]) {
    if (at) await s.open(at);
    else
      await s.act([
        s.loading(url(home)),
        s.touch ? s.on(medium) : s.to(medium),
        () => settle(s.shown, medium),
      ]);
    if (source)
      await s.act([
        s.touch
          ? () => s.hit(`document.querySelector('aside nav [value=source]')`)
          : 'u',
        () => settle(`${view}.matches('.outline')`, true),
      ]);
    check(
      wide
        ? `${tag} edge: ${name} starts at the aside's left, in the gutter`
        : `${tag} edge: ${name} keeps its margin on a phone`,
      await edge(),
      wide
        ? ([row, gutter]) => row >= 0 && row <= gutter
        : ([row]) => row === 24,
    );
  }
}

// a view starts at the top: a long folder's card, a short one's, a
// subject's summary, a message and an outline all start at one place,
// under the bar or atop the aside, and a view grown keeps its first line
// where it was. on a phone only what is open shows
async function tops(s, tag) {
  // the view's first line from where its row starts, then with the view
  // grown by a tall block at its end
  const top = () =>
    s.js(`() => {
      const v = document.querySelector('aside > :last-child');
      const nav = document.querySelector('aside > nav');
      const from = nav ? nav.getBoundingClientRect().bottom
        : document.querySelector('aside').getBoundingClientRect().top;
      const head = v.firstElementChild;
      const first = () => head ? head.getBoundingClientRect().top
        : v.getBoundingClientRect().top + parseFloat(
          getComputedStyle(v).paddingTop);
      const was = first();
      const grown = v.appendChild(document.createElement('div'));
      grown.style.blockSize = '3000px';
      const now = first();
      grown.remove();
      return [was - from, now - from].map(Math.round); }`);
  const got = [];
  if (s.width >= 800) {
    await s.load(url(home));
    // and each part of the card, its bar, head and tree: a short card's
    // sit where a long one's do, not spread down the aside
    const parts = [];
    for (const folder of [medium, design]) {
      await s.act([
        s.touch ? s.on(folder) : s.to(folder),
        () => settle(s.shown, folder),
      ]);
      got.push([folder, ...(await top())]);
      parts.push(
        await s.js(`() => [...document.querySelector('aside > :last-child')
          .children].map(e => Math.round(e.getBoundingClientRect().top))`),
      );
    }
    check(
      `${tag} top: a short card's parts sit where a long one's do`,
      parts[1],
      parts[0],
    );
    await s.act([
      s.loading(shelf),
      s.touch ? s.on('cs') : s.to('cs'),
      () => settle(s.shown, 'cs'),
    ]);
    got.push(['cs', ...(await top())]);
  }
  for (const p of ['sys/no/such/path', nodepy]) {
    await s.open(url(p));
    got.push([p, ...(await top())]);
  }
  check(
    `${tag} top: a view starts at the top, at one place, long or short`,
    got,
    got.map(([p]) => [p, got[0][1], got[0][1]]),
  );
}

// a picture at the view's top left, not across its middle; a player where
// text starts, as an outline's first heading does. a video's box is the
// whole view under the bar, a black stage, its picture contained in the
// middle, side by side and at full width
async function pictured(s, tag) {
  // from the aside's left and the bar's bottom: where each starts, its box,
  // or an outline's first heading, then the box's top
  const placed = () =>
    s.js(`() => {
      const left = document.querySelector('aside').getBoundingClientRect()
        .left;
      const top = document.querySelector('aside > nav')
        .getBoundingClientRect().bottom;
      const v = document.querySelector('aside > :last-child');
      const r = v.getBoundingClientRect();
      const head = v.querySelector('summary')?.getBoundingClientRect() ?? r;
      return [v.localName, ...[head.left - left, head.top - top, r.top - top]
        .map(Math.round)]; }`);
  // a video: how far its box is in from the view, the aside under the bar,
  // at each edge; its fit, where that puts the picture, and its colour
  const fitted = () =>
    s.js(`() => {
      const a = document.querySelector('aside').getBoundingClientRect(),
        bar = document.querySelector('aside > nav').getBoundingClientRect(),
        v = document.querySelector('aside > video'),
        r = v.getBoundingClientRect(),
        c = getComputedStyle(v);
      return [[r.left - a.left, r.top - bar.bottom, a.right - r.right,
        a.bottom - r.bottom].map(Math.round), c.objectFit,
        c.objectPosition, c.backgroundColor]; }`);
  const at = {};
  for (const [name, p, ready] of [
    [
      'text',
      'math/README.md',
      "v.matches('.outline') && !!v.querySelector('summary')",
    ],
    ['picture', 'math/gen/mathematics-trench.jpg', 'v.naturalWidth > 0'],
    ['player', 'math/bio/john-milnor-abel-prize.mp3', 'v.duration > 0'],
    [
      'video',
      'math/elem/project-mathematics-tom-apostol/01-similarity.mkv',
      'v.videoWidth > 0',
    ],
  ]) {
    await s.open(`${shelf}#${p}`);
    await settle(
      `(v => ${ready})(document.querySelector('aside > :last-child'))`,
      true,
    );
    at[name] = await (name === 'video' ? fitted : placed)();
  }
  const videos = [at.video];
  if (s.width >= 800 && !s.touch) {
    await s.act(s.tool('f'));
    videos.push(await fitted());
    await s.act(s.tool('f'));
  }
  check(
    `${tag} picture: a picture starts at the view's left, at its top`,
    at.picture,
    ['img', 0, 0, 0],
  );
  check(
    `${tag} picture: a player starts where text does, in from the view's ` +
      'left and under the bar',
    [at.player.slice(1, 3), at.text[1] > 0],
    [at.text.slice(1, 3), true],
  );
  check(
    `${tag} picture: a video's box is the whole view, black, its picture ` +
      'contained in the middle, side by side and at full width',
    videos,
    videos.map(() => [[0, 0, 0, 0], 'contain', '50% 50%', 'rgb(0, 0, 0)']),
  );
}

// a fold moves no text across: an outline grown past the view's height and
// a tree unfolded past its own keep each row's left and right where they
// were, as each keeps its scrollbar's room. only where a scrollbar takes
// room, a mouse's: a finger's overlays the page
async function still(s, tag) {
  // whether a scroller runs past its height, and each row in sight's left
  // and right, by its path or its id
  const across = (scroller, rows) =>
    s.js(
      `(scroller, rows) => {
      const e = document.querySelector(scroller);
      return [e.scrollHeight > e.clientHeight,
        Object.fromEntries([...e.querySelectorAll(rows)]
          .filter(r => r.checkVisibility())
          .map(r => (b => [r.parentElement.node?.path ?? r.parentElement.id,
            [b.left, b.right].map(Math.round)])(
            r.getBoundingClientRect())))]; }`,
      scroller,
      rows,
    );
  // past its height after, not before, and the rows in sight both times
  // that moved
  const moved = ([was, a], [now, b]) => [
    was,
    now,
    Object.keys(a).filter(t => t in b && json(a[t]) !== json(b[t])),
  ];
  await s.open(url(pagemd));
  await s.act(s.tool('c'));
  const shut = await across('aside > :last-child', 'summary');
  await s.act(s.tool('e'));
  const view = moved(shut, await across('aside > :last-child', 'summary'));
  await s.load(url(home));
  await s.act(s.on(rule));
  const tree = await across('main', '.row');
  await s.act([s.on(general), () => settle(() => s.unfolded(general), true)]);
  const rows = moved(tree, await across('main', '.row'));
  check(
    `${tag} fold: the text's x does not move as an outline grows past the ` +
      'view, or a folder runs the tree past its height',
    [view, rows],
    [
      [false, true, []],
      [false, true, []],
    ],
  );
  check(`${tag} fold: no page errors`, s.errors, []);
}

// full width: side by side or upright, f shows the file alone, the tree
// hidden, and esc, or the tool again on touch, brings the tree back, the
// file still open. on a phone the file is the whole width already: no
// tool for it, and the path has its room
async function widened(s, tag) {
  const f = `document.querySelector('aside nav [data-key=f]')`;
  // the tool shown, the tree shown, and the aside's distance from each
  // edge of the screen
  const seen = () =>
    s.js(`() => {
      const a = document.querySelector('aside').getBoundingClientRect();
      return [${f}.checkVisibility(),
        document.querySelector('main').checkVisibility(),
        ...[a.left, a.top, innerWidth - a.right, innerHeight - a.bottom]
          .map(Math.round)]; }`);
  await s.open(url(pagemd));
  const was = await seen();
  if (s.width < 800)
    return check(
      `${tag} bar: no full width on a phone: the file is the whole width`,
      was[0],
      false,
    );
  await s.act(s.tool('f'));
  const wide = await seen();
  await s.act(s.touch ? s.tool('f') : 'Escape');
  check(
    `${tag} bar: full width shows the file alone; ` +
      `${s.touch ? 'the tool' : 'esc'} again brings the tree back`,
    [wide, await seen(), await s.viewing()],
    [[true, false, 0, 0, 0, 0], was, true],
  );
}

// each group in a page of its own, at a laptop's width with a mouse and a
// phone's with touch, a group marked wide only where a preview fits; then
// the tablet upright, and a narrow window
const groups = [
  ['tree', [bykeys, bytaps, staged]],
  ['tick', [ticks]],
  ['frame', [frames]],
  ['card', [card], true],
  ['outline', [outlines, python]],
  ['nodes', [others, nodes, shapes], true],
  ['keys', [(s, tag) => (s.touch ? tapped : keyed)(s, tag)]],
  ['kept', [kept]],
  ['answers', [answers]],
  ['path', [pathed], true],
  ['help', [helped]],
  ['kind', [tagged]],
  ['folder', [cards]],
  ['source', [sources]],
  ['bar', [scrolled]],
  ['edge', [edges]],
  ['top', [tops]],
  ['picture', [pictured, widened]],
];
for (const [width, touch] of [
  [1400, false],
  [390, true],
]) {
  const tag = `${width}${touch ? '-touch' : ''}`;
  for (const [name, steps, wide] of groups) {
    if (wide && width < 800) continue;
    console.log(`-- ${name}, ${tag}`);
    for (const step of steps) await step(await session(width, touch), tag);
  }
  if (!touch) {
    console.log(`-- fold, ${tag}`);
    await still(await session(width, touch), tag);
  }
}
// the tablet upright: the viewer on top, its preview as tall as its own;
// the answers where it has them
for (const step of [
  frames,
  card,
  cards,
  edges,
  tops,
  pictured,
  widened,
  outlines,
  answers,
]) {
  console.log(`-- ${step.name}, 800 upright touch`);
  await step(await session(800, true, 1333), '800-upright-touch');
}
// a narrow window, with a mouse: no room for a preview, as on a phone
console.log('-- taps, 700');
await bytaps(await session(700, false), '700');

console.log(`shots in ${shots}`);
await c.close();
for (const [s] of served) s.close();
process.exit(failed ? 1 : 0);
