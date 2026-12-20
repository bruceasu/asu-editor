(() => {
  const {t} = window.asuI18n;
  const normalize = text => text.normalize('NFKC').toLocaleLowerCase();

  function mountCommandPalette({launcher, quickLauncher, applePlatform, commands, documents, recentDocuments, refreshRecentFiles, searchDocument}) {
    const dialog = document.getElementById('command-palette');
    const query = document.getElementById('command-palette-query');
    const list = document.getElementById('command-palette-results');
    const title = document.getElementById('command-palette-title');
    const empty = document.getElementById('command-palette-empty');
    let results = [];
    let active = -1;
    let mode;
    let opening = 0;

    launcher.querySelector('kbd').textContent = applePlatform ? '⌘⇧P' : 'Ctrl+Shift+P';
    launcher.setAttribute('aria-keyshortcuts', applePlatform ? 'Meta+Shift+P Control+Shift+P' : 'Control+Shift+P');

    function select(index, scroll = false) {
      list.children[active]?.setAttribute('aria-selected', 'false');
      active = index;
      const row = list.children[active];
      if (row) {
        row.setAttribute('aria-selected', 'true');
        query.setAttribute('aria-activedescendant', row.id);
        if (scroll) row.scrollIntoView({block:'nearest'});
      } else {
        query.removeAttribute('aria-activedescendant');
      }
    }

    function searchResult(text) {
      return {
        label: text ? t('喺目前文件搜尋「{query}」', {query:text}) : t('搜尋目前文件'),
        category: t('全文搜尋'),
        run: () => searchDocument(text),
      };
    }

    function render(keepSelection = false) {
      const previous = keepSelection ? results[active] : undefined;
      const text = query.value.trim();
      const terms = normalize(text).split(/\s+/).filter(Boolean);
      const matches = item => {
        const keywords = normalize(`${item.label} ${item.detail || ''} ${item.category} ${item.keywords || ''}`);
        return terms.every(term => keywords.includes(term));
      };
      if (mode === 'recent') {
        results = recentDocuments().filter(matches);
      } else if (text.startsWith('/')) {
        results = [searchResult(text.slice(1).trim())];
      } else {
        results = [...commands(), ...documents()].filter(matches);
        if (text) results.push(searchResult(text));
        else results.unshift(searchResult(''));
      }
      list.replaceChildren(...results.map(({label, category, detail}, index) => {
        const row = document.createElement('li');
        row.id = `command-palette-option-${index}`;
        row.dataset.index = String(index);
        row.setAttribute('role', 'option');
        row.setAttribute('aria-selected', 'false');
        const title = document.createElement('span');
        title.textContent = label;
        if (detail) {
          const path = document.createElement('small');
          path.textContent = detail;
          title.append(path);
        }
        const group = document.createElement('span');
        group.className = 'command-palette-category';
        group.textContent = category;
        row.append(title, group);
        return row;
      }));
      list.scrollTop = 0;
      empty.hidden = results.length > 0;
      empty.textContent = text ? t('搵唔到符合嘅文件。') : t('未有最近開啟嘅文件。');
      query.setAttribute('aria-expanded', String(results.length > 0));
      active = -1;
      const index = previous ? results.findIndex(result => result.label === previous.label && result.detail === previous.detail && result.category === previous.category) : 0;
      select(Math.max(0, index));
    }

    function run(index) {
      const result = results[index];
      if (!result) return;
      dialog.close();
      result.run();
    }

    function open(nextMode) {
      if (!dialog.open && document.querySelector('dialog[open]')) return;
      mode = nextMode;
      const recent = mode === 'recent';
      title.textContent = recent ? t('快速開啟') : t('命令面板');
      query.placeholder = recent ? t('搜尋已開啟或最近文件') : t('搜尋指令、文件，或用 / 搜尋內容');
      query.setAttribute('aria-label', query.placeholder);
      query.value = '';
      render();
      if (!dialog.open) dialog.showModal();
      else query.focus();
      const current = ++opening;
      if (recent) {
        refreshRecentFiles().then(() => {
          if (dialog.open && opening === current) render(true);
        }).catch(error => {
          if (!dialog.open || opening !== current) return;
          empty.textContent = error.message;
          empty.hidden = false;
        });
      }
    }

    launcher.onclick = () => open('commands');
    quickLauncher.onclick = () => open('recent');
    document.getElementById('command-palette-close').onclick = () => dialog.close();
    query.oninput = () => render();
    query.onkeydown = event => {
      if (event.isComposing || !results.length) return;
      switch (event.key) {
        case 'ArrowDown':
        case 'ArrowUp': {
          event.preventDefault();
          const step = event.key === 'ArrowDown' ? 1 : -1;
          select((active + step + results.length) % results.length, true);
          break;
        }
        case 'Enter':
          event.preventDefault();
          run(active);
          break;
      }
    };
    list.onclick = event => {
      const row = event.target.closest('[data-index]');
      if (row) run(Number(row.dataset.index));
    };
    document.addEventListener('keydown', event => {
      const modifier = event.ctrlKey || (applePlatform && event.metaKey);
      const key = event.key.toLowerCase();
      const commandShortcut = modifier && event.shiftKey && key === 'p';
      const quickShortcut = event.ctrlKey && !event.metaKey && !event.shiftKey && key === 'e';
      if (event.isComposing || event.altKey || (!commandShortcut && !quickShortcut) ||
          (!dialog.open && document.querySelector('dialog[open]'))) return;
      event.preventDefault();
      event.stopPropagation();
      if (event.repeat) return;
      const nextMode = quickShortcut ? 'recent' : 'commands';
      if (dialog.open && mode === nextMode) dialog.close();
      else open(nextMode);
    }, {capture:true});
  }

  window.asuCommands = {mountCommandPalette};
})();
