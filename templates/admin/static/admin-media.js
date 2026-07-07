async function renderMedia(container) {
  var tabHtml = '<div style="display:flex;gap:0;margin-bottom:1rem;border-bottom:2px solid var(--color-border)">' +
    '<button class="pure-button" style="border:none;border-radius:0;background:none;padding:0.5rem 1rem;cursor:pointer;color:' + (mediaSubView === 'files' ? 'var(--color-primary);border-bottom:2px solid var(--color-primary);font-weight:600' : 'var(--color-muted);border-bottom:2px solid transparent') + ';font-size:0.875rem" onclick="switchMediaTab(\'files\')">Files</button>' +
    '<button class="pure-button" style="border:none;border-radius:0;background:none;padding:0.5rem 1rem;cursor:pointer;color:' + (mediaSubView === 'collections' ? 'var(--color-primary);border-bottom:2px solid var(--color-primary);font-weight:600' : 'var(--color-muted);border-bottom:2px solid transparent') + ';font-size:0.875rem" onclick="switchMediaTab(\'collections\')">Collections</button>' +
    '</div>';

  container.innerHTML = tabHtml + '<div id="media-sub-container"></div>';

  if (mediaSubView === 'collections') {
    renderGalleries(document.getElementById('media-sub-container'));
  } else {
    renderMediaFiles(document.getElementById('media-sub-container'));
  }
}

function switchMediaTab(tab) {
  mediaSubView = tab;
  localStorage.setItem('nous_media_tab', tab);
  navigateTo('media');
}

async function renderMediaFiles(container) {
  var data = await apiFetch(AdminPath + 'api/media');
  var allMedia = data.media || [];
  var folders = data.folders || [];

  var html = '<div class="view-header"><h2>Media</h2>';
  if (currentUser.isEditor) {
    html += '<button class="pure-button" onclick="createMediaFolder()">New Folder</button>';
  }
  if (currentUser.role === 'administrator') {
    html += '<button class="pure-button" onclick="regenerateThumbnails()">Regenerate Thumbnails</button>';
  }
  html += '</div>';

  html += '<div style="display:flex;gap:0;margin-bottom:1rem;border-bottom:2px solid var(--color-border)">' +
    '<button class="pure-button" style="border:none;border-radius:0;background:none;padding:0.5rem 1rem;cursor:pointer;color:var(--color-primary);border-bottom:2px solid var(--color-primary);font-weight:600;font-size:0.875rem" onclick="switchMediaTab(\'files\')">Files</button>' +
    '<button class="pure-button" style="border:none;border-radius:0;background:none;padding:0.5rem 1rem;cursor:pointer;color:var(--color-muted);border-bottom:2px solid transparent;font-size:0.875rem" onclick="switchMediaTab(\'collections\')">Collections</button>' +
    '</div>';

  html += '<div class="card">';
  html += '<div id="drop-zone" style="border:2px dashed #ddd;border-radius:8px;padding:2rem;text-align:center;margin-bottom:1rem;cursor:pointer;transition:border-color 0.2s" ondragover="event.preventDefault();this.style.borderColor=\'var(--color-primary)\'" ondragleave="this.style.borderColor=\'#ddd\'" ondrop="event.preventDefault();handleDrop(event)">' +
    '<p style="font-size:0.875rem;color:var(--color-muted);margin:0">Drop files here or <a href="#" onclick="document.getElementById(\'media-upload-input\').click();return false">browse</a></p>' +
    '<input type="file" id="media-upload-input" style="display:none" multiple onchange="handleFileSelect(event)">' +
    '</div>';

  if (folders.length > 0) {
    html += '<div style="margin-bottom:0.75rem">';
    folders.forEach(function(f) {
      html += '<span style="display:inline-flex;align-items:center;gap:0.25rem;margin:0.25rem;padding:0.25rem 0.5rem;background:#f0f0f0;border-radius:4px;font-size:0.8125rem">' +
        esc(f.name) +
        '<button class="pure-button btn-sm" style="padding:0 4px;font-size:10px" onclick="renameMediaFolder(' + f.id + ',\'' + esc(f.name) + '\')">✎</button>' +
        '<button class="pure-button btn-sm btn-danger" style="padding:0 4px;font-size:10px" onclick="deleteMediaFolder(' + f.id + ')">✕</button>' +
        '</span>';
    });
    html += '</div>';
  }

  html += '<div class="media-grid" style="display:flex;flex-wrap:wrap;gap:0.5rem">';
  allMedia.forEach(function(m) {
    var isImage = m.mime_type && m.mime_type.startsWith('image/');
    html += '<div class="media-item" style="width:120px;cursor:pointer;border:1px solid #eee;border-radius:4px;overflow:hidden;text-align:center;font-size:0.75rem" onclick="previewMedia(' + m.id + ')">';
    if (isImage) {
      html += '<img src="/_media/' + encodeURIComponent(m.filename) + '" style="width:100%;height:80px;object-fit:cover;display:block" onerror="this.style.display=\'none\'">';
    } else {
      html += '<div style="height:80px;display:flex;align-items:center;justify-content:center;background:#f5f5f5;font-size:0.75rem;color:#999">' + esc(m.mime_type || 'File') + '</div>';
    }
    html += '<div style="padding:4px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + esc(m.original_name || '') + '</div>';
    html += '<div style="padding:0 4px 4px;color:#999">' + formatSize(m.file_size) + '</div>';
    html += '</div>';
  });
  html += '</div></div>';

  container.innerHTML = html;
}

