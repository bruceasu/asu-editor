(() => {
  const preference = 'asu-editor:interface-language';
  const fallback = 'en';
  const settings = window.asuLanguageSettings || {};
  const catalog = settings.catalog || {};
  const picker = document.getElementById('interface-language');
  const normalize = code => code.trim().split(/[.@]/, 1)[0].replaceAll('_', '-').toLowerCase();
  const languageIDs = new Map(Object.keys(catalog).map(id => [normalize(id), id]));

  function detectLanguage() {
    const code = normalize(settings.systemLanguage || navigator.language || '');
    if (languageIDs.has(code)) return languageIDs.get(code);
    const [base, ...parts] = code.split('-');
    if (base === 'zh') {
      const region = parts.find(part => /^[a-z]{2}$/.test(part));
      const target = parts.includes('hans') ? 'zh-cn'
        : region === 'hk' || region === 'mo' ? 'zh-hk'
        : parts.includes('hant') || region === 'tw' ? 'zh-tw' : 'zh-cn';
      return languageIDs.get(target) || languageIDs.get(base) || fallback;
    }
    while (parts.length) {
      parts.pop();
      const id = languageIDs.get([base, ...parts].join('-'));
      if (id) return id;
    }
    return fallback;
  }

  let saved = null;
  try {
    saved = localStorage.getItem(preference);
  } catch {}
  const language = saved
    ? languageIDs.get(normalize(saved) === 'zh-hant' ? 'zh-hk' : normalize(saved)) || fallback
    : detectLanguage();

  const locale = catalog[language] || {};
  const messages = locale.messages || {};
  const fallbackMessages = catalog[fallback]?.messages || {};

  function t(message, values) {
    const translated = Object.hasOwn(messages, message) ? messages[message]
      : Object.hasOwn(fallbackMessages, message) ? fallbackMessages[message] : message;
    return values ? translated.replace(/\{(\w+)\}/g, (token, name) => values[name] ?? token) : translated;
  }

  document.documentElement.lang = language.replaceAll('_', '-');
  if (Object.keys(catalog).length) {
    picker.replaceChildren(...Object.entries(catalog).map(([id, data]) => {
      const option = new Option(data.name, id);
      option.translate = false;
      return option;
    }));
    picker.value = language;
  }

  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    const message = node.nodeValue.trim();
    if ((Object.hasOwn(messages, message) || Object.hasOwn(fallbackMessages, message)) &&
        !node.parentElement.closest('[translate=no], script, style, textarea, code')) {
      node.nodeValue = node.nodeValue.replace(message, () => t(message));
    }
  }
  for (const element of document.querySelectorAll('[aria-label], [title], [placeholder]')) {
    for (const attribute of ['aria-label', 'title', 'placeholder']) {
      const message = element.getAttribute(attribute);
      if (message !== null && (Object.hasOwn(messages, message) || Object.hasOwn(fallbackMessages, message))) {
        element.setAttribute(attribute, t(message));
      }
    }
  }

  function saveLanguage(next) {
    if (!Object.hasOwn(catalog, next) || next === language) return false;
    try {
      localStorage.setItem(preference, next);
      return true;
    } catch {
      picker.value = language;
      return false;
    }
  }

  window.asuI18n = {
    language, t, saveLanguage,
    sourcePhrases:locale.source || {},
    cherryLocale:locale.cherryBase || 'en_US',
    cherryMessages:locale.cherry || {},
  };
})();
