// 后台页面：测算验算台（经典命例、排盘请求、全步骤推导渲染）。由 admin.html 内联脚本按职责拆出，须按 core → verify → panel → db 的顺序加载。
const WU_HU = {'甲':'丙','己':'丙','乙':'戊','庚':'戊','丙':'庚','辛':'庚','丁':'壬','壬':'壬','戊':'甲','癸':'甲'};
const WU_SHU = {'甲':'甲','己':'甲','乙':'丙','庚':'丙','丙':'戊','辛':'戊','丁':'庚','壬':'庚','戊':'壬','癸':'壬'};
// 周易六十四卦（今本卦序）——下卦_上卦 → 卦名简称（与 getGuaName 入参逆序匹配）
const GUA_64 = {
  '乾乾':'乾','乾兑':'夬','乾离':'大有','乾震':'大壮','乾巽':'小畜','乾坎':'需','乾艮':'大畜','乾坤':'泰',
  '兑乾':'履','兑兑':'兑','兑离':'睽','兑震':'归妹','兑巽':'中孚','兑坎':'节','兑艮':'损','兑坤':'临',
  '离乾':'同人','离兑':'革','离离':'离','离震':'丰','离巽':'家人','离坎':'既济','离艮':'贲','离坤':'明夷',
  '震乾':'无妄','震兑':'随','震离':'噬嗑','震震':'震','震巽':'益','震坎':'屯','震艮':'颐','震坤':'复',
  '巽乾':'姤','巽兑':'大过','巽离':'鼎','巽震':'恒','巽巽':'巽','巽坎':'井','巽艮':'蛊','巽坤':'升',
  '坎乾':'讼','坎兑':'困','坎离':'未济','坎震':'解','坎巽':'涣','坎坎':'坎','坎艮':'蒙','坎坤':'师',
  '艮乾':'遁','艮兑':'咸','艮离':'旅','艮震':'小过','艮巽':'渐','艮坎':'蹇','艮艮':'艮','艮坤':'谦',
  '坤乾':'否','坤兑':'萃','坤离':'晋','坤震':'豫','坤巽':'观','坤坎':'比','坤艮':'剥','坤坤':'坤'
};
const TIAOWEN = {
  '父母不全':[1958,2052,2068,2099,2139,2247,3443,4536,4746,6333,9221,10942,11112],
  '母先故':[1167,11227,11211,11267,11487,11503],
  '兄弟多寡':[1920,3232,3488,3517,3549,3648,3838,3870,4656,7541,7659,7743,7764,7919],
  '同父不同母':[3657,5301,6138,6272,6394,682,692],
  '丈夫去世':[2107,2249,2483,6229,6224,6442,6501,6469,6513,6536,6580,6617,6636,677,6728,6752,6928,9322,9482,9547,9742,10878,12609,12679,12779,12879,21989,1299],
  '妻子相关':[2814,3391,5339,6819,3261,3344,3410,4367,10874],
  '子女相关':[11522,2623,2628,2782,2886,3211,3743,3761,3782,3784,3829,3938,6782,76,8078,10936,10952,10962,10974,10984,21095]
};

// ================= API 调用 =================


async function loadRule(key) {
  const display = document.getElementById('resultPanel');
  if (!display.classList.contains('show')) display.classList.add('show');
  display.innerHTML = '<div style="text-align:center;padding:20px;">正在从数据库加载解密规则...</div>';
  try {
    const res = await fetch(`${API_BASE}/rules/${key}`);
    if (!res.ok) throw new Error('规则未找到');
    const data = await res.json();
    const rule = data.data;
    display.innerHTML = `
      <div class="section-card">
        <div class="section-header"><span class="num">规</span> ${esc(rule.category)} · ${esc(rule.subcategory)}</div>
        <div class="section-body">
          <div style="font-weight:700;color:var(--c-red);margin-bottom:10px;">${esc(rule.description)}</div>
          <pre style="background:#f5f5f5;padding:15px;border-radius:6px;overflow-x:auto;font-size:0.85em;line-height:1.6;">${esc(JSON.stringify(rule.rule_data, null, 2))}</pre>
          <div style="margin-top:10px;font-size:0.8em;color:#888;">规则标识: ${esc(rule.rule_key)} | 数据来源: 加密数据库（实时解密）</div>
        </div>
      </div>
    `;
    cachedRules[key] = rule.rule_data;
  } catch (e) {
    display.innerHTML = `<div style="color:var(--c-red);padding:15px;">加载失败: ${esc(e.message)}</div>`;
  }
}

