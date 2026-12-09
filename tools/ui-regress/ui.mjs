// 用法：node ui.mjs <输出.json> <names.json>（环境变量见 README.md）
// 用 Chromium(CDP) 打开 /admin：采集控制台报错、全局符号表、登录后各标签页可见文本、验算页与 DB 浏览器行为。
import { spawn } from 'node:child_process';
import { writeFileSync, readFileSync, rmSync } from 'node:fs';

const OUT = process.argv[2];
const NAMES = JSON.parse(readFileSync(process.argv[3], 'utf8'));
const BASE = process.env.UI_BASE || 'http://127.0.0.1:3499';
const WORK = process.env.UI_WORK || '/tmp/tbui-work';
const CHROMIUM = process.env.UI_CHROMIUM || '/usr/bin/chromium';
const ADMIN_PW = process.env.UI_ADMIN_PW || 'Admin-Init-1';
const PORT = Number(process.env.UI_CDP_PORT || 9333);
const sleep = (ms) => new Promise(r => setTimeout(r, ms));

const PROF = `${WORK}/prof-ui`;
rmSync(PROF, { recursive: true, force: true });
const chrome = spawn(CHROMIUM, [
  '--headless=new', '--no-sandbox', '--disable-gpu', `--remote-debugging-port=${PORT}`,
  `--user-data-dir=${PROF}`, '--window-size=1400,1000', 'about:blank',
], { stdio: 'ignore' });

async function getWs() {
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`http://127.0.0.1:${PORT}/json/list`);
      const l = await r.json();
      const p = l.find(x => x.type === 'page');
      if (p) return p.webSocketDebuggerUrl;
    } catch {}
    await sleep(250);
  }
  throw new Error('chromium 未就绪');
}

