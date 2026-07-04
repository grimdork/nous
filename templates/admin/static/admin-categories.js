async function renderCategories(container) {
  var data = await apiFetch(AdminPath + 'api/categories');
  var categories = data.categories || [];

  var html = '<div class="view-header"><h2>Categories</h2></div>';
  html += '<div class="card">';
  if (categories.length === 0) {
    html += '<div class="empty-state">No categories yet</div>';
  } else {
    html += '<table class="pure-table pure-table-horizontal"><thead><tr><th>Name</th><th>Slug</th><th>Sort</th><th></th></tr></thead><tbody>';
    categories.forEach(function(c) {
      html += '<tr>' +
        '<td><a href="#" onclick="editCategory(' + c.id + ',\'' + esc(c.name) + '\',\'' + esc(c.slug || '') + '\',\'' + esc(c.description || '') + '\',' + (c.sort_order || 0) + ');return false">' + esc(c.name) + '</a></td>' +
        '<td>' + esc(c.slug || '') + '</td>' +
        '<td>' +
        '<button class="pure-button btn-sm" style="padding:0 6px" onclick="reorderCategory(' + c.id + ',' + ((c.sort_order || 0) - 1) + ')">↑</button> ' +
        '<span style="margin:0 0.5rem;font-size:0.8125rem">' + (c.sort_order || 0) + '</span> ' +
        '<button class="pure-button btn-sm" style="padding:0 6px" onclick="reorderCategory(' + c.id + ',' + ((c.sort_order || 0) + 1) + ')">↓</button>' +
        '</td>' +
        '<td><button class="pure-button btn-sm btn-danger" onclick="event.stopPropagation();deleteCategory(' + c.id + ')">Delete</button></td></tr>';
    });
    html += '</tbody></table>';
  }
  html += '<div style="margin-top:1rem"><button class="pure-button pure-button-primary" onclick="editCategory(0,\'\',\'\',\'\',0)">Add Category</button></div>';
  html += '</div>';
  container.innerHTML = html;
}

function editCategory(id, name, slug, desc, sortOrder) {
  var isEdit = id > 0;
  openModal(isEdit ? 'Edit Category' : 'New Category',
    '<input type="hidden" id="cat-id" value="' + id + '">' +
    '<input type="hidden" id="cat-order" value="' + sortOrder + '">' +
    '<div class="form-group"><label>Name</label><input id="cat-name" class="pure-input-1" value="' + esc(name) + '"></div>' +
    '<div class="form-group"><label>Slug</label><input id="cat-slug" class="pure-input-1" value="' + esc(slug) + '"></div>' +
    '<div class="form-group"><label>Description</label><textarea id="cat-desc" class="pure-input-1" rows="2">' + esc(desc) + '</textarea></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveCategory(' + id + ',' + sortOrder + ')">Save</button>'
  );
}

async function saveCategory(id, sortOrder) {
  var name = document.getElementById('cat-name').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var slug = document.getElementById('cat-slug').value.trim();
  var desc = document.getElementById('cat-desc').value.trim();
  var body = { name: name, slug: slug, description: desc, sort_order: sortOrder };
  var method = id > 0 ? 'PUT' : 'POST';
  var url = id > 0 ? AdminPath + 'api/categories/' + id : AdminPath + 'api/categories';
  var res = await apiFetch(url, { method: method, body: JSON.stringify(body) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast(id > 0 ? 'Category updated' : 'Category created');
  navigateTo('categories');
}

async function reorderCategory(id, newOrder) {
  var res = await apiFetch(AdminPath + 'api/categories/' + id + '/order', {
    method: 'PUT', body: JSON.stringify({ sort_order: newOrder })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  navigateTo('categories');
}

async function deleteCategory(id) {
  if (!await confirmModal('Delete this category?')) return;
  var res = await apiFetch(AdminPath + 'api/categories/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Category deleted');
  navigateTo('categories');
}
