// 后台页面：管理面板各标签页（概览、用户、测算记录、规则与条文、批量删除）。由 admin.html 内联脚本按职责拆出，须按 core → verify → panel → db 的顺序加载。
// ================= 管理后台 =================

let currentAdminTab = 'stats';

function openAdminPanel() {
  document.getElementById('authOverlay').classList.add('hidden');
  document.getElementById('adminPanel').classList.add('show');
  // 重置 sidebar 到测算管理
  document.querySelectorAll('.admin-sidebar-item').forEach(el => el.classList.remove('active'));
  const calcItem = document.querySelector('.admin-sidebar-item[onclick*="calculate"]');
  if (calcItem) calcItem.classList.add('active');
  // 重置内容到测算管理
  const tabs = ['adminStatsTab','adminUsersTab','adminAdminsTab','adminUserRecordsTab','adminGuestRecordsTab','adminTbRulesTab','adminTbArticlesTab','adminZwDataTab','adminZwArticlesTab','adminMlDataTab','adminCalculateTab','adminDbTab'];
  tabs.forEach(id => { const el = document.getElementById(id); if (el) el.style.display = 'none'; });
  const calcTab = document.getElementById('adminCalculateTab');
  if (calcTab) calcTab.style.display = 'block';
  // 自动触发验算，呈现 13 步骤全景推导（等出生地列表加载完，避免“未选择出生地”的误报）
  (window.placesReady || Promise.resolve()).then(() => adminCalculate());
}

function closeAdminPanel() {
  document.getElementById('adminPanel').classList.remove('show');
}

function switchAdminTab(tab) {
  currentAdminTab = tab;
  document.querySelectorAll('.admin-sidebar-item').forEach(el => el.classList.remove('active'));
  if (event && event.target) event.target.classList.add('active');

  // 隐藏所有内容
  const tabs = ['adminStatsTab','adminUsersTab','adminAdminsTab','adminUserRecordsTab','adminGuestRecordsTab','adminTbRulesTab','adminTbArticlesTab','adminZwDataTab','adminZwArticlesTab','adminMlDataTab','adminCalculateTab','adminDbTab'];
  tabs.forEach(id => { const el = document.getElementById(id); if (el) el.style.display = 'none'; });

  // 显示当前标签
  const tabMap = {
    'stats': 'adminStatsTab',
    'users': 'adminUsersTab',
    'admins': 'adminAdminsTab',
    'userRecords': 'adminUserRecordsTab',
    'guestRecords': 'adminGuestRecordsTab',
    'tbRules': 'adminTbRulesTab',
    'tbArticles': 'adminTbArticlesTab',
    'zwData': 'adminZwDataTab',
    'zwArticles': 'adminZwArticlesTab',
    'mlData': 'adminMlDataTab',
    'calculate': 'adminCalculateTab',
    'dbBrowser': 'adminDbTab'
  };
  const target = document.getElementById(tabMap[tab]);
  if (target) target.style.display = 'block';

  if (tab === 'calculate') {
    const panel = document.getElementById('adminResultPanel');
    if (!panel || panel.innerHTML.trim() === '' || panel.style.display === 'none') {
      adminCalculate();
    }
  }

  // 加载数据
  if (tab === 'stats') loadAdminStats();
  if (tab === 'users') loadAdminUsers();
  if (tab === 'admins') loadAdminAdmins();
  if (tab === 'userRecords') loadAdminUserRecords();
  if (tab === 'guestRecords') loadAdminGuestRecords();
  if (tab === 'tbRules') loadAdminTbRules();
  if (tab === 'tbArticles') loadAdminTbArticles();
  if (tab === 'zwData') loadAdminZwRules();
  if (tab === 'zwArticles') loadAdminZwArticles();
  if (tab === 'dbBrowser') loadDbBrowser();
}

async function loadAdminStats() {
  try {
    const res = await apiFetch(`${API_BASE}/admin/stats`);
    const data = await res.json();
    if (data.success) {
      document.getElementById('statUsers').textContent = data.data.users;
      document.getElementById('statAdmins').textContent = data.data.admins;
      document.getElementById('statUserRecords').textContent = data.data.user_records;
      document.getElementById('statGuestRecords').textContent = data.data.guest_records;
      document.getElementById('statTbRules').textContent = data.data.tb_rules;
      document.getElementById('statTbArticles').textContent = data.data.tb_articles;
      document.getElementById('statZwRules').textContent = data.data.zw_rules;
      document.getElementById('statZwData').textContent = data.data.zw_data;
    }
  } catch (e) {
    console.error('加载统计失败:', e);
  }
  loadSystemArch();
}

