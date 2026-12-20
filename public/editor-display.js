(() => {
  const {t} = window.asuI18n;
  const storageKey = 'asu-editor:display';
  const latinRange = 'U+0020-024F,U+1D00-1EFF,U+2C60-2C7F,U+A720-A7FF,U+AB30-AB6F';
  const cjkRange = 'U+1100-11FF,U+2E80-2FFF,U+3000-33FF,U+3400-4DBF,U+4E00-9FFF,U+A960-A97F,U+AC00-D7FF,U+F900-FAFF,U+FE10-FE6F,U+FF00-FFEF,U+1AFF0-1B16F,U+20000-323AF';
  const cyrillicRange = 'U+0400-052F,U+1C80-1C8F,U+2DE0-2DFF,U+A640-A69F';
  const cjkFamilies = {
    HAN_T:['Noto Sans CJK TC', 'Noto Sans TC', 'Microsoft JhengHei', 'PingFang TC'],
    HAN_HK:['Noto Sans CJK HK', 'Noto Sans HK', 'PingFang HK', 'Microsoft JhengHei'],
    HAN_S:['Noto Sans CJK SC', 'Noto Sans SC', 'Microsoft YaHei', 'PingFang SC'],
    Japanese:['Noto Sans CJK JP', 'Noto Sans JP', 'Yu Gothic', 'Meiryo', 'Hiragino Sans'],
  };
  const genericFamilies = {
    'system-ui':['Segoe UI', 'Cantarell', 'Arial', 'Noto Sans'],
    'sans-serif':['Arial', 'Noto Sans', 'DejaVu Sans'],
    serif:['Times New Roman', 'Noto Serif', 'DejaVu Serif'],
    monospace:['Consolas', 'Menlo', 'DejaVu Sans Mono', 'Noto Sans Mono'],
  };

  function mountDisplaySettings(root, measureEditor, getSystemFonts) {
    const dialog = document.getElementById('display-settings');
    const source = document.getElementById('source-font');
    const preview = document.getElementById('preview-font');
    const latin = document.getElementById('latin-font'), cjk = document.getElementById('cjk-font');
    const variant = document.getElementById('cjk-font-variant');
    const fontList = document.getElementById('editor-fonts');
    const discover = document.getElementById('discover-fonts');
    const discoveryStatus = document.getElementById('font-discovery-status');
    const picker = document.getElementById('font-picker');
    const fontQuery = document.getElementById('font-query');
    const fontMatches = document.getElementById('font-matches');
    const fontApply = document.getElementById('font-apply');
    const fontNoMatches = document.getElementById('font-no-matches');
    const presets = Array.from(fontList.options, option => ({
      name:option.value, label:option.label || option.value,
    }));
    let fontChoices = presets;
    let fontTarget;
    const fontFaceNames = new Map();
    const style = document.createElement('style');
    document.head.append(style);
    const zoom = document.getElementById('editor-zoom');
    const percentage = document.getElementById('editor-zoom-value');
    const reset = document.getElementById('reset-editor-zoom');

    function rule(alias, families, range) {
      const names = families.flatMap(family => [...(fontFaceNames.get(family) || []), family, `${family} Regular`]);
      const sources = [...new Set(names)].map(name => `local(${CSS.escape(name)})`).join(',');
      return `@font-face{font-family:${alias};src:${sources};unicode-range:${range};font-display:swap}`;
    }

    function apply() {
      const preferred = cjkFamilies[variant.value];
      const overrides = [];
      const rules = preferred.map((family, index) => rule(`ASU_CJK_${index}`, [family], cjkRange));
      rules.push(rule('ASU_Cyrillic', ['Segoe UI', 'Arial', 'Noto Sans', 'DejaVu Sans'], cyrillicRange));
      for (const [input, alias, range] of [[latin, 'ASU_Latin_Override', latinRange], [cjk, 'ASU_CJK_Override', cjkRange]]) {
        const font = input.value.trim();
        if (!font) continue;
        rules.push(rule(alias, Object.hasOwn(genericFamilies, font) ? genericFamilies[font] : [font], range));
        overrides.push(alias);
      }
      style.textContent = rules.join('\n');
      const fallback = [...preferred.map((_, index) => `ASU_CJK_${index}`), 'ASU_Cyrillic', 'system-ui', 'Arial', '"Noto Sans"', '"DejaVu Sans"',
        ...[...new Set([...Object.values(cjkFamilies).flat(), 'Noto Sans CJK KR'])].map(name => CSS.escape(name)),
        '"Segoe UI Emoji"', '"Noto Color Emoji"', 'sans-serif'];
      for (const [property, input] of [['--source-font', source], ['--preview-font', preview]]) {
        const font = input.value.trim();
        root.style.setProperty(property, [...overrides, ...(font ? [CSS.escape(font)] : []), ...fallback].join(', '));
      }
      root.style.setProperty('--reading-zoom', String(Number(zoom.value) / 100));
      percentage.value = `${zoom.value}%`;
      zoom.setAttribute('aria-valuetext', percentage.value);
      reset.disabled = zoom.value === '100';
      measureEditor();
    }

    function save() {
      apply();
      try {
        localStorage.setItem(storageKey, JSON.stringify({
          sourceFont:source.value.trim(), previewFont:preview.value.trim(), zoom:Number(zoom.value),
          latinFont:latin.value.trim(), cjkFont:cjk.value.trim(), cjkVariant:variant.value,
          faces: [latin.value.trim(), cjk.value.trim()].map(font => [font, fontFaceNames.get(font)]),
        }));
      } catch {}
    }

    function setZoom(value) {
      zoom.value = String(value);
      save();
    }

    document.getElementById('open-display-settings').onclick = () => dialog.showModal();
    source.oninput = preview.oninput = latin.oninput = cjk.oninput = zoom.oninput = save;
    variant.onchange = save;
    reset.onclick = () => {
      setZoom(100);
      zoom.focus();
    };
    function renderFontPicker(selected = fontMatches.value) {
      const query = fontQuery.value.trim().toLocaleLowerCase();
      const matching = fontChoices.filter(({name, label}) =>
        name.toLocaleLowerCase().includes(query) || label.toLocaleLowerCase().includes(query));
      fontMatches.replaceChildren(...matching.map(({name, label}) => new Option(label, name)));
      fontMatches.selectedIndex = Math.max(0, matching.findIndex(choice => choice.name === selected));
      fontApply.disabled = !matching.length;
      fontNoMatches.hidden = Boolean(matching.length);
    }

    for (const button of dialog.querySelectorAll('[data-font-picker]')) {
      button.onclick = () => {
        fontTarget = document.getElementById(button.dataset.fontPicker);
        fontQuery.value = '';
        renderFontPicker(fontTarget.value);
        picker.showModal();
        fontQuery.focus();
      };
    }
    fontQuery.oninput = () => renderFontPicker();
    fontQuery.onkeydown = event => {
      if (event.key !== 'ArrowDown' || !fontMatches.options.length) return;
      event.preventDefault();
      fontMatches.focus();
    };
    const pickerForm = picker.querySelector('form');
    fontMatches.ondblclick = () => pickerForm.requestSubmit();
    pickerForm.onsubmit = event => {
      event.preventDefault();
      if (fontApply.disabled) return;
      fontTarget.value = fontMatches.value;
      save();
      picker.close();
    };
    document.getElementById('font-cancel').onclick = () => picker.close();

    async function loadSystemFonts(allowBrowser) {
      discover.disabled = true;
      discoveryStatus.textContent = t('讀取中…');
      try {
        let families;
        let browserFonts = false;
        try {
          families = await getSystemFonts();
          if (!Array.isArray(families) || !families.some(name => typeof name === 'string' && name.trim())) {
            throw Error('No system font families');
          }
        }
        catch (error) {
          if (!allowBrowser || typeof window.queryLocalFonts !== 'function') throw error;
          const fonts = await window.queryLocalFonts();
          browserFonts = true;
          families = fonts.map(font => font.family);
          for (const font of fonts) {
            if (!fontFaceNames.has(font.family) || /^(regular|normal|book)$/i.test(font.style)) {
              fontFaceNames.set(font.family, [font.postscriptName, font.fullName].filter(Boolean));
            }
          }
        }
        const discovered = [...new Set(families.filter(name => typeof name === 'string' && name.trim()).map(name => name.trim()))]
          .sort((a, b) => a.localeCompare(b));
        if (!discovered.length) throw Error('No system font families');
        const known = new Set(presets.map(({name}) => name));
        fontChoices = [...presets, ...discovered.filter(name => !known.has(name)).map(name => ({name, label:name}))];
        fontList.replaceChildren(...fontChoices.map(({name, label}) => new Option(label, name)));
        if (picker.open) renderFontPicker();
        discoveryStatus.textContent = t('已讀取 {count} 個字體家族。', {count:discovered.length});
        if (browserFonts) save();
      } catch {
        discoveryStatus.textContent = !allowBrowser && typeof window.queryLocalFonts === 'function'
          ? t('開啟設定後可手動讀取系統字體。')
          : t('未能讀取系統字體，可以手動輸入字體名稱。');
      }
      finally { discover.disabled = false; }
    }
    discover.onclick = () => loadSystemFonts(true);

    try {
      const settings = JSON.parse(localStorage.getItem(storageKey)) || {};
      if (typeof settings.sourceFont === 'string') source.value = settings.sourceFont.slice(0, source.maxLength);
      if (typeof settings.previewFont === 'string') preview.value = settings.previewFont.slice(0, preview.maxLength);
      if (typeof settings.latinFont === 'string') latin.value = settings.latinFont.slice(0, latin.maxLength);
      if (typeof settings.cjkFont === 'string') cjk.value = settings.cjkFont.slice(0, cjk.maxLength);
      if (Object.hasOwn(cjkFamilies, settings.cjkVariant)) variant.value = settings.cjkVariant;
      if (Array.isArray(settings.faces)) for (const [font, faces] of settings.faces) {
        if (typeof font === 'string' && Array.isArray(faces)) fontFaceNames.set(font, faces.filter(face => typeof face === 'string'));
      }
      if (Number.isFinite(settings.zoom)) zoom.value = String(settings.zoom);
    } catch {}
    apply();
    loadSystemFonts(false);

    return function zoomCommands(all = false) {
      const value = Number(zoom.value);
      const step = Number(zoom.step);
      return [
        {label:t('放大文字'), keywords:'zoom in 放大 縮放 缩放', value:value + step, enabled:value < Number(zoom.max)},
        {label:t('縮小文字'), keywords:'zoom out 縮小 缩小 縮放 缩放', value:value - step, enabled:value > Number(zoom.min)},
        {label:t('重設文字縮放'), keywords:'reset zoom 還原 缩放', value:100, enabled:value !== 100},
      ].filter(item => all || item.enabled).map(item => ({
        label:item.label, category:t('設定'), keywords:item.keywords, run: () => setZoom(item.value),
      }));
    };
  }

  window.asuDisplay = {mountDisplaySettings};
})();
