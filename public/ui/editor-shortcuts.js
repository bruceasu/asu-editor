(() => {
  const cursorKeys = new Map([
    ['j', ['向左', 'horizontal', false]],
    ['i', ['向上', 'vertical', false]],
    ['k', ['向下', 'vertical', true]],
    ['l', ['向右', 'horizontal', true]],
    ['h', ['向後刪除', 'delete', false]],
    ['d', ['向前刪除', 'delete', true]],
  ]);
  const graphemes = typeof Intl.Segmenter === 'function'
    ? new Intl.Segmenter(undefined, {granularity:'grapheme'}) : null;

  function deletionBoundary(doc, position, forward) {
    const line = doc.lineAt(position);
    const offset = position - line.from;
    if (forward && position === line.to) return Math.min(position + 1, doc.length);
    if (!forward && position === line.from) return Math.max(position - 1, 0);
    const segment = graphemes?.segment(line.text).containing(forward ? offset : offset - 1);
    if (segment) return line.from + segment.index + (forward ? segment.segment.length : 0);
    const character = forward ? Array.from(line.text.slice(offset))[0] : Array.from(line.text.slice(0, offset)).at(-1);
    return position + (forward ? character.length : -character.length);
  }

  function apply(view, action, forward) {
    const {state} = view;
    const Selection = state.selection.constructor;
    const deleting = action === 'delete';
    if (deleting && state.readOnly) return;
    const change = state.changeByRange(range => {
      if (deleting) {
        const edge = range.empty ? deletionBoundary(state.doc, range.head, forward) : range.to;
        const from = Math.min(range.from, edge);
        return {changes:{from, to:Math.max(range.to, edge)}, range:Selection.cursor(from)};
      }
      const direction = action === 'horizontal' && view.textDirectionAt(range.head) !== 0 ? !forward : forward;
      const position = direction ? range.to : range.from;
      if (!range.empty) return {range:Selection.cursor(position)};
      if (action === 'vertical') {
        const next = view.moveVertically(range, forward);
        return {range:next.head === range.head ? view.moveToLineBoundary(range, forward) : next};
      }
      return {range:view.moveByChar(range, direction)};
    });
    const userEvent = deleting ? (forward ? 'delete.forward' : 'delete.backward') : 'select';
    view.dispatch({...change, scrollIntoView:true, userEvent});
  }

  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);
  const prefixID = 'shortcut-prefix';
  const modifiers = ['Ctrl', 'Alt', 'Shift', 'Meta'];
  const keyNames = new Map([
    ['esc', 'Escape'], ['space', 'Space'], ['plus', 'Plus'],
    ...['Enter', 'Escape', 'Tab', 'Backspace', 'Delete', 'Insert', 'Home', 'End', 'PageUp', 'PageDown',
      'ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].map(key => [key.toLowerCase(), key]),
  ]);

  const shiftedKeys = {
    Backquote:'`', Minus:'-', Equal:'=', BracketLeft:'[', BracketRight:']',
    Backslash:'\\', Semicolon:';', Quote:"'", Comma:',', Period:'.', Slash:'/',
  };

  function normalize(raw) {
    const strokes = String(raw).trim().split(/\s+/);
    if (strokes.length > 2) return '';
    const result = [];
    for (const stroke of strokes) {
      const parts = stroke.split('+');
      const rawKey = parts.pop();
      if (!rawKey) return '';
      const key = keyNames.get(rawKey.toLowerCase()) ||
        (/^f(?:[1-9]|1\d|2[0-4])$/i.test(rawKey) || Array.from(rawKey).length === 1 ? rawKey.toUpperCase() : '');
      const names = parts.map(part => modifiers.find(name => name.toLowerCase() === part.toLowerCase().replace(/^control$/, 'ctrl')));
      if (!key || names.some(name => !name) || new Set(names).size !== names.length) return '';
      result.push([...modifiers.filter(name => names.includes(name)), key].join('+'));
    }
    // Printing characters may be used after a prefix without hijacking normal typing.
    if (!result[0].includes('+') && !/^F\d+$/.test(result[0])) return '';
    return result.join(' ');
  }

  function eventStroke(event) {
    let name = event.key === ' ' ? 'Space' : event.key === '+' ? 'Plus' : event.key;
    if (['Control', 'Alt', 'AltGraph', 'Shift', 'Meta', 'Dead', 'Process', 'Unidentified'].includes(name)) return '';
    const physicalLetter = event.altKey && !/^[a-z]$/i.test(name) && /^Key[A-Z]$/.test(event.code);
    if (physicalLetter) name = event.code.slice(3);
    if (event.shiftKey && (event.ctrlKey || event.metaKey || event.altKey)) {
      name = shiftedKeys[event.code] || (/^Digit\d$/.test(event.code) ? event.code.slice(5) : name);
    }
    return [...modifiers.filter((_, index) => [event.ctrlKey, event.altKey, event.shiftKey, event.metaKey][index]),
      name].join('+');
  }

  function mount({commands, defaults, getView, request, initial}) {
    const dialog = byId('shortcut-settings'), rows = byId('shortcut-rows');
    const search = byId('shortcut-search'), report = byId('shortcut-status');
    const prefixStatus = byId('shortcut-prefix-status');
    let overrides = initial.keys;
    let settingError = initial.error;
    let pending = '';
    let timer;
    let editing = '';
    let busy = false;
    const forwarded = new WeakSet();

    function catalog(all = true) {
      const items = commands(all);
      items.push({id:prefixID, label:t('快捷鍵前綴'), category:t('設定')});
      for (const [key, [label, direction, forward]] of cursorKeys) {
        items.push({
          id:'cursor-' + key, label:t(label), category:t('編輯'), repeat:true,
          accepts:event => getView()?.contentDOM.contains(event.target),
          run:() => apply(getView(), direction, forward),
        });
      }
      return new Map(items.map(item => [item.id, item]));
    }

    function keys(id, config = overrides) {
      return [...new Set((Object.hasOwn(config, id) ? config[id] : defaults[id] || []).map(normalize).filter(Boolean))];
    }

    function byBinding(items) {
      const bindings = new Map();
      for (const item of items.values()) for (const binding of keys(item.id)) {
        // Explicit user bindings take priority over defaults.
        if (!bindings.has(binding) || Object.hasOwn(overrides, item.id)) bindings.set(binding, item);
      }
      return bindings;
    }

    function refreshHints() {
      for (const {id, button} of catalog().values()) {
        if (!button) continue;
        const shortcuts = keys(id);
        const badge = button.querySelector('kbd');
        if (badge) {
          badge.textContent = shortcuts.join(' / ');
          badge.hidden = !shortcuts.length;
        }
        const chords = shortcuts.filter(key => !key.includes(' ')).map(key => key.replace(/^Ctrl\+/, 'Control+'));
        if (chords.length) button.setAttribute('aria-keyshortcuts', chords.join(' '));
        else button.removeAttribute('aria-keyshortcuts');
      }
    }

    function show(message = '') {
      report.textContent = message;
      report.hidden = !message;
    }

    async function change(item, next) {
      if (busy) return;
      const items = catalog();
      const blockers = byBinding(items);
      for (const binding of next ?? keys(item.id, {})) {
        const [first, second] = binding.split(' ');
        if (item.id === prefixID && second) return show(t('前綴只可以設為一組按鍵。'));
        for (const [other, owner] of blockers) {
          if (owner.id === item.id) continue;
          if (binding === other || (owner.id !== prefixID && second && first === other) ||
              (item.id !== prefixID && !second && other.startsWith(first + ' '))) {
            return show(t('快捷鍵已由「{name}」使用。', {name:owner.label}));
          }
        }
      }
      busy = true;
      try {
        overrides = await request({command:item.id, keys:next});
        editing = '';
        settingError = '';
        refreshHints();
        render();
      } catch (error) {
        show(error.message);
      } finally {
        busy = false;
      }
    }

    function button(label, run, accessibleLabel = '') {
      const node = document.createElement('button');
      node.className = 'btn';
      node.type = 'button';
      node.textContent = label;
      if (accessibleLabel) node.setAttribute('aria-label', accessibleLabel);
      node.onclick = run;
      return node;
    }

    function render() {
      const query = search.value.toLocaleLowerCase().trim();
      const output = document.createDocumentFragment();
      for (const item of catalog().values()) {
        const bindings = keys(item.id);
        if (query && ![item.label, item.category, item.id, ...bindings].join(' ').toLocaleLowerCase().includes(query)) continue;
        const row = document.createElement('div');
        row.className = 'shortcut-row';
        const name = document.createElement('div');
        const category = document.createElement('small');
        category.textContent = item.category + ' · ' + item.id;
        name.append(item.label, category);
        const keyList = document.createElement('div');
        keyList.className = 'shortcut-keys';
        for (const key of bindings) {
          const choice = document.createElement('span');
          const badge = document.createElement('kbd');
          badge.textContent = key;
          choice.append(badge, button('×', () => change(item, bindings.filter(binding => binding !== key)),
            t('刪除 {key}', {key})));
          keyList.append(choice);
        }
        if (!bindings.length) keyList.textContent = t('未綁定');
        const actions = document.createElement('div');
        actions.className = 'shortcut-row-actions';
        actions.append(button(t('綁定按鍵'), () => {
          editing = item.id;
          show();
          render();
          rows.querySelector('input')?.focus();
        }));
        if (Object.hasOwn(overrides, item.id)) actions.append(button(t('恢復預設'), () => change(item, null)));
        row.append(name, keyList, actions);
        if (item.id === editing) {
          const form = document.createElement('form');
          form.className = 'shortcut-edit';
          const input = document.createElement('input');
          input.placeholder = 'Ctrl+M F';
          input.setAttribute('aria-label', t('輸入快捷鍵'));
          let recorded = [];
          const record = button(t('錄製按鍵'), () => {
            recorded = [];
            input.value = '';
            input.readOnly = true;
            input.focus();
          });
          input.onkeydown = event => {
            if (!input.readOnly || event.isComposing || event.key === 'Tab' && !event.ctrlKey) return;
            if (event.key === 'Escape') {
              input.readOnly = false;
              event.preventDefault();
              return;
            }
            const stroke = eventStroke(event);
            if (!stroke || event.repeat) return;
            event.preventDefault();
            recorded.push(stroke);
            input.value = recorded.join(' ');
            if (recorded.length === 2 || item.id === prefixID) input.readOnly = false;
          };
          const submit = button(t('套用'), () => {});
          submit.type = 'submit';
          submit.onclick = null;
          form.onsubmit = event => {
            event.preventDefault();
            const key = normalize(input.value);
            if (!key) return show(t('請輸入有效嘅快捷鍵，例如 Ctrl+M F。'));
            change(item, [...new Set([...bindings, key])]);
          };
          form.append(input, record, submit, button(t('取消'), () => { editing = ''; show(); render(); }));
          row.append(form);
        }
        output.append(row);
      }
      rows.replaceChildren(output);
    }

    function cancelPrefix() {
      clearTimeout(timer);
      pending = '';
      prefixStatus.hidden = true;
    }

    function consume(event) {
      event.preventDefault();
      event.stopImmediatePropagation();
    }

    function run(item, event) {
      if (event.repeat && !item.repeat) return;
      if (item.nativeKey) {
        const parts = item.nativeKey.split('+');
        const key = parts.pop();
        const value = /^[A-Z]$/.test(key) && !parts.includes('Shift') ? key.toLowerCase() : key;
        const replay = new KeyboardEvent('keydown', {
          key:value, code:/^[A-Z]$/.test(key) ? 'Key' + key : key,
          bubbles:true, cancelable:true,
          ctrlKey:parts.includes('Ctrl'), altKey:parts.includes('Alt'),
          shiftKey:parts.includes('Shift'), metaKey:parts.includes('Meta'),
        });
        forwarded.add(replay);
        getView()?.contentDOM.dispatchEvent(replay);
      } else item.run?.(event);
    }

    document.addEventListener('keydown', event => {
      if (forwarded.has(event) || event.defaultPrevented || event.isComposing || event.getModifierState('AltGraph')) return;
      const modal = document.querySelector('dialog[open]');
      const stroke = eventStroke(event);
      if (!stroke) return;
      const first = normalize(stroke);
      const closesApplication = first === 'Ctrl+W' || first === 'Ctrl+Q';
      if (modal && modal.id !== 'command-palette') {
        cancelPrefix();
        if (closesApplication && modal.id !== 'shortcut-settings') consume(event);
        return;
      }
      if (!first && !pending) return;
      const items = catalog(false);
      const bindings = byBinding(items);
      const binding = pending ? normalize(pending + ' ' + stroke) : first;
      const item = bindings.get(binding);
      if (pending) {
        cancelPrefix();
        consume(event);
        if (event.key === 'Escape' || !item || item.id === prefixID) return;
      } else if (!modal && first && (item?.id === prefixID || [...bindings.keys()].some(key => key.startsWith(first + ' ')))) {
        consume(event);
        if (event.repeat) return;
        pending = first;
        prefixStatus.textContent = t('{key}，等緊下一個按鍵…', {key:first});
        prefixStatus.hidden = false;
        timer = setTimeout(cancelPrefix, 2000);
        return;
      } else {
        if (!item) {
          // CodeMirror also has built-in bindings. Prevent a removed managed
          // binding from falling through inside the editor.
          if (closesApplication || (!modal && getView()?.contentDOM.contains(event.target) &&
              [...items.values()].some(command => command.editorBinding && keys(command.id, {}).includes(first)))) consume(event);
          return;
        }
        if ((modal && !['open-command-palette', 'quick-open'].includes(item.id)) || item.accepts && !item.accepts(event)) return;
        if (item.nativeKey === first) return;
        consume(event);
      }
      if (!item.accepts || item.accepts(event)) run(item, event);
    }, {capture:true});

    window.addEventListener('blur', cancelPrefix);
    search.oninput = render;
    dialog.addEventListener('close', () => { editing = ''; });
    byId('menu-shortcut-settings').onclick = () => {
      if (dialog.open) return;
      search.value = '';
      show(settingError);
      render();
      dialog.showModal();
    };
    refreshHints();
  }

  window.asuEditorShortcuts = {mount};
})();
