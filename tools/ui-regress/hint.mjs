// 用户页出生日期/时间下方的提示：农历一行、闰月小标签、夏令时期间的换算示例（文案由后端 /api/calendar/info 返回）。
import { spawn } from 'node:child_process';
import { rmSync } from 'node:fs';
const BASE = process.env.UI_BASE || 'http://127.0.0.1:3499', WORK = process.env.UI_WORK || '/tmp/tbui-work', CHROMIUM = process.env.UI_CHROMIUM || '/usr/bin/chromium';
const PORT = Number(process.env.UI_CDP_PORT || 9337), sleep = ms => new Promise(r => setTimeout(r, ms));
const PROF = `${WORK}/prof-hint`;
rmSync(PROF, { recursive: true, force: true });
const chrome = spawn(CHROMIUM, ['--headless=new', '--no-sandbox', '--disable-gpu', `--remote-debugging-port=${PORT}`, `--user-data-dir=${PROF}`, 'about:blank'], { stdio: 'ignore' });
let l; for (let i = 0; i < 60; i++) { try { l = await (await fetch(`http://127.0.0.1:${PORT}/json/list`)).json(); if (l.find(x => x.type === 'page')) break; } catch {} await sleep(250); }
const ws = new WebSocket(l.find(x => x.type === 'page').webSocketDebuggerUrl); await new Promise(r => ws.addEventListener('open', r));
let id = 0; const pend = new Map(); const errs = [];
ws.addEventListener('message', m => { const d = JSON.parse(m.data);
  if (d.id && pend.has(d.id)) { pend.get(d.id)(d); pend.delete(d.id); }
  else if (d.method === 'Runtime.exceptionThrown') errs.push((d.params.exceptionDetails.exception?.description || d.params.exceptionDetails.text).split('\n')[0]); });
const send = (method, params = {}) => new Promise(res => { const i = ++id; pend.set(i, res); ws.send(JSON.stringify({ id: i, method, params })); setTimeout(() => { if (pend.has(i)) { pend.delete(i); res({ result: { result: { value: '__TIMEOUT__' } } }); } }, 15000); });
const ev = async e => (await send('Runtime.evaluate', { expression: e, awaitPromise: true, returnByValue: true })).result?.result?.value;
await send('Runtime.enable'); await send('Page.enable');
await send('Page.navigate', { url: BASE + '/' }); await sleep(2500);
const setDate = async (date) => {
  await ev(`(() => { const e = document.getElementById('birthDate'); e.value = '${date}'; e.dispatchEvent(new Event('change')); updateCalHint(); return 1; })()`);
  await sleep(1200);
};
const text = id => ev(`(() => { const e = document.getElementById('${id}'); return e && getComputedStyle(e).display !== 'none' ? e.innerText.replace(/\\s+/g, ' ') : ''; })()`);
await setDate('1988-08-07');
await ev(`(() => { const t = document.getElementById('birthTime'); t.value = '12:30'; t.dispatchEvent(new Event('change')); return 1; })()`);
const lunarIn = await text('birthPlaceCalHint'), dstIn = await text('birthPlaceDstHint');
await ev(`(() => { const t = document.getElementById('birthTime'); t.value = '00:20'; t.dispatchEvent(new Event('change')); return 1; })()`);
const dstMidnight = await text('birthPlaceDstHint');
await setDate('1988-12-01');
const lunarOut = await text('birthPlaceCalHint'), dstOut = await text('birthPlaceDstHint');
await setDate('1990-05-15');
const leapTag = await text('birthPlaceCalHint');
const ok1 = /不考虑夏令时/.test(dstIn) && /12:30/.test(dstIn) && /11:30/.test(dstIn) && /前一天 23:20/.test(dstMidnight) && /^农历 /.test(lunarIn);
const ok2 = dstOut === '' && /^农历 /.test(lunarOut);
const ok3 = /庚午年闰5月/.test(leapTag);
console.log('夏令时期间有提示与换算示例:', ok1, ' 期外无提示:', ok2, ' 闰月标签:', ok3, ' 页面错误:', JSON.stringify(errs.slice(0, 3)));
chrome.kill(); process.exit(ok1 && ok2 && ok3 && errs.length === 0 ? 0 : 1);