const ws = new WebSocket(await getWs());
await new Promise(r => ws.addEventListener('open', r));
let id = 0; const pending = new Map(); const events = []; const dialogs = [];
ws.addEventListener('message', (m) => {
  const d = JSON.parse(m.data);
  if (d.id && pending.has(d.id)) { pending.get(d.id)(d); pending.delete(d.id); }
  else if (d.method) {
    events.push(d);
    if (d.method === 'Page.javascriptDialogOpening') {
      dialogs.push(d.params.type + ': ' + d.params.message);
      ws.send(JSON.stringify({ id: ++id, method: 'Page.handleJavaScriptDialog', params: { accept: true } }));
    }
  }
});
const send = (method, params = {}) => new Promise(res => { const i = ++id; pending.set(i, res); ws.send(JSON.stringify({ id: i, method, params })); setTimeout(() => { if (pending.has(i)) { pending.delete(i); res({ result: { result: { value: '__TIMEOUT__' } } }); } }, 15000); });
const ev = async (expr) => {
  const r = await send('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true });
  if (r.result?.exceptionDetails) return { __error: r.result.exceptionDetails.exception?.description || r.result.exceptionDetails.text };
  return r.result?.result?.value;
};

await send('Runtime.enable'); await send('Page.enable'); await send('Log.enable'); await send('Network.enable');

const result = { errors: [], http: [], steps: {}, dialogs };
const mark = () => events.length;
const drain = (from) => {
  for (const e of events.slice(from)) {
    if (e.method === 'Runtime.exceptionThrown') result.errors.push('exception: ' + (e.params.exceptionDetails.exception?.description || e.params.exceptionDetails.text).split('\n')[0]);
    if (e.method === 'Runtime.consoleAPICalled' && e.params.type === 'error') result.errors.push('console.error: ' + e.params.args.map(a => a.value ?? a.description).join(' '));
    if (e.method === 'Log.entryAdded' && e.params.entry.level === 'error') result.errors.push('log: ' + e.params.entry.text + ' ' + (e.params.entry.url || ''));
    if (e.method === 'Network.responseReceived' && e.params.response.status >= 400) result.http.push(e.params.response.status + ' ' + e.params.response.url.replace(BASE, ''));
  }
};

// ---- A. 未登录加载
let m = mark();
await send('Page.navigate', { url: BASE + '/admin' });
await sleep(2500);
result.steps.loaded = await ev(`({
  title: document.title,
  modalVisible: !!document.querySelector('#authModal, .auth-modal') && getComputedStyle(document.querySelector('#authModal, .auth-modal')).display !== 'none',
  scripts: [...document.scripts].map(s => s.src.replace(location.origin, '') || 'inline').join(','),
})`);
const names = NAMES;
result.steps.symbols = await ev(`(() => {
  const out = {};
  for (const n of ${JSON.stringify(names)}) { try { out[n] = typeof eval(n); } catch (e) { out[n] = 'ERR:' + e.name; } }
  return out;
})()`);
drain(m);

// ---- B. 表单登录
m = mark();
await ev(`document.getElementById('adminUsername').value='superadmin'; document.getElementById('adminPassword').value='${ADMIN_PW}'; doAdminLogin(); 1`);
await sleep(2000);
result.steps.afterLogin = await ev(`({ panelShown: document.getElementById('adminPanel').classList.contains('show'), user: currentUser && currentUser.username, hasToken: !!authToken, bar: document.body.innerText.slice(0, 200) })`);
for (const e of events.slice(m)) {
  if (e.method==='Network.requestWillBeSent' && e.params.request.url.includes('admin/login')) /* 不打印请求体：含密码 */ console.log('LOGIN REQ');
  if (e.method==='Network.responseReceived' && e.params.response.url.includes('admin/login')) console.log('LOGIN RESP', e.params.response.status);
}
drain(m);

// ---- C. 各标签页（真实点击侧栏，switchAdminTab 依赖全局 event）
const tabs = [
  ['stats', 'adminStatsTab'], ['users', 'adminUsersTab'], ['admins', 'adminAdminsTab'], ['userRecords', 'adminUserRecordsTab'],
  ['guestRecords', 'adminGuestRecordsTab'], ['tbRules', 'adminTbRulesTab'], ['tbArticles', 'adminTbArticlesTab'],
  ['zwData', 'adminZwDataTab'], ['zwArticles', 'adminZwArticlesTab'], ['mlData', 'adminMlDataTab'],
];
result.steps.tabs = {};
for (const [tab, cid] of tabs) {
  m = mark();
  await ev(`[...document.querySelectorAll('.admin-sidebar-item')].find(e => (e.getAttribute('onclick')||'').includes("'${tab}'")).click(); 1`);
  await sleep(1500);
  result.steps.tabs[tab] = await ev(`(() => { const e = document.getElementById('${cid}'); return { display: e && e.style.display, text: e && e.innerText.replace(/\\s+/g,' ').slice(0, 1500) }; })()`);
  drain(m);
}

// ---- D. 条文翻页 / 搜索
for (const [k, expr] of [
  ['tbPageNext', `changeTbArticlePage(1)`], ['zwPageNext', `changeZwArticlePage(1)`],
]) {
  m = mark();
  const cid = k.startsWith('tb') ? 'adminTbArticlesTab' : 'adminZwArticlesTab';
  const tab = k.startsWith('tb') ? 'tbArticles' : 'zwArticles';
  await ev(`[...document.querySelectorAll('.admin-sidebar-item')].find(e => (e.getAttribute('onclick')||'').includes("'${tab}'")).click(); 1`);
  await sleep(800);
  await ev(`${expr}; 1`);
  await sleep(1200);
  result.steps[k] = await ev(`document.getElementById('${cid}').innerText.replace(/\\s+/g,' ').slice(0, 800)`);
  drain(m);
}

// ---- E. 验算页：经典命例
m = mark();
await ev(`[...document.querySelectorAll('.admin-sidebar-item')].find(e => (e.getAttribute('onclick')||'').includes("'calculate'")).click(); 1`);
await sleep(2500);
result.steps.calcDefault = await ev(`document.getElementById('adminCalculateTab').innerText.replace(/\\s+/g,' ').slice(0, 3000)`);
const caseKeys = await ev(`Object.keys(CLASSIC_CASES)`);
result.steps.classic = {};
for (const k of caseKeys.slice(0, 4)) {
  await ev(`loadClassicCase(${JSON.stringify(k)}); 1`);
  await sleep(2200);
  result.steps.classic[k] = await ev(`document.getElementById('adminResultPanel').innerText.replace(/\\s+/g,' ').slice(0, 4000)`);
}
drain(m);

// ---- F. 数据库浏览器
m = mark();
await ev(`[...document.querySelectorAll('.admin-sidebar-item')].find(e => (e.getAttribute('onclick')||'').includes("'dbBrowser'")).click(); 1`);
await sleep(1500);
result.steps.dbTree = await ev(`document.getElementById('adminDbTab').innerText.replace(/\\s+/g,' ').slice(0, 800)`);
await ev(`(document.querySelector('[onclick*="toggleDbTree"]')||{click(){}}).click(); 1`);
await sleep(1200);
result.steps.dbTreeOpen = await ev(`document.getElementById('adminDbTab').innerText.replace(/\\s+/g,' ').slice(0, 800)`);
await ev(`(document.querySelector('[onclick*="selectDbTable"]')||{click(){}}).click(); 1`);
await sleep(1800);
result.steps.dbTable = await ev(`document.getElementById('adminDbTab').innerText.replace(/\\s+/g,' ').slice(0, 1500)`);
await ev(`(document.querySelector('[onclick*="showDbRowDetail"]')||{click(){}}).click(); 1`);
await sleep(800);
result.steps.dbRowDetail = await ev(`document.body.innerText.replace(/\\s+/g,' ').slice(0, 400).length > 0`);
drain(m);

// ---- G. 退出
m = mark();
await ev(`doLogout(); 1`);
await sleep(1000);
result.steps.afterLogout = await ev(`({ panelShown: document.getElementById('adminPanel').classList.contains('show'), hasToken: !!authToken, ls: localStorage.getItem('tieban_admin_token') })`);
drain(m);

writeFileSync(OUT, JSON.stringify(result, null, 1));
console.log('errors:', result.errors.length, 'http>=400:', result.http.length);
ws.close(); chrome.kill();
process.exit(0);
