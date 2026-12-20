(() => {
  const {cherryLocale, cherryMessages, t} = window.asuI18n;
  let markdownLoad;
  let sourceLoad;
  function asset(tag, property, url) {
    return new Promise((resolve, reject) => {
      const element = document.createElement(tag);
      if (tag === 'link') element.rel = 'stylesheet';
      element[property] = url;
      element.onload = resolve;
      element.onerror = () => { element.remove(); reject(Error(t('无法加载 Markdown 编辑器。'))); };
      document.head.append(element);
    });
  }
  function loadMarkdown() {
    if (markdownLoad) return markdownLoad;
    const vendor = '/ui/vendor/cherry-0.11.15/';
    markdownLoad = Promise.all([
      asset('link', 'href', vendor + 'cherry-markdown.min.css'),
      asset('script', 'src', vendor + 'cherry-markdown.core.js')
    ]);
    return markdownLoad;
  }

  function loadSourceEditor() {
    if (!sourceLoad) {
      sourceLoad = asset('script', 'src', '/ui/vendor/source-editor/source-editor.js').catch(error => {
        sourceLoad = undefined;
        throw error;
      });
    }
    return sourceLoad;
  }

  function fenceAfter(line, fence) {
    const marks = line.match(/^ {0,3}(\x60{3,}|~{3,})(.*)$/);
    if (fence) {
      return marks && marks[1][0] === fence[0] && marks[1].length >= fence.length && !marks[2].trim()
        ? undefined : fence;
    }
    return marks && (marks[1][0] !== '\x60' || !marks[2].includes('\x60')) ? marks[1] : undefined;
  }

  function collectHeadings(markdown) {
    const headings = [];
    let fence;
    let fenceQuoteDepth = 0;
    let previous;
    for (const [index, source] of markdown.split('\n').entries()) {
      const quote = source.match(/^(?: {0,3}>[ \t]?)+/);
      const line = quote ? source.slice(quote[0].length) : source;
      const quoteDepth = quote ? quote[0].match(/>/g).length : 0;
      if (fence && quoteDepth >= fenceQuoteDepth) {
        if (quoteDepth === fenceQuoteDepth) fence = fenceAfter(line, fence);
        continue;
      }
      if (fence) fence = undefined;
      fence = fenceAfter(line, fence);
      if (fence) {
        fenceQuoteDepth = quoteDepth;
        previous = undefined;
        continue;
      }
      const atx = line.match(/^ {0,3}(#{1,6})(?!#)[ \t]*(.+)$/);
      const underline = line.match(/^ {0,3}(=+|-+)[ \t]*$/);
      if (atx) {
        const title = atx[2].trim().replace(/(?:^|[ \t]+)#+$/, '').trim();
        if (title) headings.push({level:atx[1].length, line:index + 1, title});
      } else if (underline && previous?.quoteDepth === quoteDepth) {
        headings.push({level:underline[1][0] === '=' ? 1 : 2, line:previous.line, title:previous.title});
      }
      previous = !atx && !underline && /^ {0,3}\S/.test(line) && !/^\s*(?:[*+-]|\d+[.)])[ \t]/.test(line)
        ? {line:index + 1, title:line.trim(), quoteDepth} : undefined;
    }
    return headings;
  }

  function preserveTimelineBody(markdown) {
    const lines = markdown.split('\n');
    let fence;
    let timeline;
    for (let index = 0; index < lines.length; index += 1) {
      const line = lines[index];
      const wasFenced = Boolean(fence);
      fence = fenceAfter(line, fence);
      if (wasFenced) continue;

      if (!timeline) {
        if (/^[ \t]*:::[ \t]*timeline(?:[ \t]|$)/i.test(line)) timeline = {start:index};
      } else if (/^[ \t]*:::[ \t]*$/.test(line)) {
        // Cherry drops everything before the first :: item. In the preview,
        // treat a malformed timeline as ordinary Markdown without moving lines.
        if (!timeline.startsWithItem) lines[timeline.start] = lines[timeline.start].replace(':::', '\\:::');
        timeline = undefined;
      } else if (timeline.startsWithItem === undefined && line.trim()) {
        timeline.startsWithItem = /^[ \t]*::(?!:)/.test(line);
      }
    }
    return lines.join('\n');
  }

  function markdownOptions(katex) {
    return {
      locale: cherryLocale,
      locales: {[cherryLocale]:{...cherryMessages, asuDrawDiagram:cherryMessages.graph || t('圖形畫布')}},
      themeSettings: {mainTheme:'dark'},
      externals: {katex},
      engine: {
        customSyntax: {
          preserveTimelineBody: window.Cherry.createSyntaxHook('preserveTimelineBody', 'sentence', {
            beforeMakeHtml: preserveTimelineBody
          })
        },
        syntax: {
          htmlBlock:false, mathBlock:{engine:'katex'}, inlineMath:{engine:'katex'},
          codeBlock:{
            mermaid:{showSourceToolbar:true},
            customRenderer:{mermaid:window.aiwTaskDiagram.previewRenderer}
          }
        }
      }
    };
  }

  function lazyKatex(onReady) {
    let load;
    let ready = false;
    return {
      renderToString(source, options) {
        if (ready) return window.katex.renderToString(source, options);
        if (!load) {
          const base = '/ui/vendor/katex-0.19.1/';
          load = Promise.all([
            asset('script', 'src', base + 'katex.min.js'),
            asset('link', 'href', base + 'katex.min.css')
          ]).then(() => {
            ready = true;
            onReady();
          }).catch(() => null);
        }
        const delimiter = options?.displayMode ? '$$' : '$';
        return delimiter + source.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;') + delimiter;
      }
    };
  }

  function mountEditor(rich, value, height, afterChange, drawDiagram) {
    let editor;
    editor = new window.Cherry({
      id: rich.id,
      value,
      ...markdownOptions(lazyKatex(() => editor.refreshPreviewer(true))),
      editor: {height, defaultModel: 'editOnly', codemirror:{lineNumbers:true}},
      toolbars: {
        toolbar: [
          'undo', 'redo', '|',
          {bold:['bold','italic','underline','strikethrough','sub','sup','ruby','color','size']},
          'header', 'list', 'quote', 'detail', 'panel', 'timeline', '|',
          {insert:['link','hr','br','code','formula','toc','table','asuDrawDiagram']}
        ],
        customMenu: {
          asuDrawDiagram: window.Cherry.createMenuHook('asuDrawDiagram', {
            iconName: 'insertChart',
            onClick() {
              this.updateMarkdown = false;
              drawDiagram();
            },
          }),
        },
        toolbarRight: ['fullScreen','shortcutKey','search'],
        bubble: ['bold','italic','strikethrough','quote'],
        float: ['table','code','graph'],
        toc: false
      },
      callback: {afterChange}
    });
    return editor;
  }

  function addToolbarButton(toolbar, {label, icon, run}) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'task-toolbar-icon cherry-toolbar-button';
    button.title = label;
    button.setAttribute('aria-label', label);
    button.innerHTML = icon;
    button.addEventListener('mousedown', event => event.preventDefault());
    button.addEventListener('click', run);
    toolbar.querySelector('.toolbar-left').append(button);
    return button;
  }

  function insertFootnote(cherry) {
    const view = cherry.getCodeMirror();
    const text = view.state.doc.toString();
    const position = view.state.selection.main.to;
    const used = new Set(Array.from(text.matchAll(/\[\^(\d+)\]/g), match => match[1].replace(/^0+/, '') || '0'));
    let number = 1;
    while (used.has(String(number))) number++;
    const reference = `[^${number}]`;
    const ending = position === text.length ? reference : text;
    const separator = ending.endsWith('\n\n') ? '' : ending.endsWith('\n') ? '\n' : '\n\n';
    const definition = `${separator}[^${number}]: `;
    const changes = position === text.length
      ? [{from:position, insert:reference + definition}]
      : [{from:position, insert:reference}, {from:text.length, insert:definition}];
    view.dispatch({changes, selection:{anchor:text.length + reference.length + definition.length},
      userEvent:'input.footnote', scrollIntoView:true});
    view.focus();
  }

  function mountToolbarOverflow(toolbar, cherry, modes) {
    const left = toolbar.querySelector('.toolbar-left');
    const right = toolbar.querySelector('.toolbar-right');
    if (!left || !right) return;

    const more = document.createElement('button');
    more.type = 'button';
    more.className = 'task-toolbar-icon toolbar-overflow-toggle';
    more.title = t('更多編輯工具');
    more.setAttribute('aria-label', more.title);
    more.setAttribute('aria-expanded', 'false');
    more.hidden = true;

    const panel = document.createElement('div');
    panel.id = 'editor-toolbar-overflow';
    panel.className = 'toolbar-overflow-panel';
    panel.setAttribute('role', 'group');
    panel.setAttribute('aria-label', more.title);
    panel.hidden = true;
    more.setAttribute('aria-controls', panel.id);

    const nativeActions = new Map();
    for (const bar of [cherry.toolbar, cherry.toolbarRight]) {
      for (const name of bar.menus.level1MenusName) {
        const button = bar.menus.hooks[name]?.dom;
        if (button) nativeActions.set(button, {bar, name});
      }
    }

    const separators = [...left.querySelectorAll(':scope > .cherry-toolbar-split')];
    const leftTools = [...left.children].filter(button => !separators.includes(button));
    const modeTools = [...modes.children];
    const viewButtons = modeTools.filter(button => button.matches('[data-mode]'));
    const rightTools = [...right.children].filter(button => button !== modes);
    const visualOrder = [...leftTools, ...modeTools, ...[...rightTools].reverse()];
    const overflowOrder = [...modeTools.filter(button => !viewButtons.includes(button)).reverse(),
      ...[...leftTools].reverse(), ...rightTools, ...[...viewButtons].reverse()];
    const locations = new Map(visualOrder.map(button => {
      const location = document.createComment('toolbar item');
      button.before(location);
      if (nativeActions.has(button) && !button.hasAttribute('role')) {
        button.setAttribute('role', 'button');
        button.tabIndex = 0;
      }
      const text = button.textContent.trim();
      const name = button.getAttribute('aria-label') || button.title || text;
      if (name) {
        button.setAttribute('aria-label', name);
        if (button.tagName !== 'SELECT' && !text) {
          const label = document.createElement('span');
          label.className = 'toolbar-overflow-label';
          label.setAttribute('aria-hidden', 'true');
          label.textContent = name;
          button.append(label);
        }
      }
      return [button, location];
    }));

    toolbar.classList.add('toolbar-with-overflow');
    toolbar.append(more, panel);

    let expandedSubmenu;
    function restoreSubmenu() {
      if (!expandedSubmenu) return;
      expandedSubmenu.classList.remove('toolbar-overflow-submenu');
      cherry.wrapperDom.append(expandedSubmenu);
      expandedSubmenu = undefined;
    }

    function placeSubmenu(button) {
      const action = nativeActions.get(button);
      const submenu = action?.bar.subMenus[action.name];
      if (expandedSubmenu && expandedSubmenu.style.display === 'none') restoreSubmenu();
      if (!submenu || submenu.style.display === 'none' || expandedSubmenu === submenu) return;
      restoreSubmenu();
      expandedSubmenu = submenu;
      submenu.classList.add('toolbar-overflow-submenu');
      button.after(submenu);
      const spaceBelow = panel.getBoundingClientRect().bottom - submenu.getBoundingClientRect().top;
      panel.scrollTop += Math.max(0, Math.min(90, submenu.offsetHeight) - spaceBelow);
    }

    function setOpen(open) {
      panel.hidden = !open;
      toolbar.toggleAttribute('data-overflow-open', open);
      more.setAttribute('aria-expanded', String(open));
      if (open) {
        const bottom = Math.min(cherry.wrapperDom.getBoundingClientRect().bottom, window.innerHeight);
        const height = Math.max(24, bottom - toolbar.getBoundingClientRect().bottom - 8);
        panel.style.setProperty('--toolbar-overflow-height', height + 'px');
      } else {
        cherry.toolbar.hideAllSubMenu();
        restoreSubmenu();
      }
    }

    function updateSeparators() {
      let hasTool = false;
      let separator;
      for (const item of left.children) {
        if (separators.includes(item)) {
          item.hidden = true;
          if (hasTool) separator = item;
        } else if (item.getClientRects().length) {
          if (separator) separator.hidden = false;
          separator = undefined;
          hasTool = true;
        }
      }
    }

    function fits() {
      const style = getComputedStyle(toolbar);
      const width = [left, right, more].reduce((total, item) => {
        if (!item.getClientRects().length) return total;
        const margin = getComputedStyle(item);
        return total + item.getBoundingClientRect().width +
          (parseFloat(margin.marginLeft) || 0) + (parseFloat(margin.marginRight) || 0);
      }, 0);
      return width <= toolbar.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight) + 0.5;
    }

    let frame;
    function layout() {
      if (!toolbar.clientWidth) return;
      const focused = document.activeElement;
      const keepFocus = focused === more || locations.has(focused);
      if (!panel.hidden) setOpen(false);
      for (const [button, location] of locations) {
        if (button.parentElement !== location.parentElement) location.after(button);
      }
      more.hidden = true;
      updateSeparators();
      if (!fits()) {
        more.hidden = false;
        for (const button of overflowOrder) {
          if (fits()) break;
          if (!button.getClientRects().length) continue;
          panel.append(button);
          if (leftTools.includes(button)) updateSeparators();
        }
        for (const button of visualOrder) {
          if (button.parentElement === panel) panel.append(button);
        }
        more.hidden = !panel.childElementCount;
      }
      if (keepFocus && document.activeElement !== focused) {
        const nextFocus = focused.getClientRects().length ? focused
          : more.hidden ? visualOrder.find(button => button.getClientRects().length) : more;
        nextFocus?.focus();
      }
    }

    function scheduleLayout() {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(layout);
    }

    function focusItems() {
      return [...panel.children].filter(button => locations.has(button) && !button.disabled && !button.classList.contains('disabled'));
    }

    // Prevent a pointer click on the overflow toggle from dropping the editor selection.
    more.addEventListener('mousedown', event => event.preventDefault());
    more.addEventListener('click', event => {
      setOpen(panel.hidden);
      if (!panel.hidden && event.detail === 0) focusItems()[0]?.focus();
    });
    function handleSubmenu(event) {
      const button = event.target.closest('.cherry-toolbar-button');
      if (panel.contains(button)) placeSubmenu(button);
    }
    // Cherry opens its menus on pointerup on browsers with pointer events.
    panel.addEventListener('pointerup', handleSubmenu);
    panel.addEventListener('click', handleSubmenu);
    toolbar.addEventListener('keydown', event => {
      if (event.defaultPrevented) return;
      const {key, target} = event;
      if (target === more && key === 'ArrowDown') {
        event.preventDefault();
        setOpen(true);
        focusItems()[0]?.focus();
      } else if (panel.contains(target) && target.tagName !== 'SELECT' && ['ArrowDown', 'ArrowUp'].includes(key)) {
        event.preventDefault();
        const items = focusItems();
        const next = items.indexOf(target) + (key === 'ArrowDown' ? 1 : -1);
        items[(next + items.length) % items.length]?.focus();
      } else if ((key === 'Enter' || key === ' ') && nativeActions.has(target)) {
        event.preventDefault();
        const {bar, name} = nativeActions.get(target);
        bar.onClick(event, name);
        if (panel.contains(target)) placeSubmenu(target);
      }
    });
    document.addEventListener('pointerdown', event => {
      if (panel.hidden || more.contains(event.target) || panel.contains(event.target)) return;
      const submenu = event.target.closest('.cherry-dropdown');
      if (!submenu || !cherry.wrapperDom.contains(submenu)) setOpen(false);
    }, true);
    document.addEventListener('keydown', event => {
      if (panel.hidden || event.key !== 'Escape' || document.querySelector('dialog[open]')) return;
      event.preventDefault();
      event.stopPropagation();
      setOpen(false);
      more.focus();
    }, true);

    new ResizeObserver(scheduleLayout).observe(toolbar);
    new MutationObserver(scheduleLayout).observe(toolbar, {attributes:true, attributeFilter:['class']});
    document.fonts?.ready.then(scheduleLayout);
    layout();
  }

  function addEditorModes(rich, cherry, modes, menuBar, onModeChange) {
    const toolbar = rich.querySelector('.cherry-toolbar');
    addToolbarButton(toolbar, {
      label:t('插入腳註'),
      icon:'<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 5h10M4 9h10M4 13h6M4 17h5M16 11l2-1v7m-2 0h4"/></svg>',
      run:() => insertFootnote(cherry),
    });
    (toolbar?.querySelector('.toolbar-right') || toolbar)?.append(modes);
    modes.hidden = false;
    const modeButtons = [...modes.querySelectorAll('[data-mode]')];
    const menuModes = [...menuBar.querySelectorAll('[data-menu-mode]')];
    function setMode(mode) {
      if (!modeButtons.some(button => button.dataset.mode === mode)) return;
      cherry.switchModel(mode);
      if (mode !== 'editOnly') cherry.refreshPreviewer();
      for (const button of modeButtons) {
        button.setAttribute('aria-pressed', String(button.dataset.mode === mode));
      }
      for (const item of menuModes) {
        item.setAttribute('aria-pressed', String(item.dataset.menuMode === mode));
      }
    }
    for (const item of menuModes) {
      item.onclick = () => modeButtons.find(button => button.dataset.mode === item.dataset.menuMode).click();
    }
    for (const button of modeButtons) {
      button.onclick = () => {
        if (button.disabled) return;
        setMode(button.dataset.mode);
        onModeChange(button.dataset.mode);
      };
    }
    prepareShortcutSettings(cherry, menuBar.querySelector('#menu-shortcut-settings'));
    mountToolbarOverflow(toolbar, cherry, modes);
    return {toolbar, setMode};
  }

  function prepareShortcutSettings(cherry, menuItem) {
    const trigger = cherry.toolbarRight?.menus.hooks.shortcutKey?.dom;
    if (!trigger) return;
    trigger.title = t('快捷鍵設定');
    trigger.tabIndex = 0;
    trigger.setAttribute('role', 'button');
    trigger.setAttribute('aria-label', trigger.title);
    trigger.addEventListener('click', event => {
      event.stopImmediatePropagation();
      menuItem.click();
    }, true);
    trigger.addEventListener('keydown', event => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      menuItem.click();
    });
  }

  window.aiwMarkdown = {loadMarkdown, loadSourceEditor, mountEditor, addEditorModes, collectHeadings};
})();
