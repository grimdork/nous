var _changedColorKeys = {};

function markColorChanged(key) {
  _changedColorKeys[key] = true;
}

function switchSettingsTab(tab) {
  settingsSubView = tab;
  localStorage.setItem('nous_settings_tab', tab);
  renderSettings(document.getElementById('view-container'));
}

async function renderSettings(container) {
  // Check if any admin tools exist
  var pluginsData = await apiFetch(AdminPath + 'api/plugins');
  var plugins = pluginsData.plugins || [];
  var hasAdminTools = plugins.some(function(p) { return p.capabilities && p.capabilities.admin_tools && p.capabilities.admin_tools.length > 0 && p.enabled !== false && !p.error; });

  var tabs = [
    { id: 'general', label: 'General' },
    { id: 'theme', label: 'Theme' },
    { id: 'navbars', label: 'Navigation' },
    { id: 'categories', label: 'Categories' },
    { id: 'tags', label: 'Tags' },
  ];
  if (hasAdminTools) {
    tabs.push({ id: 'tools', label: 'Tools' });
  }
  tabs.push({ id: 'import', label: 'Import/Export' });
  tabs.push({ id: 'api-keys', label: 'API Keys' });
  var tabHtml = '<div class="sub-tabs">';
  tabs.forEach(function(t) {
    var active = t.id === settingsSubView ? ' active' : '';
    tabHtml += '<button class="sub-tab' + active + '" onclick="switchSettingsTab(\'' + t.id + '\')">' + t.label + '</button>';
  });
  tabHtml += '</div>';
  container.innerHTML = tabHtml + '<div id="settings-sub-container"></div>';
  switch (settingsSubView) {
    case 'general': renderSettingsGeneral(document.getElementById('settings-sub-container')); break;
    case 'theme': renderTheme(document.getElementById('settings-sub-container')); break;
    case 'navbars': renderNavbars(document.getElementById('settings-sub-container')); break;
    case 'categories': renderCategories(document.getElementById('settings-sub-container')); break;
    case 'tags': renderTags(document.getElementById('settings-sub-container')); break;
    case 'tools': renderSettingsTools(document.getElementById('settings-sub-container')); break;
    case 'import': renderImportExport(document.getElementById('settings-sub-container')); break;
    case 'api-keys': renderAPIKeys(document.getElementById('settings-sub-container')); break;
  }
}

