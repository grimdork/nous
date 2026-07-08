_contactCfg = {};

syncContactConfig = function() {
  var metaInput = document.getElementById('page-meta');
  if (!metaInput) return;
  var fields = _contactCfg.fields || defaultContactFields();
  var cfg = {
    layout: document.getElementById('cfg-layout').value,
    label_position: document.getElementById('cfg-label-pos').value,
    submit_text: document.getElementById('cfg-submit').value,
    success_message: document.getElementById('cfg-success').value,
    recipient_user_id: parseInt(document.getElementById('cfg-recipient').value) || 0,
    fields: fields,
  };
  metaInput.value = JSON.stringify(cfg);
}

defaultContactFields = function() {
  return [
    {key: 'name', type: 'text', label: 'Your Name', placeholder: '', required: true},
    {key: 'email', type: 'email', label: 'Your Email', placeholder: 'you@example.com', required: true},
    {key: 'subject', type: 'text', label: 'Subject', placeholder: '', required: true},
    {key: 'message', type: 'textarea', label: 'Message', placeholder: 'Write your message here...', required: true},
  ];
}

renderContactFields = function(fields) {
  _contactCfg.fields = fields;
  syncContactConfig();
  var c = document.getElementById('cfg-fields-list');
  if (!c) return;
  var h = '';
  fields.forEach(function(f, i) {
    h += '<div style="display:flex;gap:0.375rem;align-items:center;margin-bottom:0.375rem;padding:0.375rem;background:var(--color-bg);border-radius:4px">';
    h += '<input class="pure-input-1" style="max-width:80px;font-size:0.75rem" value="' + esc(f.key) + '" placeholder="Key" onchange="_contactCfg.fields[' + i + '].key=this.value;syncContactConfig()">';
    h += '<select style="font-size:0.75rem;max-width:90px" onchange="changeFieldType(' + i + ',this.value)">';
    ['text', 'email', 'tel', 'textarea', 'select'].forEach(function(t) {
      h += '<option value="' + t + '"' + (t === f.type ? ' selected' : '') + '>' + t + '</option>';
    });
    h += '</select>';
    h += '<input class="pure-input-1" style="flex:1;font-size:0.75rem" value="' + esc(f.label) + '" placeholder="Label" onchange="_contactCfg.fields[' + i + '].label=this.value;syncContactConfig()">';
    h += '<input class="pure-input-1" style="max-width:100px;font-size:0.75rem" value="' + esc(f.placeholder || '') + '" placeholder="Placeholder" onchange="_contactCfg.fields[' + i + '].placeholder=this.value;syncContactConfig()">';
    h += '<label style="font-size:0.75rem;white-space:nowrap"><input type="checkbox"' + (f.required ? ' checked' : '') + ' onchange="_contactCfg.fields[' + i + '].required=this.checked;syncContactConfig()"> Req</label>';
    h += '<button class="pure-button btn-sm" onclick="editFieldOptions(' + i + ')"' + (f.type === 'select' ? '' : ' style="display:none"') + ' id="opt-btn-' + i + '">Options</button>';
    h += '<button class="pure-button btn-sm btn-danger" onclick="removeContactField(' + i + ')">\u00d7</button>';
    h += '</div>';
  });
  c.innerHTML = h;
}

changeFieldType = function(i, t) {
  if (!_contactCfg.fields || !_contactCfg.fields[i]) return;
  _contactCfg.fields[i].type = t;
  if (t !== 'select') _contactCfg.fields[i].options = undefined;
  renderContactFields(_contactCfg.fields);
}

addContactField = function() {
  if (!_contactCfg.fields) _contactCfg.fields = defaultContactFields();
  _contactCfg.fields.push({key: 'field' + (_contactCfg.fields.length + 1), type: 'text', label: 'New Field', placeholder: '', required: false});
  renderContactFields(_contactCfg.fields);
}

removeContactField = function(i) {
  _contactCfg.fields.splice(i, 1);
  renderContactFields(_contactCfg.fields);
}

editFieldOptions = function(i) {
  var f = _contactCfg.fields[i];
  if (!f || f.type !== 'select') return;
  var cur = (f.options || []).join('\n');
  var val = prompt('Enter options, one per line:', cur);
  if (val !== null) {
    _contactCfg.fields[i].options = val.split('\n').map(function(s) { return s.trim(); }).filter(Boolean);
    renderContactFields(_contactCfg.fields);
  }
}

// Load existing config
try {
  var cfgData = document.getElementById('cfg-form-builder').dataset.config;
  if (cfgData && cfgData !== '{}') {
    var cfg = JSON.parse(cfgData);
    document.getElementById('cfg-layout').value = cfg.layout || 'stacked';
    document.getElementById('cfg-label-pos').value = cfg.label_position || 'above';
    document.getElementById('cfg-submit').value = cfg.submit_text || 'Send Message';
    document.getElementById('cfg-success').value = cfg.success_message || '';
    document.getElementById('cfg-recipient').value = cfg.recipient_user_id || 0;
    renderContactFields(cfg.fields || defaultContactFields());
  } else {
    renderContactFields(defaultContactFields());
  }
} catch(e) {
  renderContactFields(defaultContactFields());
}
