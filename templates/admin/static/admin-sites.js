async function renderSites(container) {
  var data = await apiFetch(AdminPath + 'api/sites');
  var sites = data.sites || [];

  var html = '<div class="view-header"><h2>Sites</h2><button class="pure-button pure-button-primary btn" onclick="editSite(0,\'\',\'\')">New Site</button></div>';
  html += '<div class="card">';
  if (sites.length === 0) {
    html += '<div class="empty-state">No sites</div>';
  } else {
    html += '<table class="pure-table pure-table-horizontal"><thead><tr><th>Name</th><th>Domain</th><th>Theme</th><th></th></tr></thead><tbody>';
    sites.forEach(function(s) {
      html += '<tr>' +
        '<td><a href="#" onclick="editSite(' + s.id + ',\'' + esc(s.name) + '\',\'' + esc(s.domain || '') + '\');return false">' + esc(s.name) + '</a></td>' +
        '<td>' + esc(s.domain || '') + '</td>' +
        '<td>' + esc(s.theme || 'core') + '</td>' +
        '<td><button class="pure-button btn-sm btn-danger" onclick="event.stopPropagation();deleteSite(' + s.id + ')">Delete</button></td></tr>';
    });
    html += '</tbody></table>';
  }
  html += '</div>';
  container.innerHTML = html;
}

function editSite(id, name, domain) {
  var isEdit = id > 0;
  openModal(isEdit ? 'Edit Site' : 'New Site',
    '<input type="hidden" id="site-id" value="' + id + '">' +
    '<div class="form-group"><label>Name</label><input id="site-name" class="pure-input-1" value="' + esc(name) + '"></div>' +
    '<div class="form-group"><label>Domain</label><input id="site-domain" class="pure-input-1" value="' + esc(domain) + '"></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveSite(' + id + ')">Save</button>'
  );
}

async function saveSite(id) {
  var name = document.getElementById('site-name').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var domain = document.getElementById('site-domain').value.trim();
  var body = { name: name, domain: domain };
  var method = id > 0 ? 'PUT' : 'POST';
  var url = id > 0 ? AdminPath + 'api/sites/' + id : AdminPath + 'api/sites';
  var res = await apiFetch(url, { method: method, body: JSON.stringify(body) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast(id > 0 ? 'Site updated' : 'Site created');
  await loadSites();
  navigateTo('sites');
}

async function deleteSite(id) {
  if (!await confirmModal('Delete this site and all its content? This cannot be undone.')) return;
  var res = await apiFetch(AdminPath + 'api/sites/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Site deleted');
  await loadSites();
  navigateTo('sites');
}
