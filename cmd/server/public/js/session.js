// 会话（令牌续期、空闲退出）与改密：用户页与后台共用。
// 依赖页面先定义：全局 authToken / currentUser、函数 doLogout()、openAuthModal()，
// 以及 window.SESSION_CONFIG = { tokenKey, idleLimitMs(), reopenAuthAfterExpire }。
// 这些全局变量只在函数运行时才被读取，所以本文件可以先于页面主脚本加载。

// 无操作自动退出与会话续期。按“最后活动时间戳”判定（存 localStorage，前后台共用），
// 不依赖单个 setTimeout——标签页被冻结、电脑休眠、刷新或重开页面后仍然有效。
// 服务端同样执行空闲失效：令牌有效期=空闲时限+1 分钟余量，有操作时 refreshSession() 续期；总寿命上限 24 小时。
const ACTIVITY_KEY = 'tieban_last_active';
const IDLE_CHECK_INTERVAL_MS = 5000;
const REFRESH_EVERY_MS = 60 * 1000; // 有操作时每分钟向服务端续期一次
let inactivityTimer = null;
let lastActivityWrite = 0;
let lastRefreshAt = Date.now();
let refreshInFlight = false;
// 空闲时限由页面通过 SESSION_CONFIG.idleLimitMs() 给出（后台 5 分钟、用户 15 分钟）。
function idleLimitMs() { return SESSION_CONFIG.idleLimitMs(); }
function markActive(force) {
  if (!authToken) return;
  const now = Date.now();
  if (!force && now - lastActivityWrite < 1000) return; // 节流：mousemove 很密
  lastActivityWrite = now;
  localStorage.setItem(ACTIVITY_KEY, String(now));
  if (now - lastRefreshAt > REFRESH_EVERY_MS) refreshSession();
}

// 服务端空闲失效：令牌有效期就是空闲时限（后台 5 分钟 / 用户 15 分钟），有操作时换新令牌顺延。
// 服务端说令牌已失效（401/403）就立即退出；网络抖动不退出，等下一次再试。
const TOKEN_KEY = SESSION_CONFIG.tokenKey;
// 多标签页共用 localStorage 里的令牌：别的标签页续期后，这里的内存令牌已过期，必须先同步再用。
function syncTokenFromStorage() {
  const stored = localStorage.getItem(TOKEN_KEY);
  if (authToken && stored && stored !== authToken) authToken = stored;
}
window.addEventListener('storage', e => {
  if (e.key === TOKEN_KEY && e.newValue && authToken) authToken = e.newValue;
});
async function refreshSession() {
  syncTokenFromStorage();
  if (!authToken || refreshInFlight) return;
  refreshInFlight = true;
  const old = authToken;
  try {
    const res = await fetch(`${API_BASE}/auth/refresh`, { method: 'POST', headers: { 'Authorization': `Bearer ${old}` } });
    if (res.status === 401 || res.status === 403) {
      // 别的标签页可能已经续期：只有 localStorage 里仍是这个旧令牌时才算真的失效
      const stored = localStorage.getItem(TOKEN_KEY);
      if (stored && stored !== old) { authToken = stored; return; }
      if (authToken === old) {
        // 服务端会说明原因（如“密码已变更，请重新登录”）；读不到就用通用提示。alert 显示纯文本，不涉及 HTML。
        let reason = '登录已失效（长时间未操作、账号被停用或登录已满 24 小时），请重新登录';
        try { const d = await res.json(); if (d && d.error) reason = d.error; } catch (e) { /* 保持通用提示 */ }
        if (authToken === old) expireSession(reason);
      }
      return;
    }
    const data = await res.json();
    if (data.success && data.data && data.data.token) {
      ['tieban_admin_token', 'tieban_user_token'].forEach(k => {
        if (localStorage.getItem(k) === old) localStorage.setItem(k, data.data.token);
      });
      if (authToken === old) authToken = data.data.token;
      lastRefreshAt = Date.now();
    }
  } catch (e) { /* 网络问题：保留现有令牌，下次活动再续期 */ }
  finally { refreshInFlight = false; }
}
function idleExceeded() {
  const last = Number(localStorage.getItem(ACTIVITY_KEY));
  return !last || Date.now() - last > idleLimitMs();
}
function expireSession(msg) {
  doLogout();
  if (SESSION_CONFIG.reopenAuthAfterExpire) openAuthModal();
  alert(msg || '由于长时间未操作，已自动退出登录，请重新登录');
}
function checkIdle() {
  if (!authToken || !idleExceeded()) return;
  expireSession();
}
function startIdleWatch() {
  if (!inactivityTimer) inactivityTimer = setInterval(checkIdle, IDLE_CHECK_INTERVAL_MS);
}
function resetInactivityTimer() { // 登录成功时调用：记一次活动并开始监视
  lastRefreshAt = Date.now();
  markActive(true);
  startIdleWatch();
}
function stopInactivityTimer() {
  if (inactivityTimer) clearInterval(inactivityTimer);
  inactivityTimer = null;
  localStorage.removeItem(ACTIVITY_KEY);
}
// 页面脚本用 let 声明 authToken：本文件先于它加载，加载窗口内的事件会碰到未初始化的绑定（TDZ），
// 此时 typeof 也会抛 ReferenceError。只吞这一种错误——页面还没准备好，没有会话可续。
['click', 'mousemove', 'keydown', 'scroll', 'touchstart'].forEach(evt => {
  document.addEventListener(evt, () => {
    try { markActive(false); } catch (e) { if (!(e instanceof ReferenceError)) throw e; }
  }, true);
});

function openChangePasswordModal() {
  document.getElementById('changePasswordOverlay').classList.remove('hidden');
  document.getElementById('cpError').textContent = '';
  document.getElementById('cpOldPassword').value = '';
  document.getElementById('cpNewPassword').value = '';
  document.getElementById('cpConfirmPassword').value = '';
}

function closeChangePasswordModal() {
  document.getElementById('changePasswordOverlay').classList.add('hidden');
}

async function doChangePassword() {
  const oldPassword = document.getElementById('cpOldPassword').value;
  const newPassword = document.getElementById('cpNewPassword').value;
  const confirmPassword = document.getElementById('cpConfirmPassword').value;
  const errorEl = document.getElementById('cpError');

  if (newPassword.length < 6) {
    errorEl.textContent = '新密码长度至少6位';
    return;
  }
  if (newPassword !== confirmPassword) {
    errorEl.textContent = '两次输入的新密码不一致';
    return;
  }

  errorEl.textContent = '修改中...';
  try {
    const res = await fetch(`${API_BASE}/auth/change-password`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...authHeaders() }, // 不用 apiFetch：旧密码错误返回 401，会被它当成登录过期而强制登出
      body: JSON.stringify({ old_password: oldPassword, new_password: newPassword })
    });
    const data = await res.json();
    if (res.status === 403) {
      errorEl.textContent = '登录已过期，请重新登录后再改密码';
      return;
    }
    if (!data.success) {
      errorEl.textContent = data.error;
      return;
    }
    errorEl.textContent = '';
    alert('密码修改成功，请重新登录');
    closeChangePasswordModal();
    doLogout();
  } catch (e) {
    errorEl.textContent = '修改失败: ' + e.message;
  }
}

function authHeaders() {
  return authToken ? { 'Authorization': `Bearer ${authToken}` } : {};
}

async function apiFetch(url, options = {}) {
  options.headers = { ...authHeaders(), ...(options.headers || {}) };
  const res = await fetch(url, options);
  if (res.status === 401 || res.status === 403) {
    doLogout();
    throw new Error('登录已过期，请重新登录');
  }
  return res;
}
