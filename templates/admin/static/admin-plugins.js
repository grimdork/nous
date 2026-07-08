var pluginSubView = 'all';

async function switchPluginTab(tab) {
  pluginSubView = tab;
  localStorage.setItem('nous_plugins_tab', tab);
  renderPlugins(document.getElementById('view-container'));
}

function pluginGroupLevel(p) {
  if (p.error) return 4;
  var caps = p.capabilities || {};
  if (caps.admin_tools) {
    for (var i = 0; i < caps.admin_tools.length; i++) {
      if (caps.admin_tools[i].min_role === 'administrator') return 1;
    }
  }
  if (caps.editor_buttons || caps.filters || caps.triggers) return 2;
  if (caps.page_types || caps.sidebar_widgets) return 3;
  return 4;
}

function pluginGroupLabel(level) {
  switch (level) {
    case 1: return 'Administrator';
    case 2: return 'Editor';
    case 3: return 'Contributor / Author';
    default: return 'Other';
  }
}

async function togglePlugin(id, enable) {
  var endpoint = enable ? 'enable' : 'disable';
  var res = await apiFetch(AdminPath + 'api/plugins/' + encodeURIComponent(id) + '/' + endpoint, { method: 'POST' });
  if (res.error) {
    showToast('Error: ' + res.error);
    return;
  }
  renderPlugins(document.getElementById('view-container'));
}

async function renderPlugins(container) {
  var data = await apiFetch(AdminPath + 'api/plugins');
  var plugins = data.plugins || [];

  var tabs = [
    { id: 'all', label: 'All' },
    { id: 'active', label: 'Active' },
    { id: 'disabled', label: 'Disabled' },
  ];
  var tabHtml = '<div class="view-header"><h2>Plugins</h2></div>';
  tabHtml += '<div class="sub-tabs">';
  tabs.forEach(function(t) {
    var active = t.id === pluginSubView ? ' active' : '';
    tabHtml += '<button class="sub-tab' + active + '" onclick="switchPluginTab(\'' + t.id + '\')">' + t.label + '</button>';
  });
  tabHtml += '</div>';

  if (plugins.length === 0) {
    tabHtml += '<div class="card"><div class="empty-state">No plugins installed.</div></div>';
    container.innerHTML = tabHtml;
    return;
  }

  // Filter based on sub-tab
  var filtered = plugins.filter(function(p) {
    if (pluginSubView === 'all') return true;
    if (pluginSubView === 'active') return p.enabled !== false && !p.error;
    if (pluginSubView === 'disabled') return p.enabled === false && !p.error;
    return true;
  });

  if (filtered.length === 0) {
    tabHtml += '<div class="card"><div class="empty-state">No ' + pluginSubView + ' plugins.</div></div>';
    container.innerHTML = tabHtml;
    return;
  }

  // Group by access level
  var groups = {};
  filtered.forEach(function(p) {
    var level = pluginGroupLevel(p);
    if (!groups[level]) groups[level] = [];
    groups[level].push(p);
  });

  var sortedLevels = Object.keys(groups).map(Number).sort(function(a, b) { return a - b; });

  tabHtml += '<div class="plugin-grid">';
  sortedLevels.forEach(function(level) {
    var label = pluginGroupLabel(level);
    tabHtml += '<div class="plugin-section"><h3 class="plugin-section-title">' + label + '</h3><div class="plugin-grid-cols">';

    groups[level].sort(function(a, b) {
      return (a.name || a.id).localeCompare(b.name || b.id);
    }).forEach(function(p) {
      var enabled = p.enabled !== false;
      var caps = p.capabilities || {};
      var capLabels = [];
      if (caps.editor_buttons) capLabels.push('editor');
      if (caps.filters) capLabels.push('filters');
      if (caps.triggers) capLabels.push('triggers');
      if (caps.admin_tools) capLabels.push('admin');
      if (caps.page_types) capLabels.push('pages');
      if (caps.sidebar_widgets) capLabels.push('sidebar');

      tabHtml += '<div class="plugin-card' + (!enabled ? ' plugin-disabled' : '') + '">';
      if (p.error) {
        tabHtml += '<div class="plugin-card-error"><strong>' + esc(p.name || p.id) + '</strong><br><span>' + esc(p.error) + '</span></div>';
      } else {
        tabHtml += '<div class="plugin-card-header">' +
          '<div class="plugin-card-name">' + esc(p.name || p.id) + '</div>' +
          '<label class="plugin-toggle"><input type="checkbox"' + (enabled ? ' checked' : '') + ' onchange="togglePlugin(\'' + esc(p.id) + '\', this.checked)"><span class="toggle-slider"></span></label>' +
          '</div>' +
          '<div class="plugin-card-meta">' +
          (p.version ? 'v' + esc(p.version) : '') +
          (p.author ? ' by ' + esc(p.author) : '') +
          '</div>';
        if (p.description) {
          tabHtml += '<div class="plugin-card-desc">' + esc(p.description) + '</div>';
        }
        if (capLabels.length > 0) {
          tabHtml += '<div class="plugin-card-caps">' + capLabels.map(function(c) { return '<span class="cap-badge">' + c + '</span>'; }).join('') + '</div>';
        }
        tabHtml += '<div class="plugin-card-actions">' +
          '<button class="pure-button btn-sm" onclick="packagePlugin(\'' + esc(p.id) + '\')">Package</button>' +
          '</div>';
      }
      tabHtml += '</div>';
    });

    tabHtml += '</div></div>';
  });
  tabHtml += '</div>';

  container.innerHTML = tabHtml;
}

