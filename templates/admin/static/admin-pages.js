function ensurePluginBlotRegistered() {
  if (typeof Quill === 'undefined' || window.__pluginBlotRegistered) return;
  window.__pluginBlotRegistered = true;
  var Embed = Quill.import('blots/embed');
  if (!Embed) return;
  var Parchment = Quill.import('parchment');
  function PluginOutput(domNode) { Embed.call(this, domNode); }
  PluginOutput.prototype = Object.create(Embed.prototype);
  PluginOutput.blotName = 'plugin-output';
  PluginOutput.tagName = 'FIGURE';
  PluginOutput.className = 'ql-plugin-output';
  PluginOutput.scope = Embed.scope || 1;
  PluginOutput.create = function(value) {
    var node = document.createElement('figure');
    node.className = 'ql-plugin-output';
    node.setAttribute('contenteditable', 'false');
    node.innerHTML = value;
    return node;
  };
  PluginOutput.value = function(node) { return node.innerHTML; };
  Parchment.register(PluginOutput);
  Quill.register('blots/plugin-output', PluginOutput, true);
}

async function renderDashboard(container) {
  var [pagesData, mediaData, catsData, tagsData, navsData, usersData] = await Promise.all([
    apiFetch(AdminPath + 'api/pages'),
    apiFetch(AdminPath + 'api/media'),
    apiFetch(AdminPath + 'api/categories'),
    apiFetch(AdminPath + 'api/tags'),
    apiFetch(AdminPath + 'api/navbars'),
    apiFetch(AdminPath + 'api/users'),
  ]);
  var pages = pagesData.pages || [];
  var media = mediaData.media || [];
  var cats = catsData.categories || [];
  var tags = tagsData.tags || [];
  var navs = navsData.navbars || [];
  var users = usersData.users || [];

  var pageTypes = {};
  pages.forEach(function(p) {
    var t = p.type || 'page';
    pageTypes[t] = (pageTypes[t] || 0) + 1;
  });

  var stats = {
    pages: pageTypes.page || 0,
    posts: pageTypes.post || 0,
    blog: pageTypes.blog || 0,
    galleries: pageTypes.gallery || 0,
    downloads: pageTypes.download || 0,
    popups: pageTypes.popup || 0,
    media: media.length,
    categories: cats.length,
    tags: tags.length,
    navbars: navs.length,
    users: users.length,
  };

  var html = '<div class="view-header"><h2>Dashboard</h2></div>';

  var statItems = [
    { key: 'pages', label: 'Pages', icon: '📄' },
    { key: 'posts', label: 'Posts', icon: '📝' },
    { key: 'blog', label: 'Blog', icon: '📰' },
    { key: 'galleries', label: 'Galleries', icon: '🖼️' },
    { key: 'downloads', label: 'Downloads', icon: '📥' },
    { key: 'popups', label: 'Popups', icon: '🪟' },
    { key: 'media', label: 'Media', icon: '📁' },
    { key: 'categories', label: 'Categories', icon: '🏷️' },
    { key: 'tags', label: 'Tags', icon: '🔖' },
    { key: 'navbars', label: 'Navbars', icon: '🧭' },
    { key: 'users', label: 'Users', icon: '👤' },
  ];
  html += '<div class="card" style="display:flex;gap:0.75rem;flex-wrap:wrap;padding:0.75rem 1rem">';
  statItems.forEach(function(s) {
    var count = stats[s.key] || 0;
    html += '<div style="text-align:center;min-width:64px;padding:0.25rem 0.5rem">' +
      '<div style="font-size:0.75rem;color:var(--color-muted);white-space:nowrap">' + s.icon + ' ' + s.label + '</div>' +
      '<div style="font-size:1.25rem;font-weight:700;color:var(--color-primary)">' + count + '</div></div>';
  });
  html += '</div>';

  if (pages.length === 0) {
    html += '<div class="card"><div class="empty-state">No pages yet. <a href="#" onclick="navigateTo(\'pages\');return false">Create your first page.</a></div></div>';
    container.innerHTML = html;
    return;
  }
  html +=
    '<div class="card"><button class="pure-button pure-button-primary" onclick="publishAll()">Publish All</button></div>' +
    '<div class="card"><h3>Recent Pages</h3>' +
    tableFromPages(pages) + '</div>';

  container.innerHTML = html;
}

async function publishAll() {
  var res = await apiFetch(AdminPath + 'api/publish', { method: 'POST' });
  if (res.error) { console.error('publishAll error:', res.error); showToast('Error: ' + res.error); return; }
  showToast('Published all');
}