async function createMediaFolder() {
  openModal('New Folder',
    '<div class="form-group"><label>Folder name</label><input id="media-folder-name" class="pure-input-1" placeholder="e.g. banners"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveMediaFolder()">Create</button>'
  );
}

async function saveMediaFolder() {
  var name = document.getElementById('media-folder-name').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var res = await apiFetch(AdminPath + 'api/media/folders', {
    method: 'POST', body: JSON.stringify({ name: name })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Folder created');
  navigateTo('media');
}

async function renameMediaFolder(id, currentName) {
  openModal('Rename Folder',
    '<div class="form-group"><label>Folder name</label><input id="media-folder-rename" class="pure-input-1" value="' + esc(currentName) + '"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="doRenameMediaFolder(' + id + ')">Save</button>'
  );
}

async function doRenameMediaFolder(id) {
  var name = document.getElementById('media-folder-rename').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var res = await apiFetch(AdminPath + 'api/media/folders/' + id, {
    method: 'PUT', body: JSON.stringify({ name: name })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Folder renamed');
  navigateTo('media');
}

async function deleteMediaFolder(id) {
  if (!await confirmModal('Delete this folder? Files will not be deleted.')) return;
  var res = await apiFetch(AdminPath + 'api/media/folders/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Folder deleted');
  navigateTo('media');
}

async function previewMedia(id) {
  var data = await apiFetch(AdminPath + 'api/media/' + id);
  var m = data.media || {};
  var isImage = m.mime_type && m.mime_type.startsWith('image/');
  var html = '';
  if (isImage) {
    html += '<img src="/_media/' + encodeURIComponent(m.filename) + '" style="max-width:100%;max-height:400px;display:block;margin-bottom:0.75rem;border-radius:4px">';
  }
  html += '<table class="meta-table" style="width:100%;font-size:0.8125rem">';
  html += '<tr><td style="padding:4px 8px;color:var(--color-muted)">Filename</td><td>' + esc(m.original_name || '') + '</td></tr>';
  html += '<tr><td style="padding:4px 8px;color:var(--color-muted)">URL</td><td><code>/_media/' + encodeURIComponent(m.filename) + '</code></td></tr>';
  html += '<tr><td style="padding:4px 8px;color:var(--color-muted)">Type</td><td>' + esc(m.mime_type || '') + '</td></tr>';
  html += '<tr><td style="padding:4px 8px;color:var(--color-muted)">Size</td><td>' + formatSize(m.file_size) + '</td></tr>';
  if (m.width) html += '<tr><td style="padding:4px 8px;color:var(--color-muted)">Dimensions</td><td>' + m.width + ' × ' + m.height + '</td></tr>';
  html += '</table>';
  html += '<div style="margin-top:0.75rem">' +
    '<label style="font-size:0.8125rem">Alt text</label>' +
    '<input id="media-alt" class="pure-input-1" value="' + esc(m.alt_text || '') + '">' +
    '</div>';
  var canEdit = currentUser.isEditor || (currentUser.role === 'author' && m.uploaded_by === currentUser.id);
  var canDelete = currentUser.isEditor || (currentUser.role === 'author' && m.uploaded_by === currentUser.id);
  html += '<div class="wizard-actions" style="margin-top:0.75rem">';
  if (canEdit) {
    html += '<button class="pure-button pure-button-primary" onclick="saveMediaMeta(' + id + ')">Save</button> ';
  }
  html += '<button class="pure-button" onclick="closeModal()">Cancel</button> ';
  if (canDelete) {
    html += '<button class="pure-button btn-danger" onclick="closeModal();deleteMedia(' + id + ')">Delete</button>';
  }
  html += '</div>';

  openModal('Media Details', html);
}

async function saveMediaMeta(id) {
  var alt = document.getElementById('media-alt').value;
  var res = await apiFetch(AdminPath + 'api/media/' + id, {
    method: 'PUT', body: JSON.stringify({ alt_text: alt })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Meta saved');
  navigateTo('media');
}

async function handleDrop(e) {
  e.target.style.borderColor = '#ddd';
  var files = e.dataTransfer.files;
  if (files.length > 0) uploadFiles(files);
}

async function handleFileSelect(e) {
  var files = e.target.files;
  if (files.length > 0) uploadFiles(files);
}

async function uploadFiles(files) {
  var fd = new FormData();
  for (var i = 0; i < files.length; i++) {
    fd.append('file', files[i]);
  }
  var csrf = getCookie('csrf_token');
  var res = await fetch(AdminPath + 'api/media', {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrf },
    body: fd,
  });
  var data = await res.json();
  if (data.error) { showToast('Error: ' + data.error); return; }
  showToast('Uploaded ' + files.length + ' file(s)');
  navigateTo('media');
}

async function deleteMedia(id) {
  if (!await confirmModal('Delete this file?')) return;
  var res = await apiFetch(AdminPath + 'api/media/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('File deleted');
  navigateTo('media');
}

async function regenerateThumbnails() {
  var res = await apiFetch(AdminPath + 'api/media/thumbnails', { method: 'POST' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Thumbnails regenerated');
}
