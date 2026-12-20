(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);
  const defaultWorkspaceId = 'default';
  const workspaceName = item => item.id === defaultWorkspaceId ? t('預設工作區') : item.name;
  const iconPaths = {
    file: 'M6 3h8l4 4v14H6z M14 3v5h4',
    folder: 'M3 7h7l2 2h9v11H3z',
    'file-add': 'M6 3h8l4 4v14H6z M14 3v5h4 M9 14h6m-3-3v6',
    'folder-add': 'M3 7h7l2 2h9v11H3z M9 14h6m-3-3v6',
    refresh: 'M19 9a8 8 0 1 0 1 5 M19 4v5h-5',
    more: 'M5 12h.1m6.9 0h.1m6.9 0h.1',
    back: 'm11 6-6 6 6 6 M5 12h14',
    open: 'M3 7h7l2 2h8v3 M3 7v13h15l3-8H6l-3 8',
    rename: 'm4 16 11-11 4 4L8 20H4z M13 7l4 4',
    copy: 'M8 8h12v12H8z M4 16V4h12',
    move: 'M3 12h13m-4-4 4 4-4 4 M16 4h5v16h-5',
    remove: 'M5 12h14',
    trash: 'M3 6h18 M9 6V3h6v3 M6 6l1 14h10l1-14 M10 10v6m4-6v6',
    missing: 'M12 3 2.5 20h19z M12 9v4m0 3h.1',
  };

  function icon(name) {
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns, 'svg');
    const path = document.createElementNS(ns, 'path');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('aria-hidden', 'true');
    svg.classList.add('workspace-icon');
    path.setAttribute('d', iconPaths[name]);
    if (name === 'more') path.setAttribute('stroke-width', '3');
    svg.append(path);
    return svg;
  }

  function mountWorkspace({request, confirm, showDialog, openDocument, currentGrant, openGrants, updateGrants, native, narrow, onShow}) {
    const panel = byId('workspace-panel'), toggle = byId('toggle-workspace');
    const picker = byId('workspace-select'), list = byId('workspace-entries'), status = byId('workspace-status');
    const dialog = byId('workspace-dialog'), name = byId('workspace-name'), target = byId('workspace-target');
    const menu = byId('workspace-context-menu'), more = byId('workspace-more');
    const preference = 'asu-editor:workspace';
    let workspaces = [];
    let id = '';
    let folders = [];
    let selection;
    let busy = false;
    let refreshDefaultPending = false;
    let menuTrigger;
    const dir = () => folders.at(-1);
    const parent = () => selection?.folder && !selection.missing ? selection.path : dir()?.path;

    for (const container of [panel, menu]) {
      for (const button of container.querySelectorAll('[data-icon]')) button.prepend(icon(button.dataset.icon));
    }

    function setVisible(visible) {
      const restoreFocus = !visible && (panel.contains(document.activeElement) || menu.contains(document.activeElement));
      if (!visible) closeMenu();
      panel.hidden = !visible;
      toggle.setAttribute('aria-pressed', String(visible));
      if (visible) onShow();
      if (restoreFocus) toggle.closest('.app-menu').querySelector('summary').focus();
    }

    function closeMenu(restoreFocus = false) {
      if (menu.hidden) return;
      const trigger = menuTrigger;
      menuTrigger = undefined;
      menu.hidden = true;
      trigger.removeAttribute('data-menu-open');
      if (trigger.hasAttribute('aria-expanded')) trigger.setAttribute('aria-expanded', 'false');
      if (restoreFocus) trigger.focus({preventScroll:true});
    }

    const menuItems = () => [...menu.querySelectorAll('button:not([hidden]):enabled')];

    function showMenu(trigger, entry, point) {
      if (busy) return;
      if (menuTrigger === trigger && !point) {
        closeMenu(true);
        return;
      }
      closeMenu();
      setSelection(entry);
      const folder = entry ? entry.folder && !entry.missing : Boolean(dir());
      for (const item of menu.querySelectorAll('button')) {
        const scope = item.dataset.scope;
        const fixedWorkspaceAction = id === defaultWorkspaceId && ['workspace-rename', 'workspace-delete'].includes(item.id);
        item.hidden = fixedWorkspaceAction || (scope === 'folder' ? !folder : scope !== (entry ? 'entry' : 'workspace'));
      }
      const first = menuItems()[0];
      if (!first) return;
      const anchor = trigger.getBoundingClientRect();
      menuTrigger = trigger;
      menu.setAttribute('aria-label', entry ? t('操作 {name}', {name:entry.name}) : t('工作區操作'));
      trigger.setAttribute('data-menu-open', '');
      if (trigger.hasAttribute('aria-expanded')) trigger.setAttribute('aria-expanded', 'true');
      menu.hidden = false;
      const {width, height} = menu.getBoundingClientRect();
      const x = point?.clientX ?? anchor.left;
      const y = point?.clientY ?? anchor.bottom;
      const viewport = document.documentElement;
      menu.style.left = `${Math.max(8, Math.min(x, viewport.clientWidth - width - 8))}px`;
      menu.style.top = `${Math.max(8, Math.min(y, viewport.clientHeight - height - 8))}px`;
      first.focus({preventScroll:true});
      menu.scrollTop = 0;
    }

    function setSelection(entry, button) {
      list.querySelector('[aria-pressed=true]')?.setAttribute('aria-pressed', 'false');
      selection = entry;
      const active = button || [...list.querySelectorAll('.workspace-entry')].find(item => item.title === entry?.path);
      active?.setAttribute('aria-pressed', 'true');
      updateControls();
    }

    menu.addEventListener('keydown', event => {
      if (event.key === 'Escape' || event.key === 'Tab') {
        closeMenu(true);
        if (event.key === 'Escape') event.preventDefault();
        return;
      }
      const items = menuItems();
      const index = items.indexOf(event.target);
      let next;
      switch (event.key) {
        case 'ArrowDown': next = (index + 1) % items.length; break;
        case 'ArrowUp': next = (index + items.length - 1) % items.length; break;
        case 'Home': next = 0; break;
        case 'End': next = items.length - 1; break;
        default: return;
      }
      event.preventDefault();
      items[next]?.focus();
    });
    menu.addEventListener('click', event => {
      if (event.target.closest('button')) closeMenu(true);
    }, {capture:true});
    menu.addEventListener('focusout', event => {
      if (!menu.contains(event.relatedTarget)) closeMenu();
    });
    document.addEventListener('pointerdown', event => {
      if (!menu.contains(event.target) && !menuTrigger?.contains(event.target)) closeMenu();
    });
    window.addEventListener('resize', () => closeMenu(true));
    window.addEventListener('scroll', event => {
      if (!(event.target instanceof Node) || !menu.contains(event.target)) closeMenu(true);
    }, {capture:true, passive:true});
    more.onclick = () => showMenu(more);
    list.addEventListener('contextmenu', event => {
      event.preventDefault();
      showMenu(list, undefined, event);
    });
    list.addEventListener('keydown', event => {
      if (event.target === list && (event.key === 'ContextMenu' || (event.shiftKey && event.key === 'F10'))) {
        event.preventDefault();
        showMenu(list);
      }
    });

    function selectWorkspace(next) {
      id = next;
      folders = [];
      selection = undefined;
      try { localStorage.setItem(preference, id); } catch {}
    }

    function updateControls() {
      const active = Boolean(id);
      const custom = active && id !== defaultWorkspaceId;
      picker.disabled = busy || !workspaces.length;
      for (const [button, available] of Object.entries({
        'create-workspace': true,
        'open-workspace-folder': native,
        'workspace-rename': custom,
        'workspace-delete': custom,
        'workspace-refresh': true,
        'workspace-more': active,
        'workspace-add-folder': active && native,
        'workspace-add-files': active && native,
        'workspace-add-current': active && currentGrant(),
        'workspace-back': dir(),
        'workspace-open-entry': selection && !selection.missing,
        'workspace-rename-entry': selection && !selection.missing,
        'workspace-delete-entry': selection && !selection.missing,
        'workspace-remove-entry': selection,
        'workspace-new-file': parent(),
        'workspace-new-folder': parent(),
        'workspace-copy-entry': selection && workspaces.length > 1,
        'workspace-move-entry': selection && workspaces.length > 1,
      })) byId(button).disabled = busy || !available;
    }

    function showWorkspaces(items, next) {
      workspaces = items;
      if (!items.some(item => item.id === next)) next = items[0]?.id || '';
      if (id !== next) selectWorkspace(next);
      picker.replaceChildren(...items.map(item => new Option(workspaceName(item), item.id)));
      if (!items.length) picker.add(new Option(t('未有工作區'), ''));
      picker.value = id;
    }

    async function refreshEntries() {
      const restoreFocus = list.contains(document.activeElement);
      list.replaceChildren();
      let entries = [];
      if (id) {
        const data = await request({action:'entries', workspace:id, path:dir()?.path});
        entries = data.entries || [];
      }
      selection = entries.find(entry => entry.path === selection?.path);
      byId('workspace-back').hidden = !dir();
      const location = byId('workspace-location');
      location.textContent = dir()?.name || t('工作區根目錄');
      location.title = dir()?.path || '';
      for (const entry of entries.sort((a, b) => Number(b.folder) - Number(a.folder) || a.name.localeCompare(b.name))) {
        const row = document.createElement('li'), button = document.createElement('button');
        button.type = 'button';
        button.className = 'workspace-entry';
        button.title = entry.path;
        button.setAttribute('aria-pressed', String(entry === selection));
        button.setAttribute('aria-label', t('{name}，{kind}', {name:entry.name, kind:entry.missing ? '失效' : entry.folder ? '資料夾' : '檔案'}));
        const label = document.createElement('span');
        label.textContent = entry.name;
        button.append(icon(entry.missing ? 'missing' : entry.folder ? 'folder' : 'file'), label);
        button.onclick = () => setSelection(entry, button);
        button.ondblclick = openEntry;
        const entryMore = document.createElement('button');
        entryMore.type = 'button';
        entryMore.className = 'workspace-icon-button workspace-entry-more';
        entryMore.title = t('更多操作');
        entryMore.setAttribute('aria-label', t('{name}，更多操作', {name:entry.name}));
        entryMore.setAttribute('aria-haspopup', 'menu');
        entryMore.setAttribute('aria-expanded', 'false');
        entryMore.setAttribute('aria-controls', menu.id);
        entryMore.append(icon('more'));
        entryMore.onclick = () => showMenu(entryMore, entry);
        row.oncontextmenu = event => {
          event.preventDefault();
          event.stopPropagation();
          showMenu(button, entry, event);
        };
        button.onkeydown = event => {
          if (event.key === 'ContextMenu' || (event.shiftKey && event.key === 'F10')) {
            event.preventDefault();
            showMenu(button, entry);
          } else if (event.key === 'Enter') {
            event.preventDefault();
            setSelection(entry, button);
            openEntry();
          }
        };
        row.append(button, entryMore);
        list.append(row);
      }
      if (restoreFocus && document.activeElement === document.body) {
        (list.querySelector('[aria-pressed=true]') || list).focus({preventScroll:true});
      }
      if (!entries.length) status.textContent = id ? t('暫無項目。') : t('請新增工作區或開啟資料夾。');
    }

    async function run(action) {
      if (busy) return;
      busy = true;
      status.textContent = '';
      panel.setAttribute('aria-busy', 'true');
      updateControls();
      try { await action(); }
      catch (error) { status.textContent = error.message; }
      finally {
        busy = false;
        panel.removeAttribute('aria-busy');
        updateControls();
        if (refreshDefaultPending) {
          refreshDefaultPending = false;
          refreshDefault();
        }
      }
    }

    function refresh() {
      return run(async () => {
        const data = await request({action:'list'});
        showWorkspaces(data.workspaces, id);
        await refreshEntries();
      });
    }

    function refreshDefault() {
      if (panel.hidden || id !== defaultWorkspaceId) return;
      if (busy) {
        refreshDefaultPending = true;
        return;
      }
      closeMenu();
      return run(refreshEntries);
    }

    function apply(action, fields = {}) {
      return run(async () => {
        const data = await request({action, workspace:id, ...fields});
        if (!data) return;
        if (data.changes) updateGrants(data.changes);
        if (data.document) openDocument(data.document);
        if (action === 'open' && narrow.matches) setVisible(false);
        showWorkspaces(data.workspaces, data.selected || id);
        await refreshEntries();
        if (data.warning) status.textContent = data.warning;
      });
    }

    function openEntry() {
      if (!selection || selection.missing) return;
      if (selection.folder) {
        folders.push(selection);
        selection = undefined;
        run(refreshEntries);
      } else {
        apply('open', {path:selection.path});
      }
    }

    function promptName(title, initial, action) {
      byId('workspace-dialog-title').textContent = title;
      byId('workspace-name-field').hidden = false;
      byId('workspace-target-field').hidden = true;
      name.required = true;
      name.value = initial;
      showDialog(dialog, () => {
        const value = name.value.trim();
        if (value) action(value);
      });
      name.focus();
      name.select();
    }

    function chooseDestination(action) {
      const entry = selection;
      byId('workspace-dialog-title').textContent = action === 'move' ? t('移到其他工作區') : t('加入其他工作區');
      byId('workspace-name-field').hidden = true;
      byId('workspace-target-field').hidden = false;
      name.required = false;
      target.replaceChildren(...workspaces.filter(item => item.id !== id).map(item => new Option(workspaceName(item), item.id)));
      showDialog(dialog, () => apply(action, {path:entry.path, destination:target.value}));
      target.focus();
    }

    picker.onchange = () => {
      selectWorkspace(picker.value);
      run(refreshEntries);
    };
    toggle.onclick = () => {
      setVisible(panel.hidden);
      if (!panel.hidden) refresh();
    };
    byId('create-workspace').onclick = () => promptName(t('新增工作區'), '', value => {
      setVisible(true);
      apply('create', {name:value});
    });
    byId('open-workspace-folder').onclick = () => {
      setVisible(true);
      apply('openFolder');
    };
    byId('workspace-refresh').onclick = refresh;
    byId('workspace-back').onclick = () => {
      folders.pop();
      selection = undefined;
      run(refreshEntries);
    };
    byId('workspace-rename').onclick = () => promptName(t('重新命名工作區'), workspaces.find(item => item.id === id).name, value => apply('renameWorkspace', {name:value}));
    byId('workspace-delete').onclick = () => {
      const item = workspaces.find(item => item.id === id);
      confirm(t('刪除工作區？'), t('會刪除「{name}」嘅工作區設定，檔案同資料夾會保留。', {name:item.name}), t('刪除工作區'), () => apply('deleteWorkspace'));
    };
    byId('workspace-add-files').onclick = () => apply('addFiles');
    byId('workspace-add-folder').onclick = () => apply('addFolder');
    byId('workspace-add-current').onclick = () => apply('addOpenFile', {grants:[currentGrant()]});
    byId('workspace-open-entry').onclick = openEntry;
    byId('workspace-new-file').onclick = () => promptName(t('新建檔案'), 'untitled.md', value => apply('newFile', {path:parent(), name:value}));
    byId('workspace-new-folder').onclick = () => promptName(t('新建資料夾'), '', value => apply('newFolder', {path:parent(), name:value}));
    byId('workspace-rename-entry').onclick = () => {
      const entry = selection;
      promptName(t('重新命名'), entry.name, value => apply('rename', {path:entry.path, name:value, grants:openGrants()}));
    };
    byId('workspace-copy-entry').onclick = () => chooseDestination('copy');
    byId('workspace-move-entry').onclick = () => chooseDestination('move');
    byId('workspace-remove-entry').onclick = () => apply('remove', {path:selection.path});
    byId('workspace-delete-entry').onclick = () => {
      const entry = selection;
      const message = entry.folder ? t('會永久刪除「{name}」同入面所有內容。', {name:entry.name}) : t('會永久刪除「{name}」。', {name:entry.name});
      confirm(t('從磁碟刪除？'), t('{message} 其他工作區亦會失去呢個項目。', {message}), t('永久刪除'), () => apply('delete', {path:entry.path, grants:openGrants()}));
    };
    try { id = localStorage.getItem(preference) || ''; } catch {}
    updateControls();
    return {
      updateControls,
      refreshDefault,
      hide: () => setVisible(false),
      isBusy: () => busy,
      showLaunch: data => run(async () => {
        closeMenu();
        setVisible(true);
        selectWorkspace(data.selected);
        showWorkspaces(data.workspaces, id);
        await refreshEntries();
      }),
    };
  }

  window.asuWorkspace = {mountWorkspace};
})();
