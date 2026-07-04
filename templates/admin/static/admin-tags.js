async function renderTags(container) {
  var data = await apiFetch(AdminPath + 'api/tags');
  var tags = data.tags || [];

  var html = '<div class="view-header"><h2>Tags</h2></div>';
  html += '<div class="card">';
  if (tags.length === 0) {
    html += '<div class="empty-state">No tags yet</div>';
  } else {
    html += '<table class="pure-table pure-table-horizontal"><thead><tr><th>Name</th><th>Slug</th><th>Count</th><th></th></tr></thead><tbody>';
    tags.forEach(function(t) {
      html += '<tr>' +
        '<td><a href="#" onclick="editTag(' + t.id + ',\'' + esc(t.name) + '\');return false">' + esc(t.name) + '</a></td>' +
        '<td>' + esc(t.slug || '') + '</td>' +
        '<td>' + (t.count || 0) + '</td>' +
        '<td><button class="pure-button btn-sm btn-danger" onclick="event.stopPropagation();deleteTag(' + t.id + ')">Delete</button></td></tr>';
    });
    html += '</tbody></table>';
  }
  html += '<div style="margin-top:1rem"><button class="pure-button pure-button-primary" onclick="editTag(0,\'\')">Add Tag</button></div>';
  html += '</div>';
  container.innerHTML = html;
}

function editTag(id, name) {
  var isEdit = id > 0;
  openModal(isEdit ? 'Edit Tag' : 'New Tag',
    '<input type="hidden" id="tag-id" value="' + id + '">' +
    '<div class="form-group"><label>Name</label><input id="tag-name" class="pure-input-1" value="' + esc(name) + '"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveTag(' + id + ')">Save</button>'
  );
}

async function saveTag(id) {
  var name = document.getElementById('tag-name').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var slug = slugify(name);
  var body = { name: name, slug: slug };
  var method = id > 0 ? 'PUT' : 'POST';
  var url = id > 0 ? AdminPath + 'api/tags/' + id : AdminPath + 'api/tags';
  var res = await apiFetch(url, { method: method, body: JSON.stringify(body) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast(id > 0 ? 'Tag updated' : 'Tag created');
  navigateTo('tags');
}

async function deleteTag(id) {
  if (!await confirmModal('Delete this tag?')) return;
  var res = await apiFetch(AdminPath + 'api/tags/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Tag deleted');
  navigateTo('tags');
}