async function loadTiArticles() {
  const display = document.getElementById('resultPanel');
  if (!display.classList.contains('show')) display.classList.add('show');
  display.innerHTML = '<div style="text-align:center;padding:20px;">正在加载条文数据...</div>';
  try {
    const res = await fetch(`${API_BASE}/tiarticles?limit=30`);
    if (!res.ok) throw new Error('条文加载失败');
    const data = await res.json();
    let html = '<div class="section-card"><div class="section-header"><span class="num">文</span> 条文列表（数据库实时解密）</div><div class="section-body">';
    html += '<div class="tiaowen-list">';
    data.data.forEach(art => {
      html += `<span class="tiaowen-item" onclick="showArticleDetail(${art.tiaowen_no})">${art.tiaowen_no}</span>`;
    });
    html += '</div><div id="articleDetail"></div></div></div>';
    display.innerHTML = html;
  } catch (e) {
    display.innerHTML = `<div style="color:var(--c-red);padding:15px;">加载失败: ${esc(e.message)}</div>`;
  }
}

async function showArticleDetail(no) {
  const detail = document.getElementById('articleDetail');
  if (!detail) return;
  detail.innerHTML = '<div style="padding:10px;">解密中...</div>';
  try {
    const res = await fetch(`${API_BASE}/tiarticles/${no}`);
    if (!res.ok) throw new Error('未找到');
    const data = await res.json();
    detail.innerHTML = `
      <div class="tiaowen-detail show">
        <strong style="color:var(--c-red);">条文 ${data.data.tiaowen_no}</strong> [${esc(data.data.category)}]<br>
        ${esc(data.data.content)}<br>
        <small style="color:#888;">标签: ${esc((data.data.tags || []).join(', '))}</small>
      </div>
    `;
  } catch (e) {
    detail.innerHTML = `<div style="color:var(--c-red);">解密失败: ${esc(e.message)}</div>`;
  }
}

// ================= 计算引擎 =================

function selectGender(el) {
  document.querySelectorAll('.gender-option').forEach(e => e.classList.remove('active'));
  el.classList.add('active');
}
function getGender() {
  return document.querySelector('.gender-option.active').dataset.val;
}
function selectAdminGender(el) {
  const group = document.getElementById('adminGenderGroup');
  if (group) {
    group.querySelectorAll('.gender-option').forEach(e => e.classList.remove('active'));
    el.classList.add('active');
  }
}
function getAdminGender() {
  const group = document.getElementById('adminGenderGroup');
  if (group) {
    const active = group.querySelector('.gender-option.active');
    return active ? active.dataset.val : '男';
  }
  return '男';
}
const CLASSIC_CASES = {
  'ling': { date: '1988-07-11', time: '01:30', gender: '男' },
  'huangji10': { date: '1985-04-02', time: '11:30', gender: '男' },
  'tianji': { date: '1985-03-22', time: '09:30', gender: '男' },
  'zhang': { date: '2010-08-24', time: '11:30', gender: '男' },
  'cao': { date: '1917-06-29', time: '01:30', gender: '男' },
  'default': { date: '1990-05-15', time: '12:30', gender: '男' }
};

function loadClassicCase(key) {
  const c = CLASSIC_CASES[key];
  if (!c) return;
  document.getElementById('adminBirthDate').value = c.date;
  document.getElementById('adminBirthTime').value = c.time;
  setPlaceNone(); // 古籍命例按原始时间排盘，不做真太阳时修正
  updateCalHint();
  const group = document.getElementById('adminGenderGroup');
  if (group) {
    group.querySelectorAll('.gender-option').forEach(e => {
      if (e.dataset.val === c.gender) e.classList.add('active');
      else e.classList.remove('active');
    });
  }
  adminCalculate();
}

// 页面初始化：出生地列表与闰月提示（逻辑见 js/birth.js）
window.placesReady = initBirth();

