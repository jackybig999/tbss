import { spawn } from 'node:child_process';
import { rmSync } from 'node:fs';
const BASE = process.env.UI_BASE || 'http://127.0.0.1:3499', WORK = process.env.UI_WORK || '/tmp/tbui-work', CHROMIUM = process.env.UI_CHROMIUM || '/usr/bin/chromium', ADMIN_PW = process.env.UI_ADMIN_PW || 'Admin-Init-1';
const NEW_PW = process.env.UI_ADMIN_NEW_PW || 'Admin-New-2';
const PORT = Number(process.env.UI_CDP_PORT || 9336), sleep = ms => new Promise(r => setTimeout(r, ms));
const PROF = `${WORK}/prof-pw`;
rmSync(PROF,{recursive:true,force:true});
const chrome=spawn(CHROMIUM,['--headless=new','--no-sandbox','--disable-gpu',`--remote-debugging-port=${PORT}`,`--user-data-dir=${PROF}`,'about:blank'],{stdio:'ignore'});
let l; for(let i=0;i<60;i++){try{l=await (await fetch(`http://127.0.0.1:${PORT}/json/list`)).json(); if(l.find(x=>x.type==='page'))break;}catch{} await sleep(250);}
const ws=new WebSocket(l.find(x=>x.type==='page').webSocketDebuggerUrl); await new Promise(r=>ws.addEventListener('open',r));
let id=0; const pend=new Map(); const dialogs=[];
ws.addEventListener('message',m=>{const d=JSON.parse(m.data);
  if(d.id&&pend.has(d.id)){pend.get(d.id)(d);pend.delete(d.id);}
  else if(d.method==='Page.javascriptDialogOpening'){dialogs.push(d.params.message);ws.send(JSON.stringify({id:++id,method:'Page.handleJavaScriptDialog',params:{accept:true}}));}});
const send=(method,params={})=>new Promise(res=>{const i=++id;pend.set(i,res);ws.send(JSON.stringify({id:i,method,params}));setTimeout(()=>{if(pend.has(i)){pend.delete(i);res({result:{result:{value:'__TIMEOUT__'}}})}},15000)});
const ev=async e=>(await send('Runtime.evaluate',{expression:e,awaitPromise:true,returnByValue:true})).result?.result?.value;
await send('Runtime.enable'); await send('Page.enable');
await send('Page.navigate',{url:BASE+'/admin'}); await sleep(2500);
await ev(`document.getElementById('adminUsername').value='superadmin'; document.getElementById('adminPassword').value='${ADMIN_PW}'; doAdminLogin(); 1`); await sleep(2000);
console.log('已登录:', await ev(`document.getElementById('adminPanel').classList.contains('show')`));
// 在页面外用 API 改密码（模拟密码被改；同一令牌）。注意：会真的改掉超管密码，重新 seed 才能复位
const tok = await ev(`localStorage.getItem('tieban_admin_token')`);
const r = await fetch(BASE+'/api/auth/change-password',{method:'POST',headers:{'Content-Type':'application/json','Authorization':'Bearer '+tok},body:JSON.stringify({old_password:ADMIN_PW,new_password:NEW_PW})});
console.log('改密接口:', r.status);
await ev(`lastRefreshAt = 0; refreshSession(); 1`); await sleep(2000);
console.log('弹窗:', JSON.stringify(dialogs));
console.log('已退出:', await ev(`!localStorage.getItem('tieban_admin_token') && !document.getElementById('adminPanel').classList.contains('show')`));
chrome.kill(); process.exit(0);
