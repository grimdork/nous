let currentUser = null;
let currentView = 'dashboard';
let currentSiteId = 1;
let siteList = [];
let currentEditPage = null;
let settingsSubView = 'general';
let mediaSubView = 'files';
var AdminPath = window.AdminPath || '/_admin/';

document.addEventListener('DOMContentLoaded', async function() {
  const me = await apiFetch(AdminPath + 'api/auth/me');
  if (!me || me.error) {
    window.location.href = AdminPath + 'login';
    return;
  }
  currentUser = me;
  currentUser.canPublish = me.can_publish !== false;
  currentUser.isEditor = me.is_editor === true;
  document.getElementById('user-display').textContent = me.display_name || me.email;
  if (me.role === 'administrator' || me.role === 'admin') {
    document.getElementById('nav-users').style.display = '';
  }
  if (me.is_editor) {
    var ptab = document.querySelector('[data-view="profiles"]');
    if (ptab) ptab.style.display = '';
    var plt = document.querySelector('[data-view="plugins"]');
    if (plt) plt.style.display = '';
    var msg = document.querySelector('[data-view="messages"]');
    if (msg) msg.style.display = '';
  }

  await loadSites();

  document.querySelectorAll('[data-view]').forEach(function(el) {
    el.addEventListener('click', function(e) {
      e.preventDefault();
      navigateTo(this.dataset.view);
    });
  });

  document.getElementById('logout-link').addEventListener('click', async function(e) {
    e.preventDefault();
    await apiFetch(AdminPath + 'api/auth/logout', { method: 'POST' });
    window.location.href = AdminPath + 'login';
  });

  var savedSettings = localStorage.getItem('nous_settings_tab');
  if (savedSettings) settingsSubView = savedSettings;

  var savedMedia = localStorage.getItem('nous_media_tab');
  if (savedMedia) mediaSubView = savedMedia;

  var savedPlugins = localStorage.getItem('nous_plugins_tab');
  if (savedPlugins) pluginSubView = savedPlugins;

  navigateTo(localStorage.getItem('nous_last_view') || 'dashboard');
});

async function loadSites() {
  if (window.ShowSites === false) {
    siteList = [{id: 1, name: '', domain: ''}];
    currentSiteId = 1;
    return;
  }
  var data = await apiFetch(AdminPath + 'api/sites');
  siteList = data.sites || [];
  if (siteList.length > 0) {
    currentSiteId = siteList[0].id;
    updateSiteSwitcher();
  }
}

function updateSiteSwitcher() {
  var container = document.getElementById('site-switcher');
  if (!container) return;
  if (siteList.length < 2) { container.innerHTML = ''; return; }
  var html = '<select onchange="switchSite(this.value)" style="margin-right:1rem;font-size:0.8rem">';
  siteList.forEach(function(s) {
    var sel = s.id === currentSiteId ? ' selected' : '';
    html += '<option value="' + s.id + '"' + sel + '>' + esc(s.name || 'Unnamed') + '</option>';
  });
  html += '</select>';
  container.innerHTML = html;
}

async function switchSite(id) {
  currentSiteId = parseInt(id);
  updateSiteSwitcher();
  navigateTo(currentView);
}

function getCurrentSiteTheme() {
  var site = siteList.find(function(s) { return s.id === currentSiteId; });
  return site && site.theme ? site.theme : 'core';
}

async function fetchThemes() {
  var data = await apiFetch(AdminPath + 'api/themes');
  return data.themes || [];
}

async function navigateTo(view) {
  currentView = view;
  localStorage.setItem('nous_last_view', view);
  var container = document.getElementById('view-container');
  if (!container) return;

  document.querySelectorAll('.nav-links a').forEach(function(a) { a.classList.remove('active'); });
  var navLink = document.querySelector('.nav-links a[data-view="' + view + '"]');
  if (navLink) navLink.classList.add('active');

  switch (view) {
    case 'dashboard': renderDashboard(container); break;
    case 'pages': renderPages(container); break;
    case 'posts': renderPosts(container); break;
    case 'media': renderMedia(container); break;
    case 'themes': renderThemeBuilder(container); break;
    case 'theme-editor':
      if (globalEditThemeName) {
        renderThemeEditor(container, globalEditThemeName);
      } else {
        navigateTo('themes');
      }
      break;
    case 'galleries': navigateTo('media'); break;
    case 'settings': renderSettings(container); break;
    case 'sites': renderSites(container); break;
    case 'profiles': renderProfiles(container); break;
    case 'users': renderUsers(container); break;
    case 'plugins': renderPlugins(container); break;
    case 'messages': renderMessages(container); break;
    default: container.innerHTML = '<h2>Not found</h2>';
  }
}

