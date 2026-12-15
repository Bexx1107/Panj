// Panj · composer: attachments, sending, @mentions, /slash commands, context popover, model picker.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, $$, uid, esc, fmtK, fmtSize } = P.u;
  const { ico } = P.icons;
  const { PROVIDERS, isCvetka, modelName, providerReady } = P.providers;
  const { dom, ui, getState, live, project, activeConv, currentProject, save } = P.store;
  const { toast, closePops } = P.uiHelpers;

  let attachments = [];

  const renderAttach = () => {
    dom.attachBox.hidden = !attachments.length;
    dom.attachBox.innerHTML = attachments.map((a, i) => P.thread.attachChip(a, true, i)).join('');
  };

  const removeAttachment = (idx) => {
    const [a] = attachments.splice(idx, 1);
    if (a && a.url) URL.revokeObjectURL(a.url);
    renderAttach();
  };

  const addFiles = (files) => {
    Array.from(files).forEach((f) => {
      const image = (f.type || '').startsWith('image/');
      attachments.push({ name: f.name, size: fmtSize(f.size), image, file: f, url: image ? URL.createObjectURL(f) : null });
    });
    renderAttach();
    dom.input.focus();
  };

  const autosize = () => {
    dom.input.style.height = 'auto';
    dom.input.style.height = `${Math.min(dom.input.scrollHeight, 220)}px`;
  };

  const send = () => {
    const state = getState();
    const text = dom.input.value.trim();
    if (!text && !attachments.length) return;
    let c = activeConv();
    if (c && c.messages.some((m) => m.pending)) return;
    if (!c) {
      const base = text || attachments[0].name;
      c = {
        id: `c${uid()}`,
        projectId: state.draftProjectId && project(state.draftProjectId) ? state.draftProjectId : null,
        title: base.length > 48 ? `${base.slice(0, 48).trimEnd()}…` : base,
        updated: Date.now(),
        messages: [],
        changes: [],
        terminal: [],
      };
      state.convs.push(c);
      state.activeId = c.id;
    }
    const pendingFiles = attachments;
    c.messages.push({ role: 'user', text, attach: pendingFiles.map(({ file, ...rest }) => rest) });
    attachments = [];
    renderAttach();
    dom.input.value = '';
    autosize();
    closePops();
    P.api.runAgent(c, text, pendingFiles);
    P.renderAll();
    P.thread.scrollBottom();
  };

  const compactNow = async () => {
    const c = activeConv();
    if (!c || c.messages.length < 3) {
      toast('Pogovor je prekratek za strnjevanje.');
      return;
    }
    let compactedAt = c.messages.length - 1;
    if (P.api.isOnline() && c.serverId) {
      try {
        const res = await P.api.compactConv(c);
        const srvCompact = Number(res?.conversation?.compacted_up_to || 0);
        if (srvCompact > 0) compactedAt = Math.min(srvCompact, c.messages.length);
      } catch (err) {
        toast(`Strnjevanje ni uspelo: ${err.message}`);
        return;
      }
    }
    c.compactAt = compactedAt;
    c.contextUsage = null;
    save();
    P.thread.renderMain();
    P.thread.scrollBottom();
    if (P.api.isOnline()) await P.api.refreshContext(c);
    toast('Starejši del pogovora je strnjen.');
  };

  const SLASH = [
    { cmd: '/nov', label: 'Nov pogovor', icon: 'plus', run: () => P.sidebar.startNewChat() },
    { cmd: '/projekt', label: 'Nov projekt', icon: 'folder', run: () => P.dialogs.openNewProject() },
    { cmd: '/strni', label: 'Strni kontekst pogovora', icon: 'compress', run: () => compactNow() },
    { cmd: '/nastavitve', label: 'Odpri nastavitve', icon: 'sliders', run: () => P.settings.openSettings() },
    { cmd: '/tema', label: 'Preklopi svetlo ali temno temo', icon: 'moon', run: () => P.layout.toggleTheme() },
    { cmd: '/bliznjice', label: 'Bližnjice na tipkovnici', icon: 'keyboard', run: () => P.settings.openSettings('keys') },
  ];

  const renderSuggest = () => {
    const s = ui.sugg;
    if (!s) {
      dom.popSuggest.dataset.open = 'false';
      return;
    }
    let html;
    if (s.type === 'slash') {
      html = `<div class="sidebar-label">Ukazi</div>${s.items.length ? s.items.map((it, i) => `
        <button type="button" class="g-menu-item" data-act="sugg-pick" data-i="${i}" aria-selected="${i === s.sel}">${ico(it.icon)}<span class="mono">${esc(it.cmd)}</span><small>${esc(it.label)}</small></button>`).join('') : '<div class="row-empty">Ni ukaza s tem imenom.</div>'}`;
    } else {
      const p = currentProject();
      html = `<div class="sidebar-label">${p ? `Datoteke v projektu ${esc(p.name)}` : 'Datoteke'}</div>${!p
        ? '<div class="row-empty">Ta pogovor ni povezan s projektom.</div>'
        : s.items.length ? s.items.map((it, i) => `
        <button type="button" class="g-menu-item" data-act="sugg-pick" data-i="${i}" aria-selected="${i === s.sel}">${ico(it.type === 'i' ? 'image' : 'file')}<span class="mono">${esc(it.path)}</span></button>`).join('') : '<div class="row-empty">Ni zadetkov.</div>'}`;
    }
    dom.popSuggest.innerHTML = html;
    dom.popSuggest.dataset.open = 'true';
    const sel = $('[aria-selected="true"]', dom.popSuggest);
    if (sel) sel.scrollIntoView({ block: 'nearest' });
  };

  const updateSuggest = () => {
    const pos = dom.input.selectionStart;
    const before = dom.input.value.slice(0, pos);
    const slash = /^\/(\S*)$/.exec(before);
    if (slash) {
      const q = slash[1].toLowerCase();
      const items = SLASH.filter((x) => x.cmd.slice(1).startsWith(q) || x.label.toLowerCase().includes(q));
      ui.sugg = { type: 'slash', items, sel: 0, start: 0 };
      closePops(dom.popSuggest);
      renderSuggest();
      return;
    }
    const mention = /(^|\s)@([^\s@]*)$/.exec(before);
    if (mention) {
      const q = mention[2].toLowerCase();
      const p = currentProject();
      const items = p ? P.inspector.projectPaths(p).filter((f) => f.type !== 'd' && f.path.toLowerCase().includes(q)).slice(0, 30) : [];
      ui.sugg = { type: 'mention', items, sel: 0, start: pos - mention[2].length - 1 };
      closePops(dom.popSuggest);
      renderSuggest();
      return;
    }
    if (ui.sugg) {
      ui.sugg = null;
      renderSuggest();
    }
  };

  const pickSuggest = (i) => {
    const s = ui.sugg;
    if (!s || !s.items[i]) return;
    const it = s.items[i];
    if (s.type === 'slash') {
      dom.input.value = '';
      autosize();
      ui.sugg = null;
      renderSuggest();
      it.run();
      return;
    }
    const pos = dom.input.selectionStart;
    const insert = `@${it.path} `;
    dom.input.value = dom.input.value.slice(0, s.start) + insert + dom.input.value.slice(pos);
    const caret = s.start + insert.length;
    dom.input.setSelectionRange(caret, caret);
    ui.sugg = null;
    renderSuggest();
    autosize();
    dom.input.focus();
  };

  const insertAtCaret = (txt) => {
    const pos = dom.input.selectionStart;
    const needsSpace = pos > 0 && !/\s$/.test(dom.input.value.slice(0, pos));
    const ins = (needsSpace ? ' ' : '') + txt;
    dom.input.value = dom.input.value.slice(0, pos) + ins + dom.input.value.slice(dom.input.selectionEnd);
    const caret = pos + ins.length;
    dom.input.focus();
    dom.input.setSelectionRange(caret, caret);
    autosize();
    updateSuggest();
  };

  const renderCtxPop = () => {
    const state = getState();
    const c = activeConv();
    const st = P.thread.contextStats(c);
    const pct = (n) => `${Math.min(100, (n / st.max) * 100).toFixed(1)}%`;
    const ctxTitle = st.source === 'live'
      ? 'Dejanska meja konteksta, zaznana iz strežnika'
      : (st.source === 'override' ? 'Ročno nastavljena meja konteksta' : 'Ocenjena meja konteksta');
    const srcNote = st.source === 'live' ? ' · zaznano' : '';
    dom.popCtx.innerHTML = `
      <div class="sidebar-label" style="padding:0">Kontekst</div>
      <div class="ctx-big" title="${ctxTitle}">${fmtK(st.total)} <small>od ${fmtK(st.max)} žetonov${srcNote}</small></div>
      <div class="ctx-bar"><span style="width:${pct(st.system)};background:var(--c-sky-fg)"></span><span style="width:${pct(st.convo)};background:var(--honey-line)"></span><span style="width:${pct(st.files)};background:var(--c-iris-fg)"></span></div>
      <div class="ctx-legend">
        <div><i style="background:var(--c-sky-fg)"></i>Sistemska navodila<b>${fmtK(st.system)}</b></div>
        <div><i style="background:var(--honey-line)"></i>Pogovor<b>${fmtK(st.convo)}</b></div>
        <div><i style="background:var(--c-iris-fg)"></i>Priponke<b>${fmtK(st.files)}</b></div>
      </div>
      <div class="pop-row"><span>Samodejno strnjevanje</span><button type="button" class="g-switch" role="switch" aria-checked="${state.settings.compaction}" data-act="toggle-compaction" aria-label="Samodejno strnjevanje"><span class="g-switch-knob"></span></button></div>
      <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="compact-now" ${!c || c.messages.length < 3 ? 'disabled' : ''}>${ico('compress')}<span>Strni zdaj</span></button>`;
  };

  const renderPicker = () => {
    const s = getState().settings;
    const ids = Object.keys(PROVIDERS);
    const opt = (id) => {
      const ready = providerReady(s, id);
      const hasKey = PROVIDERS[id].local || !!(s.providers[id].key || '').trim();
      const name = ready ? modelName(s, id) : PROVIDERS[id].label;
      const cv = PROVIDERS[id].local && isCvetka(s.providers[id].model);
      const sub = ready ? PROVIDERS[id].label : (hasKey ? `${PROVIDERS[id].label} · izberi model` : `${PROVIDERS[id].label} · dodaj API ključ`);
      return `
        <button type="button" class="g-dropdown-opt" role="option" aria-selected="${s.provider === id}" ${ready ? '' : 'aria-disabled="true"'} data-act="pick-provider" data-provider="${id}">
          <span class="hex hex--sm ${cv ? 'mc-coral' : 'mc-sky'}">${esc(name.charAt(0).toUpperCase())}</span>
          <span class="pick-opt-text">${esc(name)}<small>${esc(sub)}</small></span>
          ${ico('check', 'g-dropdown-check')}
        </button>`;
    };
    $('#pick-menu').innerHTML = `
      <div class="sidebar-label">Lokalno</div>
      ${ids.filter((id) => PROVIDERS[id].local).map(opt).join('')}
      <div class="sidebar-label">V oblaku</div>
      ${ids.filter((id) => !PROVIDERS[id].local).map(opt).join('')}
      <div class="g-menu-div"></div>
      <button type="button" class="g-dropdown-opt" data-act="open-settings" data-section="models">${ico('sliders')}<span class="pick-opt-text">Upravljaj ponudnike …</span></button>`;
    const name = modelName(s, s.provider);
    const cv = PROVIDERS[s.provider].local && isCvetka(s.providers[s.provider].model);
    $('#model-pick-label').textContent = name;
    const hex = $('#model-pick-hex');
    hex.textContent = name.charAt(0).toUpperCase();
    hex.className = `hex hex--sm ${cv ? 'mc-coral' : 'mc-sky'}`;
    dom.input.placeholder = cv
      ? 'Vprašaj Cvetko ali opiši nalogo …  (@ za datoteke, / za ukaze)'
      : `Vprašaj ${name} ali opiši nalogo …  (@ za datoteke, / za ukaze)`;
  };

  const renderExecSeg = () => {
    const confirm = live().confirmCommands;
    $$('#exec-seg .g-seg-btn').forEach((b) => b.setAttribute('aria-pressed', String((b.dataset.exec === 'confirm') === confirm)));
  };

  // Composer input, paste, file pickers, drag & drop
  dom.input.addEventListener('input', () => { autosize(); updateSuggest(); });
  dom.input.addEventListener('click', updateSuggest);
  dom.input.addEventListener('keydown', (e) => {
    if (ui.sugg && dom.popSuggest.dataset.open === 'true') {
      const n = ui.sugg.items.length;
      if (e.key === 'ArrowDown' && n) { e.preventDefault(); ui.sugg.sel = (ui.sugg.sel + 1) % n; renderSuggest(); return; }
      if (e.key === 'ArrowUp' && n) { e.preventDefault(); ui.sugg.sel = (ui.sugg.sel - 1 + n) % n; renderSuggest(); return; }
      if ((e.key === 'Enter' || e.key === 'Tab') && n) { e.preventDefault(); pickSuggest(ui.sugg.sel); return; }
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); ui.sugg = null; renderSuggest(); return; }
    }
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      send();
    }
  });
  dom.input.addEventListener('paste', (e) => {
    const files = e.clipboardData && e.clipboardData.files;
    if (files && files.length) {
      e.preventDefault();
      addFiles(files);
    }
  });

  dom.fileInput.addEventListener('change', () => { if (dom.fileInput.files.length) addFiles(dom.fileInput.files); dom.fileInput.value = ''; });
  dom.imageInput.addEventListener('change', () => { if (dom.imageInput.files.length) addFiles(dom.imageInput.files); dom.imageInput.value = ''; });

  const main = $('.main');
  main.addEventListener('dragover', (e) => {
    if (Array.from(e.dataTransfer.types || []).includes('Files')) {
      e.preventDefault();
      dom.composer.classList.add('is-drop');
    }
  });
  main.addEventListener('dragleave', (e) => {
    if (!main.contains(e.relatedTarget)) dom.composer.classList.remove('is-drop');
  });
  main.addEventListener('drop', (e) => {
    e.preventDefault();
    dom.composer.classList.remove('is-drop');
    if (e.dataTransfer.files.length) addFiles(e.dataTransfer.files);
  });

  P.composer = {
    autosize, send, compactNow, updateSuggest, pickSuggest,
    insertAtCaret, removeAttachment, renderCtxPop, renderPicker, renderExecSeg,
  };
})();
