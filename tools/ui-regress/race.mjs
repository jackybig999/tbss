// 复现“脚本加载竞态”：已登录状态重载页面，同时把 admin-panel.js 延迟 3 秒返回。
import { spawn } from 'node:child_process';
import { rmSync } from 'node:fs';
const BASE = process.env.UI_BASE || 'http://127.0.0.1:3499', WORK = process.env.UI_WORK || '/tmp/tbui-work', CHROMIUM = process.env.UI_CHROMIUM || '/usr/bin/chromium', ADMIN_PW = process.env.UI_ADMIN_PW || 'Admin-Init-1';
const PORT = Number(process.env.UI_CDP_PORT || 9335), sleep = ms => new Promise(r => setTimeout(r, ms));
const PROF = `${WORK}/prof-race`;
rmSync(PROF,{recursive:true,force:true});
const chrome=spawn(CHROMIUM,['--headless=new','--no-sandbox','--disable-gpu',`--remote-debugging-port=${PORT}`,`--user-data-dir=${PROF}`,'about:blank'],{stdio:'ignore'});
let l; for(let i=0;i<60;i++){try{l=await (await fetch(`http://127.0.0.1:${PORT}/json/list`)).json(); if(l.find(x=>x.type==='page'))break;}catch{} await sleep(250);}
const ws=new WebSocket(l.find(x=>x.type==='page').webSocketDebuggerUrl); await new Promise(r=>ws.addEventListener('open',r));
let id=0; const pend=new Map(); const errs=[];
ws.addEventListener('message',m=>{const d=JSON.parse(m.data);
  if(d.id&&pend.has(d.id)){pend.get(d.id)(d);pend.delete(d.id);}
  else if(d.method==='Runtime.exceptionThrown') errs.push((d.params.exceptionDetails.exception?.description||d.params.exceptionDetails.text).split('\n')[0]);
  else if(d.method==='Runtime.consoleAPICalled'&&d.params.type==='error') errs.push('console.error: '+d.params.args.map(a=>a.value??a.description).join(' ').split('\n')[0]);
  else if(d.method==='Fetch.requestPaused'){ // 延迟 admin-panel.js
    const rid=d.params.requestId; setTimeout(()=>send('Fetch.continueRequest',{requestId:rid}),3000);
  }});
const send=(method,params={})=>new Promise(res=>{const i=++id;pend.set(i,res);ws.send(JSON.stringify({id:i,method,params}));setTimeout(()=>{if(pend.has(i)){pend.delete(i);res({result:{result:{value:'__TIMEOUT__'}}})}},20000)});
const ev=async e=>(await send('Runtime.evaluate',{expression:e,awaitPromise:true,returnByValue:true})).result?.result?.value;
await send('Runtime.enable'); await send('Page.enable');
// 1) 正常登录一次，拿到令牌与活动时间戳
await send('Page.navigate',{url:BASE+'/admin'}); await sleep(2500);
await ev(`document.getElementById('adminUsername').value='superadmin'; document.getElementById('adminPassword').value='${ADMIN_PW}'; doAdminLogin(); 1`); await sleep(2000);
console.log('登录后令牌存在:', await ev(`!!localStorage.getItem('tieban_admin_token')`));
// 2) 延迟 admin-panel.js，重载
await send('Fetch.enable',{patterns:[{urlPattern:'*admin-panel.js*',requestStage:'Request'}]});
errs.length=0;
await send('Page.navigate',{url:BASE+'/admin'}); await sleep(7000);
console.log('重载后令牌仍在:', await ev(`!!localStorage.getItem('tieban_admin_token')`));
console.log('管理面板已显示:', await ev(`document.getElementById('adminPanel').classList.contains('show')`));
console.log('页面错误:', JSON.stringify(errs.slice(0,3)));
chrome.kill(); process.exit(0);
