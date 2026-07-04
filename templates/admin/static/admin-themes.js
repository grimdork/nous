var globalEditThemeName = null;

async function renderThemeBuilder(container) {
  var data = await apiFetch(AdminPath + 'api/themes');
  var themes = data.themes || [];

  var html = '<div class="view-header"><h2>Themes</h2><button class="pure-button" onclick="importThemeArchive()">Import Theme</button></div>';
  html += '<div class="theme-grid">';

  var typeLabels = {
    page: 'Page', post: 'Post', blog: 'Blog', gallery: 'Gallery',
    download: 'Download', popup: 'Popup', categories: 'Categories'
  };

  themes.forEach(function(t) {
    var types = (t.enabled_page_types || '').split(',').map(function(s) { return s.trim(); }).filter(Boolean);
    var typeHtml = types.map(function(pt) { return '<span class="theme-type-badge">' + (typeLabels[pt] || pt) + '</span>'; }).join('');

    html += '<div class="theme-card' + (t.is_stock ? ' theme-stock' : '') + '">';
    html += '<div class="theme-card-header">' +
      '<h3 class="theme-name">' + esc(t.title || t.name) + '</h3>' +
      (t.is_stock ? '<span class="theme-badge-stock">Stock</span>' : '') +
      '</div>';
    html += '<div class="theme-meta">';
    if (t.version) html += '<span>v' + esc(t.version) + '</span>';
    if (t.author) html += '<span>by ' + esc(t.author) + '</span>';
    html += '<span class="theme-slug">' + esc(t.name) + '</span>';
    html += '</div>';
    if (t.description) html += '<div class="theme-desc">' + esc(t.description) + '</div>';
    html += '<div class="theme-types">' + typeHtml + '</div>';
    html += '<div class="theme-actions">';

    if (t.is_stock) {
      html += '<button class="pure-button pure-button-primary btn-sm" onclick="forkTheme(\'' + esc(t.name) + '\')">Fork</button>';
    } else {
      html += '<button class="pure-button btn-sm" onclick="openThemeEditor(\'' + esc(t.name) + '\')">Edit</button>' +
        '<button class="pure-button btn-sm" onclick="editThemePageTypes(\'' + esc(t.name) + '\',\'' + esc(t.enabled_page_types || '') + '\')">Page Types</button>' +
        '<button class="pure-button btn-sm" onclick="exportTheme(\'' + esc(t.name) + '\')">Export</button>' +
        '<button class="pure-button btn-sm btn-danger" onclick="deleteTheme(\'' + esc(t.name) + '\')">Delete</button>';
    }

    html += '</div></div>';
  });

  html += '</div>';
  container.innerHTML = html;
}

async function forkTheme(source) {
  openModal('Fork Theme: ' + esc(source),
    '<input type="hidden" id="fork-source" value="' + esc(source) + '">' +
    '<div class="form-group"><label>Theme name</label><input id="fork-name" class="pure-input-1" placeholder="e.g. my-custom-theme"></div>' +
    '<div class="form-group"><label>Title (optional)</label><input id="fork-title" class="pure-input-1" placeholder="My Custom Theme"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="doForkTheme()">Create</button>'
  );
}

