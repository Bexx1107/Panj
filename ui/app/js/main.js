// Panj · action router, global keyboard shortcuts, and app boot.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, $$, copyText, getPath, setPath } = P.u;
  const { modelName, providerReady } = P.providers;
  const { dom, ui, getState, getDraft, project, activeConv, currentProject, save } = P.store;
  const { toast, isOpen, askConfirm, closeConfirm, runConfirm, closeCtx, closePops } = P.uiHelpers;

  const renderAll = () => {
    P.sidebar.renderSidebar();
    P.thread.renderMain();
    P.inspector.renderInspector();
    P.composer.renderPicker();
    P.composer.renderExecSeg();
  };
  P.renderAll = renderAll;

  const postWindowIPC = (type) => {
    if (window.ipc && typeof window.ipc.postMessage === 'function') {
      window.ipc.postMessage(JSON.stringify({ type }));
      return true;
    }
    return false;
  };

  const handleAct = (act, el) => {
    const state = getState();
    const draft = getDraft();
    const c = activeConv();
    const { sui } = P.settings;

    switch (act) {
      // Top bar
      case 'toggle-theme': P.layout.toggleTheme(); return true;
      case 'toggle-left': P.layout.togglePanel('left'); return true;
      case 'toggle-right': P.layout.togglePanel('right'); return true;
      case 'open-palette': P.palette.openPalette(); return true;
      case 'open-settings': P.settings.openSettings(el.dataset.section); return true;
      case 'close-settings': P.settings.closeSettings(); return true;
      case 'save-settings': P.settings.saveSettings(); return true;
      case 'open-onboarding': P.settings.closeSettings(); P.onboarding.open(); return true;
      case 'onboard-refresh': P.onboarding.probe(); return true;
      case 'onboard-apply': P.onboarding.apply(); return true;
      case 'onboard-skip': P.onboarding.skip(); return true;
      case 'onboard-pick': P.onboarding.pick(el); return true;
      case 'onboard-settings': P.onboarding.close(); P.settings.openSettings('models'); return true;
      case 'win-minimize':
        if (!postWindowIPC('window_minimize')) toast('Gumbi okna delujejo v namizni aplikaciji Panj.');
        return true;
      case 'win-maximize':
        if (!postWindowIPC('window_maximize')) {
          if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
          else document.documentElement.requestFullscreen().catch(() => toast('Gumbi okna delujejo v namizni aplikaciji Panj.'));
        }
        return true;
      case 'win-close':
        if (!postWindowIPC('window_close')) toast('Gumbi okna delujejo v namizni aplikaciji Panj.');
        return true;

      // Sidebar
      case 'new-chat': P.sidebar.startNewChat(); return true;
      case 'new-in-project': closeCtx(); P.sidebar.startNewChat(el.dataset.pid); return true;
      case 'new-loose-chat': closeCtx(); P.sidebar.startNewChat(null); return true;
      case 'new-project': closeCtx(); P.dialogs.openNewProject(); return true;
      case 'toggle-project': {
        const p = project(el.dataset.pid);
        if (p) { p.open = !p.open; save(); P.sidebar.renderSidebar(); }
        return true;
      }
      case 'rename-project': closeCtx(); ui.editing = { type: 'project', id: el.dataset.pid }; P.sidebar.renderSidebar(); return true;
      case 'delete-project': closeCtx(); P.sidebar.deleteProject(el.dataset.pid); return true;
      case 'open-conv': closeCtx(); P.sidebar.openConv(el.dataset.cid); return true;
      case 'rename-conv': closeCtx(); ui.editing = { type: 'conv', id: el.dataset.cid }; P.sidebar.renderSidebar(); return true;
      case 'delete-conv': closeCtx(); P.sidebar.deleteConv(el.dataset.cid); return true;

      // Confirm
      case 'confirm-ok': runConfirm(); return true;
      case 'confirm-cancel': closeConfirm(); return true;

      // Dialog
      case 'close-dialog': P.dialogs.closeDialog(); return true;
      case 'dialog-submit': P.dialogs.submitDialog(); return true;
      case 'np-browse':
        if (P.api.isOnline()) {
          P.api.browseFolder().then((chosen) => {
            if (!chosen) return;
            const pathEl = $('#np-path');
            const nameEl = $('#np-name');
            if (pathEl) pathEl.value = chosen;
            if (nameEl && !nameEl.value.trim()) nameEl.value = chosen.split(/[\\/]/).filter(Boolean).pop() || '';
          });
        } else {
          dom.folderInput.click();
        }
        return true;
      case 'copy-path': {
        const p = currentProject();
        const path = el.dataset.path;
        copyText(p ? `${p.path || p.name}\\${path.replace(/\//g, '\\')}` : path, 'Pot je kopirana.');
        return true;
      }

      // Thread
      case 'toggle-think':
      case 'toggle-steps-group': {
        const sel = act === 'toggle-think' ? '.think' : '.steps-wrap';
        const box = el.closest(sel);
        const nextOpen = box.dataset.open !== 'true';
        box.dataset.open = nextOpen ? 'true' : 'false';
        if (el.dataset.bkey) {
          if (nextOpen) ui.openBlocks.add(el.dataset.bkey);
          else ui.openBlocks.delete(el.dataset.bkey);
        }
        return true;
      }
      case 'toggle-step': {
        const box = el.closest('.step');
        box.dataset.open = box.dataset.open === 'true' ? 'false' : 'true';
        return true;
      }
      case 'open-file': P.dialogs.openFile(el.dataset.path); return true;
      case 'copy-msg': {
        const body = el.closest('.msg-agent-body');
        const text = $$('.prose, .facts, .g-table-wrap, .quote, .codeblock pre', body).map((n) => n.innerText.trim()).join('\n\n');
        copyText(text);
        return true;
      }
      case 'copy-user': if (c) copyText(c.messages[+el.dataset.idx].text || ''); return true;
      case 'copy-code': copyText(el.closest('.codeblock').querySelector('pre').innerText); return true;
      case 'edit-msg': if (c) { ui.editMsg = { cid: c.id, idx: +el.dataset.idx }; P.thread.renderMain(); } return true;
      case 'edit-cancel': ui.editMsg = null; P.thread.renderMain(); return true;
      case 'edit-save': {
        if (!c) return true;
        const idx = +el.dataset.idx;
        const text = $('#edit-msg-input').value.trim();
        if (!text) { toast('Sporočilo ne sme biti prazno.'); return true; }
        c.messages[idx].text = text;
        c.messages = c.messages.slice(0, idx + 1);
        if (c.compactAt && c.compactAt > idx) c.compactAt = 0;
        ui.editMsg = null;
        P.api.runAgent(c, text);
        renderAll();
        P.thread.scrollBottom();
        return true;
      }
      case 'regenerate': {
        if (!c) return true;
        const idx = +el.dataset.idx;
        const prevUser = [...c.messages.slice(0, idx)].reverse().find((m) => m.role === 'user');
        c.messages = c.messages.slice(0, idx);
        P.api.runAgent(c, prevUser ? prevUser.text : '');
        renderAll();
        P.thread.scrollBottom();
        return true;
      }
      case 'approval-once':
      case 'approval-always':
      case 'approval-deny': {
        if (!c) return true;
        const m = c.messages[+el.dataset.idx];
        if (!m || !m.approval) return true;
        const kind = act === 'approval-deny' ? 'deny' : (act === 'approval-always' ? 'always' : 'once');
        P.api.resolveApproval(c, m, kind);
        return true;
      }
      case 'reject-all':
        if (c) {
          if (P.api.isOnline() && c.serverId) P.api.undoTurn(c).catch(() => {});
          const paths = c.changes.filter((ch) => ch.state === 'pending').map((ch) => ch.path);
          c.changes = c.changes.filter((ch) => ch.state !== 'pending');
          save(); P.thread.renderMain(); P.inspector.renderInspector();
          if (paths.length) toast(`Razveljavljeno: ${paths.join(', ')}`);
        }
        return true;
      case 'accept-all':
        if (c) {
          c.changes.forEach((ch) => { ch.state = 'accepted'; });
          save(); P.thread.renderMain(); P.inspector.renderInspector();
          toast('Vse spremembe so sprejete.');
        }
        return true;
      case 'accept-change':
        if (c && c.changes[+el.dataset.i]) {
          c.changes[+el.dataset.i].state = 'accepted';
          if (el.dataset.close) P.dialogs.closeDialog();
          save(); P.thread.renderMain(); P.inspector.renderInspector();
          toast('Spremembe so sprejete.');
        }
        return true;
      case 'reject-change':
        if (c && c.changes[+el.dataset.i]) {
          const [ch] = c.changes.splice(+el.dataset.i, 1);
          if (el.dataset.close) P.dialogs.closeDialog();
          save(); P.thread.renderMain(); P.inspector.renderInspector();
          toast(`Spremembe v ${ch.path} so razveljavljene.`);
        }
        return true;
      case 'open-diff':
        if (c && c.changes[+el.dataset.i]) P.dialogs.openFile(c.changes[+el.dataset.i].path, c.changes[+el.dataset.i]);
        return true;
      case 'clear-terminal':
        if (c) { c.terminal = []; save(); P.inspector.renderInspector(); }
        return true;

      // Composer
      case 'send': P.composer.send(); return true;
      case 'stop': P.api.stopReply(); return true;
      case 'toggle-attach': {
        const open = dom.popAttach.dataset.open !== 'true';
        closePops(dom.popAttach);
        dom.popAttach.dataset.open = String(open);
        return true;
      }
      case 'pick-files': closePops(); dom.fileInput.click(); return true;
      case 'pick-image': closePops(); dom.imageInput.click(); return true;
      case 'start-mention': closePops(); P.composer.insertAtCaret('@'); return true;
      case 'start-slash':
        closePops();
        dom.input.value = '/';
        dom.input.focus();
        dom.input.setSelectionRange(1, 1);
        P.composer.updateSuggest();
        return true;
      case 'sugg-pick': P.composer.pickSuggest(+el.dataset.i); return true;
      case 'remove-attach': P.composer.removeAttachment(+el.dataset.i); return true;
      case 'toggle-pick': {
        const open = dom.modelPick.dataset.open !== 'true';
        closePops(dom.modelPick);
        dom.modelPick.dataset.open = String(open);
        return true;
      }
      case 'pick-provider': {
        const id = el.dataset.provider;
        if (!providerReady(state.settings, id)) {
          closePops();
          P.settings.openSettings('models');
          getDraft().provider = id;
          P.settings.renderSettings();
          return true;
        }
        state.settings.provider = id;
        save();
        closePops();
        P.composer.renderPicker();
        P.thread.updateContextRing();
        P.api.syncProvider(state.settings);
        toast(`Model: ${modelName(state.settings, id)}`);
        return true;
      }
      case 'toggle-ctx': {
        const open = dom.popCtx.dataset.open !== 'true';
        closePops(dom.popCtx);
        if (open) P.composer.renderCtxPop();
        dom.popCtx.dataset.open = String(open);
        return true;
      }
      case 'toggle-compaction':
        state.settings.compaction = !state.settings.compaction;
        save();
        P.composer.renderCtxPop();
        P.api.syncCompaction(state.settings.compaction);
        return true;
      case 'compact-now': closePops(); P.composer.compactNow(); return true;

      // Palette
      case 'pal-run': P.palette.runPalette(+el.dataset.i); return true;

      // Settings internals
      case 'set-provider':
        draft.provider = el.dataset.provider;
        sui.test = null;
        sui.llama = null;
        sui.showKey = false;
        sui.fetchingModels = false;
        sui.modelsErr = null;
        P.settings.renderSettings();
        P.settings.maybeFetchModels();
        return true;
      case 'toggle-key': sui.showKey = !sui.showKey; P.settings.renderSettings(); return true;
      case 'fetch-models': P.api.fetchModels(draft.provider, sui, P.settings.renderSettings); return true;
      case 'test-conn': P.api.testConnection(sui, P.settings.renderSettings); return true;
      case 'check-llama': P.api.checkLlamaHealth(sui, P.settings.renderSettings); return true;
      case 'apply-preset': P.api.applyModelPreset(sui, P.settings.renderSettings, el.dataset.id); return true;
      case 'copy-fix': copyText(el.dataset.text, 'Ukaz je kopiran.'); return true;
      case 'set-theme': draft.theme = el.dataset.value; P.layout.applyTheme(); P.settings.renderSettings(); return true;
      case 'set-scale': draft.scale = +el.dataset.value; P.layout.applyScale(); P.settings.renderSettings(); return true;
      case 'allow-add': P.settings.addAllow(); return true;
      case 'allow-remove': draft.allow.splice(+el.dataset.i, 1); P.settings.renderSettings(); return true;
      case 'allow-clear':
        if (draft.allow.length > 3) {
          askConfirm({ title: 'Počistim vse dovoljene ukaze?', text: `Odstranjenih bo ${draft.allow.length} dovoljenih ukazov, ko shraniš nastavitve.`, ok: 'Počisti' }, () => {
            draft.allow = [];
            P.settings.renderSettings();
          });
        } else {
          draft.allow = [];
          P.settings.renderSettings();
        }
        return true;
      case 'mcp-edit': P.settings.openMcpEditor(el.dataset.id); return true;
      case 'mcp-toggle': {
        const m = draft.mcp.find((x) => x.id === el.dataset.id);
        if (m) { m.enabled = !m.enabled; P.settings.renderSettings(); }
        return true;
      }
      case 'mcp-delete': {
        const m = draft.mcp.find((x) => x.id === el.dataset.id);
        if (m) askConfirm({ title: 'Odstranim MCP strežnik?', text: `Strežnik „${m.name}“ bo odstranjen, ko shraniš nastavitve.`, ok: 'Odstrani' }, () => {
          draft.mcp = draft.mcp.filter((x) => x.id !== m.id);
          P.settings.renderSettings();
        });
        return true;
      }
      case 'skill-edit': P.settings.openSkillEditor(el.dataset.id); return true;
      case 'skill-toggle': {
        const k = draft.skills.find((x) => x.id === el.dataset.id);
        if (k) { k.enabled = !k.enabled; P.settings.renderSettings(); }
        return true;
      }
      case 'skill-delete': {
        const k = draft.skills.find((x) => x.id === el.dataset.id);
        if (k) askConfirm({ title: 'Odstranim veščino?', text: `Veščina „${k.name}“ bo odstranjena, ko shraniš nastavitve.`, ok: 'Odstrani' }, () => {
          draft.skills = draft.skills.filter((x) => x.id !== k.id);
          P.settings.renderSettings();
        });
        return true;
      }
      case 'check-updates': P.settings.checkUpdates(); return true;
      case 'usage-refresh': P.settings.loadUsage(); return true;
      case 'usage-copy': P.settings.copyUsageReport(); return true;
      case 'usage-clear': P.settings.clearUsageLog(); return true;
      case 'dd-toggle': {
        const dd = el.closest('.g-dropdown');
        const open = dd.dataset.open !== 'true';
        closePops(dd);
        dd.dataset.open = String(open);
        return true;
      }
      case 'dd-pick': {
        const dd = el.closest('.g-dropdown');
        setPath(draft, dd.dataset.dd, el.dataset.value);
        P.settings.renderSettings();
        return true;
      }
      case 'reset-demo': P.settings.resetDemo(); return true;
      default:
        return false;
    }
  };

  document.addEventListener('click', (e) => {
    const state = getState();
    const draft = getDraft();
    if (!dom.ctxMenu.contains(e.target)) closeCtx();
    const inPop = e.target.closest('.popover, .model-pick, .g-dropdown, [data-act="toggle-attach"], [data-act="toggle-ctx"]');
    if (!inPop) closePops();
    if (e.target.closest('.inline-input')) return;

    // Backdrop clicks close the top overlay
    if (e.target === dom.confirmEl) { closeConfirm(); return; }
    if (e.target === dom.onboardEl) { P.onboarding.skip(); return; }
    if (e.target === dom.dialogEl) { P.dialogs.closeDialog(); return; }
    if (e.target === dom.paletteEl) { P.palette.closePalette(); return; }
    if (e.target === dom.settingsEl) { P.settings.closeSettings(); return; }

    const el = e.target.closest('[data-act], [data-suggest], [data-stab], [data-tab], [data-exec], .g-switch[data-bind]');
    if (!el) return;

    if (el.dataset.act && handleAct(el.dataset.act, el)) return;

    if (el.dataset.suggest) {
      dom.input.value = el.dataset.suggest;
      P.composer.autosize();
      dom.input.focus();
      return;
    }
    if (el.dataset.stab) {
      P.settings.setSection(el.dataset.stab);
      return;
    }
    if (el.dataset.tab) {
      state.ui.tab = el.dataset.tab;
      save();
      P.inspector.renderInspector();
      return;
    }
    if (el.dataset.exec) {
      state.settings.confirmCommands = el.dataset.exec === 'confirm';
      save();
      P.composer.renderExecSeg();
      P.api.syncMode(state.settings.confirmCommands);
      toast(state.settings.confirmCommands ? 'Cvetka bo pred ukazi vprašala za dovoljenje.' : 'Cvetka bo ukaze izvajala samodejno.');
      return;
    }
    if (el.matches('.g-switch[data-bind]') && draft) {
      const bind = el.dataset.bind;
      setPath(draft, bind, !getPath(draft, bind));
      P.settings.renderSettings();
      if (bind === 'confirmCommands') P.composer.renderExecSeg();
    }
  });

  document.addEventListener('keydown', (e) => {
    const ctrl = e.ctrlKey || e.metaKey;
    if (ctrl && !e.altKey) {
      const k = e.key.toLowerCase();
      if (k === 'k') { e.preventDefault(); if (isOpen(dom.paletteEl)) P.palette.closePalette(); else P.palette.openPalette(); return; }
      if (k === 'n') { e.preventDefault(); P.sidebar.startNewChat(); return; }
      if (k === 'b') { e.preventDefault(); P.layout.togglePanel('left'); return; }
      if (k === 'j') { e.preventDefault(); P.layout.togglePanel('right'); return; }
      if (k === ',') { e.preventDefault(); P.settings.openSettings(); return; }
      if (k === '=' || k === '+') { e.preventDefault(); P.layout.stepScale(1); return; }
      if (k === '-') { e.preventDefault(); P.layout.stepScale(-1); return; }
      if (k === '0') { e.preventDefault(); P.layout.setScale(1.25); return; }
    }
    if (e.key !== 'Escape') return;
    if (!dom.ctxMenu.hidden) { closeCtx(); return; }
    const pops = [dom.popAttach, dom.popSuggest, dom.popCtx, dom.modelPick].some((p) => p.dataset.open === 'true') || $('.g-dropdown[data-open="true"]');
    if (pops) { closePops(); return; }
    if (isOpen(dom.confirmEl)) { closeConfirm(); return; }
    if (isOpen(dom.onboardEl)) { P.onboarding.skip(); return; }
    if (isOpen(dom.dialogEl)) { P.dialogs.closeDialog(); return; }
    if (isOpen(dom.paletteEl)) { P.palette.closePalette(); return; }
    if (isOpen(dom.settingsEl)) { P.settings.closeSettings(); return; }
    if (ui.editMsg) { ui.editMsg = null; P.thread.renderMain(); return; }
    P.api.stopReply();
  });

  // Frameless desktop titlebar drag (4px threshold so dblclick maximizes cleanly)
  const topbarEl = $('.topbar');
  if (topbarEl) {
    let dragOrigin = null;
    topbarEl.addEventListener('mousedown', (e) => {
      if (e.button !== 0 || e.target.closest('button, a, input, [data-act]')) {
        dragOrigin = null;
        return;
      }
      if (e.detail >= 2) {
        dragOrigin = null;
        return;
      }
      dragOrigin = { x: e.clientX, y: e.clientY };
    });
    window.addEventListener('mousemove', (e) => {
      if (!dragOrigin) return;
      if (Math.hypot(e.clientX - dragOrigin.x, e.clientY - dragOrigin.y) >= 4) {
        dragOrigin = null;
        postWindowIPC('window_drag');
      }
    });
    window.addEventListener('mouseup', () => { dragOrigin = null; });
    topbarEl.addEventListener('dblclick', (e) => {
      if (e.target.closest('button, a, input, [data-act]')) return;
      dragOrigin = null;
      if (!postWindowIPC('window_maximize')) {
        if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
        else document.documentElement.requestFullscreen().catch(() => {});
      }
    });
  }

  // Keep relative times fresh
  setInterval(P.sidebar.renderSidebar, 60 * 1000);

  // Boot
  P.layout.applyTheme();
  P.layout.applyScale();
  P.layout.applyLayout();
  renderAll();
  P.thread.scrollBottom();
  P.api.bootstrap().then(() => P.onboarding.maybeAutoOpen());
})();