function tableFromPages(pages) {
  if (!pages || pages.length === 0) return '<div class="empty-state">No pages</div>';
  var html = '<table class="pure-table pure-table-horizontal"><thead><tr><th>Title</th><th>Type</th><th>Status</th><th>Updated</th><th></th></tr></thead><tbody>';
  pages.forEach(function(p) {
    var pub = p.status === 'published';
    var status = pub ? '<span class="badge badge-published">Published</span>' : '<span class="badge badge-draft">Draft</span>';
    html += '<tr>' +
      '<td><a href="#" onclick="editPage(' + p.id + ');return false">' + esc(p.title || 'Untitled') + '</a></td>' +
      '<td>' + esc(p.type || 'page') + '</td>' +
      '<td>' + status + '</td>' +
      '<td>' + (p.updated_at || '').substring(0, 10) + '</td>' +
      '<td><button class="pure-button btn-sm" onclick="event.stopPropagation();togglePublish(' + p.id + ',' + (pub ? 1 : 0) + ')">' + (pub ? 'Unpublish' : 'Publish') + '</button></td></tr>';
  });
  html += '</tbody></table>';
  return html;
}

async function togglePublish(id, currentStatus) {
  var status = currentStatus === 1 ? 'draft' : 'published';
  var res = await apiFetch(AdminPath + 'api/pages/' + id, { method: 'PATCH', body: JSON.stringify({ status: status }) });
  if (res.error) { console.error('togglePublish error:', res.error); showToast('Error: ' + res.error); return; }
  showToast(status === 'published' ? 'Published' : 'Unpublished');
  navigateTo('pages');
}

async function renderPages(container) {
  var data = await apiFetch(AdminPath + 'api/pages');
  var pages = data.pages || [];

  var nonPosts = pages.filter(function(p) { return (p.type || 'page') !== 'post'; });

  container.innerHTML = '<div class="view-header"><h2>Pages</h2><button class="pure-button pure-button-primary btn" onclick="editPage(0)">New Page</button></div>' +
    '<div id="pages-sub-container"></div>';
  document.getElementById('pages-sub-container').innerHTML = tableFromPages(nonPosts);
}

async function renderPosts(container) {
  var data = await apiFetch(AdminPath + 'api/pages');
  var pages = data.pages || [];

  var posts = pages.filter(function(p) { return p.type === 'post'; });

  var html = '<div class="view-header"><h2>Posts</h2><button class="pure-button pure-button-primary btn" onclick="newPost()">New Post</button></div>';

  if (posts.length === 0) {
    html += '<div class="card"><div class="empty-state">No posts yet. <a href="#" onclick="newPost();return false">Create your first post.</a></div></div>';
    container.innerHTML = html;
    return;
  }

  html += '<div class="card"><table class="pure-table pure-table-horizontal"><thead><tr><th>Title</th><th>Category</th><th>Status</th><th>Updated</th><th></th></tr></thead><tbody>';
  posts.forEach(function(p) {
    var pub = p.status === 'published';
    var status = pub ? '<span class="badge badge-published">Published</span>' : '<span class="badge badge-draft">Draft</span>';
    html += '<tr>' +
      '<td><a href="#" onclick="editPost(' + p.id + ');return false">' + esc(p.title || 'Untitled') + '</a></td>' +
      '<td>' + esc(p.type || 'page') + '</td>' +
      '<td>' + status + '</td>' +
      '<td>' + (p.updated_at || '').substring(0, 10) + '</td>' +
      '<td><button class="pure-button btn-sm" onclick="event.stopPropagation();togglePublish(' + p.id + ',' + (pub ? 1 : 0) + ')">' + (pub ? 'Unpublish' : 'Publish') + '</button></td></tr>';
  });
  html += '</tbody></table></div>';

  container.innerHTML = html;
}

async function editPage(id) {
  var page = {};
  if (id > 0) {
    var data = await apiFetch(AdminPath + 'api/pages/' + id);
    page = data.page || {};
    page._category_ids = (data.categories || []).map(function(c) { return c.id; });
    page._tag_ids = (data.tags || []).map(function(t) { return t.id; });
    page._attachments = data.attachments || [];
    currentEditPage = page;
  } else {
    currentEditPage = null;
    page.type = 'page';
    page._attachments = [];
  }
  showPageForm(id, page);
}

