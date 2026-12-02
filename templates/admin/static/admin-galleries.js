var currentGalleryData = null;

async function renderGalleries(container) {
  var data = await apiFetch(AdminPath + 'api/galleries');
  var galleries = data.galleries || [];
  var html = '<div class="view-header"><h2>Collections</h2><button class="pure-button pure-button-primary btn" onclick="editGallery(0)">New Collection</button></div>';
  html += '<div class="card">';
  if (galleries.length === 0) {
    html += '<div class="empty-state">No collections yet</div>';
  } else {
    html += '<table><thead><tr><th>Title</th><th>Created</th><th></th></tr></thead><tbody>';
    galleries.forEach(function(g) {
      html += '<tr onclick="editGallery(' + g.id + ')" style="cursor:pointer">' +
        '<td>' + esc(g.title) + '</td>' +
        '<td>' + (g.created_at || '').substring(0, 10) + '</td>' +
        '<td><button class="pure-button btn-sm btn-danger" onclick="event.stopPropagation();deleteGallery(' + g.id + ')">Delete</button></td></tr>';
    });
    html += '</tbody></table>';
  }
  html += '</div>';
  container.innerHTML = html;
}

async function editGallery(id) {
  if (id > 0) {
    var data = await apiFetch(AdminPath + 'api/galleries/' + id);
    currentGalleryData = data.gallery || {};
    var cats = data.categories || [];
    currentGalleryData.categories = cats;
    var mediaRes = await apiFetch(AdminPath + 'api/gallery-media?gallery_id=' + id);
    currentGalleryData.media = mediaRes.media || [];
    showGalleryForm(id, currentGalleryData);
  } else {
    showGalleryForm(0, null);
  }
}

function showGalleryForm(id, gallery) {
  gallery = gallery || {};
  var isEdit = id > 0;
  var title = isEdit ? 'Edit Collection' : 'New Collection';

  var html = '';
  html += '<input type="hidden" id="gallery-id" value="' + id + '">' +
    '<div class="form-group"><label>Title</label><input id="gallery-title" class="pure-input-1" value="' + esc(gallery.title || '') + '"></div>' +
    '<div class="form-group"><label>Slug</label><input id="gallery-slug" class="pure-input-1" value="' + esc(gallery.slug || '') + '"></div>' +
    '<div class="form-group"><label>Description</label><textarea id="gallery-desc" class="pure-input-1" rows="3">' + esc(gallery.description || '') + '</textarea></div>' +
    '<div class="form-group"><label><input type="checkbox" id="gallery-comments-enabled"' + (gallery.comments_enabled ? ' checked' : '') + '> Enable comments</label></div>';

  if (isEdit && gallery.media) {
    html += '<h4 style="margin:1rem 0 0.5rem">Images</h4>' +
      '<button class="pure-button btn-sm" onclick="galleryImagePicker(' + id + ')">Add Images</button>' +
      '<div style="margin-top:0.5rem;display:flex;flex-wrap:wrap;gap:0.5rem">';
    gallery.media.forEach(function(gm) {
      html += '<div style="position:relative;width:80px;height:80px;border:1px solid #ddd;border-radius:4px;overflow:hidden">' +
        '<img src="/_media/' + encodeURIComponent(gm.filename || '') + '" style="width:100%;height:100%;object-fit:cover" onerror="this.style.display=\'none\'">' +
        '<button class="pure-button btn-sm btn-danger" style="position:absolute;top:2px;right:2px;padding:0 4px;font-size:10px;line-height:1.2" onclick="removeGalleryMedia(' + gm.id + ',' + id + ')">✕</button>' +
        '</div>';
    });
    html += '</div>';
  }

  html += '<div class="wizard-actions" style="margin-top:' + (isEdit ? '1rem' : '1rem') + '">' +
    '<button class="pure-button" onclick="closeModal();mediaSubView=\'collections\';navigateTo(\'media\')">Cancel</button>' +
    '<button class="pure-button pure-button-primary" onclick="saveGallery(' + id + ')">Save</button>' +
    '</div>';

  openModal(title, html);
}