var currentAdminToolPlugin = null;
var currentAdminToolId = null;
var currentAdminToolLabel = null;

async function openAdminTool(pluginId, toolId, label) {
  currentAdminToolPlugin = pluginId;
  currentAdminToolId = toolId;
  currentAdminToolLabel = label;

  var res = await apiFetch(AdminPath + 'api/plugins/' + encodeURIComponent(pluginId), {
    method: 'POST',
    body: JSON.stringify({
      args: {
        capability: 'admin_tools',
        method: 'page',
        tool_id: toolId,
      }
    })
  });

  var result = res.result || {};
  var html = result.html || '<div class="empty-state">No content returned</div>';
  var js = result.js || '';

  openModal(label, html);
  if (js) {
    try {
      new Function(js)();
    } catch(e) {
      console.error('Admin tool JS error:', e);
    }
  }
}

async function pluginAdminRPC(method, params) {
  if (!currentAdminToolPlugin || !currentAdminToolId) return null;
  var res = await apiFetch(AdminPath + 'api/plugins/' + encodeURIComponent(currentAdminToolPlugin) + '/admin/rpc', {
    method: 'POST',
    body: JSON.stringify({ method: currentAdminToolId, params: params || {} })
  });
  return res.result || null;
}

async function packagePlugin(pluginId) {
  var res = await apiFetch(AdminPath + 'api/plugins/package', {
    method: 'POST',
    body: JSON.stringify({ id: pluginId, src_dir: '' })
  });

  if (res.error) {
    showToast(res.error);
    return;
  }

  var html = '<h3>Package: ' + esc(res.manifest.id) + '</h3>' +
    '<p>Version ' + esc(res.manifest.version) + '</p>' +
    '<p><a href="' + AdminPath + 'api/plugins/' + encodeURIComponent(pluginId) + '/package/' + encodeURIComponent(res.zip_name) + '" class="pure-button">Download ZIP</a></p>' +
    '<p><a href="' + AdminPath + 'api/plugins/' + encodeURIComponent(pluginId) + '/package/' + encodeURIComponent(pluginId + '.json') + '" class="pure-button">Download Manifest</a></p>' +
    '<pre style="font-size:0.75rem;background:var(--color-bg);padding:0.5rem;border-radius:4px;overflow-x:auto">SHA512: ' + esc(res.sha512) + '</pre>';

  openModal('Package Plugin', html);
}