function showPageForm(id, page) {
  page = page || {};
  var isEdit = id > 0;

  var initialType = 'page';
  if (page.type === 'gallery') initialType = 'gallery';
  else if (page.type === 'blog' || page.sidebar_mode === 'blog') initialType = 'blog';

  var title = isEdit ? 'Edit Page: ' + esc(page.title || '') : 'New Page';

  var typeCards = [
    { type: 'page', label: 'Generic Page', icon: '📄' },
    { type: 'blog', label: 'Blog Index', icon: '📰' },
    { type: 'gallery', label: 'Gallery', icon: '🖼️' },
  ];

  var html = '<input type="hidden" id="page-id" value="' + id + '">';
  html += '<input type="hidden" id="page-meta" value="' + esc(page.meta || '{}') + '">';

  html += '<div style="display:flex;gap:0.5rem;margin-bottom:1rem">';
  typeCards.forEach(function(tc) {
    var active = tc.type === initialType;
    html += '<div class="type-card" data-type="' + tc.type + '" onclick="selectPageType(\'' + tc.type + '\')"' +
      (active ? ' style="border-color:var(--color-primary);background:var(--color-primary);color:#fff"' : '') + '>' +
      '<div style="font-size:1.5rem;margin-bottom:0.25rem">' + tc.icon + '</div>' +
      '<div style="font-size:0.8125rem;font-weight:600">' + tc.label + '</div></div>';
  });
  html += '</div>';

  html += '<input type="hidden" id="page-selected-type" value="' + initialType + '">';

  html += '<div class="form-group"><label>Title</label><input id="page-title" class="pure-input-1" value="' + esc(page.title || '') + '"></div>' +
    '<div class="form-group"><label>Slug</label><input id="page-slug" class="pure-input-1" value="' + esc(page.slug || '') + '"></div>';

	html += '<div class="form-group-inline"><label class="checkbox-label">' +
	  '<input type="checkbox" id="page-show-navbar"' + (page.show_navbar !== false ? ' checked' : '') + '> Show navbar</label></div>';
	
	html += '<div class="form-group-inline"><label class="checkbox-label">' +
	  '<input type="checkbox" id="page-is-home"' + (page.is_home ? ' checked' : '') + '> Front Page</label></div>';

	html += '<div class="form-group-inline"><label class="checkbox-label">' +
	  '<input type="checkbox" id="page-comments-enabled"' + (page.comments_enabled ? ' checked' : '') + '> Enable Comments</label></div>';


  var sidebarMode = page.sidebar_mode || (initialType === 'blog' ? 'blog' : 'categories');
  html += '<div style="margin-bottom:1rem"><label style="display:block;font-weight:600;font-size:0.8125rem;margin-bottom:0.25rem">Sidebar</label><div>';
  var sidebarOptions = [
    { value: 'none', label: 'None' },
    { value: 'categories', label: 'Categories' },
    { value: 'blog', label: 'Blog' },
    { value: 'attachments', label: 'Attachments' },
  ];
  sidebarOptions.forEach(function(so) {
    var checked = sidebarMode === so.value ? ' checked' : '';
    html += '<label style="display:inline-block;margin-right:1.5rem;white-space:nowrap"><input type="radio" name="sidebar-mode" value="' + so.value + '"' + checked + '> ' + so.label + '</label>';
  });
  html += '</div></div>';

  html += '<div class="form-group"><label>Category</label><select id="page-category" class="pure-input-1" style="max-width:300px">' +
    '<option value="">Loading...</option></select></div>';

  // Editor area (shared, label changes per type)
  var editorLabel = initialType === 'blog' ? 'Blurb' : 'Content';
  var editorHidden = initialType === 'gallery' ? ' style="display:none"' : '';
  html += '<div id="editor-section"' + editorHidden + '>' +
    '<div class="form-group"><label id="editor-label">' + editorLabel + '</label>' +
    '<div id="editor-container" style="min-height:300px;border:1px solid #ddd;border-radius:4px"></div></div></div>';

  var sidebarPos = page.sidebar_pos || 'right';
  var blogStyle = page.blog_style || 'index';
  var postsPerPage = page.posts_per_page || 5;
  html += '<div id="section-blog" class="page-type-section"' + (initialType !== 'blog' ? ' style="display:none"' : '') + '>' +
    '<div style="margin-bottom:1rem"><label style="display:block;font-weight:600;font-size:0.8125rem;margin-bottom:0.25rem">Sidebar position</label><div>' +
    '<label style="display:inline-block;margin-right:1.5rem;white-space:nowrap"><input type="radio" name="sidebar-pos" value="left"' + (sidebarPos === 'left' ? ' checked' : '') + '> Left</label>' +
    '<label style="display:inline-block;margin-right:1.5rem;white-space:nowrap"><input type="radio" name="sidebar-pos" value="right"' + (sidebarPos === 'right' ? ' checked' : '') + '> Right</label></div></div>' +
    '<div class="form-group"><label>Style</label><select id="page-blog-style" class="pure-input-1" style="max-width:300px">' +
    '<option value="index"' + (blogStyle === 'index' ? ' selected' : '') + '>Index (flat list)</option>' +
    '<option value="calendar"' + (blogStyle === 'calendar' ? ' selected' : '') + '>Calendar (grouped by month)</option>' +
    '</select></div>' +
    '<div class="form-group"><label>Posts per page (3–10)</label>' +
    '<input type="number" id="page-posts-per-page" class="pure-input-1" style="max-width:100px" min="3" max="10" value="' + postsPerPage + '"></div></div>';

  html += '<div id="section-gallery" class="page-type-section"' + (initialType !== 'gallery' ? ' style="display:none"' : '') + '>' +
    '<div class="form-group"><label>Collection</label><select id="page-gallery-id" class="pure-input-1" style="max-width:300px">' +
    '<option value="">Loading...</option></select></div>' +
    '<div class="form-group"><label>Layout</label><select id="page-layout" class="pure-input-1" style="max-width:200px">' +
    '<option value="grid"' + (page.gallery_type === 'grid' ? ' selected' : '') + '>Grid</option>' +
    '<option value="masonry"' + (page.gallery_type === 'masonry' ? ' selected' : '') + '>Masonry</option>' +
    '<option value="slideshow"' + (page.gallery_type === 'slideshow' ? ' selected' : '') + '>Slideshow</option>' +
    '</select></div></div>' +
    '<div id="section-attachments" class="page-type-section"' + (initialType === 'gallery' ? ' style="display:none"' : '') + '>' +
    '<div style="margin-top:1rem;border-top:1px solid var(--color-border);padding-top:1rem">' +
    '<h4 style="margin:0 0 0.5rem">File Attachments</h4>' +
    '<div class="form-group"><label>Sidebar title</label>' +
    '<input id="page-attachments-title" class="pure-input-1" style="max-width:300px" value="' + esc(page.attachments_title || 'Downloads') + '"></div>' +
    '<input type="hidden" id="page-attachments-data" value="' + esc(JSON.stringify(page._attachments || [])) + '">' +
    '<div id="page-attachments-list"></div>' +
    '<button class="pure-button btn-sm" onclick="addPageAttachment()" style="margin-top:0.5rem">+ Add Attachment</button></div></div>';

  html += '<div id="plugin-editor-extra" style="margin-top:1rem;border-top:1px solid var(--color-border);padding-top:1rem;display:none"></div>';

  html += '<div style="display:flex;gap:0.5rem">' +
    '<button class="pure-button" onclick="savePageFromWizard(' + id + ', false)">Save Draft</button>' +
    '<button class="pure-button pure-button-primary" onclick="savePageFromWizard(' + id + ', true)">Save &amp; Publish</button>' +
    '<button class="pure-button" onclick="closeModal();navigateTo(\'pages\')">Cancel</button>';
  if (isEdit) {
    html += '<button class="pure-button btn-danger" onclick="deletePage(' + id + ')">Delete</button>';
  }
  html += '</div>';

  openModal(title, html);

  if (typeof Quill !== 'undefined' && initialType !== 'gallery') {
    window.currentQuillEditor = new Quill('#editor-container', {
      theme: 'snow',
      modules: {
        toolbar: [
          [{ header: [1, 2, 3, false] }],
          ['bold', 'italic', 'underline', 'strike'],
          [{ list: 'ordered' }, { list: 'bullet' }],
          ['link', 'image', 'blockquote', 'code-block'],
          ['clean'],
        ],
      },
    });
    ensurePluginBlotRegistered();
    if (page.content) window.currentQuillEditor.root.innerHTML = page.content;
    loadPluginEditorButtons();
  }

  loadPluginPageTypes(page.type);
  loadPluginEditorExtra();

  apiFetch(AdminPath + 'api/categories').then(function(catsData) {
    var cats = catsData.categories || [];
    var sel = document.getElementById('page-category');
    if (!sel) return;
    var opts = '<option value="">None</option>';
    cats.forEach(function(c) {
      var seld = page._category_ids && page._category_ids.indexOf(c.id) !== -1 ? ' selected' : '';
      opts += '<option value="' + c.id + '"' + seld + '>' + esc(c.name) + '</option>';
    });
    sel.innerHTML = opts;
  });

  apiFetch(AdminPath + 'api/galleries').then(function(data) {
    var galleries = data.galleries || [];
    var sel = document.getElementById('page-gallery-id');
    if (!sel) return;
    if (galleries.length === 0) {
      sel.innerHTML = '<option value="">No collections yet — create one in Media</option>';
    } else {
      var opts = '<option value="">— Select a collection —</option>';
      galleries.forEach(function(g) {
        opts += '<option value="' + g.id + '"' + (page.gallery_id === g.id ? ' selected' : '') + '>' + esc(g.title) + '</option>';
      });
      sel.innerHTML = opts;
    }
  });

  renderAttachmentsList();
}

