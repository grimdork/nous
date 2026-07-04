var currentNavbarId = 0;

async function renderNavbars(container) {
  var data = await apiFetch(AdminPath + 'api/navbars');
  var navbars = data.navbars || [];

  if (navbars.length === 0) {
    var res = await apiFetch(AdminPath + 'api/navbars', {
      method: 'POST',
      body: JSON.stringify({ name: 'Main Menu', page_type_filter: '' })
    });
    if (res.error) {
      container.innerHTML = '<div class="view-header"><h2>Navigation</h2></div><div class="card"><div class="empty-state">Error creating menu</div></div>';
      return;
    }
    navbars = [res.navbar];
  }

  var nav = navbars[0];
  currentNavbarId = nav.id;

  var html = '<div class="view-header"><h2>Navigation</h2>' +
    '<button class="pure-button btn-sm" onclick="editNavbar(' + nav.id + ',\'' + esc(nav.name) + '\',\'' + esc(nav.page_type_filter || '') + '\')">Edit Menu</button></div>';

  var itemsData = await apiFetch(AdminPath + 'api/navbar-items?navbar_id=' + nav.id);
  var items = itemsData.items || [];

  html += '<div class="card">';
  if (items.length === 0) {
    html += '<div class="empty-state">No menu items yet</div>';
  } else {
    html += '<table class="pure-table pure-table-horizontal"><thead><tr><th>Label</th><th>URL</th><th>Sort</th><th></th></tr></thead><tbody>';
    items.forEach(function(item) {
      html += '<tr>' +
        '<td><a href="#" onclick="editNavbarItem(' + item.id + ');return false">' + esc(item.label) + '</a></td>' +
        '<td style="font-family:monospace;font-size:0.8125rem">' + esc(item.url || '/') + '</td>' +
        '<td>' + (item.sort_order || 0) + '</td>' +
        '<td><button class="pure-button btn-sm btn-danger" onclick="deleteNavbarItem(' + item.id + ')">Delete</button></td></tr>';
    });
    html += '</tbody></table>';
  }
  html += '<div style="margin-top:1rem"><button class="pure-button pure-button-primary btn" onclick="createNavbarItem(' + nav.id + ')">Add Item</button></div>';
  html += '</div>';

  container.innerHTML = html;
}

function editNavbar(id, name, filterVal) {
  openModal('Edit Menu',
    '<input type="hidden" id="navbar-id" value="' + id + '">' +
    '<div class="form-group"><label>Name</label><input id="navbar-name" class="pure-input-1" value="' + esc(name) + '"></div>' +
    '<div class="form-group"><label>Show on page types</label><br>' + navbarTypeCheckboxes(filterVal) + '</div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveNavbar(' + id + ')">Save</button>'
  );
}

async function saveNavbar(id) {
  var name = document.getElementById('navbar-name').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var filterVal = navbarTypeFilterValue();
  var body = { name: name, page_type_filter: filterVal };
  var res = await apiFetch(AdminPath + 'api/navbars/' + id, { method: 'PUT', body: JSON.stringify(body) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Menu updated');
  settingsSubView = 'navbars';
  navigateTo('settings');
}

async function createNavbarItem(navbarId) {
  openModal('New Menu Item',
    '<div class="form-group"><label>Label</label><input id="nitem-label" class="pure-input-1" placeholder="e.g. Home"></div>' +
    '<div class="form-group"><label>URL</label><input id="nitem-url" class="pure-input-1" placeholder="/"></div>' +
    '<div class="form-group"><label>Sort Order</label><input id="nitem-sort" class="pure-input-1" type="number" value="0"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveNavbarItem(0,' + navbarId + ')">Create</button>'
  );
}

async function editNavbarItem(id) {
  var data = await apiFetch(AdminPath + 'api/navbar-items/' + id);
  var item = data.item || {};
  openModal('Edit Menu Item',
    '<input type="hidden" id="nitem-id" value="' + id + '">' +
    '<div class="form-group"><label>Label</label><input id="nitem-label" class="pure-input-1" value="' + esc(item.label || '') + '"></div>' +
    '<div class="form-group"><label>URL</label><input id="nitem-url" class="pure-input-1" value="' + esc(item.url || '/') + '"></div>' +
    '<div class="form-group"><label>Sort Order</label><input id="nitem-sort" class="pure-input-1" type="number" value="' + (item.sort_order || 0) + '"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveNavbarItem(' + id + ',' + (item.navbar_id || currentNavbarId) + ')">Save</button>'
  );
}

async function saveNavbarItem(id, navbarId) {
  var label = document.getElementById('nitem-label').value.trim();
  if (!label) { showToast('Label is required'); return; }
  var url = document.getElementById('nitem-url').value.trim() || '/';
  var sort = parseInt(document.getElementById('nitem-sort').value) || 0;
  var body = { navbar_id: navbarId, label: label, url: url, sort_order: sort };
  var method = id > 0 ? 'PUT' : 'POST';
  var apiUrl = id > 0 ? AdminPath + 'api/navbar-items/' + id : AdminPath + 'api/navbar-items';
  var res = await apiFetch(apiUrl, { method: method, body: JSON.stringify(body) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast(id > 0 ? 'Item updated' : 'Item created');
  settingsSubView = 'navbars';
  navigateTo('settings');
}

async function deleteNavbarItem(id) {
  if (!await confirmModal('Delete this menu item?')) return;
  var res = await apiFetch(AdminPath + 'api/navbar-items/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Item deleted');
  settingsSubView = 'navbars';
  navigateTo('settings');
}

function navbarTypeCheckboxes(selected) {
  var types = ['page', 'post', 'gallery', 'download', 'popup', 'blog'];
  var selArr = selected ? selected.split(',').map(function(s) { return s.trim(); }) : [];
  return types.map(function(t) {
    var checked = selArr.indexOf(t) !== -1 ? ' checked' : '';
    return '<label><input type="checkbox" class="navbar-type-filter" value="' + t + '"' + checked + '> ' + t + '</label> ';
  }).join('');
}

function navbarTypeFilterValue() {
  var checks = document.querySelectorAll('.navbar-type-filter:checked');
  var vals = [];
  checks.forEach(function(cb) { vals.push(cb.value); });
  return vals.join(',');
}
