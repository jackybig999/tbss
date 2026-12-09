// ================= 出生地 / 真太阳时 / 闰月提示（数据与换算都在后端，这里只负责显示） =================

// 页面通过 window.BIRTH_CONFIG = { placeId, dateId, allowNone } 配置：
// 出生地下拉框 id、出生日期输入框 id、是否提供“不修正”选项（后台对照古籍命例用）。
const PLACE_ID = BIRTH_CONFIG.placeId;
const DATE_ID = BIRTH_CONFIG.dateId;
const ALLOW_NO_CORRECTION = !!BIRTH_CONFIG.allowNone;

async function loadPlaces() {
  const sel = document.getElementById(PLACE_ID);
  if (!sel) return;
  let data;
  try {
    const res = await fetch(`${API_BASE}/calendar/places`);
    data = (await res.json()).data;
  } catch (e) {
    sel.innerHTML = '<option value="">出生地列表加载失败，请刷新页面</option>';
    return;
  }
  let html = '<option value="">请选择出生地（真太阳时必需）…</option>';
  if (ALLOW_NO_CORRECTION) html += '<option value="none">不修正（按所填时间直接排盘，仅用于对照古籍命例）</option>';
  const groups = {};
  data.places.forEach(p => { (groups[p.region] = groups[p.region] || []).push(p); });
  Object.keys(groups).forEach(r => {
    html += `<optgroup label="${esc(r)}">` + groups[r].map(p => `<option value="${esc(p.id)}">${esc(p.name)}（${lonText(p.lon)}）</option>`).join('') + '</optgroup>';
  });
  html += '<option value="manual">手动输入经度…</option>';
  sel.innerHTML = html;
  const tz = document.getElementById(PLACE_ID + 'Tz');
  if (tz) tz.innerHTML = data.timezones.map(z => `<option value="${esc(z)}">${esc(z)}</option>`).join('');
  if (ALLOW_NO_CORRECTION) sel.value = 'none';
  onPlaceChange();
}

function setPlaceNone() {
  const sel = document.getElementById(PLACE_ID);
  if (sel && ALLOW_NO_CORRECTION) { sel.value = 'none'; onPlaceChange(); }
}

function onPlaceChange() {
  const sel = document.getElementById(PLACE_ID);
  const manual = document.getElementById(PLACE_ID + 'Manual');
  if (sel && manual) manual.style.display = sel.value === 'manual' ? 'block' : 'none';
}

// 返回提交给后端的出生地字段；没选或输入不合法时抛出提示文字
function getPlacePayload() {
  const v = document.getElementById(PLACE_ID).value;
  if (!v) throw new Error('请选择出生地：真太阳时需要出生地经度，未选择不能排盘');
  if (v === 'manual') {
    const lon = parseFloat(document.getElementById(PLACE_ID + 'Lon').value);
    if (!Number.isFinite(lon) || lon < -180 || lon > 180) throw new Error('经度应在 -180 到 180 之间（东经为正，西经为负）');
    return { longitude: lon, timezone: document.getElementById(PLACE_ID + 'Tz').value };
  }
  return { placeId: v };
}

let calHintSeq = 0;
async function updateCalHint() {
  const box = document.getElementById(PLACE_ID + 'CalHint');
  const dateStr = (document.getElementById(DATE_ID) || {}).value;
  if (!box) return;
  if (!dateStr) { box.innerHTML = ''; return; }
  const [y, m, d] = dateStr.split('-').map(Number);
  const seq = ++calHintSeq;
  try {
    const res = await fetch(`${API_BASE}/calendar/info?year=${y}&month=${m}&day=${d}`);
    const j = await res.json();
    if (seq !== calHintSeq) return; // 已有更新的请求
    if (!j.success) { box.textContent = j.error || ''; return; }
    const h = j.data;
    const leaps = [h.yearLeap, h.date.yearLeap].filter((l, i, a) => l.month > 0 && a.findIndex(x => x.lunarYear === l.lunarYear) === i);
    const badges = leaps.map(l => `<span style="display:inline-block;padding:1px 8px;margin-right:6px;background:#8b0000;color:#fff;border-radius:10px;font-weight:700;">${esc(l.ganZhi)}年${esc(l.text)}</span>`).join('');
    // 夏令时提示由后端给出文案与案例（1986–1991 年中国大陆），前端只显示
    const dst = h.dstNote ? `<div style="margin-top:4px;padding:4px 8px;background:#fff4e0;border-left:3px solid #d98200;color:#7a4a00;">${esc(h.dstNote)}</div>` : '';
    box.innerHTML = badges + `<span style="color:${leaps.length ? '#8b0000' : '#666'};">${esc(h.text)}</span>` + dst;
  } catch (e) { if (seq === calHintSeq) box.textContent = ''; }
}