function selectPageType(type) {
  var el = document.getElementById('page-selected-type');
  if (el) el.value = type;

  var cards = document.querySelectorAll('.type-card');
  for (var i = 0; i < cards.length; i++) {
    var isActive = cards[i].dataset.type === type;
    cards[i].style.borderColor = isActive ? 'var(--color-primary)' : '';
    cards[i].style.background = isActive ? 'var(--color-primary)' : '';
    cards[i].style.color = isActive ? '#fff' : '';
  }

  var sections = document.querySelectorAll('.page-type-section');
  for (var j = 0; j < sections.length; j++) {
    sections[j].style.display = 'none';
  }

  var blogSection = document.getElementById('section-blog');
  var gallerySection = document.getElementById('section-gallery');
  var editorSection = document.getElementById('editor-section');
  var label = document.getElementById('editor-label');

  if (type === 'blog') {
    if (blogSection) blogSection.style.display = 'block';
    if (editorSection) editorSection.style.display = '';
    if (label) label.textContent = 'Blurb';
  } else if (type === 'gallery') {
    if (gallerySection) gallerySection.style.display = 'block';
    if (editorSection) editorSection.style.display = 'none';
  } else if (type.indexOf('plugin:') === 0) {
    if (editorSection) editorSection.style.display = '';
    if (label) label.textContent = 'Content';
    loadPluginEditorExtra();
  } else {
    if (editorSection) editorSection.style.display = '';
    if (label) label.textContent = 'Content';
    hidePluginEditorExtra();
  }

  // Init Quill if not yet done and editor is visible
  if (!window.currentQuillEditor && type !== 'gallery' && typeof Quill !== 'undefined') {
    window.currentQuillEditor = new Quill('#editor-container', {
      theme: 'snow',
      modules: {
        toolbar: [
          [{ header: [1, 2, 3, false] }],
          ['bold', 'italic', 'underline', 'strike'],
          [{ list: 'ordered' }, { list: 'bullet' }],
          ['link', 'image', 'blockquote', 'code-block'],
          ['clean'],
        ],
      },
    });
    ensurePluginBlotRegistered();
  }
}