async function doForkTheme() {
  var source = document.getElementById('fork-source').value.trim();
  var name = document.getElementById('fork-name').value.trim();
  if (!name) { showToast('Theme name is required'); return; }
  var title = document.getElementById('fork-title').value.trim();
  var res = await apiFetch(AdminPath + 'api/themes', {
    method: 'POST',
    body: JSON.stringify({ name: name, title: title, source: source })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Theme created');
  navigateTo('themes');
}

async function editThemePageTypes(name, enabledStr) {
  var enabled = enabledStr ? enabledStr.split(',') : [];
  var allTypes = ['page', 'post', 'blog', 'gallery', 'download', 'popup', 'categories'];
  var typeLabels = { page: 'Page', post: 'Post', blog: 'Blog', gallery: 'Gallery',
    download: 'Download', popup: 'Popup', categories: 'Categories' };

  var html = '<input type="hidden" id="edit-theme-name" value="' + esc(name) + '">';
  allTypes.forEach(function(pt) {
    var checked = enabled.indexOf(pt) !== -1 ? ' checked' : '';
    html += '<label class="checkbox-label"><input type="checkbox" class="ept-checkbox" value="' + pt + '"' + checked + '> ' + (typeLabels[pt] || pt) + '</label>';
  });
  html += '<div style="margin-top:0.75rem"><button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="doEditThemePageTypes()">Save</button></div>';

  openModal('Page Types: ' + esc(name), html);
}

async function doEditThemePageTypes() {
  var name = document.getElementById('edit-theme-name').value;
  var checks = document.querySelectorAll('.ept-checkbox:checked');
  var types = [];
  checks.forEach(function(cb) { types.push(cb.value); });
  var res = await apiFetch(AdminPath + 'api/themes/' + encodeURIComponent(name), {
    method: 'PUT',
    body: JSON.stringify({ enabled_page_types: types.join(',') })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Page types updated');
  navigateTo('themes');
}

async function exportTheme(name) {
  window.location.href = AdminPath + 'api/themes/export?name=' + encodeURIComponent(name);
}

async function importThemeArchive() {
  var html = '<div class="form-group"><label>Select a theme archive (.zip)</label><input type="file" id="import-file" accept=".zip"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="doImportThemeArchive()">Upload</button>';
  openModal('Import Theme', html);
}

async function doImportThemeArchive() {
  var fileInput = document.getElementById('import-file');
  if (!fileInput.files || !fileInput.files[0]) { showToast('Select a file'); return; }
  var fd = new FormData();
  fd.append('file', fileInput.files[0]);
  var csrf = getCookie('csrf_token');
  var res = await fetch(AdminPath + 'api/themes/import', {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrf },
    body: fd,
  });
  var data = await res.json();
  if (data.error) { showToast('Error: ' + data.error); return; }
  closeModal();
  showToast('Theme imported');
  navigateTo('themes');
}

async function deleteTheme(name) {
  if (!await confirmModal('Delete theme "' + name + '"? This cannot be undone.')) return;
  var res = await apiFetch(AdminPath + 'api/themes/' + encodeURIComponent(name), { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Theme deleted');
  navigateTo('themes');
}

function openThemeEditor(name) {
  globalEditThemeName = name;
  navigateTo('theme-editor');
}

async function renderThemeEditor(container, name) {
  var data = await apiFetch(AdminPath + 'api/themes/files?name=' + encodeURIComponent(name));
  var files = data.files || [];

  var html = '<a href="#" class="wizard-back" onclick="globalEditThemeName=null;navigateTo(\'themes\');return false">&larr; Back to Themes</a>';
  html += '<div class="view-header"><h2>Editing: ' + esc(name) + '</h2></div>';
  html += '<div class="theme-editor-layout">';
  html += '<div class="theme-editor-tree" id="theme-editor-tree"><h3>Files</h3>';

  var dirs = {};
  files.forEach(function(f) {
    var parts = f.split('/');
    var dir = parts.length > 1 ? parts.slice(0, -1).join('/') : '';
    var base = parts[parts.length - 1];
    if (!dirs[dir]) dirs[dir] = [];
    dirs[dir].push({ name: base, path: f });
  });

  var sortedDirs = Object.keys(dirs).sort();
  sortedDirs.forEach(function(dir) {
    html += '<div class="tree-dir">';
    if (dir) {
      html += '<span class="tree-dir-label">' + esc(dir) + '/</span>';
    } else {
      html += '<span class="tree-dir-label">/</span>';
    }
    dirs[dir].sort(function(a, b) { return a.name.localeCompare(b.name); }).forEach(function(f) {
      var icon = '📄';
      if (f.name.endsWith('.css')) icon = '🎨';
      else if (f.name.endsWith('.gohtml')) icon = '📝';
      else if (f.name.endsWith('.json')) icon = '⚙';
      html += '<div class="tree-file" onclick="loadThemeFile(\'' + esc(name) + '\',\'' + esc(f.path) + '\')">' + icon + ' ' + esc(f.name) + '</div>';
    });
    html += '</div>';
  });

  html += '</div>'; // end tree
  html += '<div class="theme-editor-main">';
  html += '<div class="theme-editor-toolbar">';
  html += '<span id="editor-file-label" class="editor-file-label">Select a file</span>';
  html += '<button class="pure-button pure-button-primary btn-sm" id="editor-save-btn" style="display:none" onclick="saveThemeFile()">Save</button>';
  html += '</div>';
  html += '<textarea id="theme-editor-textarea" class="theme-editor-textarea" readonly placeholder="Select a file from the tree to start editing."></textarea>';
  html += '</div>';
  html += '</div>';

  container.innerHTML = html;
}

async function loadThemeFile(themeName, filePath) {
  var data = await apiFetch(AdminPath + 'api/themes/files?name=' + encodeURIComponent(themeName) + '&path=' + encodeURIComponent(filePath));
  if (data.error) { showToast('Error: ' + data.error); return; }
  var textarea = document.getElementById('theme-editor-textarea');
  var label = document.getElementById('editor-file-label');
  var saveBtn = document.getElementById('editor-save-btn');
  textarea.value = data.content || '';
  textarea.readOnly = false;
  label.textContent = filePath;
  saveBtn.style.display = 'inline-block';
  textarea.dataset.currentFile = filePath;
}

async function saveThemeFile() {
  var textarea = document.getElementById('theme-editor-textarea');
  var filePath = textarea.dataset.currentFile;
  if (!filePath) { showToast('No file selected'); return; }
  var name = globalEditThemeName;
  if (!name) { showToast('No theme selected'); return; }
  var res = await apiFetch(AdminPath + 'api/themes/files?name=' + encodeURIComponent(name) + '&path=' + encodeURIComponent(filePath), {
    method: 'PUT',
    body: JSON.stringify({ content: textarea.value }),
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('File saved');
}