function lonText(lon) { return lon >= 0 ? `东经 ${lon}°` : `西经 ${-lon}°`; }
function fmtDeltaSec(sec) {
  const s = Math.round(sec), a = Math.abs(s);
  return (s < 0 ? '−' : '+') + Math.floor(a / 60) + '分' + String(a % 60).padStart(2, '0') + '秒';
}
function fmtUtcOffset(min) {
  const a = Math.abs(min), h = Math.floor(a / 60), m = a % 60;
  return 'UTC' + (min < 0 ? '−' : '+') + h + (m ? ':' + String(m).padStart(2, '0') : '');
}

// 真太阳时核定卡片：把换算的每一步都列出来，便于核对
function solarTimeCardHTML(st) {
  if (!st) return '';
  const eff = st.effective || {};
  const effStr = `${eff.year}-${String(eff.month).padStart(2, '0')}-${String(eff.day).padStart(2, '0')} ${String(eff.hour).padStart(2, '0')}:${String(eff.minute).padStart(2, '0')}`;
  const notes = (st.notes || []).map(n => `<div>· ${esc(n)}</div>`).join('');
  if (!st.applied) {
    return `<div style="margin-bottom:14px;padding:10px 14px;border:2px solid #b8860b;background:#fff8e6;border-radius:8px;font-size:0.9em;">
      <strong style="color:#8b0000;">⚠ 未做真太阳时修正</strong>：按所填钟表时间 ${esc(st.clock)} 直接排盘（排盘采用 ${esc(effStr)}${st.rolledToNextDay ? '，23 时起算第二天子时，已进位' : ''}）。${notes}</div>`;
  }
  const row = (k, v) => `<tr><td style="padding:3px 10px 3px 0;color:#666;white-space:nowrap;">${k}</td><td style="padding:3px 0;">${v}</td></tr>`;
  const dst = st.dstMin ? row('夏令时修正', `${fmtDeltaSec(st.dstCorrectionSec)}（当时实行夏令时 +${st.dstMin} 分钟）`) : '';
  return `<div style="margin-bottom:14px;padding:10px 14px;border:2px solid #2d6a2e;background:#f4f9f4;border-radius:8px;font-size:0.9em;">
    <div style="margin-bottom:6px;"><span style="display:inline-block;padding:1px 10px;background:#2d6a2e;color:#fff;border-radius:10px;font-weight:700;">真太阳时</span>
      <strong style="margin-left:8px;">${esc(st.solarTime)}</strong>
      <span style="margin-left:8px;color:#555;">（${esc(st.placeName)}，${lonText(st.longitude)}）</span></div>
    <table style="border-collapse:collapse;">
      ${row('钟表时间', `${esc(st.clock)}　${esc(st.timezone)}，${fmtUtcOffset(st.utcOffsetMin)}`)}
      ${row('经度修正', `(${st.longitude}° − 标准经线 ${st.stdMeridian}°) × 4 分/度 = ${fmtDeltaSec(st.lonCorrectionSec)}`)}
      ${dst}
      ${row('均时差', `${fmtDeltaSec(st.equationOfTimeSec)}（视太阳时 − 平太阳时）`)}
      ${row('合计', `${fmtDeltaSec(st.totalSec)} ➔ 真太阳时 ${esc(st.solarTime)}`)}
      ${row('年月柱依据', `出生的绝对时刻 ${esc(st.instantText)}（北京时间），与节气交接时刻比对`)}
      ${row('排盘采用', `<strong style="color:#8b0000;">${esc(effStr)}</strong>${st.rolledToNextDay ? '　<span style="color:#8b0000;font-weight:700;">真太阳时已过 23:00，按第二天子时进位</span>' : ''}`)}
    </table>
    ${notes ? `<div style="margin-top:4px;color:#8b4500;">${notes}</div>` : ''}
    <div style="margin-top:6px;color:#777;font-size:0.85em;">依据：<strong>日柱、时柱用真太阳时；年柱、月柱用出生的绝对时刻（北京时间）与节气交接时刻比对</strong>。真太阳时 = UTC + 经度×4 分/度 + 均时差；均时差用 NOAA 算法（误差约数秒）；时区与夏令时取自 IANA 时区库；城市经度为公开地理坐标（约 0.01°），需要更精确可手动输入经度；真太阳时 ≥ 23:00 起算第二天子时。</div>
  </div>`;
}


// 页面初始化：加载出生地列表并显示当前日期的闰月提示。页面主脚本末尾调用一次。
function initBirth() {
  const ready = loadPlaces();
  updateCalHint();
  return ready;
}