async function savePageFromWizard(id, publish) {
  var title = document.getElementById('page-title').value;
  if (!title) { showToast('Title is required'); return; }
  var slug = document.getElementById('page-slug').value || slugify(title);

  var typeEl = document.getElementById('page-selected-type');
  var type = typeEl ? typeEl.value : 'page';

  var category = document.getElementById('page-category');
  var categoryIds = category && category.value ? [parseInt(category.value)] : [];
  var layout = document.getElementById('page-layout');
  var layoutVal = layout ? layout.value : '';
  var galleryId = document.getElementById('page-gallery-id');
  var galleryIdVal = galleryId ? parseInt(galleryId.value) || null : null;

  var navbarCheck = document.getElementById('page-show-navbar');
  var showNavbar = navbarCheck ? navbarCheck.checked : true;

  var body = {
    title: title,
    slug: slug,
    type: type,
    category_ids: categoryIds,
    status: publish ? 'published' : 'draft',
    show_navbar: showNavbar,
  };

  if (window.currentQuillEditor) {
    body.content = window.currentQuillEditor.root.innerHTML;
  }

  if (layoutVal) body.gallery_type = layoutVal;
  if (galleryIdVal) body.gallery_id = galleryIdVal;

	var isHomeCheck = document.getElementById('page-is-home');
	if (isHomeCheck) body.is_home = isHomeCheck.checked;

	var commentsCheck = document.getElementById('page-comments-enabled');
	if (commentsCheck) body.comments_enabled = commentsCheck.checked;
	
	var sidebarRadios = document.getElementsByName('sidebar-mode');

  for (var i = 0; i < sidebarRadios.length; i++) {
    if (sidebarRadios[i].checked) { body.sidebar_mode = sidebarRadios[i].value; break; }
  }

  if (type === 'blog') {
    var posRadios = document.getElementsByName('sidebar-pos');
    for (var j = 0; j < posRadios.length; j++) {
      if (posRadios[j].checked) { body.sidebar_pos = posRadios[j].value; break; }
    }
    body.blog_style = document.getElementById('page-blog-style').value;
    var ppp = document.getElementById('page-posts-per-page');
    if (ppp) {
      var val = parseInt(ppp.value);
      if (val >= 3 && val <= 10) body.posts_per_page = val;
    }
  }

  var attTitleEl = document.getElementById('page-attachments-title');
  if (attTitleEl) body.attachments_title = attTitleEl.value;

  var metaEl = document.getElementById('page-meta');
  if (metaEl && metaEl.value && metaEl.value !== '{}') body.meta = metaEl.value;

  var method = id > 0 ? 'PUT' : 'POST';
  var url = id > 0 ? AdminPath + 'api/pages/' + id : AdminPath + 'api/pages';
  var res = await apiFetch(url, { method: method, body: JSON.stringify(body) });
  if (res.error) { console.error('API error:', res.error); showToast('Error: ' + res.error); return; }

  var pageId = id > 0 ? id : (res.page ? res.page.id : 0);
  if (pageId > 0) {
    var atts = getAttachmentsData();
    if (atts.length > 0) {
      await apiFetch(AdminPath + 'api/page-attachments?page_id=' + pageId, {
        method: 'PUT', body: JSON.stringify({ attachments: atts })
      });
    }
  }

  window.currentQuillEditor = null;
  closeModal();
  showToast(publish ? 'Page published' : 'Draft saved');
  navigateTo('pages');
}

async function deletePage(id) {
  if (!await confirmModal('Delete this page? This cannot be undone.')) return;
  var res = await apiFetch(AdminPath + 'api/pages/' + id, { method: 'DELETE' });
  if (res.error) { console.error('API error:', res.error); showToast('Error: ' + res.error); return; }
  window.currentQuillEditor = null;
  closeModal();
  showToast('Page deleted');
  navigateTo('pages');
}

async function newPost() {
  showPostForm(0, {});
}

async function editPost(id) {
  var data = await apiFetch(AdminPath + 'api/pages/' + id);
  var page = data.page || {};
  page._category_ids = (data.categories || []).map(function(c) { return c.id; });
  page._tag_ids = (data.tags || []).map(function(t) { return t.id; });
  currentEditPage = page;
  showPostForm(id, page);
}

