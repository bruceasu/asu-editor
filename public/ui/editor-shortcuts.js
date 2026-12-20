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

  function mount(getView, fresh, open, position) {
    const editorKeys = new Map([['n', fresh], ['o', open], ['g', position]]);
    document.addEventListener('keydown', event => {
      if (event.defaultPrevented || event.isComposing || event.getModifierState('AltGraph') ||
          event.shiftKey || event.metaKey || document.querySelector('dialog[open], .cherry-shortcut-key-config-panel:focus-within')) return;
      const letter = event.key.toLowerCase();
      if (event.ctrlKey && !event.altKey) {
        const button = editorKeys.get(letter);
        if (!button || button.disabled) return;
        event.preventDefault();
        event.stopPropagation();
        if (!event.repeat) button.click();
      } else if (event.altKey && !event.ctrlKey) {
        const chord = cursorKeys.get(letter) ||
          (!/^[a-z]$/.test(letter) && event.code.startsWith('Key') && cursorKeys.get(event.code.slice(3).toLowerCase()));
        if (!chord) return;
        const view = getView();
        if (!view?.contentDOM.contains(event.target)) return;
        event.preventDefault();
        event.stopPropagation();
        apply(view, chord[1], chord[2]);
      }
    }, {capture:true});
  }

  function list() {
    const {t} = window.asuI18n;
    const list = document.createElement('ul');
    list.className = 'app-shortcuts';
    list.setAttribute('aria-label', t('編輯器內置快捷鍵'));
    for (const [key, label] of [
      ['Ctrl+N', '新增'], ['Ctrl+O', '開啟'], ['Ctrl+G', '跳到指定行…'],
      ...Array.from(cursorKeys, ([key, [label]]) => ['Alt+' + key.toUpperCase(), label]),
    ]) {
      const row = document.createElement('li');
      const shortcut = document.createElement('kbd');
      shortcut.textContent = key;
      row.append(shortcut, ' ', t(label));
      list.append(row);
    }
    return list;
  }

  window.asuEditorShortcuts = {mount, list};
})();
