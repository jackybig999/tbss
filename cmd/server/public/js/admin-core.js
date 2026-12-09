// 后台页面：全局状态、管理员登录与退出、会话检查、数据库连接状态。由 admin.html 内联脚本按职责拆出，须按 core → verify → panel → db 的顺序加载。
// ================= 配置 =================
let dbConnected = false;
let cachedRules = {};
let currentUser = null;
localStorage.removeItem('tieban_token'); // 清除旧版共享token
let authToken = localStorage.getItem('tieban_admin_token');


// 预加载测算相关规则（排卦、元堂）
(async function preloadCalcRules() {
  const keys = ['yin_yang_zhong_gua', 'yuan_tang_qu_fa'];
  for (const key of keys) {
    try {
      const res = await fetch(`${API_BASE}/rules/${key}`);
      if (res.ok) {
        const data = await res.json();
        if (data.success) cachedRules[key] = data.data;
      }
    } catch (e) { /* ignore */ }
  }
})();

// ================= 认证系统 =================

function switchAuthTab(tab) {
  document.querySelectorAll('.auth-tab').forEach(el => el.classList.remove('active'));
  document.querySelectorAll('.auth-form').forEach(el => el.classList.remove('active'));
  event.target.classList.add('active');
  document.getElementById('adminLoginForm').classList.add('active');
  document.getElementById('adminLoginError').textContent = '';
}

function clearAuthForms() {
  const adminUsername = document.getElementById('adminUsername');
  const adminPassword = document.getElementById('adminPassword');
  const adminLoginError = document.getElementById('adminLoginError');
  if (adminUsername) adminUsername.value = '';
  if (adminPassword) adminPassword.value = '';
  if (adminLoginError) adminLoginError.textContent = '';
  document.querySelectorAll('.auth-tab').forEach(el => el.classList.remove('active'));
  document.querySelectorAll('.auth-form').forEach(el => el.classList.remove('active'));
  const firstTab = document.querySelector('.auth-tabs .auth-tab:nth-child(1)');
  if (firstTab) firstTab.classList.add('active');
  const adminLoginForm = document.getElementById('adminLoginForm');
  if (adminLoginForm) adminLoginForm.classList.add('active');
}

function openAuthModal() {
  clearAuthForms();
  document.getElementById('authOverlay').classList.remove('hidden');
}

function closeAuthModal() {
  if (!currentUser) {
    return; // 未登录管理员严禁关闭登录浮层
  }
  clearAuthForms();
  document.getElementById('authOverlay').classList.add('hidden');
}

async function doAdminLogin() {
  const username = document.getElementById('adminUsername').value.trim();
  const password = document.getElementById('adminPassword').value;
  const errorEl = document.getElementById('adminLoginError');
  errorEl.textContent = '登录中...';
  try {
    const res = await fetch(`${API_BASE}/auth/admin/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password })
    });
    const data = await res.json();
    if (!data.success) {
      errorEl.textContent = data.error;
      return;
    }
    authToken = data.data.token;
    localStorage.setItem('tieban_admin_token', authToken);
    currentUser = data.data;
    closeAuthModal();
    onLoginSuccess();
    resetInactivityTimer();
  } catch (e) {
    errorEl.textContent = '网络错误，请检查服务是否启动';
  }
}

function doLogout() {
  stopInactivityTimer();
  authToken = null;
  currentUser = null;
  localStorage.removeItem('tieban_admin_token');
  localStorage.removeItem('tieban_user_token'); // 前台登录页登录的管理员会同时写入该键，不清掉会被前台静默恢复
  clearAuthForms();
  document.getElementById('adminPanel').classList.remove('show');
  document.getElementById('resultPanel').classList.remove('show');
  document.getElementById('resultPanel').innerHTML = '';
  openAuthModal();
}


function onLoginSuccess() {
  updateAuthBar();
  checkDbConnection();
  openAdminPanel();
}

function updateAuthBar() {
  const bar = document.getElementById('authBar');
  const isSuper = currentUser && currentUser.role === 'super';
  let html = `
    <div class="user-info">
      <span>${esc(currentUser.real_name || currentUser.username)}</span>
      <span class="user-role">${isSuper ? '超级管理员' : '管理员'}</span>
    </div>
    <button onclick="openChangePasswordModal()">修改密码</button>
    <button onclick="openAdminPanel()">管理后台</button>
    <button onclick="doLogout()">退出</button>
  `;
  bar.innerHTML = html;

  // 显示/隐藏超级管理员专属标签
  document.querySelectorAll('.admin-only-tab').forEach(el => {
    el.style.display = isSuper ? 'block' : 'none';
  });

  // 管理员隐藏前台测算面板
  const frontInput = document.getElementById('frontInputPanel');
  const frontResult = document.getElementById('resultPanel');
  if (frontInput) frontInput.style.display = 'none';
  if (frontResult) { frontResult.classList.remove('show'); frontResult.innerHTML = ''; }
}

async function checkAuth() {
  if (!authToken) {
    openAuthModal();
    return;
  }
  try {
    const res = await fetch(`${API_BASE}/auth/me`, {
      headers: { 'Authorization': `Bearer ${authToken}` }
    });
    if (!res.ok) throw new Error('token invalid');
    const data = await res.json();
    if (data.success) {
      if (data.data.role !== 'admin' && data.data.role !== 'super' && data.data.type !== 'admin') {
        throw new Error('非管理员账号，无权访问中台');
      }
      if (idleExceeded()) throw new Error('idle'); // 离开太久（含关闭后重开页面）：回到登录页
      currentUser = data.data;
      onLoginSuccess();
      startIdleWatch();
      lastRefreshAt = 0; refreshSession(); // 重开页面时令牌可能已用掉一部分有效期，立即续一次
    } else {
      throw new Error('auth failed');
    }
  } catch (e) {
    authToken = null;
    currentUser = null;
    localStorage.removeItem('tieban_admin_token');
    localStorage.removeItem('tieban_user_token');
    localStorage.removeItem(ACTIVITY_KEY);
    document.getElementById('adminPanel').classList.remove('show');
    openAuthModal();
  }
}

// ================= 数据库连接 =================

// checkAuth() 的启动调用放在 admin-db.js 末尾：它的续体（onLoginSuccess → openAdminPanel）会用到后面几个脚本里的函数，
// 经典脚本逐个加载，函数声明不跨脚本提升，必须等四个脚本都执行完再启动。

async function checkDbConnection() {
  try {
    const res = await fetch(`${API_BASE}/config`);
    if (res.ok) {
      const data = await res.json();
      document.getElementById('dbStatus').textContent = `数据库已连接 (v${data.data.version}, 多库架构)`;
      document.getElementById('dbStatus').classList.add('connected');
      dbConnected = true;
    }
  } catch (e) {
    document.getElementById('dbStatus').textContent = '数据库未连接，将使用本地缓存规则计算';
    document.getElementById('dbStatus').classList.add('error');
    dbConnected = false;
  }
}