function showPostForm(id, page) {
  page = page || {};
  var isEdit = id > 0;
  var title = isEdit ? 'Edit Post: ' + esc(page.title || '') : 'New Post';

  var extraFields = '';

  if (currentUser.isEditor) {
    extraFields += '<div class="form-group"><label>Author</label><select id="page-author" class="pure-input-1" style="max-width:300px"><option value="">Loading...</option></select></div>';
    apiFetch(AdminPath + 'api/users').then(function(usersData) {
      var users = usersData.users || [];
      var sel = document.getElementById('page-author');
      if (!sel) return;
      sel.innerHTML = '<option value="' + (page.author_id || currentUser.id) + '">Current</option>';
      users.forEach(function(u) {
        var seld = u.id === page.author_id ? ' selected' : '';
        sel.innerHTML += '<option value="' + u.id + '"' + seld + '>' + esc(u.display_name || u.email) + '</option>';
      });
    });
  }

  extraFields += '<div class="form-group"><label>Attribution Profile</label><select id="page-profile" class="pure-input-1" style="max-width:300px"><option value="">Site default</option></select></div>';
  var profileUrl = currentUser.isEditor ? AdminPath + 'api/profiles' : AdminPath + 'api/profiles';
  apiFetch(profileUrl).then(function(profData) {
    var profiles = profData.profiles || [];
    var sel = document.getElementById('page-profile');
    if (!sel) return;
    profiles.forEach(function(p) {
      var seld = page.attribution_profile_id == p.id ? ' selected' : '';
      sel.innerHTML += '<option value="' + p.id + '"' + seld + '>' + esc(p.name) + ' (' + esc(p.type) + ')' + '</option>';
    });
  });

  var html = '<input type="hidden" id="page-id" value="' + id + '">' +
    '<input type="hidden" id="page-type" value="post">' +
    '<div class="form-group"><label>Title</label><input id="page-title" class="pure-input-1" value="' + esc(page.title || '') + '"></div>' +
    '<div class="form-group"><label>Slug</label><input id="page-slug" class="pure-input-1" value="' + esc(page.slug || '') + '"></div>' +
    '<div class="form-group"><label>Content</label>' +
    '<div id="editor-container" style="min-height:300px;border:1px solid #ddd;border-radius:4px"></div></div>' +
    '<div class="form-group"><label>Category</label><select id="page-category" class="pure-input-1" style="max-width:300px"><option value="">Loading...</option></select></div>' +
    '<div class="form-group"><label>Tags</label><div id="page-tags-container">Loading...</div></div>' +
    extraFields +
    '<div style="display:flex;gap:0.5rem">' +
    '<button class="pure-button" onclick="savePost(' + id + ', false)">Save Draft</button>';
  if (currentUser.canPublish) {
    html += '<button class="pure-button pure-button-primary" onclick="savePost(' + id + ', true)">Save &amp; Publish</button>';
  }
  html += '<button class="pure-button" onclick="closeModal();navigateTo(\'posts\')">Cancel</button>';
  if (isEdit) {
    html += '<button class="pure-button btn-danger" onclick="deletePost(' + id + ')">Delete</button>';
  }
  html += '</div>';

  openModal(title, html);

  if (typeof Quill !== 'undefined') {
    window.currentQuillEditor = new Quill('#editor-container', {
      theme: 'snow',
      modules: {
        toolbar: [
          [{ header: [1, 2, 3, false] }],
          ['bold', 'italic', 'underline', 'strike'],
          [{ list: 'ordered' }, { list: 'bullet' }],
          ['link', 'image', 'blockquote', 'code-block'],
          ['clean'],
        ],
      },
    });
    ensurePluginBlotRegistered();
    if (page.content) window.currentQuillEditor.root.innerHTML = page.content;
    loadPluginEditorButtons();
  }

  apiFetch(AdminPath + 'api/categories').then(function(catsData) {
    var cats = catsData.categories || [];
    var sel = document.getElementById('page-category');
    if (!sel) return;
    var opts = '<option value="">None</option>';
    cats.forEach(function(c) {
      var seld = page._category_ids && page._category_ids.indexOf(c.id) !== -1 ? ' selected' : '';
      opts += '<option value="' + c.id + '"' + seld + '>' + esc(c.name) + '</option>';
    });
    sel.innerHTML = opts;
  });

  apiFetch(AdminPath + 'api/tags').then(function(tagsData) {
    var tags = tagsData.tags || [];
    var tc = document.getElementById('page-tags-container');
    if (!tc) return;
    if (tags.length === 0) {
      tc.innerHTML = '<span style="color:#888;font-size:0.875rem">No tags defined — create them in Settings</span>';
    } else {
      var thtml = '';
      tags.forEach(function(t) {
        var chk = page._tag_ids && page._tag_ids.indexOf(t.id) !== -1 ? ' checked' : '';
        thtml += '<label class="checkbox-label" style="margin-bottom:0.25rem"><input type="checkbox" class="page-tag-cb" value="' + t.id + '"' + chk + '> ' + esc(t.name) + '</label>';
      });
      tc.innerHTML = thtml;
    }
  });
}