async function loadSystemArch() {
  const container = document.getElementById('sysArch');
  if (!container) return;
  try {
    const res = await apiFetch(`${API_BASE}/admin/system-arch`);
    const data = await res.json();
    if (!data.success || !data.data) { container.innerHTML = ''; return; }
    const fw = data.data.framework || {};
    const dbs = data.data.databases || [];
    let html = '';
    // 软件框架
    html += `<div class="arch-card"><h4>软件框架结构 (纯 Go 高性能架构)</h4><div class="arch-tree">`;
    html += `<div class="node root">${esc(fw.name || '铁版神数预测系统')}</div><div class="branch">`;
    html += `<div class="node folder">${esc(fw.entry || 'main.go')}</div><div class="branch">`;
    html += `<div class="node file">Go Web 核心服务主入口<span class="comment">端口 ${fw.port || 3456}</span></div>`;
    (fw.middleware || []).forEach(m => {
      html += `<div class="node file">${esc(m.name)}<span class="comment">${esc(m.note)}</span></div>`;
    });
    html += `</div>`;
    html += `<div class="node folder">routes/ 核心路由层</div><div class="branch">`;
    (fw.routes || []).forEach(r => {
      html += `<div class="node file">${esc(r.file)}<span class="comment">${esc(r.note)}</span></div>`;
    });
    html += `</div>`;
    html += `<div class="node folder">middleware/ 中间件层</div><div class="branch">`;
    (fw.middleware_files || []).forEach(m => {
      html += `<div class="node file">${esc(m.file)}<span class="comment">${esc(m.note)}</span></div>`;
    });
    html += `</div>`;
    html += `<div class="node folder">services/ 算法与核心逻辑层</div><div class="branch">`;
    (fw.services || []).forEach(s => {
      html += `<div class="node file">${esc(s.file)}<span class="comment">${esc(s.note)}</span></div>`;
    });
    html += `</div></div></div></div>`;
    // 数据库表结构
    html += `<div class="arch-card"><h4>数据库表结构 (SQLite 双库全景)</h4><div class="arch-tree">`;
    dbs.forEach(db => {
      html += `<div class="node root">${esc(db.name)} <span class="comment">${esc(db.note || '')}</span></div><div class="branch">`;
      (db.tables || []).forEach(t => {
        html += `<div class="node file">${esc(t.name)}<span class="comment">${esc(t.note || '')}</span></div>`;
      });
      html += `</div>`;
    });
    html += `</div></div>`;
    container.innerHTML = html;
  } catch (e) {
    console.error('加载架构信息失败:', e);
    container.innerHTML = '<div style="color:var(--c-red);padding:20px;">架构信息加载失败，请检查后台服务状态。</div>';
  }
}

