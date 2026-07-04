async function renderUsers(container) {
  var data = await apiFetch(AdminPath + 'api/users');
  var users = data.users || [];

  var html = '<div class="view-header"><h2>Users</h2><button class="pure-button pure-button-primary btn" onclick="editUser(0)">New User</button></div>';
  html += '<div class="card">';
  if (users.length === 0) {
    html += '<div class="empty-state">No users</div>';
  } else {
    html += '<table class="pure-table pure-table-horizontal"><thead><tr><th>Name</th><th>Email</th><th>Role</th><th></th></tr></thead><tbody>';
    users.forEach(function(u) {
      html += '<tr>' +
        '<td><a href="#" onclick="editUser(' + u.id + ');return false">' + esc(u.display_name || u.email) + '</a></td>' +
        '<td>' + esc(u.email) + '</td>' +
        '<td>' + esc(u.role || 'author') + '</td>' +
        '<td>' + (u.id === currentUser.id ? '' : '<button class="pure-button btn-sm btn-danger" onclick="event.stopPropagation();deleteUser(' + u.id + ')">Delete</button>') + '</td></tr>';
    });
    html += '</tbody></table>';
  }
  html += '</div>';
  container.innerHTML = html;
}

function editUser(id) {
  openModal('New User',
    '<input type="hidden" id="user-id" value="' + id + '">' +
    '<div class="form-group"><label>Display Name</label><input id="user-display-name" class="pure-input-1"></div>' +
    '<div class="form-group"><label>Email</label><input id="user-email" class="pure-input-1" type="email"></div>' +
    '<div class="form-group"><label>Password</label><input id="user-password" class="pure-input-1" type="password"></div>' +
    '<div class="form-group"><label>Role</label><select id="user-role" class="pure-input-1" style="max-width:200px">' +
    '<option value="author">Author</option><option value="admin">Admin</option></select></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveUser(' + id + ')">Save</button>'
  );
}

async function saveUser(id) {
  var email = document.getElementById('user-email').value.trim();
  if (!email) { showToast('Email is required'); return; }
  var body = {
    display_name: document.getElementById('user-display-name').value.trim(),
    email: email,
    password: document.getElementById('user-password').value,
    role: document.getElementById('user-role').value,
  };
  var method = id > 0 ? 'PUT' : 'POST';
  var url = id > 0 ? AdminPath + 'api/users/' + id : AdminPath + 'api/users';
  var res = await apiFetch(url, { method: method, body: JSON.stringify(body) });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast(id > 0 ? 'User updated' : 'User created');
  navigateTo('users');
}

async function deleteUser(id) {
  if (!await confirmModal('Delete this user? This cannot be undone.')) return;
  var res = await apiFetch(AdminPath + 'api/users/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('User deleted');
  navigateTo('users');
}
