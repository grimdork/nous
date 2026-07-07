async function renderProfiles(container) {
  var data = await apiFetch(AdminPath + 'api/profiles');
  var profiles = data.profiles || [];

  var html = '<div class="view-header"><h2>Attribution Profiles</h2>';
  if (currentUser.isEditor) {
    html += '<button class="pure-button pure-button-primary btn" onclick="createProfile()">New Profile</button>';
  }
  html += '</div>';
  html += '<div class="card">';
  if (profiles.length === 0) {
    html += '<div class="empty-state">No profiles</div>';
  } else {
    html += '<table class="pure-table pure-table-horizontal"><thead><tr><th>Name</th><th>Type</th><th>Members</th><th></th></tr></thead><tbody>';
    for (var i = 0; i < profiles.length; i++) {
      var p = profiles[i];
      var membersData = await apiFetch(AdminPath + 'api/profiles/members?profile_id=' + p.id);
      var members = membersData.members || [];
      html += '<tr>' +
        '<td>' + esc(p.name) + '</td>' +
        '<td>' + esc(p.type) + '</td>' +
        '<td>' + members.length + ' member(s)</td>' +
        '<td>';
      if (currentUser.isEditor && p.type !== 'personal') {
        html += '<button class="pure-button btn-sm" onclick="editProfile(' + p.id + ')">Edit</button> ';
        html += '<button class="pure-button btn-sm" onclick="editProfileMembers(' + p.id + ')">Members</button> ';
        html += '<button class="pure-button btn-sm btn-danger" onclick="deleteProfile(' + p.id + ')">Delete</button>';
      }
      html += '</td></tr>';
    }
    html += '</tbody></table>';
  }
  html += '</div>';
  container.innerHTML = html;
}

function createProfile() {
  openModal('New Profile',
    '<div class="form-group"><label>Profile Name</label><input id="profile-name" class="pure-input-1" placeholder="e.g. Company Blog"></div>' +
    '<div class="form-group"><label>Type</label><select id="profile-type" class="pure-input-1" style="max-width:200px">' +
    '<option value="group">Group</option></select></div>' +
    '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
    '<button class="pure-button pure-button-primary" onclick="saveProfile()">Create</button>'
  );
}

async function saveProfile() {
  var name = document.getElementById('profile-name').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var type = document.getElementById('profile-type').value;
  var res = await apiFetch(AdminPath + 'api/profiles', {
    method: 'POST', body: JSON.stringify({ name: name, type: type })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Profile created');
  navigateTo('profiles');
}

function editProfile(profileId) {
  apiFetch(AdminPath + 'api/profiles/' + profileId).then(function(data) {
    var p = data.profile || {};
    openModal('Edit Profile',
      '<input type="hidden" id="edit-profile-id" value="' + p.id + '">' +
      '<div class="form-group"><label>Name</label><input id="edit-profile-name" class="pure-input-1" value="' + esc(p.name) + '"></div>' +
      '<div class="form-group"><label>Slug (username)</label><input id="edit-profile-slug" class="pure-input-1" value="' + esc(p.slug) + '"></div>' +
      '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
      '<button class="pure-button pure-button-primary" onclick="saveProfileEdit()">Save</button>'
    );
  });
}

async function saveProfileEdit() {
  var id = document.getElementById('edit-profile-id').value;
  var name = document.getElementById('edit-profile-name').value.trim();
  var slug = document.getElementById('edit-profile-slug').value.trim();
  if (!name) { showToast('Name is required'); return; }
  var res = await apiFetch(AdminPath + 'api/profiles/' + id, {
    method: 'PUT', body: JSON.stringify({ name: name, slug: slug })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Profile updated');
  navigateTo('profiles');
}

function editProfileMembers(profileId) {
  apiFetch(AdminPath + 'api/profiles/members?profile_id=' + profileId).then(function(membersData) {
    var members = membersData.members || [];
    apiFetch(AdminPath + 'api/users').then(function(usersData) {
      var allUsers = usersData.users || [];
      var html = allUsers.map(function(u) {
        var checked = members.some(function(m) { return m.user_id === u.id; }) ? ' checked' : '';
        return '<label class="checkbox-label" style="margin-bottom:0.25rem;display:block">' +
          '<input type="checkbox" class="profile-member-cb" value="' + u.id + '"' + checked + '> ' +
          esc(u.display_name || u.email) + '</label>';
      }).join('');
      html += '<button class="pure-button" onclick="closeModal()">Cancel</button> ' +
        '<button class="pure-button pure-button-primary" onclick="saveProfileMembers(' + profileId + ')">Save</button>';
      openModal('Edit Members', html);
    });
  });
}

async function saveProfileMembers(profileId) {
  var checks = document.querySelectorAll('.profile-member-cb:checked');
  var userIds = [];
  checks.forEach(function(cb) { userIds.push(parseInt(cb.value)); });
  var res = await apiFetch(AdminPath + 'api/profiles/members?profile_id=' + profileId, {
    method: 'PUT', body: JSON.stringify({ user_ids: userIds })
  });
  if (res.error) { showToast('Error: ' + res.error); return; }
  closeModal();
  showToast('Members updated');
  navigateTo('profiles');
}

async function deleteProfile(id) {
  if (!await confirmModal('Delete this profile? This cannot be undone.')) return;
  var res = await apiFetch(AdminPath + 'api/profiles/' + id, { method: 'DELETE' });
  if (res.error) { showToast('Error: ' + res.error); return; }
  showToast('Profile deleted');
  navigateTo('profiles');
}
