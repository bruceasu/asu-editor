(() => {
  const {t} = window.asuI18n;
  const byId = id => document.getElementById(id);
  const vendor = '/ui/vendor/xterm-6.0.0/';
  const encoder = new TextEncoder();
  let assets;

  function loadScript(path) {
    return new Promise((resolve, reject) => {
      const script = document.createElement('script');
      script.src = vendor + path;
      script.onload = resolve;
      script.onerror = () => {
        script.remove();
        reject(Error(t('終端機連線未能建立。')));
      };
      document.head.append(script);
    });
  }

  function loadAssets() {
    assets ??= (window.Terminal ? Promise.resolve() : loadScript('xterm.js'))
      .then(() => window.FitAddon ? undefined : loadScript('addon-fit.js'))
      .catch(error => { assets = undefined; throw error; });
    return assets;
  }

  function mount({request, requestProfiles, getGrant, onLayout, restoreFocus}) {
    const panel = byId('terminal-panel'), tabs = byId('terminal-tabs'), container = byId('terminal-groups');
    const toggle = byId('toggle-terminal'), status = byId('terminal-status');
    const newButton = byId('terminal-new'), closeButton = byId('terminal-close');
    const splitSide = byId('terminal-split-side'), splitStack = byId('terminal-split-stack');
    const profilePicker = byId('terminal-profile');
    const groups = [];
    let group;
    let nextTab = 0;
    let count = 0;
    let fitFrame;
    let previousFocus;
    let profileList;
    let profilesPending;
    let profilesError = '';

    function installProfiles(result, selectDefault = false) {
      const previous = profilePicker.value;
      profileList = result;
      profilesError = '';
      profilePicker.replaceChildren(...result.profiles.map(profile => new Option(profile.name, profile.id)));
      profilePicker.value = !selectDefault && result.profiles.some(profile => profile.id === previous)
        ? previous : result.defaultProfile;
      update();
      return result;
    }

    function loadProfiles() {
      profilesPending ??= requestProfiles()
        .then(result => installProfiles(result))
        .catch(error => { profilesError = error.message; throw error; })
        .finally(() => { profilesPending = undefined; update(); });
      return profilesPending;
    }

    window.asuTerminalProfiles.mount({
      load:loadProfiles,
      edit:async change => installProfiles(await requestProfiles(change), change.action === 'default'),
    });

    function fitVisible() {
      cancelAnimationFrame(fitFrame);
      fitFrame = requestAnimationFrame(() => {
        if (panel.hidden) return;
        for (const pane of group?.panes || []) {
          if (pane.node.clientWidth > 10 && pane.node.clientHeight > 10) pane.fit?.fit();
        }
      });
    }

    const paneResize = new ResizeObserver(fitVisible);
    new ResizeObserver(onLayout).observe(panel);

    function update() {
      for (const item of groups) {
        item.tab.setAttribute('aria-pressed', String(item === group));
        item.tab.textContent = t('終端機 {number}', {number:item.number}) + ' · ' + item.active.profileName;
        item.node.hidden = item !== group;
        for (const pane of item.panes) pane.node.classList.toggle('active', item === group && pane === item.active);
      }
      status.textContent = group?.active?.status || profilesError;
      status.hidden = !status.textContent;
      profilePicker.disabled = !profileList;
      newButton.disabled = !profileList || count >= 12;
      splitSide.disabled = splitStack.disabled = newButton.disabled || !group?.active;
      closeButton.disabled = !group?.active;
      fitVisible();
    }

    function setStatus(pane, message) {
      if (pane.status === message) return;
      pane.status = message;
      if (group?.active === pane) update();
    }

    function select(item, pane, focus = true) {
      group = item;
      item.active = pane;
      update();
      if (focus) pane.terminal?.focus();
    }

    function size(terminal) {
      return {cols:Math.max(2, Math.min(500, terminal.cols)), rows:Math.max(2, Math.min(300, terminal.rows))};
    }

    async function connect(pane) {
      try {
        await loadAssets();
        if (pane.dead) return;
        const terminal = pane.terminal = new window.Terminal({
          allowProposedApi:false, scrollback:3000, cursorBlink:true,
          fontSize:13, theme:{background:'#151a22', foreground:'#edf2fa'},
        });
        const fit = pane.fit = new window.FitAddon.FitAddon();
        terminal.loadAddon(fit);
        terminal.open(pane.node);
        if (!panel.hidden && group === pane.group) {
          fit.fit();
          if (group.active === pane) terminal.focus();
        }
        const started = await request({...size(terminal), grant:pane.grant, profile:pane.profile});
        if (pane.dead) return;
        if (started.protocol !== 'asu-terminal-v1') throw Error(t('終端機連線未能建立。'));
        const endpoint = new URL('/api/terminal/stream', window.location.href);
        endpoint.protocol = endpoint.protocol === 'https:' ? 'wss:' : 'ws:';
        const socket = pane.socket = new WebSocket(endpoint, [started.protocol, 'ticket.' + started.ticket]);
        socket.binaryType = 'arraybuffer';

        function send(data) {
          if (socket.readyState === WebSocket.OPEN) socket.send(data);
        }
        function resize() {
          send(JSON.stringify({type:'resize', ...size(terminal)}));
        }
        terminal.onData(data => {
          const bytes = encoder.encode(data);
          if (socket.readyState !== WebSocket.OPEN) return;
          if (socket.bufferedAmount + bytes.length > 1024 * 1024) {
            setStatus(pane, t('輸入太大，終端機未收到。'));
            return;
          }
          setStatus(pane, '');
          for (let offset = 0; offset < bytes.length; offset += 16384) send(bytes.subarray(offset, offset + 16384));
        });
        terminal.onBinary(data => send(Uint8Array.from(data, char => char.charCodeAt(0))));
        terminal.onResize(resize);
        socket.onmessage = event => {
          if (pane.dead) return;
          if (typeof event.data !== 'string') {
            terminal.write(new Uint8Array(event.data));
            return;
          }
          const update = JSON.parse(event.data);
          if (update.type === 'ready') {
            setStatus(pane, '');
            resize();
          } else if (update.type === 'error' || update.type === 'exit') {
            pane.finished = true;
            setStatus(pane, update.message || t('終端機已結束（{code}）', {code:update.code}));
          }
        };
        socket.onerror = () => { if (!pane.dead) setStatus(pane, t('終端機連線未能建立。')); };
        socket.onclose = () => {
          if (!pane.dead && !pane.finished && !pane.status) setStatus(pane, t('終端機連線已中斷。'));
          else if (!pane.dead && !pane.finished && pane.status === t('正在連接終端機…')) setStatus(pane, t('終端機連線未能建立。'));
        };
      } catch (error) {
        if (!pane.dead) setStatus(pane, error.message);
      }
    }

    function addPane(item, direction) {
      if (!profileList || count >= 12) return;
      const node = document.createElement('div');
      node.className = 'terminal-pane';
      const profile = profileList.profiles.find(profile => profile.id === profilePicker.value);
      if (!profile) return;
      const pane = {group:item, node, status:t('正在連接終端機…'), grant:getGrant() || '',
        profile:profile.id, profileName:profile.name};
      node.setAttribute('aria-label', profile.name);
      node.addEventListener('focusin', () => select(item, pane, false));
      node.addEventListener('pointerdown', () => select(item, pane, false));
      if (direction) {
        const split = document.createElement('div');
        split.className = 'terminal-split ' + direction;
        const sibling = item.active.node;
        sibling.replaceWith(split);
        split.append(sibling, node);
      } else {
        item.node.append(node);
      }
      item.panes.add(pane);
      count++;
      paneResize.observe(node);
      select(item, pane);
      connect(pane);
    }

    function newTab() {
      if (!profileList || count >= 12) return;
      const node = document.createElement('div');
      node.className = 'terminal-group';
      const tab = document.createElement('button');
      tab.className = 'btn';
      tab.type = 'button';
      const item = {tab, node, panes:new Set(), number:++nextTab};
      tab.onclick = () => select(item, item.active);
      groups.push(item);
      tabs.append(tab);
      container.append(node);
      addPane(item);
    }

    function closePane() {
      const item = group, pane = item?.active;
      if (!pane) return;
      pane.dead = true;
      if (pane.socket && pane.socket.readyState < WebSocket.CLOSING) pane.socket.close();
      pane.terminal?.dispose();
      paneResize.unobserve(pane.node);
      const branch = pane.node.parentElement;
      const sibling = pane.node === branch.firstElementChild ? branch.lastElementChild : branch.firstElementChild;
      pane.node.remove();
      if (branch !== item.node) branch.replaceWith(sibling);
      item.panes.delete(pane);
      count--;
      if (item.panes.size) {
        select(item, item.panes.values().next().value);
      } else {
        const index = groups.indexOf(item);
        groups.splice(index, 1);
        item.node.remove();
        item.tab.remove();
        group = groups[Math.min(index, groups.length - 1)];
        if (group) select(group, group.active);
        else {
          update();
          newButton.focus();
        }
      }
    }

    function setVisible(visible) {
      panel.hidden = !visible;
      toggle.setAttribute('aria-expanded', String(visible));
      onLayout();
      if (visible) {
        previousFocus = document.activeElement;
        if (!group && profileList) newTab();
        else if (!group) {
          update();
          loadProfiles().then(() => { if (!panel.hidden && !group) newTab(); }).catch(() => {});
        }
        else select(group, group.active);
      } else if (previousFocus?.isConnected && !previousFocus.closest('.app-menu-panel')) {
        previousFocus.focus();
      } else {
        restoreFocus();
      }
    }

    toggle.onclick = () => setVisible(panel.hidden);
    newButton.onclick = newTab;
    splitSide.onclick = () => addPane(group, 'horizontal');
    splitStack.onclick = () => addPane(group, 'vertical');
    closeButton.onclick = closePane;
    byId('terminal-hide').onclick = () => setVisible(false);
  }

  window.asuTerminal = {mount};
})();