async function loadAdminUsers() {
  const tbody = document.getElementById('adminUsersBody');
  tbody.innerHTML = '<tr><td colspan="9" style="text-align:center;color:#888;">加载中...</td></tr>';
  try {
    const res = await apiFetch(`${API_BASE}/admin/users`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="9" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="9" style="text-align:center;color:#888;">暂无用户</td></tr>'; return; }
    tbody.innerHTML = data.data.map(u => `
      <tr>
        <td>${u.id}</td><td>${esc(u.username)}</td><td>${esc(u.real_name || '-')}</td>
        <td>${esc(u.gender || '-')}</td><td>${esc(u.birth_date || '-')}</td><td>${esc(u.email || '-')}</td><td>${esc(u.phone || '-')}</td>
        <td>${esc(u.created_at)}</td>
        <td>
          <button class="btn-secondary" onclick="deleteUser(${u.id})" style="margin:0;padding:4px 10px;font-size:0.8em;">删除</button>
        </td>
      </tr>
    `).join('');
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="9" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

async function loadAdminAdmins() {
  const tbody = document.getElementById('adminAdminsBody');
  tbody.innerHTML = '<tr><td colspan="8" style="text-align:center;color:#888;">加载中...</td></tr>';
  try {
    const res = await apiFetch(`${API_BASE}/admin/admins`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="8" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="8" style="text-align:center;color:#888;">暂无管理员</td></tr>'; return; }
    tbody.innerHTML = data.data.map(a => {
        const isSelf = currentUser && currentUser.id === a.id;
        return `
          <tr>
            <td>${a.id}</td><td>${esc(a.username)}</td><td>${esc(a.role)}</td>
            <td>${esc(a.email || '-')}</td><td>${esc(a.phone || '-')}</td>
            <td>${a.is_active ? '启用' : '禁用'}</td>
            <td>${esc(a.created_at)}</td>
            <td>${isSelf ? '<button class="btn-secondary" onclick="openChangePasswordModal()" style="margin:0;padding:4px 10px;font-size:0.8em;">修改密码</button>' : '-'}</td>
          </tr>
        `;
      }).join('');
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="8" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

let selectedUserRecs = new Set();
let selectedGuestRecs = new Set();

function toggleSelectAll(type) {
  const isUser = type === 'user';
  const master = document.getElementById(isUser ? 'selectAllUser' : 'selectAllGuest');
  const cls = isUser ? '.rec-check-user' : '.rec-check-guest';
  const set = isUser ? selectedUserRecs : selectedGuestRecs;
  document.querySelectorAll(cls).forEach(cb => {
    cb.checked = master.checked;
    const id = parseInt(cb.value);
    if (master.checked) set.add(id);
    else set.delete(id);
  });
  updateBatchBtn(type);
}

function onRecCheckChange(type, cb) {
  const isUser = type === 'user';
  const id = parseInt(cb.value);
  const set = isUser ? selectedUserRecs : selectedGuestRecs;
  if (cb.checked) set.add(id);
  else set.delete(id);
  updateBatchBtn(type);
}

function updateBatchBtn(type) {
  const isUser = type === 'user';
  const set = isUser ? selectedUserRecs : selectedGuestRecs;
  const btn = document.getElementById(isUser ? 'btnBatchDelUser' : 'btnBatchDelGuest');
  if (!btn) return;
  if (set.size > 0) {
    btn.style.display = 'inline-block';
    btn.textContent = `批量删除选中项 (${set.size})`;
  } else {
    btn.style.display = 'none';
  }
}

async function batchDeleteRecords(type) {
  const isUser = type === 'user';
  const set = isUser ? selectedUserRecs : selectedGuestRecs;
  if (set.size === 0) { alert('请先勾选需要删除的记录'); return; }
  const count = set.size;
  if (!confirm(`确定要永久删除选中的 ${count} 条测算记录吗？此操作不可撤销。`)) return;
  const ids = Array.from(set);
  try {
    const endpoint = isUser ? `${API_BASE}/admin/records/user/batch-delete` : `${API_BASE}/admin/records/guest/batch-delete`;
    const res = await apiFetch(endpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids })
    });
    const data = await res.json();
    if (data.success) {
      alert(`已成功删除 ${data.affected || count} 条记录`);
      set.clear();
      updateBatchBtn(type);
      const master = document.getElementById(isUser ? 'selectAllUser' : 'selectAllGuest');
      if (master) master.checked = false;
      if (isUser) loadAdminUserRecords();
      else loadAdminGuestRecords();
      loadAdminStats();
    } else {
      alert('批量删除失败: ' + (data.error || '未知错误'));
    }
  } catch (e) {
    alert('请求失败，请检查服务状态');
  }
}

async function loadAdminUserRecords() {
  const tbody = document.getElementById('adminUserRecordsBody');
  tbody.innerHTML = '<tr><td colspan="10" style="text-align:center;color:#888;">加载中...</td></tr>';
  selectedUserRecs.clear();
  updateBatchBtn('user');
  const master = document.getElementById('selectAllUser');
  if (master) master.checked = false;
  try {
    const res = await apiFetch(`${API_BASE}/admin/records/user`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="10" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="10" style="text-align:center;color:#888;">暂无记录</td></tr>'; return; }
    tbody.innerHTML = data.data.map(r => `
      <tr>
        <td style="text-align:center;"><input type="checkbox" class="rec-check-user" value="${r.id}" onchange="onRecCheckChange('user', this)"></td>
        <td>${r.id}</td><td>${esc(r.username)}</td><td>${esc(r.birth_date)} ${esc(r.birth_time)}</td>
        <td>${esc(r.gender)}</td><td>${esc(r.gua_name || '-')}</td><td>${esc(r.yuan_tang || '-')}</td>
        <td>${esc(r.huang_ji || '-')}</td><td>${esc(r.created_at)}</td>
        <td>
          <button class="btn-secondary" onclick="verifyRecordFromTable(${jsArg(r.birth_date)}, ${jsArg(r.birth_time)}, ${jsArg(r.gender)})" style="margin:0 4px 0 0;padding:4px 8px;font-size:0.8em;color:var(--c-red);font-weight:bold;">🔬 验算</button>
          <button class="btn-secondary" onclick="deleteUserRecord(${r.id})" style="margin:0;padding:4px 10px;font-size:0.8em;">删除</button>
        </td>
      </tr>
    `).join('');
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="10" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

async function loadAdminGuestRecords() {
  const tbody = document.getElementById('adminGuestRecordsBody');
  tbody.innerHTML = '<tr><td colspan="10" style="text-align:center;color:#888;">加载中...</td></tr>';
  selectedGuestRecs.clear();
  updateBatchBtn('guest');
  const master = document.getElementById('selectAllGuest');
  if (master) master.checked = false;
  try {
    const res = await apiFetch(`${API_BASE}/cs/guest-records`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="10" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="10" style="text-align:center;color:#888;">暂无记录</td></tr>'; return; }
    tbody.innerHTML = data.data.map(r => `
      <tr>
        <td style="text-align:center;"><input type="checkbox" class="rec-check-guest" value="${r.id}" onchange="onRecCheckChange('guest', this)"></td>
        <td>${r.id}</td><td>${esc((r.session_id||'').substring(0, 16))}...</td><td>${esc(r.birth_date)} ${esc(r.birth_time)}</td>
        <td>${esc(r.gender)}</td><td>${esc(r.gua_name || '-')}</td><td>${esc(r.yuan_tang || '-')}</td>
        <td>${esc(r.huang_ji || '-')}</td><td>${esc(r.created_at)}</td>
        <td>
          <button class="btn-secondary" onclick="verifyRecordFromTable(${jsArg(r.birth_date)}, ${jsArg(r.birth_time)}, ${jsArg(r.gender)})" style="margin:0 4px 0 0;padding:4px 8px;font-size:0.8em;color:var(--c-red);font-weight:bold;">🔬 验算</button>
          <button class="btn-secondary" onclick="deleteGuestRecord(${r.id})" style="margin:0;padding:4px 10px;font-size:0.8em;">删除</button>
        </td>
      </tr>
    `).join('');
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="10" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

function verifyRecordFromTable(birthDate, birthTime, gender) {
  switchAdminTab('calculate');
  if (birthDate) document.getElementById('adminBirthDate').value = birthDate;
  setPlaceNone(); // 记录里存的是当时排盘采用的时间，按原样复现
  updateCalHint();
  if (birthTime) {
    const parts = birthTime.split(':');
    document.getElementById('adminBirthTime').value = (parts[0] || '12').padStart(2, '0') + ':' + (parts[1] || '00').padStart(2, '0');
  }
  const group = document.getElementById('adminGenderGroup');
  if (group && gender) {
    group.querySelectorAll('.gender-option').forEach(e => {
      if (e.dataset.val === gender) e.classList.add('active');
      else e.classList.remove('active');
    });
  }
  adminCalculate();
}

async function loadAdminTbRules() {
  const tbody = document.getElementById('adminTbRulesBody');
  tbody.innerHTML = '<tr><td colspan="5" style="text-align:center;color:#888;">加载中...</td></tr>';
  try {
    const res = await apiFetch(`${API_BASE}/admin/tb-rules`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="5" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="5" style="text-align:center;color:#888;">暂无规则</td></tr>'; return; }
    tbody.innerHTML = data.data.map(r => `
      <tr>
        <td>${r.id}</td><td>${esc(r.category)}</td><td>${esc(r.rule_key)}</td>
        <td>${esc(r.description || '-')}</td><td>${r.priority}</td>
      </tr>
    `).join('');
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="5" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

let _tbArticlePage = 0;
const _tbArticleLimit = 50;
let _tbArticleTotalPages = 0;

async function loadAdminTbArticles(page = 0) {
  _tbArticlePage = page;
  const tbody = document.getElementById('adminTbArticlesBody');
  const pager = document.getElementById('tbArticlesPager');
  const detail = document.getElementById('tbArticleDetail');
  tbody.innerHTML = '<tr><td colspan="3" style="text-align:center;color:#888;">加载中...</td></tr>';
  if (detail) detail.style.display = 'none';
  try {
    const res = await apiFetch(`${API_BASE}/admin/tb-articles?limit=${_tbArticleLimit}&offset=${page * _tbArticleLimit}`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="3" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="3" style="text-align:center;color:#888;">暂无条文</td></tr>'; pager.style.display = 'none'; return; }
    tbody.innerHTML = data.data.map(a => `
      <tr>
        <td>${a.tiaowen_no}</td><td>${esc(a.category)}</td><td>${esc(a.content || '-')}</td>
      </tr>
    `).join('');
    _tbArticleTotalPages = Math.ceil(data.total / _tbArticleLimit);
    pager.style.display = data.total > _tbArticleLimit ? 'block' : 'none';
    document.getElementById('tbArticlesPageInfo').textContent = `第 ${_tbArticlePage + 1} 页 / 共 ${_tbArticleTotalPages} 页（共 ${data.total} 条）`;
    const select = document.getElementById('tbArticlePageSelect');
    if (select) {
      select.innerHTML = '<option value="">跳转页码</option>';
      for (let i = 1; i <= _tbArticleTotalPages; i++) {
        select.innerHTML += `<option value="${i - 1}" ${i - 1 === _tbArticlePage ? 'selected' : ''}>第 ${i} 页</option>`;
      }
    }
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="3" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

function changeTbArticlePage(delta) {
  const newPage = _tbArticlePage + delta;
  if (newPage < 0 || newPage >= _tbArticleTotalPages) return;
  loadAdminTbArticles(newPage);
}

function jumpTbArticlePage(pageStr) {
  const page = parseInt(pageStr, 10);
  if (isNaN(page) || page < 0 || page >= _tbArticleTotalPages) return;
  loadAdminTbArticles(page);
}

async function searchTbArticle(no) {
  const input = document.getElementById('tbArticleSearchNo');
  const detail = document.getElementById('tbArticleDetail');
  const contentDiv = document.getElementById('tbArticleDetailContent');
  const resultLabel = document.getElementById('tbArticleSearchResult');
  const num = no || parseInt(input.value, 10);
  if (!num || num < 1001 || num > 13000) {
    resultLabel.textContent = '请输入1001-13000之间的编号';
    resultLabel.style.color = 'var(--c-red)';
    return;
  }
  resultLabel.textContent = '检索中...';
  resultLabel.style.color = 'var(--c-gold)';
  try {
    const res = await fetch(`${API_BASE}/tiarticles/${num}`);
    const data = await res.json();
    if (!data.success) {
      resultLabel.textContent = '未找到该条文';
      resultLabel.style.color = 'var(--c-red)';
      detail.style.display = 'none';
      return;
    }
    const a = data.data;
    contentDiv.innerHTML = `
      <div style="margin-bottom:6px;"><strong>编号：</strong>${a.tiaowen_no}</div>
      <div style="margin-bottom:6px;"><strong>所属集：</strong>${esc(a.category)}</div>
      <div style="padding:10px; background:#fff; border-radius:4px; line-height:1.8;">${esc(a.content || '-')}</div>
    `;
    detail.style.display = 'block';
    resultLabel.textContent = '检索成功';
    resultLabel.style.color = 'green';
    if (input) input.value = num;
  } catch (e) {
    resultLabel.textContent = '检索失败';
    resultLabel.style.color = 'var(--c-red)';
  }
}

let _zwArticlePage = 0;
const _zwArticleLimit = 50;
let _zwArticleTotalPages = 0;

async function loadAdminZwArticles(page = 0) {
  _zwArticlePage = page;
  const tbody = document.getElementById('adminZwArticlesBody');
  const pager = document.getElementById('zwArticlesPager');
  tbody.innerHTML = '<tr><td colspan="3" style="text-align:center;color:#888;">加载中...</td></tr>';
  try {
    const res = await apiFetch(`${API_BASE}/admin/zw-articles?limit=${_zwArticleLimit}&offset=${page * _zwArticleLimit}`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="3" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="3" style="text-align:center;color:#888;">暂无断文</td></tr>'; pager.style.display = 'none'; return; }
    tbody.innerHTML = data.data.map(a => `
      <tr>
        <td>${a.data_no}</td><td>${esc(a.category)}</td><td>${esc(a.content || '-')}</td>
      </tr>
    `).join('');
    _zwArticleTotalPages = Math.ceil(data.total / _zwArticleLimit);
    pager.style.display = data.total > _zwArticleLimit ? 'block' : 'none';
    document.getElementById('zwArticlesPageInfo').textContent = `第 ${_zwArticlePage + 1} 页 / 共 ${_zwArticleTotalPages} 页（共 ${data.total} 条）`;
    const select = document.getElementById('zwArticlePageSelect');
    if (select) {
      select.innerHTML = '<option value="">跳转页码</option>';
      for (let i = 1; i <= _zwArticleTotalPages; i++) {
        select.innerHTML += `<option value="${i - 1}" ${i - 1 === _zwArticlePage ? 'selected' : ''}>第 ${i} 页</option>`;
      }
    }
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="3" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

function changeZwArticlePage(delta) {
  const newPage = _zwArticlePage + delta;
  if (newPage < 0 || newPage >= _zwArticleTotalPages) return;
  loadAdminZwArticles(newPage);
}

function jumpZwArticlePage(pageStr) {
  const page = parseInt(pageStr, 10);
  if (isNaN(page) || page < 0 || page >= _zwArticleTotalPages) return;
  loadAdminZwArticles(page);
}

async function loadAdminZwRules() {
  const tbody = document.getElementById('adminZwRulesBody');
  tbody.innerHTML = '<tr><td colspan="6" style="text-align:center;color:#888;">加载中...</td></tr>';
  try {
    const res = await apiFetch(`${API_BASE}/admin/zw-rules`);
    const data = await res.json();
    if (!data.success) { tbody.innerHTML = `<tr><td colspan="6" style="text-align:center;color:var(--c-red);">${esc(data.error)}</td></tr>`; return; }
    if (data.data.length === 0) { tbody.innerHTML = '<tr><td colspan="6" style="text-align:center;color:#888;">暂无规则</td></tr>'; return; }
    tbody.innerHTML = data.data.map(r => `
      <tr>
        <td>${r.id}</td><td>${esc(r.category)}</td><td>${esc(r.subcategory || '-')}</td>
        <td>${esc(r.rule_key)}</td><td>${esc(r.description || '-')}</td><td>${r.priority}</td>
      </tr>
    `).join('');
  } catch (e) {
    tbody.innerHTML = `<tr><td colspan="6" style="text-align:center;color:var(--c-red);">加载失败</td></tr>`;
  }
}

async function deleteUser(id) {
  if (!confirm('确定删除该用户？')) return;
  try {
    const res = await apiFetch(`${API_BASE}/admin/user/${id}`, { method: 'DELETE' });
    const data = await res.json();
    if (data.success) { loadAdminUsers(); loadAdminStats(); }
    else alert(data.error);
  } catch (e) { alert('删除失败'); }
}

async function deleteUserRecord(id) {
  if (!confirm('确定删除该记录？')) return;
  try {
    const res = await apiFetch(`${API_BASE}/admin/record/user/${id}`, { method: 'DELETE' });
    const data = await res.json();
    if (data.success) { loadAdminUserRecords(); loadAdminStats(); }
    else alert(data.error);
  } catch (e) { alert('删除失败'); }
}

async function deleteGuestRecord(id) {
  if (!confirm('确定删除该记录？')) return;
  try {
    const res = await apiFetch(`${API_BASE}/admin/record/guest/${id}`, { method: 'DELETE' });
    const data = await res.json();
    if (data.success) { loadAdminGuestRecords(); loadAdminStats(); }
    else alert(data.error);
  } catch (e) { alert('删除失败'); }
}