async function saveGallery(id) {
  var title = document.getElementById('gallery-title').value;
  if (!title) { showToast('Title is required'); return; }
	var body = {
	  title: title,
	  slug: document.getElementById('gallery-slug').value,
	  description: document.getElementById('gallery-desc').value,
	  comments_enabled: document.getElementById('gallery-comments-enabled').checked,
	};

  var method = id > 0 ? 'PUT' : 'POST';
  var url = id > 0 ? AdminPath + 'api/galleries/' + id : AdminPath + 'api/galleries';
  var res = await apiFetch(url, { method: method, body: JSON.stringify(body) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast(id > 0 ? 'Collection updated' : 'Collection created');
  mediaSubView = 'collections';
  navigateTo('media');
}

async function deleteGallery(id) {
  if (!await confirmModal('Delete this gallery and all its images?')) return;
  var res = await apiFetch(AdminPath + 'api/galleries/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Collection deleted');
  mediaSubView = 'collections';
  navigateTo('media');
}

async function galleryImagePicker(galleryId) {
  var mediaData = await apiFetch(AdminPath + 'api/media');
  var allMedia = mediaData.media || [];

  var typeMap = {};
  allMedia.forEach(function(m) { if (m.mime_type) typeMap[m.mime_type] = true; });
  var mediaTypes = Object.keys(typeMap).sort();

  var html = '<div class="form-group"><label>Search</label><input id="picker-search" class="pure-input-1" placeholder="Filter by name..." oninput="filterPickerMedia()"></div>' +
    '<div style="display:flex;gap:0.5rem;flex-wrap:wrap;margin-bottom:0.75rem">' +
    '<label style="font-size:0.8125rem;display:flex;align-items:center;gap:0.25rem">Min W <input id="picker-wmin" type="number" style="width:60px" oninput="filterPickerMedia()"></label>' +
    '<label style="font-size:0.8125rem;display:flex;align-items:center;gap:0.25rem">Max W <input id="picker-wmax" type="number" style="width:60px" oninput="filterPickerMedia()"></label>' +
    '<label style="font-size:0.8125rem;display:flex;align-items:center;gap:0.25rem">Min H <input id="picker-hmin" type="number" style="width:60px" oninput="filterPickerMedia()"></label>' +
    '<label style="font-size:0.8125rem;display:flex;align-items:center;gap:0.25rem">Max H <input id="picker-hmax" type="number" style="width:60px" oninput="filterPickerMedia()"></label>' +
    '</div>' +
    '<div class="form-group"><label>Type</label><select id="picker-type" class="pure-input-1" onchange="filterPickerMedia()">' +
    '<option value="">All types</option>';
  mediaTypes.forEach(function(t) { html += '<option value="' + esc(t) + '">' + esc(t) + '</option>'; });
  html += '</select></div>';

  html += '<div id="picker-grid" style="display:flex;flex-wrap:wrap;gap:0.5rem;max-height:400px;overflow-y:auto;border:1px solid #eee;padding:0.5rem;border-radius:4px">';
  allMedia.forEach(function(m) {
    var isImage = m.mime_type && m.mime_type.startsWith('image/');
    html += '<div class="picker-item" data-id="' + m.id + '" data-name="' + esc((m.original_name || '').toLowerCase()) + '" data-type="' + esc(m.mime_type || '') + '" data-width="' + (m.width || 0) + '" data-height="' + (m.height || 0) + '" style="width:80px;cursor:pointer;border:2px solid transparent;border-radius:4px;overflow:hidden;text-align:center;font-size:0.6875rem" onclick="togglePickerItem(this)">' +
      (isImage ? '<img src="/_media/' + encodeURIComponent(m.filename) + '" style="width:100%;height:64px;object-fit:cover;display:block" onerror="this.style.display=\'none\'">' : '<div style="height:64px;display:flex;align-items:center;justify-content:center;background:#f5f5f5;font-size:0.75rem">' + esc(m.mime_type) + '</div>') +
      '<div style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;padding:2px">' + esc(m.original_name || '') + '</div>' +
      '</div>';
  });
  html += '</div>';

  html += '<div class="wizard-actions" style="margin-top:0.75rem">' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button>' +
    '<button class="pure-button pure-button-primary" onclick="confirmPickerMedia(' + galleryId + ')">Add Selected</button>' +
    '</div>';

  openModal('Add Images', html);
}

function togglePickerItem(el) {
  var current = el.style.borderColor;
  el.style.borderColor = current === 'rgb(25, 118, 210)' ? 'transparent' : '#1976d2';
  el.style.background = current === 'rgb(25, 118, 210)' ? '' : '#e3f2fd';
}

function filterPickerMedia() {
  var q = (document.getElementById('picker-search').value || '').toLowerCase();
  var typeFilter = document.getElementById('picker-type').value;
  var wmin = parseInt(document.getElementById('picker-wmin').value) || 0;
  var wmax = parseInt(document.getElementById('picker-wmax').value) || 0;
  var hmin = parseInt(document.getElementById('picker-hmin').value) || 0;
  var hmax = parseInt(document.getElementById('picker-hmax').value) || 0;

  var items = document.querySelectorAll('.picker-item');
  items.forEach(function(el) {
    var name = el.getAttribute('data-name') || '';
    var mtype = el.getAttribute('data-type') || '';
    var w = parseInt(el.getAttribute('data-width')) || 0;
    var h = parseInt(el.getAttribute('data-height')) || 0;
    var show = true;

    if (q && name.indexOf(q) === -1) show = false;
    if (typeFilter && mtype !== typeFilter) show = false;
    if (wmin > 0 && w < wmin) show = false;
    if (wmax > 0 && w > wmax) show = false;
    if (hmin > 0 && h < hmin) show = false;
    if (hmax > 0 && h > hmax) show = false;

    el.style.display = show ? '' : 'none';
  });
}

async function confirmPickerMedia(galleryId) {
  var selected = [];
  document.querySelectorAll('.picker-item').forEach(function(el) {
    if (el.style.borderColor === 'rgb(25, 118, 210)') {
      selected.push(parseInt(el.getAttribute('data-id')));
    }
  });
  if (selected.length === 0) { showToast('No images selected'); return; }

  for (var i = 0; i < selected.length; i++) {
    var res = await apiFetch(AdminPath + 'api/gallery-media', {
      method: 'POST',
      body: JSON.stringify({ gallery_id: galleryId, media_id: selected[i], sort_order: i }),
    });
    if (res.error) { showToast('Error adding image: ' + res.error); return; }
  }
  closeModal();
  showToast('Added ' + selected.length + ' image(s)');
  editGallery(galleryId);
}

async function removeGalleryMedia(mediaId, galleryId) {
  if (!await confirmModal('Remove this image from the gallery?', 'Remove')) return;
  var res = await apiFetch(AdminPath + 'api/gallery-media/' + mediaId, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Image removed');
  editGallery(galleryId);
}