async function adminCalculate() {
  const dateStr = document.getElementById('adminBirthDate').value;
  const timeStr = document.getElementById('adminBirthTime').value;
  const gender = getAdminGender();
  const panel = document.getElementById('adminResultPanel');

  if (!dateStr || !timeStr) { alert('请输入完整的公历出生日期和时间'); return; }
  let placePayload;
  try { placePayload = getPlacePayload(); } catch (e) { alert(e.message); return; }

  const [y, m, d] = dateStr.split('-').map(Number);
  const [hh, mm] = timeStr.split(':').map(Number);

  panel.style.display = 'block';
  panel.innerHTML = '<div style="text-align:center;padding:40px;color:var(--c-gold);font-size:1.1em;">正在执行纯Go后台算法全步骤推导演算...</div>';

  try {
    const res = await fetch(`${API_BASE}/calculate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...authHeaders() },
      body: JSON.stringify({
        year: y, month: m, day: d, hour: hh, minute: mm || 0, gender, ...placePayload
      })
    });
    const result = await res.json();
    if (!result.success || !result.data) {
      panel.innerHTML = `<div style="color:var(--c-red);padding:20px;text-align:center;">推导失败: ${esc(result.error || '未知错误')}</div>`;
      return;
    }
    renderAdminVerificationResult(result.data);
  } catch (e) {
    panel.innerHTML = `<div style="color:var(--c-red);padding:20px;text-align:center;">请求异常: ${esc(e.message)}</div>`;
  }
}

function renderAdminVerificationResult(d) {
  const panel = document.getElementById('adminResultPanel');
  const input = d.input || {};
  const lunar = d.lunar || {};
  const sizhu = d.sizhu || {};
  const baziNums = d.baziNums || [];
  const gua = d.guaInfo || {};
  const yuan = d.yuanTang || {};
  const houTianLines = d.houTianLines || [];
  const nayin = d.nayinInfo || {};
  const hj = d.huangJi || {};
  const hjCalc = d.huangJiCalc || [];
  const zhiYun = d.zhiYun || [];
  const tw = d.tiaowen || {};
  const qin = d.qinqi || {};

  let html = solarTimeCardHTML(d.solarTime) + `<div style="margin-bottom:20px;padding:14px;background:#fbf9f5;border:2px solid var(--c-gold);border-radius:8px;display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px;">
    <div>
      <span style="font-size:1.15em;font-weight:700;color:var(--c-red);">命盘验算报告 · ${input.year}年${input.month}月${input.day}日 ${String(input.hour).padStart(2,'0')}:${String(input.minute||0).padStart(2,'0')} (${esc(input.gender)})</span>
      <span style="margin-left:12px;font-size:0.9em;color:var(--c-brown);">农历 ${lunar.yearInGanZhi || ''}年 ${lunar.monthInGanZhi || ''}月 ${lunar.dayInGanZhi || ''}日 ${lunar.timeInGanZhi || ''}时</span>
    </div>
    <div style="font-size:0.9em;color:var(--c-gold);font-weight:700;">先天卦：${esc(gua.name || '-')} ➔ 后天卦：${esc(d.houTianName || '-')}</div>
  </div>`;

  // 步骤 1：起四柱八字
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤一 · 起四柱（排八字）</span>
      <span class="step-badge">四柱干支与五行纳音</span>
    </div>
    <div class="step-card-body">
      <div class="sizhu-grid" style="margin-bottom:12px;">
        <div class="sizhu-item"><div class="label">年柱</div><div class="gan">${sizhu.nian?.gan||'-'}</div><div class="zhi">${sizhu.nian?.zhi||'-'}</div><div style="font-size:0.75em;color:#888;margin-top:4px;">${nayin.nian||''}</div></div>
        <div class="sizhu-item"><div class="label">月柱</div><div class="gan">${sizhu.yue?.gan||'-'}</div><div class="zhi">${sizhu.yue?.zhi||'-'}</div><div style="font-size:0.75em;color:#888;margin-top:4px;">${nayin.yue||''}</div></div>
        <div class="sizhu-item"><div class="label">日柱</div><div class="gan">${sizhu.ri?.gan||'-'}</div><div class="zhi">${sizhu.ri?.zhi||'-'}</div><div style="font-size:0.75em;color:#888;margin-top:4px;">${nayin.ri||''}</div></div>
        <div class="sizhu-item"><div class="label">时柱</div><div class="gan">${sizhu.shi?.gan||'-'}</div><div class="zhi">${sizhu.shi?.zhi||'-'}</div><div style="font-size:0.75em;color:#888;margin-top:4px;">${nayin.shi||''}</div></div>
      </div>
      <div style="font-size:0.85em;color:#666;">
        年干属性：${d.nianYang ? '阳年' : '阴年'} · 命造性别：${esc(input.gender)} · 归类判定：<strong style="color:var(--c-red);">${input.gender === '男' ? (d.nianYang ? '男命阳年' : '男命阴年') : (d.nianYang ? '女命阳年' : '女命阴年')}</strong>
      </div>
    </div>
  </div>`;

  // 步骤 2：八字取数表
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤二 · 八字天干地支配数明细表</span>
      <span class="step-badge">洛书与干支配数</span>
    </div>
    <div class="step-card-body">
      <table class="data-table">
        <thead><tr><th>柱名</th><th>天干</th><th>天干配数</th><th>地支</th><th>地支配数</th><th>数理奇偶属性</th></tr></thead>
        <tbody>
          <tr><td>年柱</td><td><strong>${sizhu.nian?.gan}</strong></td><td>${baziNums[0]?.ganNum}</td><td><strong>${sizhu.nian?.zhi}</strong></td><td>${(baziNums[0]?.zhiNums||[]).join('、')}</td><td>${baziNums[0]?.ganNum % 2 === 1 ? '单数 (天数)' : '双数 (地数)'}</td></tr>
          <tr><td>月柱</td><td><strong>${sizhu.yue?.gan}</strong></td><td>${baziNums[1]?.ganNum}</td><td><strong>${sizhu.yue?.zhi}</strong></td><td>${(baziNums[1]?.zhiNums||[]).join('、')}</td><td>${baziNums[1]?.ganNum % 2 === 1 ? '单数 (天数)' : '双数 (地数)'}</td></tr>
          <tr><td>日柱</td><td><strong>${sizhu.ri?.gan}</strong></td><td>${baziNums[2]?.ganNum}</td><td><strong>${sizhu.ri?.zhi}</strong></td><td>${(baziNums[2]?.zhiNums||[]).join('、')}</td><td>${baziNums[2]?.ganNum % 2 === 1 ? '单数 (天数)' : '双数 (地数)'}</td></tr>
          <tr><td>时柱</td><td><strong>${sizhu.shi?.gan}</strong></td><td>${baziNums[3]?.ganNum}</td><td><strong>${sizhu.shi?.zhi}</strong></td><td>${(baziNums[3]?.zhiNums||[]).join('、')}</td><td>${baziNums[3]?.ganNum % 2 === 1 ? '单数 (天数)' : '双数 (地数)'}</td></tr>
        </tbody>
      </table>
    </div>
  </div>`;

  // 步骤 3：以数起卦演算法式
  const isDanShang = !!gua.danNormal; // 取引擎结果，不在前端按性别/年干重算

  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤三 · 以数起卦演算法式</span>
      <span class="step-badge">天地之数折卦 · 先天重卦</span>
    </div>
    <div class="step-card-body">
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;margin-bottom:12px;">
        <div class="calc-formula">
          <div style="color:var(--c-red);font-weight:700;">天数计算（单数相加）：</div>
          <div>${(gua.danNums||[]).join(' + ')} = 和为 <strong>${gua.danSum}</strong></div>
          <div>${esc(gua.danRule || '')}</div>
        </div>
        <div class="calc-formula">
          <div style="color:var(--c-red);font-weight:700;">地数计算（双数相加）：</div>
          <div>${(gua.shuangNums||[]).join(' + ')} = 和为 <strong>${gua.shuangSum}</strong></div>
          <div>${esc(gua.shuangRule || '')}</div>
        </div>
      </div>
      <div class="calc-formula" style="background:#f4f9f4;">
        <strong>配卦法则：</strong>${isDanShang ? '男命阳年 / 女命阴年 ➔ 单数天数作上卦，双数地数作下卦' : '男命阴年 / 女命阳年 ➔ 双数地数作上卦，单数天数作下卦'}<br>
        <strong>重卦结果：</strong>上卦【${gua.shang}】+ 下卦【${gua.xia}】➔ 先天卦：<strong style="color:var(--c-red);font-size:1.15em;">【${esc(gua.fullName || gua.name)}】</strong>
      </div>
      <div style="display:flex;justify-content:center;margin-top:10px;">
        <div class="gua-box">
          <h4>先天卦 · ${esc(gua.fullName || gua.name)}</h4>
          <div class="gua-display" style="padding:6px;">${renderGuaLines(gua.lines || [], yuan.yao, true, d.yaoHours)}</div>
          <div class="gua-info">上卦：${gua.shang} &nbsp; 下卦：${gua.xia}</div>
        </div>
      </div>
    </div>
  </div>`;

  // 步骤 4：卦起元堂演算法式
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤四 · 卦起元堂（动爻）定位演算法式</span>
      <span class="step-badge">按时辰取第几个阳爻 / 阴爻</span>
    </div>
    <div class="step-card-body">
      <div class="calc-formula">
        <div><strong>取爻过程：</strong>${esc(yuan.rule || '')}</div>
        <div><strong>动爻：</strong><strong style="color:var(--c-red);font-size:1.25em;">第 ${yuan.yao} 爻</strong>（图中高亮显示）</div>
      </div>
    </div>
  </div>`;

  // 步骤 5：变爻与天旋地转后天卦
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤五 · 变爻与天旋地转后天卦演算法式</span>
      <span class="step-badge">动爻翻转 · 上下互易</span>
    </div>
    <div class="step-card-body">
      <div class="calc-formula">
        <div><strong>动爻变爻：</strong>先天卦第 ${yuan.yao} 爻动变（${yuan.keepYao ? '按月令只变其卦、不易其爻（坎屯蹇）' : ((gua.lines||[])[6-yuan.yao]===1?'阳爻变阴爻':'阴爻变阳爻')}）</div>
        <div><strong>天旋地转法则：</strong>初爻变四爻、二爻变五爻、三爻变上爻，上下体翻转互易</div>
        <div><strong>后天重卦：</strong>推导得出后天卦为 <strong style="color:var(--c-red);font-size:1.15em;">【${esc(d.houTianFullName || d.houTianName)}】</strong></div>
      </div>
      <div style="display:flex;justify-content:center;margin-top:10px;">
        <div class="gua-box">
          <h4>后天卦 · ${esc(d.houTianFullName || d.houTianName)}</h4>
          <div class="gua-display" style="padding:6px;">${renderGuaLines(houTianLines, 0, false)}</div>
          <div class="gua-info">天旋地转，元堂变爻</div>
        </div>
      </div>
    </div>
  </div>`;

  // 步骤 6：内外互卦演算法式
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤六 · 内外互卦演算法式</span>
      <span class="step-badge">取二三四五爻</span>
    </div>
    <div class="step-card-body">
      <div class="calc-formula">
        <div><strong>取爻法则：</strong>去掉初爻与上爻，取中间四爻（二、三、四、五爻）相互：</div>
        <div>· 内互卦：取二、三、四爻 ➔ <strong style="color:var(--c-red);">【${d.huNei}】卦</strong></div>
        <div>· 外互卦：取三、四、五爻 ➔ <strong style="color:var(--c-red);">【${d.huWai}】卦</strong></div>
        <div>· 合互重卦：上${d.huWai}下${d.huNei} ➔ <strong style="color:var(--c-red);">【${d.huGuaHe}】卦</strong></div>
      </div>
      <div style="display:flex;justify-content:center;gap:30px;margin-top:10px;flex-wrap:wrap;">
        <div class="gua-box" style="width:140px;">
          <h4>内互卦 · ${d.huNei}</h4>
          <div class="gua-display" style="padding:4px;">${renderGuaLines(d.huNeiLines||[], 0, false)}</div>
        </div>
        <div class="gua-box" style="width:140px;">
          <h4>外互卦 · ${d.huWai}</h4>
          <div class="gua-display" style="padding:4px;">${renderGuaLines(d.huWaiLines||[], 0, false)}</div>
        </div>
      </div>
    </div>
  </div>`;

  // 步骤 7：安世应与六爻纳甲
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤七 · 安世应与六爻纳甲地支</span>
      <span class="step-badge">世应位 · 纳音配位</span>
    </div>
    <div class="step-card-body">
      <div class="calc-formula" style="margin-bottom:10px;">
        <strong>世应定位：</strong>卦身世在 <strong>第 ${d.shiYing?.[0]||1} 爻</strong>，应在 <strong>第 ${d.shiYing?.[1]||4} 爻</strong>（世应相隔三位）
      </div>
      <table class="data-table">
        <thead><tr><th>爻位</th><th>六爻</th><th>五爻</th><th>四爻</th><th>三爻</th><th>二爻</th><th>初爻</th></tr></thead>
        <tbody>
          <tr><td>爻象</td>${(gua.lines||[]).map(l => `<td>${l===1?'阳 ⚊':'阴 ⚋'}</td>`).join('')}</tr>
          <tr><td>时辰配位</td>${(d.yaoHours||[]).map(h => `<td>${esc(h) || '—'}</td>`).join('')}</tr>
        </tbody>
      </table>
    </div>
  </div>`;

  // 步骤 8：起值运卦（大运管年）
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤八 · 起值运卦（大运管年推演全表）</span>
      <span class="step-badge">阳九阴六 · 1-80岁大运全览</span>
    </div>
    <div class="step-card-body">
      <p style="margin-bottom:8px;color:#666;font-size:0.85em;">阳爻管九年，阴爻管六年，从元堂爻开始起运，六爻走完转行后天卦：</p>
      <table class="data-table">
        <thead><tr><th>大运</th><th>起止岁数</th><th>值运爻</th><th>爻性</th><th>管年期</th><th>所行卦期</th></tr></thead>
        <tbody>
          ${zhiYun.map((yun, i) => `<tr>
            <td><strong>第 ${i+1} 运</strong></td>
            <td>${yun.start} - ${yun.end} 岁</td>
            <td>第 ${yun.yao} 爻</td>
            <td>${esc(yun.type)}</td>
            <td>${yun.years} 年</td>
            <td>${esc(yun.period)}</td>
          </tr>`).join('')}
        </tbody>
      </table>
    </div>
  </div>`;

  // 步骤 9：附录P八卦加则演算法式（主线承接值运卦）
  const jz = d.jiaze || {};
  const pNums = { '乾': 9, '兑': 2, '离': 4, '震': 5, '巽': 6, '坎': 3, '艮': 1, '坤': 8 };
  const shangP = pNums[gua.shang] || 9;
  const xiaP = pNums[gua.xia] || 8;
  const huWaiP = pNums[d.huWai] || 1;
  const huNeiP = pNums[d.huNei] || 5;
  const calcBase = shangP * 1000 + xiaP * 100 + huWaiP * 10 + huNeiP;
  const jzBase = jz.base || calcBase;
  const jzNumber = jz.number || (jzBase + (jz.benMing || shangP));
  const cands = jz.candidates || [jzBase, jzBase+10, jzBase-10, jzBase+30, jzBase-30, jzBase+1327];

  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤九 · 附录P八卦加则演算法式</span>
      <span class="step-badge">附录P 5838核心断言自检 · 先天本卦加则基数</span>
    </div>
    <div class="step-card-body">
      <div class="calc-formula" style="margin-bottom:12px;">
        <div style="font-weight:700;color:var(--c-red);margin-bottom:6px;">正统八卦加则法式（上卦为千下为百，互上为十互下个）：</div>
        <div>· 先天卦：上卦【${gua.shang||'-'}】(配数 ${shangP} × 1000) + 下卦【${gua.xia||'-'}】(配数 ${xiaP} × 100) = ${shangP * 1000 + xiaP * 100}</div>
        <div>· 互体卦：外互【${d.huWai||'-'}】(配数 ${huWaiP} × 10) + 内互【${d.huNei||'-'}】(配数 ${huNeiP} × 1) = ${huWaiP * 10 + huNeiP}</div>
        <div style="margin-top:6px;">➔ <strong>四位加则基数：</strong><strong style="color:var(--c-red);font-size:1.25em;">${jzBase}</strong></div>
        <div style="margin-top:6px;font-size:0.9em;color:#444;">
          <strong>本命卦爻校正：</strong>基数 ${jzBase} + 本命加数 (${jz.benMing || shangP}) ➔ 条文数：<strong style="color:var(--c-gold);font-size:1.1em;">${jzNumber}</strong>
        </div>
      </div>
      <div class="calc-formula" style="background:#f4f9f4;border-left:4px solid green;margin-bottom:12px;">
        <strong style="color:green;">附录P 5838核心断言自检：</strong>
        <span style="color:#2d6a2e;">附录P 示例（上震坤坎艮 → 5838）在服务启动时自检，未通过则服务拒绝启动；本页能正常打开即表示该自检已通过。</span>
      </div>
      <div style="font-size:0.85em;color:#666;">
        <strong>加则衍生考刻候选数序列：</strong>${cands.slice(0, 8).map(c => `<span style="display:inline-block;padding:2px 6px;margin:2px;background:#fff;border:1px solid #ddd;border-radius:3px;">${c}</span>`).join('')}
      </div>
    </div>
  </div>`;

  // 步骤 10：坤集十七表初刻定分与考刻
  const chuKe = qin.chuKe || {};
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤十 · 坤集十七表初刻定分与考刻验算法式</span>
      <span class="step-badge">年支初刻定位 · 考父母/兄弟/夫妻/子女</span>
    </div>
    <div class="step-card-body">
      <div class="calc-formula" style="margin-bottom:10px;">
        <strong>初刻演算法式：</strong>未填生肖时，父、母按年支初刻。填了生肖才直查。锁刻只认初刻、一步加减 10、30、50，或对宫。直查有号不等于出生刻已定。
      </div>
      <table class="data-table">
        <thead><tr><th>六亲</th><th>所属坤集表</th><th>条文编号</th><th>条文断语</th></tr></thead>
        <tbody>
          <tr><td>父亲</td><td>${esc(chuKe.father?.table||'乾宫甲流度')}</td><td><strong>${esc(chuKe.father?.number||'-')}</strong></td><td>${esc(chuKe.father?.text||'-')}</td></tr>
          <tr><td>母亲</td><td>${esc(chuKe.mother?.table||'坤宫甲流度')}</td><td><strong>${esc(chuKe.mother?.number||'-')}</strong></td><td>${esc(chuKe.mother?.text||'-')}</td></tr>
          <tr><td>夫妻</td><td>${esc(chuKe.spouse?.table||'木/金宫甲流度')}</td><td><strong>${esc(chuKe.spouse?.number||'-')}</strong></td><td>${esc(chuKe.spouse?.text||'-')}</td></tr>
          <tr><td>儿子</td><td>${esc(chuKe.son?.table||'纳艮卦')}</td><td><strong>${esc(chuKe.son?.number||'-')}</strong></td><td>${esc(chuKe.son?.text||'-')}</td></tr>
          <tr><td>女儿</td><td>${esc(chuKe.daughter?.table||'纳兑卦')}</td><td><strong>${esc(chuKe.daughter?.number||'-')}</strong></td><td>${esc(chuKe.daughter?.text||'-')}</td></tr>
        </tbody>
      </table>
    </div>
  </div>`;

  // 步骤 11：张椿来大运与十四表流年
  const ln14 = tw.liu_nian_14 || {};
  const y14 = ln14.years || [];
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤十一 · 张椿来大运与十四表流年（岁流度推导全表）</span>
      <span class="step-badge">纯Go内核 · 1-80岁流年无对号表</span>
    </div>
    <div class="step-card-body">
      <div class="calc-formula" style="margin-bottom:10px;">
        先天命数：<strong>${esc(ln14.cong_num||'-')}</strong> · 考刻分：<strong>${esc(ln14.moment_cn||'-')}</strong> · 本命数：<strong>${esc(ln14.main_num||'-')}</strong> · 后天命数：<strong>${esc(ln14.pn_num||'-')}</strong>
      </div>
      ${y14.length ? `
      <div style="max-height:300px;overflow-y:auto;">
        <table class="data-table">
          <thead><tr><th>岁数</th><th>干支</th><th>字母</th><th>原号</th><th>校正号</th><th>断语摘录</th></tr></thead>
          <tbody>
            ${y14.map(r => `<tr>
              <td>${r.age} 岁</td>
              <td>${esc(r.gz||'')}</td>
              <td>${esc(r.letter||'')}</td>
              <td>${r.n0||''}</td>
              <td><strong style="color:var(--c-red);">${r.n1||''}</strong></td>
              <td>${esc((r.original_text||'').slice(0, 30))}</td>
            </tr>`).join('')}
          </tbody>
        </table>
      </div>` : '<div style="color:#888;">十四表流年推导中...</div>'}
    </div>
  </div>`;

  // 步骤 12：铁板正统命盘与流年条文总装配全览
  const mingPanList = tw.ming_pan?.tiaowen_list || [];
  const yuanList = tw.yuan_flow?.tiaowen_list || [];
  const liuNianList = tw.liu_nian?.tiaowen_list || [];
  const hjList = tw.huangji?.tiaowen_list || [];

  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤十二 · 铁板神数正统命盘与流年条文总装配全览</span>
      <span class="step-badge">命盘核心条文 + 铁板十四表流年条文</span>
    </div>
    <div class="step-card-body">
      <h4 style="color:var(--c-red);margin-bottom:8px;">1. 命盘条文（${esc(tw.ming_pan?.system || '坤集')}，共 ${mingPanList.length} 条）</h4>
      <div style="max-height:280px;overflow-y:auto;margin-bottom:15px;">
        ${mingPanList.map(a => renderTiaowenItem(a)).join('') || '<div style="color:#888;">暂无条文</div>'}
      </div>
      <h4 style="color:var(--c-red);margin-bottom:8px;">1b. 原流程（${esc(tw.yuan_flow?.system || '八卦加则与由卦变数')}，共 ${yuanList.length} 条，不作断语）</h4>
      <div style="max-height:180px;overflow-y:auto;margin-bottom:15px;">
        ${yuanList.map(a => renderTiaowenItem(a)).join('') || '<div style="color:#888;">暂无</div>'}
      </div>
      <h4 style="color:var(--c-red);margin-bottom:8px;">2. 铁板流年条文（十四表岁流度推导，共 ${liuNianList.length} 条）</h4>
      <div style="max-height:280px;overflow-y:auto;">
        ${liuNianList.map(a => renderTiaowenItem(a)).join('') || '<div style="color:#888;">暂无条文</div>'}
      </div>
    </div>
  </div>`;

  // 步骤 13：皇极经世（皇极易数）独立体用推算过程（移到最后作为独立外围系统）
  html += `
  <div class="step-card">
    <div class="step-card-header">
      <span>步骤十三 · 皇极经世（皇极易数）独立体用推算过程</span>
      <span class="step-badge">独立外围系统 · 元会运世太玄体用合数</span>
    </div>
    <div class="step-card-body">
      <div style="padding:10px 14px;background:#fef9e7;border-left:4px solid var(--c-gold);border-radius:4px;margin-bottom:12px;font-size:0.88em;line-height:1.6;color:#705010;">
        <strong>独立系统说明：</strong>邵雍《皇极经世》以四柱干支太玄数配元、会、运、世，通过体用合数推求大数，完全独立于铁板八卦加则与坤集查表主线，作为多维体用合数印证对照。
      </div>
      <div class="calc-formula" style="margin-bottom:10px;">
        <strong>体用互合成数：</strong><span class="calc-highlight" style="font-size:1.3em;">${hj.heShu || hj.yuanHui || '-'}</span>（独立太玄体用模型）
      </div>
      <table class="data-table" style="margin-bottom:12px;">
        <thead><tr><th>体系</th><th>元（年）</th><th>会（月）</th><th>运（日）</th><th>世（时）</th><th>体用合数</th></tr></thead>
        <tbody>
          <tr>
            <td>太玄数值</td>
            <td>${hj.yuan||0}</td>
            <td>${hj.hui||0}</td>
            <td>${hj.yun||0}</td>
            <td>${hj.shi||0}</td>
            <td><strong style="color:var(--c-red);font-size:1.15em;">${hj.heShu||0}</strong></td>
          </tr>
        </tbody>
      </table>
      ${hjCalc && hjCalc.length ? `<div style="margin-top:8px;margin-bottom:12px;font-size:0.85em;color:#666;">推导过程明细：${esc(JSON.stringify(hjCalc))}</div>` : ''}
      <h4 style="color:var(--c-red);margin-bottom:8px;">皇极易数独立参考条文（共 ${hjList.length} 条）</h4>
      <div style="max-height:280px;overflow-y:auto;">
        ${hjList.map(a => renderTiaowenItem(a)).join('') || '<div style="color:#888;">暂无条文</div>'}
      </div>
    </div>
  </div>`;

  panel.innerHTML = html;
  setTimeout(() => panel.scrollIntoView({ behavior: 'smooth' }), 100);
}

function getGuaName(upper, lower) {
  // GUA_64 键为 lower+upper（下卦_上卦），通过逆序查值实现卦象与卦名匹配
  return GUA_64[lower+upper] || upper+lower;
}








// ================= 渲染 =================




function renderTiaowenItem(art) {
  const ageLabel = art.age_info ? `<span style="color:#888;font-size:0.85em;">(${esc(art.age_info)})</span>` : '';
  const fortuneColor = art.fortune_level?.includes('吉') ? 'green' : (art.fortune_level?.includes('凶') ? 'var(--c-red)' : '#666');
  return `
    <div class="tiaowen-item" onclick="showArticleDetail(${art.tiaowen_no})" style="display:block;width:100%;margin:4px 0;padding:8px;border:1px solid var(--c-border);border-radius:6px;cursor:pointer;transition:all 0.3s;" onmouseover="this.style.background='#f5f0e8'" onmouseout="this.style.background=''">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:4px;">
        <strong style="color:var(--c-red);font-size:0.95em;">条文 ${art.tiaowen_no}</strong>
        <span style="color:var(--c-gold);font-size:0.8em;">${esc(art.hj_role || art.category || '')}</span>
      </div>
      <div style="font-size:0.9em;margin-bottom:2px;">${esc(art.original_text)} ${ageLabel}</div>
      <div style="font-size:0.8em;color:#666;">${esc(art.baihua?.substring(0, 50) || '')}${art.baihua?.length > 50 ? '...' : ''}</div>
      <div style="margin-top:4px;font-size:0.75em;">
        <span style="color:${fortuneColor};">${esc(art.fortune_level || '')}</span>
        ${art.aspects ? `<span style="color:#888;margin-left:6px;">${esc(art.aspects)}</span>` : ''}
      </div>
    </div>`;
}


function renderGuaLines(lines, dongYao, showHours, customHours) {
  let html = '';
  for (let i = 0; i < 6; i++) {
    const yaoNum = 6 - i;
    const isDong = yaoNum === dongYao;
    const type = lines[i] === 1 ? 'yang' : 'yin';
    const hourLabel = customHours ? esc(customHours[i]) : '';
    if (showHours) {
      html += `<div class="gua-line-wrap"><span class="gua-hour-label">${hourLabel}</span><div class="gua-line ${esc(type)} ${isDong?'dong':''}"></div></div>`;
    } else {
      html += `<div class="gua-line ${esc(type)} ${isDong?'dong':''}"></div>`;
    }
    if (isDong) html += `<div class="gua-label">第${yaoNum}爻（动）</div>`;
  }
  return html;
}