async function renderSettingsGeneral(container) {
  var data = await apiFetch(AdminPath + 'api/settings');
  var settings = data.settings || {};
  var siteName = settings.site_name || '';
  var siteDesc = settings.site_description || '';

  var hotlinkDomains = settings.hotlink_domains || '';
  var hotlinkList = hotlinkDomains.split(',').map(function(s) { return s.trim(); }).filter(Boolean);
  if (hotlinkList.length === 0) hotlinkList = [''];

  var blogPPP = settings.blog_posts_per_page || '5';
  var blogRecent = settings.blog_show_recent === 'true';
  var blogRecentCount = settings.blog_recent_count || '5';
  var blogCategories = settings.blog_show_categories === 'true';
  var blogArchive = settings.blog_show_archive === 'true';
  var blogAttr = settings.blog_attribution || 'personal';
  var mediaQuota = settings.media_quota || '524288000';
  var restrictedMaxUpload = settings.restricted_max_upload_size || '10485760';
  var restrictedAllowed = settings.restricted_allowed_types || '';
  var siteFooter = settings.site_footer || '';
  var footerTypes = (settings.footer_page_types || '').split(',').filter(Boolean);

  container.innerHTML =
    '<div class="card"><h3>Site</h3>' +
    '<div class="form-group"><label>Site Name</label><input id="set-site-name" class="pure-input-1" value="' + esc(siteName) + '"></div>' +
    '<div class="form-group"><label>Description</label><textarea id="set-site-desc" class="pure-input-1" rows="2">' + esc(siteDesc) + '</textarea></div>' +

    '<h3>Hotlink Protection</h3>' +
    '<div class="form-group"><label>Allowed domains (one per row)</label><div id="hotlink-list">' +
    hotlinkList.map(function(d, i) {
      return '<div class="hotlink-row" style="display:flex;gap:0.5rem;margin-bottom:0.25rem">' +
        '<input class="pure-input-1 hotlink-input" style="flex:1" value="' + esc(d) + '" placeholder="example.com">' +
        '<button class="pure-button btn-sm" onclick="this.parentElement.remove()">Remove</button></div>';
    }).join('') +
    '<div class="form-note"><a href="#" onclick="addHotlinkRow();return false">+ Add domain</a></div>' +
    '</div></div>' +

    '<h3>Blog Settings</h3>' +
    '<div class="form-group"><label>Posts per page</label><input id="set-blog-ppp" class="pure-input-1" style="max-width:100px" value="' + esc(blogPPP) + '"></div>' +
    '<div class="form-group"><label class="checkbox-label"><input type="checkbox" id="set-blog-recent"' + (blogRecent ? ' checked' : '') + '> Show recent posts in sidebar</label></div>' +
    '<div class="form-group"><label>Recent post count</label><input id="set-blog-recent-count" class="pure-input-1" style="max-width:100px" value="' + esc(blogRecentCount) + '"></div>' +
    '<div class="form-group"><label class="checkbox-label"><input type="checkbox" id="set-blog-categories"' + (blogCategories ? ' checked' : '') + '> Show categories in sidebar</label></div>' +
    '<div class="form-group"><label class="checkbox-label"><input type="checkbox" id="set-blog-archive"' + (blogArchive ? ' checked' : '') + '> Show archive in sidebar</label></div>' +
    '<div class="form-group"><label>Post Attribution</label><br>' +
    '<label style="margin-right:1rem;font-size:0.875rem"><input type="radio" name="blog-attribution" value="personal"' + (blogAttr === 'personal' ? ' checked' : '') + '> Personal blog (show author)</label>' +
    '<label style="font-size:0.875rem"><input type="radio" name="blog-attribution" value="generic"' + (blogAttr === 'generic' ? ' checked' : '') + '> Generic site post (no byline)</label></div>' +

    '<h3>Media</h3>' +
    '<div class="form-group"><label>Upload quota for authors/contributors (bytes)</label><input id="set-media-quota" class="pure-input-1" style="max-width:200px" value="' + esc(mediaQuota) + '"></div>' +
    '<div class="form-group"><label>Restricted max upload size (bytes)</label><input id="set-restricted-max" class="pure-input-1" style="max-width:200px" value="' + esc(restrictedMaxUpload) + '"></div>' +
    '<div class="form-group"><label>Restricted allowed MIME types (comma-separated)</label><textarea id="set-restricted-types" class="pure-input-1" rows="3">' + esc(restrictedAllowed) + '</textarea></div>' +

    '<h3>Footer</h3>' +
    '<div class="form-group"><label>Custom footer HTML</label><textarea id="set-site-footer" class="pure-input-1" rows="3">' + esc(siteFooter) + '</textarea></div>' +
    '<div class="form-group"><label>Show footer on page types</label><br>' +
    ['page', 'post', 'blog', 'gallery'].map(function(pt) {
      var checked = footerTypes.indexOf(pt) !== -1 ? ' checked' : '';
      return '<label style="margin-right:0.75rem;font-size:0.875rem"><input type="checkbox" class="footer-type-checkbox" value="' + pt + '"' + checked + '> ' + pt + '</label>';
    }).join('') +
    '</div>' +

    '<button class="pure-button pure-button-primary" onclick="saveSettings()">Save Settings</button></div>';
}

