// Panj · persisted state, transient UI state, DOM refs, and overlay helpers.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const DATA = P.data;
  const { $, $$, esc } = P.u;
  const { ico, hydrateIcons } = P.icons;

  const STORE = 'panj.state.v2';
  const DEFAULT_W = { left: 268, right: 344 };
  const LIMITS = { left: [200, 460], right: [260, 620] };
  const SCALES = [1, 1.1, 1.25, 1.5];
  const MIN_MAIN = 500;

  const load = () => {
    try {
      const raw = localStorage.getItem(STORE);
      if (!raw) return DATA.seed();
      const s = JSON.parse(raw);
      if (!s || s.v !== 2 || !Array.isArray(s.projects) || !Array.isArray(s.convs)) return DATA.seed();
      s.settings = { ...DATA.defaultSettings(), ...(s.settings || {}) };
      ['llamacpp', 'ollama', 'lmstudio', 'openai', 'anthropic', 'gemini'].forEach((id) => {
        const p = s.settings.providers[id];
        if (!p) return;
        p.models = Array.isArray(p.models) ? p.models : [];
        if (id === 'ollama' && typeof p.key !== 'string') p.key = '';
        if (!p.key && ['gpt-4.1', 'claude-sonnet-4', 'gemini-2.5-pro'].includes(p.model)) p.model = '';
      });
      s.ui = { ...DATA.seed().ui, ...(s.ui || {}) };
      // A reply that was still running when the window closed is stopped now.
      s.convs.forEach((c) => c.messages.forEach((m) => {
        if (m.pending) {
          m.pending = false;
          m.parts = [{ t: 'stopped' }];
        }
      }));
      return s;
    } catch (_) {
      return DATA.seed();
    }
  };

  let state = load();
  const ui = {
    query: '',
    editing: null, // { type: 'project'|'conv', id }
    editMsg: null, // { cid, idx }
    sugg: null, // composer suggestion popup
    openBlocks: new Set(), // expanded thinking/steps block keys across live re-renders
    ctxDefaults: { max: 32768, system: 0, source: 'default' },
  };
  let settingsDraft = null;

  const save = () => {
    try {
      localStorage.setItem(STORE, JSON.stringify(state, (k, v) => ((k === 'file' || (k === 'url' && typeof v === 'string' && v.startsWith('blob:'))) ? undefined : v)));
    } catch (_) { /* storage unavailable */ }
  };

  // DOM refs (hydrated once at load)
  const dom = {
    app: $('#app'),
    shell: $('#shell'),
    sideList: $('#side-list'),
    sideSearch: $('#side-search'),
    thread: $('#thread'),
    viewThread: $('#view-thread'),
    viewEmpty: $('#view-empty'),
    input: $('#composer-input'),
    composer: $('#composer'),
    attachBox: $('#composer-attach'),
    fileInput: $('#file-input'),
    imageInput: $('#image-input'),
    folderInput: $('#folder-input'),
    modelPick: $('#model-pick'),
    popAttach: $('#pop-attach'),
    popSuggest: $('#pop-suggest'),
    popCtx: $('#pop-ctx'),
    settingsEl: $('#settings'),
    dialogEl: $('#dialog'),
    paletteEl: $('#palette'),
    confirmEl: $('#confirm'),
    onboardEl: $('#onboarding'),
    ctxMenu: $('#ctx-menu'),
    toastHost: $('#toast-host'),
  };

  hydrateIcons();

  // Selectors
  const getState = () => state;
  const setState = (next) => { state = next; };
  const getDraft = () => settingsDraft;
  const setDraft = (next) => { settingsDraft = next; };
  const live = () => settingsDraft || state.settings;
  const scale = () => live().scale || 1.25;
  const project = (id) => state.projects.find((p) => p.id === id) || null;
  const convById = (id) => state.convs.find((c) => c.id === id) || null;
  const activeConv = () => convById(state.activeId);
  const currentProject = () => {
    const c = activeConv();
    return project(c ? c.projectId : state.draftProjectId);
  };

  // Toast, overlays, confirm, context menu, popovers
  let toastTimer = null;
  const toast = (text) => {
    dom.toastHost.innerHTML = `<div class="g-toast"><span>${esc(text)}</span></div>`;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { dom.toastHost.innerHTML = ''; }, 2600);
  };

  const isOpen = (el) => el.dataset.open === 'true';
  const openOverlay = (el) => { el.dataset.open = 'true'; el.setAttribute('aria-hidden', 'false'); };
  const closeOverlay = (el) => {
    if (el.contains(document.activeElement) && document.activeElement.blur) document.activeElement.blur();
    el.dataset.open = 'false';
    el.setAttribute('aria-hidden', 'true');
  };

  let confirmCb = null;
  const askConfirm = ({ title, text, ok = 'Izbriši', danger = true }, cb) => {
    $('#confirm-title').textContent = title;
    $('#confirm-text').textContent = text;
    const okBtn = $('#confirm-ok');
    okBtn.textContent = ok;
    okBtn.className = `g-btn ${danger ? 'g-btn--danger' : 'g-btn--primary'}`;
    confirmCb = cb;
    openOverlay(dom.confirmEl);
    setTimeout(() => okBtn.focus(), 30);
  };
  const closeConfirm = () => { closeOverlay(dom.confirmEl); confirmCb = null; };
  const runConfirm = () => {
    const cb = confirmCb;
    closeConfirm();
    if (cb) cb();
  };

  const closeCtx = () => { dom.ctxMenu.hidden = true; };
  const openCtx = (x, y, items) => {
    dom.ctxMenu.innerHTML = items.map((it) => (it === '-'
      ? '<div class="g-menu-div"></div>'
      : `<button type="button" class="g-menu-item${it.danger ? ' g-menu-item--danger' : ''}" data-act="${it.act}" ${it.data || ''}>${ico(it.icon)}<span>${it.label}</span></button>`)).join('');
    dom.ctxMenu.hidden = false;
    const z = scale();
    const r = dom.ctxMenu.getBoundingClientRect();
    dom.ctxMenu.style.left = `${Math.min(x, window.innerWidth - r.width - 8) / z}px`;
    dom.ctxMenu.style.top = `${Math.min(y, window.innerHeight - r.height - 8) / z}px`;
  };

  const closePops = (except) => {
    [dom.popAttach, dom.popSuggest, dom.popCtx].forEach((p) => { if (p !== except) p.dataset.open = 'false'; });
    if (except !== dom.modelPick) dom.modelPick.dataset.open = 'false';
    if (except !== dom.popSuggest) ui.sugg = null;
    $$('.g-dropdown[data-open="true"]').forEach((d) => { if (d !== except) d.dataset.open = 'false'; });
  };

  P.store = {
    DEFAULT_W, LIMITS, SCALES, MIN_MAIN,
    ui, dom, save,
    getState, setState, getDraft, setDraft,
    live, scale, project, convById, activeConv, currentProject,
  };

  P.uiHelpers = {
    toast, isOpen, openOverlay, closeOverlay,
    askConfirm, closeConfirm, runConfirm,
    openCtx, closeCtx, closePops,
  };
})();