async function savePost(id, publish) {
  var title = document.getElementById('page-title').value;
  if (!title) { showToast('Title is required'); return; }
  var slug = document.getElementById('page-slug').value || slugify(title);

  var category = document.getElementById('page-category');
  var categoryIds = category && category.value ? [parseInt(category.value)] : [];

  var body = {
    title: title,
    slug: slug,
    type: 'post',
    category_ids: categoryIds,
    status: publish ? 'published' : 'draft',
    show_navbar: false,
  };

  var authorSel = document.getElementById('page-author');
  if (authorSel && authorSel.value) {
    body.author_id = parseInt(authorSel.value);
  }

  var profSel = document.getElementById('page-profile');
  if (profSel && profSel.value) {
    body.attribution_profile_id = parseInt(profSel.value);
  }

  if (window.currentQuillEditor) {
    body.content = window.currentQuillEditor.root.innerHTML;
  }

  var checks = document.querySelectorAll('.page-tag-cb:checked');
  var tagIds = [];
  checks.forEach(function(cb) { tagIds.push(parseInt(cb.value)); });
  if (tagIds.length > 0) body.tag_ids = tagIds;

  var method = id > 0 ? 'PUT' : 'POST';
  var url = id > 0 ? AdminPath + 'api/pages/' + id : AdminPath + 'api/pages';
  var res = await apiFetch(url, { method: method, body: JSON.stringify(body) });
  if (res.error) { console.error('API error:', res.error); showToast('Error: ' + res.error); return; }

  window.currentQuillEditor = null;
  closeModal();
  showToast(publish ? 'Post published' : 'Draft saved');
  navigateTo('posts');
}

async function deletePost(id) {
  if (!await confirmModal('Delete this post? This cannot be undone.')) return;
  var res = await apiFetch(AdminPath + 'api/pages/' + id, { method: 'DELETE' });
  if (res.error) { console.error('API error:', res.error); showToast('Error: ' + res.error); return; }
  window.currentQuillEditor = null;
  closeModal();
  showToast('Post deleted');
  navigateTo('posts');
}

function renderAttachmentsList() {
  var dataEl = document.getElementById('page-attachments-data');
  if (!dataEl) return;
  var atts = [];
  try { atts = JSON.parse(dataEl.value) || []; } catch(e) {}
  var container = document.getElementById('page-attachments-list');
  if (!container) return;
  var html = '';
  atts.forEach(function(a, i) {
    html += '<div style="display:flex;align-items:center;gap:0.5rem;margin-bottom:0.25rem">' +
      '<input type="number" class="page-attachment-media" style="max-width:80px" value="' + (a.media_id || '') + '" placeholder="Media ID" onchange="updateAttachment(' + i + ', this.value, null)">' +
      '<input type="text" class="page-attachment-title" style="flex:1" value="' + esc(a.title || '') + '" placeholder="Display title" onchange="updateAttachment(' + i + ', null, this.value)">' +
      '<button class="pure-button btn-sm btn-danger" style="padding:0 6px;font-size:12px" onclick="removeAttachment(' + i + ')">✕</button></div>';
  });
  container.innerHTML = html;
}

function getAttachmentsData() {
  var dataEl = document.getElementById('page-attachments-data');
  if (!dataEl) return [];
  try { return JSON.parse(dataEl.value) || []; } catch(e) { return []; }
}

function setAttachmentsData(atts) {
  var dataEl = document.getElementById('page-attachments-data');
  if (dataEl) dataEl.value = JSON.stringify(atts);
}

function updateAttachment(idx, mediaId, title) {
  var atts = getAttachmentsData();
  if (idx >= 0 && idx < atts.length) {
    if (mediaId !== null) atts[idx].media_id = parseInt(mediaId) || 0;
    if (title !== null) atts[idx].title = title;
  }
  setAttachmentsData(atts);
}

function addPageAttachment() {
  var atts = getAttachmentsData();
  atts.push({ media_id: 0, title: '' });
  setAttachmentsData(atts);
  renderAttachmentsList();
}

function removeAttachment(idx) {
  var atts = getAttachmentsData();
  atts.splice(idx, 1);
  setAttachmentsData(atts);
  renderAttachmentsList();
}

async function loadPluginEditorButtons() {
  try {
    var editor = window.currentQuillEditor;
    if (!editor) return;
    var toolbar = editor.getModule('toolbar');
    if (!toolbar || !toolbar.container) { console.warn('plugins: no toolbar found'); return; }
    var container = toolbar.container;
    var data = await apiFetch(AdminPath + 'api/plugins');
    var plugins = data.plugins || [];
    var count = 0;
    plugins.forEach(function(p) {
      if (p.error) return;
      if (!p.capabilities || !p.capabilities.editor_buttons) return;
      if (p.capabilities.editor_buttons.length === 0) return;
      var span = document.createElement('span');
      span.className = 'ql-formats';
      span.style.cssText = 'border-left:1px solid #ccc;padding-left:4px;margin-left:4px';
      p.capabilities.editor_buttons.forEach(function(btn) {
        var b = document.createElement('button');
        b.type = 'button';
        b.textContent = btn.label || btn.id;
        b.title = (p.name || p.id) + ' \u2014 ' + (btn.label || btn.id);
        b.style.cssText = 'font-size:11px;padding:2px 6px;cursor:pointer;background:none;border:1px solid transparent;border-radius:3px;white-space:nowrap';
        b.onmouseover = function() { this.style.borderColor = '#ccc'; };
        b.onmouseout = function() { this.style.borderColor = 'transparent'; };
        b.onclick = function(e) {
          e.preventDefault();
          invokePluginEditorButton(p.id, btn.id);
        };
        span.appendChild(b);
        count++;
      });
      container.appendChild(span);
    });
  } catch(e) {
    console.error('plugins: loadPluginEditorButtons error:', e);
  }
}

