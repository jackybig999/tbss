// 后台页面：数据库浏览器与 SQL 控制台。由 admin.html 内联脚本按职责拆出，须按 core → verify → panel → db 的顺序加载。
// ================= 数据库浏览器 =================
let _dbBrowserData = { db: null, table: null, page: 0, limit: 100, total: 0, columns: [] };

async function loadDbBrowser() {
  const tree = document.getElementById('dbTree');
  tree.innerHTML = '<div style="color:#888;text-align:center;padding:20px;">加载中...</div>';
  try {
    const res = await apiFetch(`${API_BASE}/admin/db/databases`);
    const data = await res.json();
    if (!data.success) { tree.innerHTML = `<div style="color:var(--c-red);padding:10px;">${esc(data.error)}</div>`; return; }

    let html = '';
    for (const db of data.data) {
      html += `<div class="db-tree-group">`;
      html += `<div class="db-tree-header" onclick="toggleDbTree(${jsArg(db.name)})">`;
      html += `<span id="db-arrow-${esc(db.name)}">▸</span> ${esc(db.name)}</div>`;
      html += `<div id="db-tables-${esc(db.name)}" style="display:none;">加载中...</div>`;
      html += `</div>`;
    }
    tree.innerHTML = html;
  } catch (e) {
    tree.innerHTML = `<div style="color:var(--c-red);padding:10px;">加载失败</div>`;
  }
}

async function toggleDbTree(dbName) {
  const container = document.getElementById(`db-tables-${dbName}`);
  const arrow = document.getElementById(`db-arrow-${dbName}`);
  if (!container || !arrow) return;
  if (container.style.display === 'none') {
    container.style.display = 'block';
    arrow.textContent = '▾';
    if (container.textContent === '加载中...') {
      try {
        const res = await apiFetch(`${API_BASE}/admin/db/tables/${encodeURIComponent(dbName)}`);
        const data = await res.json();
        if (!data.success) { container.innerHTML = `<div style="color:var(--c-red);padding:4px;">${esc(data.error)}</div>`; return; }
        if (data.data.length === 0) { container.innerHTML = '<div style="padding:4px;color:#888;">无表</div>'; return; }
        container.innerHTML = data.data.map(t =>
          `<div class="db-tree-item" onclick="selectDbTable(${jsArg(dbName)},${jsArg(t)},this)">${esc(t)}</div>`
        ).join('');
      } catch (e) {
        container.innerHTML = `<div style="color:var(--c-red);padding:4px;">加载失败</div>`;
      }
    }
  } else {
    container.style.display = 'none';
    arrow.textContent = '▸';
  }
}

async function selectDbTable(dbName, tableName, el) {
  document.querySelectorAll('.db-tree-item').forEach(i => i.classList.remove('active'));
  if (el) el.classList.add('active');
  _dbBrowserData = { db: dbName, table: tableName, page: 0, limit: 100, total: 0, columns: [] };
  document.getElementById('dbCurrentPath').textContent = `${dbName} / ${tableName}`;
  await loadDbDataPage();
}

async function loadDbDataPage() {
  const { db, table, page, limit } = _dbBrowserData;
  const wrap = document.getElementById('dbTableWrap');
  const pager = document.getElementById('dbPager');
  wrap.innerHTML = '<div style="text-align:center;color:#888;padding:40px;">加载中...</div>';
  pager.style.display = 'none';
  try {
    const res = await apiFetch(`${API_BASE}/admin/db/data/${encodeURIComponent(db)}/${encodeURIComponent(table)}?limit=${limit}&offset=${page * limit}`);
    const data = await res.json();
    if (!data.success) { wrap.innerHTML = `<div style="text-align:center;color:var(--c-red);padding:40px;">${esc(data.error)}</div>`; return; }
    _dbBrowserData.total = data.count;
    _dbBrowserData.columns = data.columns;
    renderDbTable(data.columns, data.data, db, table);
    const totalPages = Math.ceil(data.count / limit);
    document.getElementById('dbPageInfo').textContent = `第 ${page + 1} 页 / 共 ${totalPages} 页（共 ${data.count} 条）`;
    pager.style.display = data.count > limit ? 'flex' : 'none';
  } catch (e) {
    wrap.innerHTML = `<div style="text-align:center;color:var(--c-red);padding:40px;">加载失败</div>`;
  }
}

let _dbRowCache = [];

function renderDbTable(columns, rows, db, table) {
  const wrap = document.getElementById('dbTableWrap');
  _dbRowCache = rows;
  if (rows.length === 0) { wrap.innerHTML = '<div style="text-align:center;color:#888;padding:40px;">无数据</div>'; return; }
  let html = '<table class="data-table"><thead><tr>';
  columns.forEach(c => html += `<th>${esc(c)}</th>`);
  html += '<th>操作</th></tr></thead><tbody>';
  for (const row of rows) {
    html += '<tr>';
    columns.forEach(c => {
      let val = row[c];
      if (val === null || val === undefined) val = '';
      if (typeof val === 'object') val = JSON.stringify(val);
      html += `<td><input class="db-cell-edit" value="${escapeHtml(val)}" data-col="${esc(c)}" data-id="${esc(row.id || '')}"></td>`;
    });
    html += `<td><button class="btn-secondary" onclick="showDbRowDetail(${Number(row.id) || 0})">详情</button> <button class="btn-secondary" onclick="saveDbRow(${jsArg(db)},${jsArg(table)},${Number(row.id) || 0})">保存</button> <button class="btn-secondary" onclick="deleteDbRow(${jsArg(db)},${jsArg(table)},${Number(row.id) || 0})">删除</button></td>`;
    html += '</tr>';
  }
  html += '</tbody></table>';
  wrap.innerHTML = html;
}

