(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);

  const windowsTemplates = [
    {id:'powershell7', name:'PowerShell 7', executable:'pwsh.exe', args:['-NoLogo']},
    {id:'powershell', name:'Windows PowerShell 5.1', executable:'powershell.exe', args:['-NoLogo']},
    {id:'cmd', name:'Command Prompt', executable:'cmd.exe'},
    {id:'git-bash', name:'Git Bash', executable:'C:\\Program Files\\Git\\bin\\bash.exe', args:['--login', '-i']},
    {id:'ubuntu', name:'Ubuntu (WSL)', executable:'wsl.exe', args:['--distribution', 'Ubuntu']},
  ];
  const linuxTemplates = [
    {id:'bash', name:'Bash', executable:'bash', args:['-i']},
    {id:'zsh', name:'Zsh', executable:'zsh', args:['-i']},
  ];

  function mount({load, edit}) {
    const dialog = byId('terminal-profile-dialog');
    const defaults = byId('terminal-profile-default'), choose = byId('terminal-profile-edit');
    const templates = byId('terminal-profile-template'), form = byId('terminal-profile-form');
    const id = byId('terminal-profile-id'), name = byId('terminal-profile-name');
    const exe = byId('terminal-profile-exe'), args = byId('terminal-profile-args');
    const directory = byId('terminal-profile-directory'), remove = byId('terminal-profile-remove');
    const submit = form.querySelector('[type=submit]'), status = byId('terminal-profile-status');
    let catalog;
    let busy = false;

    function report(message) {
      status.textContent = message;
      status.hidden = !message;
    }

    function fill(profile) {
      id.value = profile?.id || '';
      id.readOnly = Boolean(profile);
      name.value = profile?.name || '';
      exe.value = profile?.executable || '';
      args.value = JSON.stringify(profile?.args || []);
      directory.value = profile?.startingDirectory || '';
      templates.value = '';
      templates.disabled = Boolean(profile);
      remove.disabled = !profile?.custom;
    }

    function render(result, selected = '') {
      catalog = result;
      const options = () => result.profiles.map(profile => new Option(profile.name, profile.id));
      defaults.replaceChildren(new Option(t('自動揀選'), ''), ...options());
      defaults.value = result.profiles.some(profile => profile.id === result.configuredDefault) ? result.configuredDefault : '';
      choose.replaceChildren(new Option(t('新增設定檔'), ''), ...options());
      choose.value = result.profiles.some(profile => profile.id === selected) ? selected : '';
      const presets = result.platform === 'windows' ? windowsTemplates : linuxTemplates;
      templates.replaceChildren(new Option(t('選擇範本'), ''), ...presets.map(profile => new Option(profile.name, profile.id)));
      fill(result.profiles.find(profile => profile.id === choose.value));
      defaults.disabled = choose.disabled = submit.disabled = false;
    }

    async function update(change, selected) {
      if (busy) return;
      busy = true;
      defaults.disabled = choose.disabled = submit.disabled = remove.disabled = true;
      report('');
      try {
        render(await edit(change), selected);
        report(t('終端機設定檔已儲存。'));
      } catch (error) {
        if (catalog) {
          defaults.value = catalog.profiles.some(profile => profile.id === catalog.configuredDefault) ? catalog.configuredDefault : '';
          defaults.disabled = choose.disabled = submit.disabled = false;
          remove.disabled = !catalog.profiles.find(profile => profile.id === choose.value)?.custom;
        }
        report(error.message);
      } finally {
        busy = false;
      }
    }

    byId('terminal-manage-profiles').onclick = async () => {
      dialog.showModal();
      defaults.disabled = choose.disabled = templates.disabled = submit.disabled = remove.disabled = true;
      report('');
      try {
        render(await load());
      } catch (error) {
        report(error.message);
      }
    };
    byId('terminal-profile-done').onclick = () => dialog.close();
    defaults.onchange = () => update({action:'default', id:defaults.value}, choose.value);
    choose.onchange = () => fill(catalog.profiles.find(profile => profile.id === choose.value));
    templates.onchange = () => {
      const presets = catalog.platform === 'windows' ? windowsTemplates : linuxTemplates;
      const preset = presets.find(profile => profile.id === templates.value);
      if (!preset) return;
      const existing = catalog.profiles.find(profile => profile.id === preset.id);
      let candidate = preset.id;
      for (let n = 2; catalog.profiles.some(profile => profile.id === candidate); n++) {
        candidate = preset.id + '-' + n;
      }
      id.value = candidate;
      name.value = preset.name;
      exe.value = existing?.executable || preset.executable;
      args.value = JSON.stringify(preset.args || []);
      directory.value = '';
    };
    form.onsubmit = event => {
      event.preventDefault();
      let parsed;
      try {
        parsed = JSON.parse(args.value.trim() || '[]');
        if (!Array.isArray(parsed) || !parsed.every(value => typeof value === 'string')) throw Error();
      } catch {
        report(t('參數必須係 JSON 字串陣列。'));
        return;
      }
      update({action:'save', profile:{id:id.value.trim(), name:name.value.trim(), executable:exe.value.trim(),
        args:parsed, startingDirectory:directory.value.trim()}}, id.value.trim());
    };
    remove.onclick = () => update({action:'remove', id:choose.value}, '');
  }

  window.asuTerminalProfiles = {mount};
})();
