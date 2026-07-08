var messagesPluginFilter = '';
var messagesStatusFilter = '';

async function renderMessages(container) {
  var data = await apiFetch(AdminPath + 'api/messages?site_id=' + currentSiteId);
  var messages = data.messages || [];

  var html = '<div class="view-header"><h2>Messages</h2></div>';

  // Collect unique plugin IDs
  var pluginIds = {};
  messages.forEach(function(m) {
    pluginIds[m.plugin_id] = true;
  });
  var pluginList = Object.keys(pluginIds).sort();

  html += '<div style="display:flex;gap:0.5rem;margin-bottom:1rem;align-items:center">';
  html += '<label style="font-size:0.8125rem;font-weight:600">Plugin:</label>';
  html += '<select class="pure-input-1" style="max-width:300px" onchange="messagesPluginFilter=this.value;renderMessages(document.getElementById(\'view-container\'))">';
  html += '<option value=""' + (messagesPluginFilter === '' ? ' selected' : '') + '>All plugins</option>';
  pluginList.forEach(function(pid) {
    var sel = messagesPluginFilter === pid ? ' selected' : '';
    html += '<option value="' + esc(pid) + '"' + sel + '>' + esc(pid) + '</option>';
  });
  html += '</select>';

  html += '<label style="font-size:0.8125rem;font-weight:600;margin-left:1rem">Status:</label>';
  html += '<select class="pure-input-1" style="max-width:150px" onchange="messagesStatusFilter=this.value;renderMessages(document.getElementById(\'view-container\'))">';
  html += '<option value=""' + (messagesStatusFilter === '' ? ' selected' : '') + '>All</option>';
  html += '<option value="unread"' + (messagesStatusFilter === 'unread' ? ' selected' : '') + '>Unread</option>';
  html += '<option value="read"' + (messagesStatusFilter === 'read' ? ' selected' : '') + '>Read</option>';
  html += '</select>';
  html += '</div>';

  var filtered = messages;
  if (messagesPluginFilter) filtered = filtered.filter(function(m) { return m.plugin_id === messagesPluginFilter; });
  if (messagesStatusFilter) filtered = filtered.filter(function(m) { return m.status === messagesStatusFilter; });

  if (filtered.length === 0) {
    html += '<div class="card"><div class="empty-state">No messages' + (messagesPluginFilter || messagesStatusFilter ? ' match the filter.' : ' yet.') + '</div></div>';
    container.innerHTML = html;
    return;
  }

  html += '<div class="card" style="padding:0;overflow:hidden">';
  html += '<table class="pure-table pure-table-striped" style="width:100%;font-size:0.8125rem">';
  html += '<thead><tr><th>Plugin</th><th>From</th><th>Subject</th><th>Date</th><th>Status</th><th></th></tr></thead><tbody>';

  filtered.forEach(function(m) {
    var date = new Date(m.created_at).toLocaleString();
    var statusBadge = m.status === 'unread'
      ? '<span style="color:var(--color-primary);font-weight:600">Unread</span>'
      : '<span style="color:var(--color-muted)">Read</span>';

    var rowStyle = m.status === 'unread' ? 'font-weight:600;cursor:pointer' : 'cursor:pointer';

    html += '<tr onclick="showMessage(' + m.id + ')" style="' + rowStyle + '">' +
      '<td><code style="font-size:0.75rem">' + esc(m.plugin_id) + '</code></td>' +
      '<td>' + esc(m.from_name) + '<br><span style="font-size:0.75rem;color:var(--color-muted)">' + esc(m.from_email) + '</span></td>' +
      '<td>' + esc(m.subject) + '</td>' +
      '<td style="white-space:nowrap">' + esc(date) + '</td>' +
      '<td>' + statusBadge + '</td>' +
      '<td style="white-space:nowrap;text-align:right" onclick="event.stopPropagation()">' +
      '<button class="pure-button btn-sm" onclick="event.stopPropagation();toggleMessageStatus(' + m.id + ', \'' + (m.status === 'unread' ? 'read' : 'unread') + '\')">' +
      (m.status === 'unread' ? 'Mark read' : 'Mark unread') + '</button> ' +
      '<button class="pure-button btn-sm btn-danger" onclick="event.stopPropagation();deleteMessage(' + m.id + ')">Delete</button>' +
      '</td></tr>';
  });

  html += '</tbody></table></div>';
  container.innerHTML = html;
}

async function showMessage(id) {
  var data = await apiFetch(AdminPath + 'api/messages/' + id);
  var m = data.message;
  if (!m) return;

  var html = '<div style="font-size:0.8125rem">' +
    '<div style="display:grid;grid-template-columns:auto 1fr;gap:0.25rem 0.75rem;margin-bottom:1rem">' +
    '<span style="font-weight:600;color:var(--color-muted)">Plugin:</span><span>' + esc(m.plugin_id) + '</span>' +
    '<span style="font-weight:600;color:var(--color-muted)">From:</span><span>' + esc(m.from_name) + ' (' + esc(m.from_email) + ')</span>' +
    '<span style="font-weight:600;color:var(--color-muted)">Subject:</span><span>' + esc(m.subject) + '</span>' +
    '<span style="font-weight:600;color:var(--color-muted)">Date:</span><span>' + new Date(m.created_at).toLocaleString() + '</span>' +
    (m.sender_ip ? '<span style="font-weight:600;color:var(--color-muted)">IP:</span><span>' + esc(m.sender_ip) + '</span>' : '') +
    '</div>' +
    '<div style="background:var(--color-bg);padding:0.75rem;border-radius:4px;white-space:pre-wrap;line-height:1.6;font-family:\'SF Mono\',Monaco,monospace;font-size:0.75rem">' + esc(m.body) + '</div>' +
    '</div>';

  openModal('Message: ' + esc(m.subject), html);

  if (m.status === 'unread') {
    await apiFetch(AdminPath + 'api/messages/' + id, {
      method: 'PATCH',
      body: JSON.stringify({ status: 'read' })
    });
    renderMessages(document.getElementById('view-container'));
  }
}

async function toggleMessageStatus(id, status) {
  await apiFetch(AdminPath + 'api/messages/' + id, {
    method: 'PATCH',
    body: JSON.stringify({ status: status })
  });
  renderMessages(document.getElementById('view-container'));
}

async function deleteMessage(id) {
  if (!await confirmModal('Delete this message?', 'Delete')) return;
  await apiFetch(AdminPath + 'api/messages/' + id, { method: 'DELETE' });
  renderMessages(document.getElementById('view-container'));
}