async function apiFetch(url, opts) {
  opts = opts || {};
  opts.headers = opts.headers || {};
  opts.headers['X-CSRF-Token'] = getCookie('csrf_token');
  if (opts.body && typeof opts.body === 'string') {
    opts.headers['Content-Type'] = 'application/json';
  }
  try {
    var res = await fetch(url, opts);
    var text = await res.text();
    if (!text) return {};
    return JSON.parse(text);
  } catch (e) {
    return { error: e.message };
  }
}

function getCookie(name) {
  var match = document.cookie.match(new RegExp('(^| )' + name + '=([^;]+)'));
  return match ? decodeURIComponent(match[2]) : '';
}

function showToast(msg) {
  var isError = msg && (msg.startsWith('Error') || msg.indexOf('required') !== -1);
  var el = document.getElementById('toast');
  if (!el) {
    el = document.createElement('div');
    el.id = 'toast';
    document.body.appendChild(el);
  }
  if (isError) {
    el.innerHTML = '<span style="flex:1">' + esc(msg) + '</span><button onclick="dismissToast()" style="background:none;border:none;color:#fff;font-size:1.2rem;cursor:pointer;padding:0 0 0 8px">&times;</button>';
    el.style.cssText = 'position:fixed;bottom:20px;right:20px;background:#c62828;color:#fff;padding:10px 20px;border-radius:4px;z-index:9999;display:flex;align-items:center;gap:8px;font-size:0.875rem;max-width:400px';
    if (el.classList) el.classList.remove('toast-hiding');
  } else {
    el.textContent = msg;
    el.style.cssText = 'position:fixed;bottom:20px;right:20px;background:#333;color:#fff;padding:10px 20px;border-radius:4px;z-index:9999;opacity:1;font-size:0.875rem';
    el.onclick = null;
    clearTimeout(el._timer);
    el._timer = setTimeout(function() {
      el.style.transition = 'opacity 0.3s';
      el.style.opacity = '0';
    }, 3000);
  }
}

function dismissToast() {
  var el = document.getElementById('toast');
  if (el) el.remove();
}

function openModal(title, bodyHTML) {
  document.getElementById('modal-title').textContent = title;
  document.getElementById('modal-body').innerHTML = bodyHTML;
  document.getElementById('modal-overlay').classList.remove('hidden');
}

function closeModal() {
  document.getElementById('modal-overlay').classList.add('hidden');
}

function promptModal(msg, okLabel) {
  return new Promise(function(resolve) {
    var label = okLabel || 'OK';
    openModal('Input',
      '<p>' + esc(msg) + '</p>' +
      '<div style="margin:1rem 0"><input id="prompt-input" class="pure-input-1" style="box-sizing:border-box" autofocus></div>' +
      '<div class="wizard-actions">' +
      '<button class="pure-button" id="prompt-cancel">Cancel</button> ' +
      '<button class="pure-button pure-button-primary" id="prompt-ok">' + label + '</button></div>'
    );
    var input = document.getElementById('prompt-input');
    setTimeout(function() { if (input) input.focus(); }, 50);
    document.getElementById('prompt-cancel').onclick = function() { closeModal(); resolve(null); };
    document.getElementById('prompt-ok').onclick = function() { closeModal(); resolve(input ? input.value : null); };
    if (input) input.onkeydown = function(e) { if (e.key === 'Enter') { closeModal(); resolve(input.value); } };
  });
}

function confirmModal(msg, confirmLabel) {
  return new Promise(function(resolve) {
    var label = confirmLabel || 'Delete';
    openModal('Confirm',
      '<p>' + msg + '</p>' +
      '<div class="wizard-actions" style="margin-top:1rem">' +
      '<button class="pure-button" id="confirm-cancel">Cancel</button> ' +
      '<button class="pure-button pure-button-primary" id="confirm-ok">' + label + '</button></div>'
    );
    document.getElementById('confirm-cancel').onclick = function() { closeModal(); resolve(false); };
    document.getElementById('confirm-ok').onclick = function() { closeModal(); resolve(true); };
  });
}

function slugify(s) {
  return s.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || 'untitled';
}

function esc(s) {
  if (!s) return '';
  return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;').replace(/'/g,'&#39;');
}

function formatSize(bytes) {
  if (!bytes) return '0 B';
  var u = ['B', 'KB', 'MB', 'GB'];
  var i = 0;
  var s = bytes;
  while (s >= 1024 && i < u.length - 1) { s /= 1024; i++; }
  return s.toFixed(1) + ' ' + u[i];
}