async function loadPluginPageTypes(currentType) {
  try {
    var firstCard = document.querySelector('.type-card');
    if (!firstCard) return;
    var container = firstCard.parentNode;
    if (!container) return;
    var data = await apiFetch(AdminPath + 'api/plugins');
    var plugins = data.plugins || [];
    plugins.forEach(function(p) {
      if (p.error) return;
      if (!p.capabilities || !p.capabilities.page_types) return;
      if (p.capabilities.page_types.length === 0) return;
      p.capabilities.page_types.forEach(function(pt) {
        var fullType = 'plugin:' + p.id + ':' + pt.id;
        var card = document.createElement('div');
        card.className = 'type-card';
        card.dataset.type = fullType;
        card.onclick = function() { selectPageType(this.dataset.type); };
        card.innerHTML = '<div style="font-size:1.5rem;margin-bottom:0.25rem">🧩</div>' +
          '<div style="font-size:0.8125rem;font-weight:600">' + esc(pt.label) + '</div>';
        container.appendChild(card);

        if (currentType === fullType) {
          selectPageType(fullType);
        }
      });
    });
  } catch(e) {
    console.error('plugins: loadPluginPageTypes error:', e);
  }
}

async function invokePluginEditorButton(pluginId, buttonId) {
  ensurePluginBlotRegistered();
  var editor = window.currentQuillEditor;
  if (!editor) return;
  var sel = editor.getSelection();
  var selectionText = '';
  if (sel && sel.length > 0) {
    selectionText = editor.getText(sel.index, sel.length);
  }
  var res = await apiFetch(AdminPath + 'api/plugins/' + encodeURIComponent(pluginId), {
    method: 'POST',
    body: JSON.stringify({
      args: {
        capability: 'editor_buttons',
        button_id: buttonId,
        selection: selectionText,
      }
    })
  });
  if (!res || res.error) {
    showToast('Plugin error: ' + (res && res.error ? res.error : 'no response'));
    return;
  }
  var html = '';
  if (res.result && res.result.html) {
    html = res.result.html;
  } else if (typeof res.result === 'string') {
    html = res.result;
  }
  if (!html) return;
  var idx = sel ? sel.index : editor.getLength();
  var len = sel ? sel.length : 0;
  // Build a Delta that retains content before the cursor, deletes the
  // selection, then inserts the plugin's HTML as an atomic embed blot.
  // This bypasses Quill's clipboard pipeline entirely so the markup is
  // never sanitised or stripped.
  try {
    var Delta = Quill.import('delta');
    var delta = new Delta();
    delta.retain(idx);
    if (len > 0) delta.delete(len);
    delta.insert({ 'plugin-output': html });
    editor.updateContents(delta, 'api');
    editor.setSelection(idx + 1, 0);
  } catch(e) {
    console.error('plugin insert error:', e);
    showToast('Plugin insert failed: ' + e.message);
  }
}

async function loadPluginEditorExtra() {
  var typeEl = document.getElementById('page-selected-type');
  var type = typeEl ? typeEl.value : '';
  if (type.indexOf('plugin:') !== 0) return;

  var parts = type.split(':');
  if (parts.length < 3) return;
  var pluginId = parts[1];
  var typeId = parts[2];

  var metaInput = document.getElementById('page-meta');
  var container = document.getElementById('plugin-editor-extra');
  if (!container || !metaInput) return;

  var pageIdEl = document.getElementById('page-id');
  var pageId = pageIdEl ? parseInt(pageIdEl.value) || 0 : 0;

  var config = {};
  try { config = JSON.parse(metaInput.value || '{}'); } catch(e) {}

  try {
    var res = await apiFetch(AdminPath + 'api/plugins/' + encodeURIComponent(pluginId), {
      method: 'POST',
      body: JSON.stringify({
        args: {
          capability: 'page_types',
          method: 'editor_extra',
          type_id: typeId,
          site_id: currentSiteId,
          page_id: pageId,
          config: config,
        }
      })
    });

    var result = res.result || {};
    var html = result.html || '';
    var js = result.js || '';

    if (html) {
      container.style.display = '';
      container.innerHTML = html;
      if (js) {
        try { new Function(js)(); } catch(e) { console.error('Plugin editor extra JS error:', e); }
      }
    }
  } catch(e) {
    console.error('Plugin editor extra error:', e);
  }
}

function hidePluginEditorExtra() {
  var container = document.getElementById('plugin-editor-extra');
  if (container) { container.style.display = 'none'; container.innerHTML = ''; }
}