function showDbRowDetail(id) {
  const row = _dbRowCache.find(r => r.id === id || r.id === String(id));
  if (!row) { alert('未找到该行数据'); return; }
  let html = '<div style="max-height:70vh;overflow:auto;">';
  for (const [key, val] of Object.entries(row)) {
    let display = val;
    if (typeof val === 'object') display = JSON.stringify(val, null, 2);
    html += `<div style="margin-bottom:10px;border-bottom:1px solid var(--c-border);padding-bottom:6px;">`;
    html += `<div style="font-weight:700;color:var(--c-red);font-size:0.9em;">${esc(key)}</div>`;
    html += `<div style="font-size:0.85em;white-space:pre-wrap;word-break:break-all;">${escapeHtml(display)}</div>`;
    html += `</div>`;
  }
  html += '</div>';

  const modal = document.createElement('div');
  modal.style.cssText = 'position:fixed;top:0;left:0;right:0;bottom:0;background:rgba(0,0,0,0.5);display:flex;align-items:center;justify-content:center;z-index:2000;';
  modal.innerHTML = `
    <div style="background:#fff;border:3px solid var(--c-gold);border-radius:12px;padding:25px;width:90%;max-width:600px;max-height:90vh;overflow:hidden;display:flex;flex-direction:column;">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:15px;">
        <h3 style="color:var(--c-red);margin:0;">行详情 (id: ${id})</h3>
        <span style="cursor:pointer;font-size:1.5em;" onclick="this.closest('.db-detail-modal').remove()">&times;</span>
      </div>
      <div style="flex:1;overflow:auto;">${html}</div>
      <button class="btn-primary" onclick="this.closest('.db-detail-modal').remove()" style="margin-top:15px;max-width:120px;">关闭</button>
    </div>
  `;
  modal.className = 'db-detail-modal';
  modal.onclick = e => { if (e.target === modal) modal.remove(); };
  document.body.appendChild(modal);
}

// HTML 转义（含引号）：接口返回的文本一律先转义再拼进页面；属性或内联事件里用 jsArg
function escapeHtml(text) { return esc(text); }
// 放进 onclick="..." 的 JS 字符串参数：先 JSON 字面量化，再做 HTML 转义
function jsArg(v) { return esc(JSON.stringify(String(v == null ? '' : v))); }

async function saveDbRow(db, table, id) {
  if (!id) { alert('该行无 id，无法更新'); return; }
  const inputs = document.querySelectorAll(`.db-cell-edit[data-id="${id}"]`);
  const updates = {};
  inputs.forEach(inp => {
    const col = inp.dataset.col;
    if (col !== 'id') updates[col] = inp.value;
  });
  try {
    const res = await apiFetch(`${API_BASE}/admin/db/update/${encodeURIComponent(db)}/${encodeURIComponent(table)}/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(updates)
    });
    const data = await res.json();
    if (data.success) { alert('保存成功'); await loadDbDataPage(); }
    else alert(data.error || '保存失败');
  } catch (e) { alert('保存失败'); }
}

async function deleteDbRow(db, table, id) {
  if (!id) { alert('该行无 id，无法删除'); return; }
  if (!confirm('确定删除该记录？')) return;
  try {
    const res = await apiFetch(`${API_BASE}/admin/db/delete/${encodeURIComponent(db)}/${encodeURIComponent(table)}/${encodeURIComponent(id)}`, { method: 'DELETE' });
    const data = await res.json();
    if (data.success) { alert('删除成功'); await loadDbDataPage(); }
    else alert(data.error || '删除失败');
  } catch (e) { alert('删除失败'); }
}

function changeDbPage(delta) {
  const newPage = _dbBrowserData.page + delta;
  if (newPage < 0 || newPage * _dbBrowserData.limit >= _dbBrowserData.total) return;
  _dbBrowserData.page = newPage;
  loadDbDataPage();
}

function refreshDbData() {
  if (_dbBrowserData.db && _dbBrowserData.table) loadDbDataPage();
  else loadDbBrowser();
}

async function execDbSql() {
  const sql = document.getElementById('dbSqlInput').value.trim();
  if (!sql) { alert('请输入 SQL'); return; }
  const db = _dbBrowserData.db || 'user_data';
  const wrap = document.getElementById('dbTableWrap');
  const pager = document.getElementById('dbPager');
  wrap.innerHTML = '<div style="text-align:center;color:#888;padding:40px;">执行中...</div>';
  pager.style.display = 'none';
  try {
    const res = await apiFetch(`${API_BASE}/admin/db/sql/${encodeURIComponent(db)}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ sql })
    });
    const data = await res.json();
    if (!data.success) { wrap.innerHTML = `<div style="text-align:center;color:var(--c-red);padding:40px;">${esc(data.error)}</div>`; return; }
    if (!data.data || data.data.length === 0) { wrap.innerHTML = `<div style="text-align:center;color:#888;padding:40px;">查询完成，共 ${data.count} 条，耗时 ${data.elapsed_ms}ms，无返回数据</div>`; return; }
    const cols = Object.keys(data.data[0]);
    renderDbTable(cols, data.data, db, 'sql');
    pager.style.display = 'none';
  } catch (e) {
    wrap.innerHTML = `<div style="text-align:center;color:var(--c-red);padding:40px;">执行失败</div>`;
  }
}

// 页面启动：必须是最后加载的脚本的最后一条语句（见 admin-core.js 的说明）。
checkAuth();