async function renderSettingsTools(container) {
  var data = await apiFetch(AdminPath + 'api/plugins');
  var plugins = data.plugins || [];

  var html = '<div class="view-header"><h2>Admin Tools</h2></div>';
  var hasTools = false;

  plugins.forEach(function(p) {
    if (p.error || p.enabled === false) return;
    if (!p.capabilities || !p.capabilities.admin_tools) return;
    hasTools = true;
    p.capabilities.admin_tools.forEach(function(t) {
      html += '<div class="card" style="display:flex;align-items:center;justify-content:space-between;padding:0.75rem 1rem">' +
        '<div><strong>' + esc(t.label) + '</strong><br><span style="font-size:0.8rem;color:var(--color-muted)">' + esc(p.name) + '</span></div>' +
        '<button class="pure-button btn-sm" onclick="openAdminTool(\'' + esc(p.id) + '\',\'' + esc(t.id) + '\',\'' + esc(t.label) + '\')">Open</button></div>';
    });
  });

  if (!hasTools) {
    html += '<div class="card"><div class="empty-state">No admin tools available.</div></div>';
  }

  container.innerHTML = html;
}

async function renderTheme(container) {
  _changedColorKeys = {};
  var settingsData = await apiFetch(AdminPath + 'api/settings');
  var settings = settingsData.settings || {};
  var themesData = await fetchThemes();

  window._themeDefaults = {};
  themesData.forEach(function(t) {
    _themeDefaults[t.name] = t.default_colors || {};
  });
  var currentTheme = getCurrentSiteTheme();
  var themeMeta = themesData.find(function(t) { return t.name === currentTheme; });
  var defaults = _themeDefaults[currentTheme] || {};

  var themeFields = [
    { key: 'theme_color_primary', label: 'Primary accent' },
    { key: 'theme_color_header_bg', label: 'Header background' },
    { key: 'theme_color_header_text', label: 'Header text' },
    { key: 'theme_color_bg', label: 'Page background' },
    { key: 'theme_color_text', label: 'Body text' },
    { key: 'theme_color_card_bg', label: 'Card background' },
    { key: 'theme_color_border', label: 'Border colour' },
    { key: 'theme_color_muted', label: 'Muted text' },
    { key: 'theme_color_code_bg', label: 'Code background' },
  ];

  themeFields.forEach(function(f) {
    if (!settings[f.key]) settings[f.key] = defaults[f.key] || '';
  });

  var themeOptions = themesData.map(function(t) {
    var sel = t.name === currentTheme ? ' selected' : '';
    return '<option value="' + t.name + '"' + sel + '>' + esc(t.title || t.name) + '</option>';
  }).join('');
  var html = '<div class="view-header"><h2>Appearance</h2></div>' +
    '<div class="card">' +
    '<div class="form-group"><label>Theme</label>' +
    '<select id="site-theme-select" class="pure-input-1" onchange="previewTheme(this.value)">' + themeOptions + '</select></div>';

  if (themeMeta) {
    html += '<div class="form-note" style="margin-bottom:1rem">' +
      esc(themeMeta.title || themeMeta.name) + ' by ' + esc(themeMeta.author || 'Unknown') +
      ' &mdash; ' + esc(themeMeta.version || '') +
      (themeMeta.description ? '<br>' + esc(themeMeta.description) : '') +
      '</div>';
  }

  html += '<h3>Colours</h3>';
  themeFields.forEach(function(f) {
    var val = settings[f.key];
    html += '<div class="form-group" style="display:flex;align-items:center;gap:0.75rem">' +
      '<label style="min-width:160px;font-weight:600;font-size:0.8125rem">' + f.label + '</label>' +
      '<input type="color" id="theme-' + f.key + '" value="' + val + '" style="width:48px;height:32px;padding:2px;cursor:pointer" onchange="markColorChanged(\'' + f.key + '\')">' +
      '<input class="pure-input-1" style="max-width:120px;font-family:monospace" value="' + val + '" oninput="document.getElementById(\'theme-' + f.key + '\').value=this.value;markColorChanged(\'' + f.key + '\')" onchange="document.getElementById(\'theme-' + f.key + '\').value=this.value;markColorChanged(\'' + f.key + '\')">' +
      '</div>';
  });
  html += '<div style="display:flex;gap:0.5rem;margin-top:1rem">' +
    '<button class="pure-button pure-button-primary" onclick="saveThemeSettings()">Save</button>' +
    '<button class="pure-button" onclick="resetThemeColours()">Reset to theme defaults</button></div></div>';

  html += '<div class="card" style="margin-top:1rem">' +
    '<h3>Creating Themes</h3>' +
    '<div style="font-size:0.875rem;line-height:1.7">' +
    '<p>Themes are Go template bundles stored in <code>templates/themes/&lt;name&gt;/</code>.</p>' +
    '<h4>Directory structure</h4>' +
    '<pre style="background:var(--color-code-bg);padding:0.75rem;border-radius:4px;font-size:0.8125rem">' +
    'themes/&lt;name&gt;/' + '\n' +
    '  theme.json          # manifest (required)' + '\n' +
    '  shared/' + '\n' +
    '    header.gohtml     # &lt;head&gt;, CSS links, &lt;header&gt;, nav' + '\n' +
    '    footer.gohtml     # &lt;footer&gt;, &lt;/body&gt;, &lt;/html&gt;' + '\n' +
    '    sidebar.gohtml    # simple categories sidebar' + '\n' +
    '    sidebar-blog.gohtml  # tabbed Recent/Categories/Tags sidebar' + '\n' +
    '  *page type*/body.gohtml  # one per page type (page, post, blog, etc.)' + '\n' +
    '  *.css               # CSS files' + '\n' +
    '</pre>' +
    '<h4>theme.json</h4>' +
    '<pre style="background:var(--color-code-bg);padding:0.75rem;border-radius:4px;font-size:0.8125rem">' +
    '{' + '\n' +
    '  "name": "mytheme",' + '\n' +
    '  "title": "My Theme",' + '\n' +
    '  "version": "1.0.0",' + '\n' +
    '  "author": "You",' + '\n' +
    '  "description": "A brief description.",' + '\n' +
    '  "components": {' + '\n' +
    '    "header": "shared/header.gohtml",' + '\n' +
    '    "footer": "shared/footer.gohtml",' + '\n' +
    '    "sidebar": "shared/sidebar.gohtml",' + '\n' +
    '    "sidebar-blog": "shared/sidebar-blog.gohtml"' + '\n' +
    '  },' + '\n' +
    '  "page_types": {' + '\n' +
    '    "page": { "body": "page/body.gohtml", "sidebar": "sidebar" },' + '\n' +
    '    "post": { "body": "post/body.gohtml", "sidebar": "sidebar-blog" },' + '\n' +
    '    ...' + '\n' +
    '  },' + '\n' +
    '  "css": ["main.css", "page.css", ...]' + '\n' +
    '}' + '\n' +
    '</pre>' +
    '<h4>Available template variables</h4>' +
    '<pre style="background:var(--color-code-bg);padding:0.75rem;border-radius:4px;font-size:0.8125rem">' +
    '.Title          — page title' + '\n' +
    '.Page           — the Page model (not on blog front)' + '\n' +
    '.PageType       — string: "page", "post", "blog", etc.' + '\n' +
    '.Site           — the Site model (name, domain, theme)' + '\n' +
    '.Content        — rendered HTML content' + '\n' +
    '.NavbarWithItems — navbar items for current page type' + '\n' +
    '.AllCategories  — list of categories (for sidebar)' + '\n' +
    '.CurrentURL     — current page URL (for nav highlighting)' + '\n' +
    '.ShowCategoryNav — whether to show category nav dropdown' + '\n' +
    '.CategoryNavItems — list of categories for nav dropdown' + '\n' +
    '.HasSidebar — whether sidebar is composed (based on sidebar_mode)' + '\n' +
    '.SidebarPos     — "left" or "right"' + '\n' +
    '.ShowFooter     — whether custom footer is shown' + '\n' +
    '.SiteFooter     — custom footer HTML' + '\n' +
    '</pre>' +
    '<p>Create your theme directory under <code>templates/themes/</code>, add embed directives to <code>templates/embed.go</code>, rebuild the binary, and select your theme in the Sites tab or Appearance settings.</p>' +
    '</div></div>';

  container.innerHTML = html;
}

