(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);
  const examples = {
    sql: {
      '建立表格': 'CREATE TABLE IF NOT EXISTS asu_demo (id INTEGER PRIMARY KEY, name VARCHAR(100));',
      '新增資料': "INSERT INTO asu_demo (id, name) VALUES (1, 'Ada');",
      '查詢資料': 'SELECT id, name FROM asu_demo ORDER BY id;',
      '更新資料': "UPDATE asu_demo SET name = 'Grace' WHERE id = 1;",
      '刪除資料': 'DELETE FROM asu_demo WHERE id = 1;',
    },
    redis: {
      '新增資料': 'SET asu:demo "Hello Redis" NX',
      '查詢資料': 'GET asu:demo',
      '更新資料': 'SET asu:demo "New value" XX',
      '刪除資料': 'DEL asu:demo',
    },
    mongo: {
      '新增資料': '{"insert":"asu_demo","documents":[{"_id":1,"name":"Ada"}]}',
      '查詢資料': '{"find":"asu_demo","filter":{},"sort":{"_id":1},"limit":100}',
      '更新資料': '{"update":"asu_demo","updates":[{"q":{"_id":1},"u":{"$set":{"name":"Grace"}}}]}',
      '刪除資料': '{"delete":"asu_demo","deletes":[{"q":{"_id":1},"limit":1}]}',
    },
  };
  const addresses = {
    sqlite: /^Win/.test(navigator.platform) ? 'sqlite:///C:/notes/demo.sqlite' : 'sqlite:///home/me/demo.sqlite',
    postgres: 'postgresql://user@localhost:5432/mydb',
    mysql: 'mysql://user@localhost:3306/mydb',
    redis: 'redis://localhost:6379/0',
    mongo: 'mongodb://localhost:27017/mydb',
  };

  function sqliteAddress(value) {
    const path = value.replaceAll('\\', '/');
    if (!/^(?:[a-z]:\/|\/)/i.test(path)) return value;
    const encoded = path.split('/').map((part, index) =>
      index === 0 && /^[a-z]:$/i.test(part) ? part : encodeURIComponent(part)).join('/');
    return 'sqlite://' + (encoded.startsWith('/') ? encoded : '/' + encoded);
  }

  function mount({request, openQuery, canChooseFile}) {
    const dialog = byId('database-dialog');
    const profiles = byId('database-profile'), kind = byId('database-kind');
    const address = byId('database-address'), name = byId('database-name');
    const example = byId('database-example'), template = byId('database-template');
    const format = byId('database-output-format'), file = byId('database-output-file');
    const affected = byId('database-affected'), affectedField = byId('database-affected-field');
    const browse = byId('database-browse'), status = byId('database-status');
    const drafts = new Map();
    let profileList = [], profileRequest;
    let activeKind = kind.value, manualKind = kind.value;

    function renderTemplate() {
      const prefix = activeKind === 'redis' ? '#' : activeKind === 'mongo' ? '//' : '--';
      const headers = [];
      if (profiles.value) {
        headers.push('@profile ' + profiles.value);
      } else {
        let connection = address.value.trim() || addresses[activeKind];
        if (activeKind === 'sqlite') connection = sqliteAddress(connection);
        headers.push('@connect ' + connection);
        if (activeKind === 'mongo' && name.value.trim()) headers.push('@database ' + name.value.trim());
      }
      headers.push('@output ' + format.value);
      if (file.value.trim()) headers.push('@file ' + file.value.trim());
      if (!affectedField.hidden && affected.checked) headers.push('@mode affected');
      template.value = headers.map(header => prefix + ' ' + header).join('\n') + '\n\n' + example.value + '\n';
    }

    function setKind(next) {
      if (next !== activeKind) {
        drafts.set(activeKind, {address:address.value, name:name.value});
        activeKind = next;
        const draft = drafts.get(next);
        address.value = draft?.address ?? '';
        name.value = draft?.name ?? '';
      }
      kind.value = activeKind;
      const direct = !profiles.value;
      const sqlite = activeKind === 'sqlite';
      const mongo = activeKind === 'mongo';
      const sql = !mongo && activeKind !== 'redis';
      kind.disabled = !direct;
      address.type = sqlite ? 'text' : 'password';
      address.placeholder = addresses[activeKind];
      byId('database-address-label').textContent = t(sqlite ? 'SQLite 檔案路徑' : '連線網址');
      byId('database-address-field').hidden = !direct;
      browse.hidden = !direct || !sqlite || !canChooseFile;
      byId('database-name-field').hidden = !direct || !mongo;
      affectedField.hidden = !sql;
      affected.checked = false;
      const commands = examples[sql ? 'sql' : activeKind];
      example.replaceChildren(...Object.keys(commands).map(key => new Option(t(key), commands[key])));
      example.value = commands['查詢資料'];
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
        profileList = list;
        profiles.replaceChildren(new Option(t('手動連線'), ''), ...list.map(p => new Option(p.label, p.id)));
        if (list.some(profile => profile.id === previous)) profiles.value = previous;
        byId('database-profile-field').hidden = list.length === 0;
        applyProfile();
      } catch (error) {
        if (!controller.signal.aborted) status.textContent = error.message;
      }
    }

    byId('open-database').onclick = () => {
      if (dialog.open) return;
      status.textContent = '';
      applyProfile();
      dialog.showModal();
      loadProfiles();
    };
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
        if (response.status !== 204 && dialog.open && activeKind === 'sqlite' && !profiles.value) {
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
      const extension = activeKind === 'redis' || activeKind === 'mongo' ? activeKind : 'sql';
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
  }

  window.asuDatabase = {mount};
})();
