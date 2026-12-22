(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);
  function fileAddress(value, scheme) {
    const path = value.replaceAll('\\', '/');
    if (!/^(?:[a-z]:\/|\/)/i.test(path)) return value;
    const encoded = path.split('/').map((part, index) =>
      index === 0 && /^[a-z]:$/i.test(part) ? part : encodeURIComponent(part)).join('/');
    return scheme + '://' + (encoded.startsWith('/') ? encoded : '/' + encoded);
  }

  function mount({request, openQuery, canChooseFile, commands}) {
    const dialog = byId('database-dialog');
    const profiles = byId('database-profile'), kind = byId('database-kind');
    const address = byId('database-address'), name = byId('database-name');
    const example = byId('database-example'), template = byId('database-template');
    const format = byId('database-output-format'), file = byId('database-output-file');
    const affected = byId('database-affected'), affectedField = byId('database-affected-field');
    const browse = byId('database-browse'), status = byId('database-status');
    const drafts = new Map();
    let profileList = [], profileRequest;
    const providers = new Map();
    for (const command of commands) {
      if (command.workflow === 'database' && command.query && !providers.has(command.driver)) {
        providers.set(command.driver, {...command.query, scheme:command.schemes[0]});
      }
    }
    kind.replaceChildren(...[...providers].map(([id, provider]) => new Option(t(provider.label), id)));
    if (providers.has('sqlite')) kind.value = 'sqlite';
    let activeKind = kind.value, manualKind = kind.value;

    function renderTemplate() {
      const provider = providers.get(activeKind);
      if (!provider) return;
      const prefix = provider.comment;
      const headers = [];
      if (profiles.value) {
        headers.push('@profile ' + profiles.value);
      } else {
        let connection = address.value.trim() || address.placeholder;
        if (provider.file) connection = fileAddress(connection, provider.scheme);
        headers.push('@connect ' + connection);
        if (provider.database && name.value.trim()) headers.push('@database ' + name.value.trim());
      }
      headers.push('@output ' + format.value);
      if (file.value.trim()) headers.push('@file ' + file.value.trim());
      if (!affectedField.hidden && affected.checked) headers.push('@mode affected');
      template.value = headers.map(header => prefix + ' ' + header).join('\n') + '\n\n' + example.value + '\n';
    }

    function setKind(next) {
      const provider = providers.get(next);
      if (!provider) return;
      if (next !== activeKind) {
        drafts.set(activeKind, {address:address.value, name:name.value});
        activeKind = next;
        const draft = drafts.get(next);
        address.value = draft?.address ?? '';
        name.value = draft?.name ?? '';
      }
      kind.value = activeKind;
      const direct = !profiles.value;
      kind.disabled = !direct;
      address.type = provider.file ? 'text' : 'password';
      address.placeholder = (/^Win/.test(navigator.platform) && provider.windowsAddress) || provider.address;
      byId('database-address-label').textContent = t(provider.file ? 'SQLite 檔案路徑' : '連線網址');
      byId('database-address-field').hidden = !direct;
      browse.hidden = !direct || !provider.file || !canChooseFile;
      byId('database-name-field').hidden = !direct || !provider.database;
      affectedField.hidden = !provider.affected;
      affected.checked = false;
      const examples = provider.examples || {};
      example.replaceChildren(...Object.entries(examples).map(([label, value]) => new Option(t(label), value)));
      if (examples['查詢資料']) example.value = examples['查詢資料'];
      renderTemplate();
    }

    function applyProfile() {
      setKind(profileList.find(profile => profile.id === profiles.value)?.kind || manualKind);
    }

    async function loadProfiles() {
      profileRequest?.abort();
      const controller = profileRequest = new AbortController();
      try {
        const response = await request(undefined, controller.signal);
        const list = await response.json();
        if (controller.signal.aborted) return;
        const previous = profiles.value;
        profileList = list.filter(profile => providers.has(profile.kind));
        profiles.replaceChildren(new Option(t('手動連線'), ''), ...profileList.map(p => new Option(p.label, p.id)));
        if (profileList.some(profile => profile.id === previous)) profiles.value = previous;
        byId('database-profile-field').hidden = profileList.length === 0;
        applyProfile();
      } catch (error) {
        if (!controller.signal.aborted) status.textContent = error.message;
      }
    }

    function open(defaultKind) {
      if (dialog.open) return;
      status.textContent = '';
      if (defaultKind && [...kind.options].some(option => option.value === defaultKind)) {
        profiles.value = '';
        setKind(manualKind = defaultKind);
      }
      applyProfile();
      dialog.showModal();
      loadProfiles();
    }
    byId('open-database').onclick = () => open();
    byId('database-close').onclick = () => dialog.close();
    dialog.addEventListener('close', () => profileRequest?.abort());
    kind.onchange = () => setKind(manualKind = kind.value);
    profiles.onchange = applyProfile;
    for (const field of [address, name, format, file, affected]) {
      field.addEventListener('input', renderTemplate);
    }
    example.onchange = () => {
      if (!affectedField.hidden) affected.checked = !example.value.startsWith('SELECT ');
      renderTemplate();
    };
    browse.onclick = async () => {
      browse.disabled = true;
      try {
        const response = await request({action:'choose-sqlite'});
        if (response.status !== 204 && dialog.open && providers.get(activeKind)?.file && !profiles.value) {
          address.value = (await response.json()).path;
          renderTemplate();
        }
      } catch (error) {
        if (dialog.open) status.textContent = error.message;
      } finally {
        browse.disabled = false;
      }
    };
    byId('database-new-query').onclick = () => {
      const extension = providers.get(activeKind)?.extension;
      if (!extension) return;
      dialog.close();
      openQuery(extension, template.value);
    };
    byId('database-copy-template').onclick = async () => {
      try {
        await navigator.clipboard.writeText(template.value);
        status.textContent = t('範本已複製。');
      } catch (error) {
        status.textContent = error.message;
        template.select();
      }
    };
    return {open};
  }

  window.asuDatabase = {mount};
})();