function previewTheme(name) {
  _changedColorKeys = {};
  var defaults = _themeDefaults[name] || {};
  var keys = ['theme_color_primary', 'theme_color_header_bg', 'theme_color_header_text', 'theme_color_bg', 'theme_color_text', 'theme_color_card_bg', 'theme_color_border', 'theme_color_muted', 'theme_color_code_bg'];
  keys.forEach(function(key) {
    var val = defaults[key] || '';
    var colourInput = document.getElementById('theme-' + key);
    if (colourInput) colourInput.value = val || '#000000';
    var textInput = document.querySelector('[oninput*="theme-' + key + '"]');
    if (textInput) textInput.value = val;
  });
}

async function resetThemeColours() {
  if (!await confirmModal('Reset all colour overrides to theme defaults? This cannot be undone.', 'Reset')) return;
  var themeKeys = ['theme_color_primary', 'theme_color_header_bg', 'theme_color_header_text', 'theme_color_bg', 'theme_color_text', 'theme_color_card_bg', 'theme_color_border', 'theme_color_muted', 'theme_color_code_bg'];
  var res = await apiFetch(AdminPath + 'api/settings', { method: 'POST', body: JSON.stringify(Object.fromEntries(themeKeys.map(function(k) { return [k, '']; }))) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  _changedColorKeys = {};
  showToast('Colour overrides cleared');
  switchSettingsTab('theme');
}

async function saveThemeSettings() {
  var themeSelect = document.getElementById('site-theme-select');
  if (themeSelect) {
    var site = siteList.find(function(s) { return s.id === currentSiteId; });
    if (site) {
      var themeName = themeSelect.value;
      var siteRes = await apiFetch(AdminPath + 'api/sites/' + currentSiteId, {
        method: 'PUT',
        body: JSON.stringify({ name: site.name, domain: site.domain, theme: themeName }),
      });
      if (siteRes.error) { showToast('Error saving theme: ' + siteRes.error); return; }
      site.theme = themeName;
    }
  }

  var settings = {};
  var themeKeys = ['theme_color_primary', 'theme_color_header_bg', 'theme_color_header_text', 'theme_color_bg', 'theme_color_text', 'theme_color_card_bg', 'theme_color_border', 'theme_color_muted', 'theme_color_code_bg'];
  themeKeys.forEach(function(k) {
    var el = document.getElementById('theme-' + k);
    if (el && _changedColorKeys[k]) settings[k] = el.value;
  });
  if (Object.keys(settings).length > 0) {
    var res = await apiFetch(AdminPath + 'api/settings', { method: 'POST', body: JSON.stringify(settings) });
    if (res.error) { showToast('Error: ' + res.error); return; }
  }

  showToast('Appearance saved');
  switchSettingsTab('theme');
}

async function saveSettings() {
  var settings = {
    site_name: document.getElementById('set-site-name').value,
    site_description: document.getElementById('set-site-desc').value,
    hotlink_domains: (function() {
        var inputs = document.querySelectorAll('#hotlink-list .hotlink-input');
        var vals = [];
        inputs.forEach(function(inp) {
          var v = inp.value.trim();
          if (v) vals.push(v);
        });
        return vals.join(', ');
      })(),
    blog_posts_per_page: document.getElementById('set-blog-ppp').value || '5',
    blog_show_recent: document.getElementById('set-blog-recent').checked ? 'true' : 'false',
    blog_recent_count: document.getElementById('set-blog-recent-count').value || '5',
    blog_show_categories: document.getElementById('set-blog-categories').checked ? 'true' : 'false',
    blog_show_archive: document.getElementById('set-blog-archive').checked ? 'true' : 'false',
    blog_attribution: (document.querySelector('input[name="blog-attribution"]:checked') || {}).value || 'personal',
    media_quota: document.getElementById('set-media-quota').value || '524288000',
    restricted_max_upload_size: document.getElementById('set-restricted-max').value || '10485760',
    restricted_allowed_types: document.getElementById('set-restricted-types').value || '',
    site_footer: document.getElementById('set-site-footer').value,
    footer_page_types: (function() {
      var checks = document.querySelectorAll('.footer-type-checkbox:checked');
      var vals = [];
      checks.forEach(function(cb){ vals.push(cb.value); });
      return vals.join(',');
    })(),
  };
  var res = await apiFetch(AdminPath + 'api/settings', { method: 'POST', body: JSON.stringify(settings) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Settings saved');
}

function addHotlinkRow() {
  var list = document.getElementById('hotlink-list');
  if (!list) return;
  var note = list.querySelector('.form-note');
  var row = document.createElement('div');
  row.className = 'hotlink-row';
  row.style.cssText = 'display:flex;gap:0.5rem;margin-bottom:0.25rem';
  row.innerHTML = '<input class="pure-input-1 hotlink-input" style="flex:1" placeholder="example.com">' +
    '<button class="pure-button btn-sm" onclick="this.parentElement.remove()">Remove</button>';
  if (note) {
    list.insertBefore(row, note);
  } else {
    list.appendChild(row);
  }
}

async function renderImportExport(container) {
  container.innerHTML =
    '<div class="card"><h3>Export</h3>' +
    '<p style="font-size:0.875rem;color:#666;margin-bottom:0.75rem">Download all site content as a JSON file for backup or transfer.</p>' +
    '<button class="pure-button pure-button-primary" onclick="exportSite()">Export Site</button></div>' +
    '<div class="card"><h3>Import</h3>' +
    '<p style="font-size:0.875rem;color:#666;margin-bottom:0.75rem">Upload a Nous JSON export or a WordPress WXR (.xml) file.</p>' +
    '<div class="form-group"><label>File</label><input id="import-file" class="pure-input-1" type="file"></div>' +
    '<div class="form-group"><label>Format (leave auto for most cases)</label><select id="import-format" class="pure-input-1" style="max-width:300px">' +
    '<option value="">Auto-detect</option>' +
    '<option value="nous-json">Nous JSON</option>' +
    '<option value="wordpress">WordPress WXR</option>' +
    '</select></div>' +
    '<button class="pure-button pure-button-primary" onclick="importSite()">Import</button></div>';
}

async function renderAPIKeys(container) {
  var data = await apiFetch(AdminPath + 'api/api-keys?site_id=' + currentSiteId);
  var keys = data.keys || [];

  var html = '<div class="view-header"><h2>API Keys</h2></div>' +
    '<div class="card">' +
    '<p style="font-size:0.875rem;color:#666;margin-bottom:0.75rem">API keys authenticate external services via an <code>Authorization: Bearer &lt;key&gt;</code> header.</p>' +
    '<button class="pure-button pure-button-primary" onclick="showNewKeyForm()">New API Key</button>';

  if (keys.length === 0) {
    html += '<div class="empty-state" style="margin-top:1rem">No API keys created yet.</div>';
  } else {
    html += '<table class="pure-table pure-table-striped" style="width:100%;margin-top:1rem;font-size:0.875rem">' +
      '<thead><tr><th>Name</th><th>Key Prefix</th><th>Enabled</th><th>Created</th><th>Last Used</th><th></th></tr></thead><tbody>';
    keys.forEach(function(k) {
      var lastUsed = k.last_used ? new Date(k.last_used).toLocaleDateString() : 'Never';
      var created = new Date(k.created_at).toLocaleDateString();
      var checked = k.enabled ? ' checked' : '';
      html += '<tr>' +
        '<td>' + esc(k.name) + '</td>' +
        '<td><code>' + esc(k.key_prefix) + '...</code></td>' +
        '<td><label class="switch"><input type="checkbox" class="key-toggle" data-id="' + k.id + '"' + checked + ' onchange="toggleKey(' + k.id + ', this.checked)"><span class="slider"></span></label></td>' +
        '<td>' + created + '</td>' +
        '<td>' + lastUsed + '</td>' +
        '<td><button class="pure-button btn-sm btn-danger" onclick="deleteKey(' + k.id + ')">Delete</button></td>' +
        '</tr>';
    });
    html += '</tbody></table>';
  }

  html += '</div>';
  container.innerHTML = html;
}

async function showNewKeyForm() {
  var name = await promptModal('Enter a name for the new API key:', 'Create Key');
  if (!name) return;
  var res = await apiFetch(AdminPath + 'api/api-keys?site_id=' + currentSiteId, {
    method: 'POST',
    body: JSON.stringify({ name: name }),
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  if (res.secret) {
    await showSecretModal(res.secret, name);
  }
  switchSettingsTab('api-keys');
}

function showSecretModal(secret, name) {
  var html = '<div style="text-align:center">' +
    '<p style="font-size:0.875rem;margin-bottom:1rem">API key <strong>' + esc(name) + '</strong> created. Copy it now — it will not be shown again.</p>' +
    '<div id="secret-text" style="background:var(--color-code-bg);padding:0.75rem;border-radius:4px;margin-bottom:1rem;word-break:break-all;font-family:monospace;font-size:0.8125rem;cursor:pointer" onclick="copySecretFromElement()">' + esc(secret) + '</div>' +
    '<div style="display:flex;gap:0.5rem;justify-content:center">' +
    '<button class="pure-button pure-button-primary" onclick="copySecretFromElement();closeModal()">Copy &amp; Close</button>' +
    '<button class="pure-button" onclick="closeModal()">Close</button></div>' +
    '</div>';
  openModal('API Key Created', html);
}

function copySecretFromElement() {
  var el = document.getElementById('secret-text');
  if (!el) return;
  var text = el.textContent;
  navigator.clipboard.writeText(text).then(function() {
    showToast('Copied to clipboard');
  }).catch(function() {
    showToast('Error: Could not copy to clipboard');
  });
}

async function toggleKey(id, enabled) {
  var res = await apiFetch(AdminPath + 'api/api-keys/' + id, {
    method: 'PUT',
    body: JSON.stringify({ enabled: enabled }),
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
}

async function deleteKey(id) {
  if (!await confirmModal('Delete this API key? Any service using it will lose access.', 'Delete')) return;
  var res = await apiFetch(AdminPath + 'api/api-keys/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  switchSettingsTab('api-keys');
}

async function exportSite() {
  var res = await fetch(AdminPath + 'api/export?site_id=' + currentSiteId, {
    method: 'POST',
    headers: { 'X-CSRF-Token': getCookie('csrf_token') },
  });
  if (!res.ok) { showToast('Export failed'); return; }
  var blob = await res.blob();
  var url = URL.createObjectURL(blob);
  var a = document.createElement('a');
  a.href = url;
  a.download = 'nous-export.json';
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
  showToast('Export downloaded');
}

async function importSite() {
  var file = document.getElementById('import-file');
  if (!file || !file.files[0]) { showToast('Select a file'); return; }
  var fd = new FormData();
  fd.append('file', file.files[0]);
  var fmt = document.getElementById('import-format').value;
  if (fmt) fd.append('format', fmt);
  var res = await fetch(AdminPath + 'api/import?site_id=' + currentSiteId, {
    method: 'POST',
    headers: { 'X-CSRF-Token': getCookie('csrf_token') },
    body: fd,
  });
  if (!res.ok) { showToast('Import failed'); return; }
  showToast('Import started — check server logs');
}
