async function renderPlugins(container) {
  var data = await apiFetch(AdminPath + 'api/plugins');
  var plugins = data.plugins || [];

  var html = '<div class="view-header"><h2>Plugins</h2></div>';

  if (plugins.length === 0) {
    html += '<div class="card"><div class="empty-state">No plugins installed. Drop .tengo files in the plugins/ directory.</div></div>';
    container.innerHTML = html;
    return;
  }

  // Collect admin tools across all plugins
  var adminTools = [];
  plugins.forEach(function(p) {
    if (p.error) return;
    if (p.capabilities && p.capabilities.admin_tools) {
      p.capabilities.admin_tools.forEach(function(t) {
        adminTools.push({ plugin: p, tool: t });
      });
    }
  });

  if (adminTools.length > 0) {
    html += '<div class="card"><h3 style="margin-top:0">Admin Tools</h3>';
    adminTools.forEach(function(at) {
      html += '<div style="padding:0.5rem 0;border-bottom:1px solid var(--color-border);display:flex;align-items:center;justify-content:space-between">' +
        '<div><strong>' + esc(at.tool.label) + '</strong><br><span style="font-size:0.8rem;color:var(--color-muted)">' + esc(at.plugin.name) + '</span></div>' +
        '<button class="pure-button btn-sm" onclick="openAdminTool(\'' + esc(at.plugin.id) + '\',\'' + esc(at.tool.id) + '\',\'' + esc(at.tool.label) + '\')">Open</button></div>';
    });
    html += '</div>';
  }

  // List all plugins with their capabilities
  html += '<div class="card"><h3 style="margin-top:0">Installed Plugins</h3>';
  plugins.forEach(function(p) {
    if (p.error) {
      html += '<div style="padding:0.75rem 0;border-bottom:1px solid var(--color-border)">' +
        '<strong>' + esc(p.name || p.id) + '</strong> ' +
        '<span style="color:var(--color-danger, #d32f2f);font-size:0.8rem">load error</span>' +
        '<br><span style="font-size:0.8rem;color:var(--color-danger, #d32f2f)">' + esc(p.error) + '</span></div>';
      return;
    }
    html += '<div style="padding:0.75rem 0;border-bottom:1px solid var(--color-border)">' +
      '<strong>' + esc(p.name || p.id) + '</strong> v' + esc(p.version || '0.0.0');
    if (p.description) {
      html += '<br><span style="font-size:0.8rem;color:var(--color-muted)">' + esc(p.description) + '</span>';
    }
    var caps = [];
    if (p.capabilities) {
      if (p.capabilities.editor_buttons && p.capabilities.editor_buttons.length > 0) caps.push('editor');
      if (p.capabilities.filters && p.capabilities.filters.length > 0) caps.push('filters');
      if (p.capabilities.triggers && p.capabilities.triggers.length > 0) caps.push('triggers');
      if (p.capabilities.admin_tools && p.capabilities.admin_tools.length > 0) caps.push('admin');
      if (p.capabilities.page_types && p.capabilities.page_types.length > 0) caps.push('pages');
      if (p.capabilities.sidebar_widgets && p.capabilities.sidebar_widgets.length > 0) caps.push('sidebar');
    }
    if (caps.length > 0) {
      html += '<br><span style="font-size:0.75rem">' + caps.join(', ') + '</span>';
    }
    html += '</div>';
  });
  html += '</div>';

  container.innerHTML = html;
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
