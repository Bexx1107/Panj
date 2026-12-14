// Panj · UI prototype. Behaves like the real harness; only the model and the
// daemon (panjd) are not connected yet. All state lives in localStorage.

(() => {
  'use strict';

  const DATA = window.PANJ_DATA;

  /* ======================================================================
     Icons (Pack 05 line style: 24px grid, 1.65 stroke, round caps)
     ====================================================================== */

  const ICONS = {
    plus: '<path d="M12 5v14M5 12h14"/>',
    search: '<circle cx="11" cy="11" r="6.5"/><path d="M19.25 19.25l-3.4-3.4"/>',
    folder: '<path d="M3.75 7A1.5 1.5 0 0 1 5.25 5.5h4.2l1.8 2h7.25A1.5 1.5 0 0 1 20 9v8.5A1.5 1.5 0 0 1 18.5 19h-13a1.5 1.5 0 0 1-1.75-1.5V7z"/>',
    sliders: '<path d="M4.5 7.5h15M4.5 16.5h15"/><circle cx="15.5" cy="7.5" r="2.25"/><circle cx="8.5" cy="16.5" r="2.25"/>',
    copy: '<rect x="9.25" y="9.25" width="10" height="10" rx="1.5"/><path d="M6.25 14.75H5.25A1.5 1.5 0 0 1 3.75 13.25V5.25A1.5 1.5 0 0 1 5.25 3.75h8A1.5 1.5 0 0 1 14.75 5.25v1"/>',
    check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
    chev: '<path d="M6 9.5l6 6 6-6"/>',
    file: '<path d="M6.5 3.75h7l4.75 4.75v10.25a1.5 1.5 0 0 1-1.5 1.5H6.5a1.5 1.5 0 0 1-1.5-1.5V5.25a1.5 1.5 0 0 1 1.5-1.5z"/><path d="M13.25 3.75V8.5h5"/>',
    edit: '<path d="M14.5 5.5l4 4L9 19H5v-4l9.5-9.5z"/><path d="M12.75 7.25l4 4"/>',
    terminal: '<rect x="3.75" y="5" width="16.5" height="14" rx="1.5"/><path d="M7.5 9.75l2.75 2.25L7.5 14.25M12.5 14.5h4"/>',
    image: '<rect x="3.75" y="4.75" width="16.5" height="14.5" rx="1.5"/><circle cx="9" cy="10" r="1.75"/><path d="M4 17l4.75-4.25 3.5 3 3-2.5L20 17.5"/>',
    arrow: '<path d="M12 19V5.5M6.25 11.25L12 5.5l5.75 5.75"/>',
    undo: '<path d="M8.5 7.5L4.75 11.25 8.5 15"/><path d="M5 11.25h9.25a4.75 4.75 0 0 1 0 9.5H12"/>',
    redo: '<path d="M19.25 12a7.25 7.25 0 1 1-2.1-5.1"/><path d="M19.5 4.75v4.5H15"/>',
    panel: '<rect x="3.75" y="4.75" width="16.5" height="14.5" rx="1.5"/><path d="M14.5 4.75v14.5"/>',
    panelLeft: '<rect x="3.75" y="4.75" width="16.5" height="14.5" rx="1.5"/><path d="M9.5 4.75v14.5"/>',
    sun: '<circle cx="12" cy="12" r="3.75"/><path d="M12 3.5v1.75M12 18.75v1.75M3.5 12h1.75M18.75 12h1.75M6 6l1.25 1.25M16.75 16.75L18 18M6 18l1.25-1.25M16.75 7.25L18 6"/>',
    moon: '<path d="M19.25 14.5A7.75 7.75 0 0 1 9.5 4.75a7.75 7.75 0 1 0 9.75 9.75z"/>',
    hex: '<polygon points="12,3.5 19.4,7.75 19.4,16.25 12,20.5 4.6,16.25 4.6,7.75"/>',
    trash: '<path d="M5 7h14l-.85 11.25A1.5 1.5 0 0 1 16.65 20H7.35a1.5 1.5 0 0 1-1.5-1.75L5 7zM4 7h16M9.5 7V5.25A1.25 1.25 0 0 1 10.75 4h2.5A1.25 1.25 0 0 1 14.5 5.25V7"/>',
    x: '<path d="M7 7l10 10M17 7L7 17"/>',
    at: '<circle cx="12" cy="12" r="3.5"/><path d="M15.5 12v1.5a2.5 2.5 0 0 0 5 0V12a8.5 8.5 0 1 0-3.3 6.7"/>',
    slash: '<path d="M15.5 4.5l-7 15"/>',
    shield: '<path d="M12 3.75l7 2.75v5.25c0 4.2-2.9 7.6-7 8.5-4.1-.9-7-4.3-7-8.5V6.5l7-2.75z"/><path d="M9 12l2.2 2.2L15.5 10"/>',
    plug: '<path d="M9 3.75v4.5M15 3.75v4.5M6.75 8.25h10.5v3a5.25 5.25 0 0 1-10.5 0v-3zM12 16.5v3.75"/>',
    book: '<path d="M5 4.75h9.5A2.5 2.5 0 0 1 17 7.25v12a2 2 0 0 0-2-2H5V4.75z"/><path d="M17 7.25h2v12.5h-4"/>',
    keyboard: '<rect x="3.25" y="6.25" width="17.5" height="11.5" rx="1.5"/><path d="M7 10h.01M10.33 10h.01M13.66 10h.01M17 10h.01M7 13.75h10"/>',
    refresh: '<path d="M19.25 12a7.25 7.25 0 0 1-13.1 4.25M4.75 12a7.25 7.25 0 0 1 13.1-4.25"/><path d="M18.25 4.25v3.75H14.5M5.75 19.75V16H9.5"/>',
    info: '<circle cx="12" cy="12" r="8.25"/><path d="M12 11v5M12 8h.01"/>',
    eye: '<path d="M2.75 12S6 5.75 12 5.75 21.25 12 21.25 12 18 18.25 12 18.25 2.75 12 2.75 12z"/><circle cx="12" cy="12" r="2.75"/>',
    external: '<path d="M13.5 4.75h5.75v5.75M19 5l-8 8M17.25 13.5v4.25a1.5 1.5 0 0 1-1.5 1.5H6.25a1.5 1.5 0 0 1-1.5-1.5V8.25a1.5 1.5 0 0 1 1.5-1.5h4.25"/>',
    compress: '<path d="M9 4.75V9H4.75M15 4.75V9h4.25M9 19.25V15H4.75M15 19.25V15h4.25"/>',
  };

  const ico = (name, extraClass) => {
    const cls = ['g-ico'];
    if (name === 'chev') cls.push('acc-chev');
    if (extraClass) cls.push(extraClass);
    return `<svg class="${cls.join(' ')}" viewBox="0 0 24 24" aria-hidden="true">${ICONS[name] || ''}</svg>`;
  };

  const hydrateIcons = (root = document) => {
    root.querySelectorAll('i[data-i]').forEach((el) => {
      const tpl = document.createElement('template');
      tpl.innerHTML = ico(el.dataset.i, el.className);
      const svg = tpl.content.firstElementChild;
      if (el.id) svg.id = el.id;
      el.replaceWith(svg);
    });
  };

  // Seven-cell honeycomb “thinking” indicator. Ring lights up first, centre last.
  const hexFlower = () => {
    const r = 2.9;
    const d = 5.6;
    const cell = (cx, cy) => {
      const pts = [];
      for (let k = 0; k < 6; k += 1) {
        const a = (Math.PI / 180) * (60 * k - 90);
        pts.push(`${(cx + r * Math.cos(a)).toFixed(2)},${(cy + r * Math.sin(a)).toFixed(2)}`);
      }
      return pts.join(' ');
    };
    const centres = [];
    for (let k = 0; k < 6; k += 1) {
      const a = (Math.PI / 180) * (60 * k);
      centres.push([10 + d * Math.cos(a), 10 + d * Math.sin(a)]);
    }
    centres.push([10, 10]);
    const polys = centres
      .map(([x, y], i) => `<polygon points="${cell(x, y)}" style="animation-delay:${(i * 0.14).toFixed(2)}s"/>`)
      .join('');
    return `<span class="hexflower" aria-hidden="true"><svg viewBox="0 0 20 20">${polys}</svg></span>`;
  };

  /* ======================================================================
     Helpers
     ====================================================================== */

  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));
  const uid = () => Math.random().toString(36).slice(2, 10);
  const clone = (o) => JSON.parse(JSON.stringify(o));
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const md = (s) => esc(s)
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/`([^`]+)`/g, '<code class="inline">$1</code>');
  const clockNow = () => new Date().toLocaleTimeString('sl-SI', { hour: '2-digit', minute: '2-digit' });
  const fmtK = (n) => (n >= 1000 ? `${(n / 1000).toFixed(1).replace('.', ',')}k` : String(n));

  // Slovenian plural: 1 / 2 / 3–4 / 5+
  const plural = (n, one, two, few, many) => {
    const m = n % 100;
    if (m === 1) return one;
    if (m === 2) return two;
    if (m === 3 || m === 4) return few;
    return many;
  };

  const ago = (ts) => {
    const min = Math.floor((Date.now() - ts) / 60000);
    if (min < 1) return 'zdaj';
    if (min < 60) return `${min} min`;
    const h = Math.floor(min / 60);
    if (h < 24) return `${h} h`;
    const d = Math.floor(h / 24);
    if (d < 7) return `${d} d`;
    const dt = new Date(ts);
    return `${dt.getDate()}. ${dt.getMonth() + 1}.`;
  };

  const fmtSize = (b) => {
    if (b < 1024 * 1024) return `${Math.max(1, Math.round(b / 1024))} KB`;
    return `${(b / 1048576).toFixed(1).replace('.', ',')} MB`;
  };

  const getPath = (obj, path) => path.split('.').reduce((o, k) => (o == null ? o : o[k]), obj);
  const setPath = (obj, path, value) => {
    const keys = path.split('.');
    const last = keys.pop();
    const target = keys.reduce((o, k) => o[k], obj);
    target[last] = value;
  };

  /* ======================================================================
     Providers
     ====================================================================== */

  const PROVIDERS = {
    llamacpp: { label: 'llama.cpp', sub: 'Lokalno · GGUF', local: true, health: '/health', fields: ['url', 'model', 'mmproj'] },
    ollama: { label: 'Ollama', sub: 'Lokalno ali v oblaku', local: true, health: '/api/tags', fields: ['url', 'model'] },
    lmstudio: { label: 'LM Studio', sub: 'Lokalno', local: true, health: '/models', fields: ['url', 'model'] },
    openai: { label: 'OpenAI-združljivo', sub: 'OpenAI, Groq, Mistral …', local: false, keyPlaceholder: 'sk-…', fields: ['url', 'key', 'model'] },
    anthropic: { label: 'Anthropic', sub: 'Lastni API ključ', local: false, keyPlaceholder: 'sk-ant-…', fields: ['key', 'model'] },
    gemini: { label: 'Google Gemini', sub: 'Lastni API ključ', local: false, keyPlaceholder: 'AIza…', fields: ['key', 'model'] },
  };

  const FIELDS = {
    url: { label: 'Naslov strežnika', mono: true },
    model: { label: 'Model', mono: true },
    mmproj: { label: 'Projektor za slike (mmproj)', mono: true, hint: 'Potreben za branje slik in skeniranih dokumentov.' },
    key: { label: 'API ključ', mono: true, secret: true, hint: 'Ključ se shrani lokalno in se pošilja samo ponudniku.' },
  };

  const isCvetka = (name) => /cvetka/i.test(name || '');
  const modelName = (s, id) => {
    const p = s.providers[id];
    if (PROVIDERS[id].local && isCvetka(p.model)) return 'Cvetka R1 27B';
    return p.model || PROVIDERS[id].label;
  };
  const providerReady = (s, id) => (PROVIDERS[id].local
    ? true
    : Boolean((s.providers[id].key || '').trim() && (s.providers[id].model || '').trim()));

  /* ======================================================================
     State + persistence
     ====================================================================== */

  const STORE = 'panj.state.v2';
  const DEFAULT_W = { left: 268, right: 344 };
  const LIMITS = { left: [200, 460], right: [260, 620] };
  const SCALES = [1, 1.1, 1.25, 1.5];
  const PREVIEW_REPLY = 'Panj še ni povezan z modelom, zato je to samo predogled odgovora. Ko bo daemon zagnan, bo tukaj odgovorila Cvetka.';

  const load = () => {
    try {
      const raw = localStorage.getItem(STORE);
      if (!raw) return DATA.seed();
      const s = JSON.parse(raw);
      if (!s || s.v !== 2 || !Array.isArray(s.projects) || !Array.isArray(s.convs)) return DATA.seed();
      s.settings = { ...DATA.defaultSettings(), ...(s.settings || {}) };
      ['openai', 'anthropic', 'gemini'].forEach((id) => {
        const p = s.settings.providers[id];
        if (!p) return;
        p.models = Array.isArray(p.models) ? p.models : [];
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
  };
  const timers = new Map(); // convId -> timeout id (simulated agent)

  const save = () => {
    try {
      localStorage.setItem(STORE, JSON.stringify(state, (k, v) => (k === 'url' && typeof v === 'string' && v.startsWith('blob:') ? undefined : v)));
    } catch (_) { /* storage unavailable */ }
  };

  const project = (id) => state.projects.find((p) => p.id === id) || null;
  const convById = (id) => state.convs.find((c) => c.id === id) || null;
  const activeConv = () => convById(state.activeId);
  const currentProject = () => {
    const c = activeConv();
    return project(c ? c.projectId : state.draftProjectId);
  };

  /* ======================================================================
     DOM refs
     ====================================================================== */

  const app = $('#app');
  hydrateIcons();

  const shell = $('#shell');
  const sideList = $('#side-list');
  const sideSearch = $('#side-search');
  const thread = $('#thread');
  const viewThread = $('#view-thread');
  const viewEmpty = $('#view-empty');
  const input = $('#composer-input');
  const composer = $('#composer');
  const attachBox = $('#composer-attach');
  const fileInput = $('#file-input');
  const imageInput = $('#image-input');
  const folderInput = $('#folder-input');
  const modelPick = $('#model-pick');
  const popAttach = $('#pop-attach');
  const popSuggest = $('#pop-suggest');
  const popCtx = $('#pop-ctx');
  const settingsEl = $('#settings');
  const dialogEl = $('#dialog');
  const paletteEl = $('#palette');
  const confirmEl = $('#confirm');
  const ctxMenu = $('#ctx-menu');
  const toastHost = $('#toast-host');

  /* ======================================================================
     Theme, scale, panels, resizing
     ====================================================================== */

  let settingsDraft = null; // non-null while the settings modal is open
  const live = () => settingsDraft || state.settings;
  const scale = () => live().scale || 1.25;

  const applyTheme = () => {
    const dark = live().theme === 'dark';
    app.classList.toggle('pane--dark', dark);
    app.classList.toggle('pane--light', !dark);
    const themeIco = $('#theme-ico');
    if (themeIco) themeIco.innerHTML = ICONS[dark ? 'sun' : 'moon'];
  };

  const applyScale = () => {
    app.style.setProperty('--ui-scale', String(scale()));
    applyLayout();
  };

  const MIN_MAIN = 500;

  const applyLayout = () => {
    let leftW = state.ui.leftOpen ? state.ui.left : 0;
    let rightW = state.ui.rightOpen ? state.ui.right : 0;
    const shellW = shell.offsetWidth;
    if (shellW > 0 && leftW + rightW > shellW - MIN_MAIN) {
      let excess = leftW + rightW - (shellW - MIN_MAIN);
      if (rightW > 0) {
        const take = Math.min(excess, Math.max(0, rightW - LIMITS.right[0]));
        rightW -= take;
        excess -= take;
      }
      if (leftW > 0 && excess > 0) {
        const take = Math.min(excess, Math.max(0, leftW - LIMITS.left[0]));
        leftW -= take;
      }
    }
    shell.style.setProperty('--left-w', `${leftW}px`);
    shell.style.setProperty('--right-w', `${rightW}px`);
    app.dataset.left = state.ui.leftOpen ? 'open' : 'closed';
    app.dataset.right = state.ui.rightOpen ? 'open' : 'closed';
  };

  const clampW = (side, w) => {
    const [mn, mx] = LIMITS[side];
    const other = side === 'left'
      ? (state.ui.rightOpen ? state.ui.right : 0)
      : (state.ui.leftOpen ? state.ui.left : 0);
    const availMax = shell.offsetWidth ? Math.max(mn, shell.offsetWidth - other - MIN_MAIN) : mx;
    return Math.max(mn, Math.min(mx, availMax, Math.round(w)));
  };

  window.addEventListener('resize', applyLayout);

  const startResize = (side, e) => {
    if (e.button !== 0) return;
    e.preventDefault();
    const handle = e.currentTarget;
    const rect = shell.getBoundingClientRect();
    // getBoundingClientRect and clientX are in zoomed (visual) pixels;
    // widths are stored in CSS pixels of the zoomed .app.
    const z = rect.width / shell.offsetWidth || 1;
    app.classList.add('is-resizing');
    handle.classList.add('is-active');
    const move = (ev) => {
      const w = side === 'left' ? (ev.clientX - rect.left) / z : (rect.right - ev.clientX) / z;
      state.ui[side] = clampW(side, w);
      applyLayout();
    };
    const up = () => {
      app.classList.remove('is-resizing');
      handle.classList.remove('is-active');
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', up);
      save();
    };
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', up);
  };

  $$('[data-resize]').forEach((h) => {
    const side = h.dataset.resize;
    h.addEventListener('pointerdown', (e) => startResize(side, e));
    h.addEventListener('dblclick', () => {
      state.ui[side] = DEFAULT_W[side];
      applyLayout();
      save();
    });
    h.addEventListener('keydown', (e) => {
      if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
      e.preventDefault();
      const grow = (e.key === 'ArrowRight') === (side === 'left');
      state.ui[side] = clampW(side, state.ui[side] + (grow ? 16 : -16));
      applyLayout();
      save();
    });
  });

  const setScale = (value) => {
    const s = settingsDraft || state.settings;
    s.scale = value;
    if (!settingsDraft) save();
    applyScale();
    if (settingsDraft) renderSettings();
    toast(`Velikost vmesnika: ${Math.round(value * 100)} %`);
  };
  const stepScale = (dir) => {
    const cur = scale();
    let i = SCALES.findIndex((v) => Math.abs(v - cur) < 0.001);
    if (i < 0) i = 2;
    const next = SCALES[Math.max(0, Math.min(SCALES.length - 1, i + dir))];
    if (next !== cur) setScale(next);
  };

  /* ======================================================================
     Toast, confirm, overlays, context menu
     ====================================================================== */

  let toastTimer = null;
  const toast = (text) => {
    toastHost.innerHTML = `<div class="g-toast"><span>${esc(text)}</span></div>`;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { toastHost.innerHTML = ''; }, 2600);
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
    openOverlay(confirmEl);
    setTimeout(() => okBtn.focus(), 30);
  };
  const closeConfirm = () => { closeOverlay(confirmEl); confirmCb = null; };

  const closeCtx = () => { ctxMenu.hidden = true; };
  const openCtx = (x, y, items) => {
    ctxMenu.innerHTML = items.map((it) => (it === '-'
      ? '<div class="g-menu-div"></div>'
      : `<button type="button" class="g-menu-item${it.danger ? ' g-menu-item--danger' : ''}" data-act="${it.act}" ${it.data || ''}>${ico(it.icon)}<span>${it.label}</span></button>`)).join('');
    ctxMenu.hidden = false;
    const z = scale();
    const r = ctxMenu.getBoundingClientRect();
    ctxMenu.style.left = `${Math.min(x, window.innerWidth - r.width - 8) / z}px`;
    ctxMenu.style.top = `${Math.min(y, window.innerHeight - r.height - 8) / z}px`;
  };

  const closePops = (except) => {
    [popAttach, popSuggest, popCtx].forEach((p) => { if (p !== except) p.dataset.open = 'false'; });
    if (except !== modelPick) modelPick.dataset.open = 'false';
    if (except !== popSuggest) ui.sugg = null;
    $$('.g-dropdown[data-open="true"]').forEach((d) => { if (d !== except) d.dataset.open = 'false'; });
  };

  /* ======================================================================
     Sidebar
     ====================================================================== */

  const inlineInput = (kind, id, value, placeholder) =>
    `<input class="inline-input" name="inline-${kind}" data-inline="${kind}" data-id="${id || ''}" value="${esc(value || '')}" placeholder="${esc(placeholder)}" maxlength="80" />`;

  const convRow = (c) => {
    const editing = ui.editing && ui.editing.type === 'conv' && ui.editing.id === c.id;
    const pending = c.messages.some((m) => m.pending);
    const waiting = c.messages.some((m) => m.approval && m.approval.state === 'pending');
    let meta = ago(c.updated);
    if (pending) meta = hexFlower();
    else if (waiting) meta = '<span class="unread-dot" title="Čaka na tvojo potrditev"></span>';
    else if (c.unread) meta = `<span class="unread-dot" title="Nov odgovor"></span>${ago(c.updated)}`;
    return `
      <div class="row conv-row" role="button" tabindex="0" data-act="open-conv" data-cid="${c.id}" ${c.id === state.activeId ? 'aria-current="page"' : ''} title="${esc(c.title)}">
        ${editing ? inlineInput('conv', c.id, c.title, 'Ime pogovora') : `<span class="row-title">${esc(c.title)}</span>
        <span class="row-time">${meta}</span>
        <span class="row-acts">
          <button type="button" class="icon-act" data-act="rename-conv" data-cid="${c.id}" title="Preimenuj (F2)" aria-label="Preimenuj pogovor">${ico('edit')}</button>
          <button type="button" class="icon-act icon-act--danger" data-act="delete-conv" data-cid="${c.id}" title="Izbriši (Delete)" aria-label="Izbriši pogovor">${ico('trash')}</button>
        </span>`}
      </div>`;
  };

  const renderSidebar = () => {
    const q = ui.query.trim().toLowerCase();
    const match = (c) => !q || c.title.toLowerCase().includes(q);
    const byTime = (a, b) => b.updated - a.updated;
    const activeProjId = (activeConv() ? activeConv().projectId : state.draftProjectId) || null;
    let html = '';
    let shownAny = false;

    html += `<div class="side-head"><span class="sidebar-label">Projekti</span>
      <button type="button" class="icon-act" data-act="new-project" title="Nov projekt" aria-label="Nov projekt">${ico('plus')}</button></div>`;

    state.projects.forEach((p) => {
      const convs = state.convs.filter((c) => c.projectId === p.id).sort(byTime);
      const shown = convs.filter(match);
      const nameHit = q && p.name.toLowerCase().includes(q);
      if (q && !shown.length && !nameHit) return;
      shownAny = true;
      const open = q ? true : p.open;
      const editing = ui.editing && ui.editing.type === 'project' && ui.editing.id === p.id;
      const list = (q && !nameHit) ? shown : convs;
      html += `
        <div class="proj">
          <div class="row project-row" role="button" tabindex="0" data-act="toggle-project" data-pid="${p.id}" data-open="${open}" data-active="${p.id === activeProjId}" title="${esc(p.path || p.name)}">
            ${ico('folder')}
            ${editing ? inlineInput('project', p.id, p.name, 'Ime projekta') : `<span class="row-title">${esc(p.name)}</span>
            <span class="row-count">${convs.length}</span>
            <span class="row-acts">
              <button type="button" class="icon-act" data-act="new-in-project" data-pid="${p.id}" title="Nov pogovor v projektu" aria-label="Nov pogovor v projektu">${ico('plus')}</button>
              <button type="button" class="icon-act" data-act="rename-project" data-pid="${p.id}" title="Preimenuj (F2)" aria-label="Preimenuj projekt">${ico('edit')}</button>
              <button type="button" class="icon-act icon-act--danger" data-act="delete-project" data-pid="${p.id}" title="Odstrani projekt" aria-label="Odstrani projekt">${ico('trash')}</button>
            </span>`}
          </div>
          ${open ? `<div class="conv-list">${list.map(convRow).join('')}${!list.length ? '<div class="row-empty">Ni pogovorov</div>' : ''}</div>` : ''}
        </div>`;
    });

    if (!state.projects.length) {
      html += '<div class="row-empty">Še nimaš projektov. Dodaj ga s +.</div>';
    }

    const loose = state.convs.filter((c) => !c.projectId).sort(byTime).filter(match);
    if (loose.length) {
      shownAny = true;
      html += `<div class="side-head"><span class="sidebar-label">Brez projekta</span></div>
        ${loose.map(convRow).join('')}`;
    }

    if (q && !shownAny) {
      html = `<div class="row-empty">Ni zadetkov za „${esc(ui.query)}“.</div>`;
    }

    sideList.innerHTML = html;

    const inl = $('.inline-input', sideList);
    if (inl) {
      inl.focus();
      inl.select();
    }
  };

  /* ======================================================================
     Thread
     ====================================================================== */

  const STEP_KIND = {
    read: { ico: 'file', c: 'mc-sky', verb: 'Prebrala', file: true },
    search: { ico: 'search', c: 'mc-tangerine', verb: 'Iskala' },
    edit: { ico: 'edit', c: 'mc-amber', verb: 'Uredila', file: true },
    run: { ico: 'terminal', c: 'mc-iris', verb: 'Zagnala' },
    list: { ico: 'folder', c: 'mc-cobalt', verb: 'Pregledala' },
  };

  const diffstat = (a, d) => `<span class="diffstat"><span class="add">+${a}</span> <span class="del">−${d}</span></span>`;

  const lineHtml = (s, diff) => {
    let cls = 'ln';
    let text = s;
    if (s.startsWith('✔ ')) {
      cls += ' ln--ok';
      text = s.slice(2);
    } else if (diff) {
      if (s.startsWith('@@')) cls += ' ln--hunk';
      else if (s.startsWith('+')) cls += ' ln--add';
      else if (s.startsWith('-')) cls += ' ln--del';
    }
    return `<span class="${cls}">${esc(text)}</span>`;
  };

  const codeHtml = (lines, diff, numbered) =>
    `<pre class="code${numbered ? ' code--numbered' : ''}">${lines.map((l) => lineHtml(l, diff)).join('')}</pre>`;

  const stepHtml = (st) => {
    const k = STEP_KIND[st.k];
    const hasBody = st.lines && st.lines.length;
    const right = st.k === 'edit' ? diffstat(st.add, st.del) : esc(st.r || '');
    const status = st.denied
      ? `<span class="step-denied" title="Zavrnjeno">${ico('x')}</span>`
      : `<span class="step-ok">${ico('check')}</span>`;
    const target = k.file
      ? `<button type="button" class="file-link" data-act="open-file" data-path="${esc(st.t)}" title="Odpri datoteko">${esc(st.t)}</button>`
      : `<b class="mono">${esc(st.t)}</b>`;
    return `
      <div class="step" data-open="${st.open && hasBody ? 'true' : 'false'}">
        <div class="step-head" ${hasBody ? 'role="button" tabindex="0" data-act="toggle-step"' : ''}>
          <span class="step-ico ${k.c}">${ico(k.ico)}</span>
          <span class="step-label">${k.verb} ${target}</span>
          <span class="step-right">${right} ${status}${hasBody ? ico('chev') : '<span class="chev-gap"></span>'}</span>
        </div>
        ${hasBody ? `<div class="step-body">${codeHtml(st.lines, st.k === 'edit')}</div>` : ''}
      </div>`;
  };

  const partHtml = (p) => {
    switch (p.t) {
      case 'think':
        return `<div class="think" data-open="${live().showThinking ? 'true' : 'false'}"><button type="button" class="think-btn" data-act="toggle-think">Razmišljala ${p.sec} s ${ico('chev')}</button><div class="think-body">${md(p.text)}</div></div>`;
      case 'steps':
        return `<div class="steps">${p.items.map(stepHtml).join('')}</div>`;
      case 'p':
        return `<div class="prose"><p>${md(p.text)}</p></div>`;
      case 'stopped':
        return '<div class="prose prose--muted"><p>Odgovor je bil ustavljen.</p></div>';
      case 'facts':
        return `<div class="facts">${p.items.map(([k, v, c]) => `<div class="fact ${c}"><span class="fact-k">${esc(k)}</span><span class="fact-v">${esc(v)}</span></div>`).join('')}</div>`;
      case 'table':
        return `<div class="g-table-wrap"><table class="g-table"><thead><tr>${p.head.map((h) => `<th>${esc(h)}</th>`).join('')}</tr></thead><tbody>${p.rows.map((r) => `<tr>${r.map((c) => `<td>${esc(c)}</td>`).join('')}</tr>`).join('')}</tbody></table></div>`;
      case 'list':
        return `<ul class="prose prose-list">${p.items.map((i) => `<li>${md(i)}</li>`).join('')}</ul>`;
      case 'quote':
        return `<blockquote class="quote">${md(p.text)}</blockquote>`;
      case 'code':
        return `<div class="codeblock"><div class="codeblock-head"><span class="mono">${esc(p.lang)}</span><button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="copy-code">${ico('copy')}<span>Kopiraj</span></button></div>${codeHtml(p.text.split('\n'), false)}</div>`;
      default:
        return '';
    }
  };

  const approvalHtml = (m, idx) => `
    <div class="approval">
      <div class="approval-head"><span class="step-ico mc-iris">${ico('terminal')}</span>Cvetka želi zagnati ukaz</div>
      <div class="approval-cmd">${esc(m.approval.cmd)}</div>
      <div class="approval-meta">V mapi ${esc(m.approval.cwd)} · časovna omejitev ${live().cmdTimeout} s</div>
      <div class="approval-actions">
        <button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="approval-deny" data-idx="${idx}">Zavrni</button>
        <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="approval-always" data-idx="${idx}">Vedno dovoli</button>
        <button type="button" class="g-btn g-btn--primary g-btn--sm" data-act="approval-once" data-idx="${idx}">${ico('check')}<span>Dovoli</span></button>
      </div>
    </div>`;

  const attachChip = (a, removable, i) => `
    <span class="attach-chip">
      <span class="attach-thumb ${a.image ? 'mc-amber' : 'mc-sky'}">${a.url ? `<img src="${a.url}" alt="" />` : ico(a.image ? 'image' : 'file')}</span>
      <span class="attach-name">${esc(a.name)}</span><span class="attach-size">${esc(a.size)}</span>
      ${removable ? `<button type="button" class="icon-act" data-act="remove-attach" data-i="${i}" aria-label="Odstrani priponko">${ico('x')}</button>` : ''}
    </span>`;

  const userHtml = (m, idx, c) => {
    if (ui.editMsg && ui.editMsg.cid === c.id && ui.editMsg.idx === idx) {
      return `
        <div class="msg-edit">
          <textarea id="edit-msg-input" name="edit-message">${esc(m.text)}</textarea>
          <div class="btn-row">
            <span class="card-sub" style="margin-right:auto">Sporočila za tem bodo zamenjana z novim odgovorom.</span>
            <button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="edit-cancel">Prekliči</button>
            <button type="button" class="g-btn g-btn--primary g-btn--sm" data-act="edit-save" data-idx="${idx}">Pošlji</button>
          </div>
        </div>`;
    }
    const busy = c.messages.some((x) => x.pending);
    return `
      <div class="msg-user">
        ${(m.attach || []).map((a) => attachChip(a, false)).join('')}
        ${m.text ? `<div class="msg-user-bubble">${md(m.text)}</div>` : ''}
        <div class="msg-user-actions">
          <button type="button" class="g-btn g-btn--ghost" data-act="copy-user" data-idx="${idx}">${ico('copy')}<span>Kopiraj</span></button>
          ${busy ? '' : `<button type="button" class="g-btn g-btn--ghost" data-act="edit-msg" data-idx="${idx}">${ico('edit')}<span>Uredi</span></button>`}
        </div>
      </div>`;
  };

  const agentHtml = (m, idx, c) => {
    const hasPending = c.changes.some((ch) => ch.state === 'pending');
    const isLast = idx === c.messages.length - 1;
    let body;
    if (m.pending) {
      body = `<div class="working">${hexFlower()}<span>Razmišlja …</span></div>`;
    } else {
      body = m.parts.map(partHtml).join('');
      if (m.approval && m.approval.state === 'pending') {
        body += approvalHtml(m, idx);
      } else {
        body += `
          <div class="msg-actions">
            <button type="button" class="g-btn g-btn--ghost" data-act="copy-msg">${ico('copy')}<span>Kopiraj</span></button>
            ${isLast ? `<button type="button" class="g-btn g-btn--ghost" data-act="regenerate" data-idx="${idx}">${ico('redo')}<span>Ponovi</span></button>` : ''}
            ${m.undo && hasPending ? `<button type="button" class="g-btn g-btn--ghost" data-act="reject-all">${ico('undo')}<span>Razveljavi spremembe</span></button>` : ''}
          </div>`;
      }
    }
    return `
      <div class="msg-agent">
        <span class="hex mc-coral" title="Cvetka">C</span>
        <div class="msg-agent-body">
          <div class="msg-meta"><b>Cvetka</b><span>${esc(m.time || '')}</span></div>
          ${body}
        </div>
      </div>`;
  };

  const greeting = () => {
    const h = new Date().getHours();
    if (h >= 5 && h < 10) return 'Dobro jutro.';
    if (h >= 10 && h < 18) return 'Dober dan.';
    return 'Dober večer.';
  };

  // Rough token estimate for the context ring.
  const contextStats = (c) => {
    const max = 32768;
    if (!c) return { system: 0, convo: 0, files: 0, total: 0, max };
    const from = c.compactAt || 0;
    const msgs = c.messages.slice(from);
    const convo = Math.round(JSON.stringify(msgs.map((m) => [m.text, m.parts])).length / 3.6) + (from ? 600 : 0);
    const files = msgs.reduce((n, m) => n + (m.attach || []).reduce((k, a) => k + (a.image ? 850 : 1200), 0), 0);
    const system = 1400;
    return { system, convo, files, total: system + convo + files, max };
  };

  const updateContextRing = () => {
    const c = activeConv();
    const st = contextStats(c);
    const pct = c ? Math.min(100, Math.round((st.total / st.max) * 100)) : 0;
    const circ = 37.7;
    $('#ctx-ring .ring-fill').setAttribute('stroke-dashoffset', String(circ - (circ * pct) / 100));
    $('#ctx-pct').textContent = `${pct} %`;
    if (popCtx.dataset.open === 'true') renderCtxPop();
  };

  const updateSendButton = () => {
    const c = activeConv();
    const busy = !!(c && c.messages.some((m) => m.pending));
    const btn = $('#send-btn');
    btn.dataset.act = busy ? 'stop' : 'send';
    btn.setAttribute('aria-label', busy ? 'Ustavi (Esc)' : 'Pošlji');
    btn.title = busy ? 'Ustavi (Esc)' : 'Pošlji (Enter)';
    btn.innerHTML = busy ? '<span class="stop-square"></span>' : ico('arrow');
  };

  const renderMain = () => {
    const c = activeConv();
    const p = currentProject();
    $('#crumb-project').textContent = p ? p.name : 'Brez projekta';
    $('#crumb-title').textContent = c ? c.title : 'Nov pogovor';
    document.title = c ? `${c.title} · Panj` : 'Panj';

    if (!c) {
      viewThread.hidden = true;
      viewEmpty.hidden = false;
      $('#greeting').textContent = greeting();
      $('#empty-sub').textContent = p
        ? `Nov pogovor v projektu ${p.name}.`
        : 'Kaj delamo danes? Cvetka teče na tvojem računalniku.';
    } else {
      viewEmpty.hidden = true;
      viewThread.hidden = false;
      thread.innerHTML = c.messages.map((m, i) => {
        const note = c.compactAt && i === c.compactAt ? '<div class="compact-note">Starejši del pogovora je strnjen v povzetek</div>' : '';
        return note + (m.role === 'user' ? userHtml(m, i, c) : agentHtml(m, i, c));
      }).join('');
      const ed = $('#edit-msg-input');
      if (ed) {
        ed.focus();
        ed.setSelectionRange(ed.value.length, ed.value.length);
      }
    }
    updateContextRing();
    updateSendButton();
  };

  const scrollBottom = () => { viewThread.scrollTop = viewThread.scrollHeight; };

  /* ======================================================================
     Inspector
     ====================================================================== */

  const emptyBox = (icon, text) => `<div class="insp-empty">${ico(icon)}<span>${text}</span></div>`;

  // Flatten a project's [depth, type, name] tree into full relative paths.
  const projectPaths = (p) => {
    const stack = [];
    return (p.files || []).map(([depth, type, name]) => {
      stack.length = depth;
      const path = [...stack, name].join('/');
      if (type === 'd') stack[depth] = name;
      return { depth, type, name, path };
    });
  };

  const renderInspector = () => {
    const c = activeConv();
    const p = currentProject();

    $$('#insp-tabs .g-seg-btn').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.tab === state.ui.tab)));
    $$('.insp-panel[data-panel]').forEach((el) => { el.hidden = el.dataset.panel !== state.ui.tab; });

    // Spremembe
    const changes = c ? c.changes : [];
    if (!changes.length) {
      $('#insp-changes').innerHTML = emptyBox('edit', 'V tem pogovoru še ni sprememb.');
    } else {
      const add = changes.reduce((s, ch) => s + ch.add, 0);
      const del = changes.reduce((s, ch) => s + ch.del, 0);
      const n = changes.length;
      const pendingN = changes.filter((ch) => ch.state === 'pending').length;
      $('#insp-changes').innerHTML = `
        <div class="insp-title"><span>${n} ${plural(n, 'datoteka spremenjena', 'datoteki spremenjeni', 'datoteke spremenjene', 'datotek spremenjenih')}</span>${diffstat(add, del)}</div>
        ${changes.map((ch, i) => `
          <div class="file-change">
            <button type="button" class="file-change-head" data-act="open-diff" data-i="${i}" title="Odpri razlike">
              <span class="step-ico mc-amber">${ico('edit')}</span>
              <span class="mono">${esc(ch.path)}</span>
              ${ch.state === 'accepted' ? '<span class="g-badge mc-iris">Sprejeto</span>' : diffstat(ch.add, ch.del)}
            </button>
            ${codeHtml(ch.lines.filter((l) => l.startsWith('+') || l.startsWith('-')), true)}
            ${ch.state === 'pending' ? `
              <div class="file-change-actions">
                <button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="reject-change" data-i="${i}">Zavrni</button>
                <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="accept-change" data-i="${i}">${ico('check')}<span>Sprejmi</span></button>
              </div>` : ''}
          </div>`).join('')}
        ${pendingN > 1 ? `<div class="btn-row" style="justify-content:flex-end"><button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="reject-all">Zavrni vse</button><button type="button" class="g-btn g-btn--primary g-btn--sm" data-act="accept-all">Sprejmi vse</button></div>` : ''}`;
    }

    // Datoteke
    if (!p) {
      $('#insp-files').innerHTML = emptyBox('folder', 'Ta pogovor ni povezan s projektom.');
    } else if (!p.files || !p.files.length) {
      $('#insp-files').innerHTML = `<div class="insp-title"><span>${esc(p.name)}</span></div>${emptyBox('folder', 'Projekt je še prazen.')}`;
    } else {
      const touched = new Set(changes.filter((ch) => ch.state === 'pending').map((ch) => ch.path));
      const entries = projectPaths(p);
      const fileCount = entries.filter((f) => f.type !== 'd').length;
      $('#insp-files').innerHTML = `
        <div class="insp-title"><span title="${esc(p.path || '')}">${esc(p.name)}</span><span>${fileCount} ${plural(fileCount, 'datoteka', 'datoteki', 'datoteke', 'datotek')}</span></div>
        <div class="tree">${entries.map((f) => (f.type === 'd'
          ? `<div class="tree-row" data-depth="${Math.min(f.depth, 3)}">${ico('folder')}<span>${esc(f.name)}</span></div>`
          : `<button type="button" class="tree-row" data-depth="${Math.min(f.depth, 3)}" data-act="open-file" data-path="${esc(f.path)}">${ico(f.type === 'i' ? 'image' : 'file')}<span>${esc(f.name)}</span>${touched.has(f.path) ? '<span class="tag" title="Spremenjeno">S</span>' : ''}</button>`)).join('')}
        </div>`;
    }

    // Terminal
    if (!c || !c.terminal.length) {
      $('#insp-term').innerHTML = emptyBox('terminal', 'Ukazi, ki jih zažene Cvetka, se izpišejo tukaj.');
    } else {
      $('#insp-term').innerHTML = `
        <div class="term">
          <div class="term-head">${ico('terminal')}<span class="mono">${esc(p ? p.path || p.name : '~')}</span></div>
          ${codeHtml(c.terminal, false)}
        </div>
        <div class="btn-row" style="justify-content:flex-end"><button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="clear-terminal">Počisti</button></div>`;
    }
  };

  const renderAll = () => {
    renderSidebar();
    renderMain();
    renderInspector();
    renderPicker();
    renderExecSeg();
  };

  /* ======================================================================
     Simulated agent (until the daemon is connected)
     ====================================================================== */

  const COMMAND_RULES = [
    [/git/i, 'git status'],
    [/npm|node/i, 'npm test'],
    [/namesti|pip|odvisnost/i, 'pip install -r requirements.txt'],
    [/test|zaženi|zazeni|poženi|pozeni|ukaz|build|prevedi kodo/i, 'pytest -q'],
  ];

  const pickCommand = (text) => {
    const rule = COMMAND_RULES.find(([re]) => re.test(text));
    return rule ? rule[1] : null;
  };

  const playDone = () => {
    if (!live().sound) return;
    try {
      const ctx = new (window.AudioContext || window.webkitAudioContext)();
      const o = ctx.createOscillator();
      const g = ctx.createGain();
      o.frequency.value = 660;
      g.gain.setValueAtTime(0.08, ctx.currentTime);
      g.gain.exponentialRampToValueAtTime(0.0001, ctx.currentTime + 0.35);
      o.connect(g).connect(ctx.destination);
      o.start();
      o.stop(ctx.currentTime + 0.36);
    } catch (_) { /* audio unavailable */ }
  };

  const finishReply = (c) => {
    c.updated = Date.now();
    if (state.activeId !== c.id) c.unread = true;
    save();
    renderSidebar();
    if (state.activeId === c.id) {
      renderMain();
      renderInspector();
      scrollBottom();
    }
    playDone();
  };

  const runCommand = (c, reply, cmd) => {
    const out = 'Daemon ni povezan, zato ukaz v predogledu ni bil zagnan.';
    reply.parts.push({ t: 'steps', items: [{ k: 'run', t: cmd, r: 'predogled', lines: [out] }] });
    reply.parts.push({ t: 'p', text: PREVIEW_REPLY });
    c.terminal.push(`$ ${cmd}`, out, '');
  };

  const runAgent = (c, text) => {
    const reply = { role: 'agent', time: clockNow(), pending: true, parts: [] };
    c.messages.push(reply);
    c.updated = Date.now();
    save();

    const id = setTimeout(() => {
      timers.delete(c.id);
      if (!convById(c.id)) return;
      reply.pending = false;
      reply.time = clockNow();
      const p = project(c.projectId);
      const cmd = p ? pickCommand(text) : null;
      if (cmd) {
        const s = state.settings;
        const allowed = !s.confirmCommands || s.allow.some((a) => cmd === a || cmd.startsWith(`${a} `));
        reply.parts.push({ t: 'p', text: 'Za nadaljevanje moram zagnati ukaz v projektu.' });
        if (allowed) runCommand(c, reply, cmd);
        else reply.approval = { cmd, cwd: p.path || p.name, state: 'pending' };
      } else {
        reply.parts.push({ t: 'p', text: PREVIEW_REPLY });
      }
      finishReply(c);
    }, 1500);
    timers.set(c.id, id);
  };

  const stopReply = () => {
    const c = activeConv();
    if (!c) return;
    const reply = c.messages.find((m) => m.pending);
    if (!reply) return;
    clearTimeout(timers.get(c.id));
    timers.delete(c.id);
    reply.pending = false;
    reply.parts = [{ t: 'stopped' }];
    save();
    renderAll();
  };

  /* ======================================================================
     Composer: attachments, sending, suggestions, popovers
     ====================================================================== */

  let attachments = [];
  const renderAttach = () => {
    attachBox.hidden = !attachments.length;
    attachBox.innerHTML = attachments.map((a, i) => attachChip(a, true, i)).join('');
  };
  const addFiles = (files) => {
    Array.from(files).forEach((f) => {
      const image = (f.type || '').startsWith('image/');
      attachments.push({ name: f.name, size: fmtSize(f.size), image, url: image ? URL.createObjectURL(f) : null });
    });
    renderAttach();
    input.focus();
  };

  const autosize = () => {
    input.style.height = 'auto';
    input.style.height = `${Math.min(input.scrollHeight, 220)}px`;
  };

  const send = () => {
    const text = input.value.trim();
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
    c.messages.push({ role: 'user', text, attach: attachments.map((a) => ({ ...a })) });
    attachments = [];
    renderAttach();
    input.value = '';
    autosize();
    closePops();
    runAgent(c, text);
    renderAll();
    scrollBottom();
  };

  const SLASH = [
    { cmd: '/nov', label: 'Nov pogovor', icon: 'plus', run: () => startNewChat() },
    { cmd: '/projekt', label: 'Nov projekt', icon: 'folder', run: () => openNewProject() },
    { cmd: '/strni', label: 'Strni kontekst pogovora', icon: 'compress', run: () => compactNow() },
    { cmd: '/nastavitve', label: 'Odpri nastavitve', icon: 'sliders', run: () => openSettings() },
    { cmd: '/tema', label: 'Preklopi svetlo ali temno temo', icon: 'moon', run: () => toggleTheme() },
    { cmd: '/bliznjice', label: 'Bližnjice na tipkovnici', icon: 'keyboard', run: () => openSettings('keys') },
  ];

  const renderSuggest = () => {
    const s = ui.sugg;
    if (!s) {
      popSuggest.dataset.open = 'false';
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
    popSuggest.innerHTML = html;
    popSuggest.dataset.open = 'true';
    const sel = $('[aria-selected="true"]', popSuggest);
    if (sel) sel.scrollIntoView({ block: 'nearest' });
  };

  const updateSuggest = () => {
    const pos = input.selectionStart;
    const before = input.value.slice(0, pos);
    const slash = /^\/(\S*)$/.exec(before);
    if (slash) {
      const q = slash[1].toLowerCase();
      const items = SLASH.filter((x) => x.cmd.slice(1).startsWith(q) || x.label.toLowerCase().includes(q));
      ui.sugg = { type: 'slash', items, sel: 0, start: 0 };
      closePops(popSuggest);
      renderSuggest();
      return;
    }
    const mention = /(^|\s)@([^\s@]*)$/.exec(before);
    if (mention) {
      const q = mention[2].toLowerCase();
      const p = currentProject();
      const items = p ? projectPaths(p).filter((f) => f.type !== 'd' && f.path.toLowerCase().includes(q)).slice(0, 30) : [];
      ui.sugg = { type: 'mention', items, sel: 0, start: pos - mention[2].length - 1 };
      closePops(popSuggest);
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
      input.value = '';
      autosize();
      ui.sugg = null;
      renderSuggest();
      it.run();
      return;
    }
    const pos = input.selectionStart;
    const insert = `@${it.path} `;
    input.value = input.value.slice(0, s.start) + insert + input.value.slice(pos);
    const caret = s.start + insert.length;
    input.setSelectionRange(caret, caret);
    ui.sugg = null;
    renderSuggest();
    autosize();
    input.focus();
  };

  const insertAtCaret = (txt) => {
    const pos = input.selectionStart;
    const needsSpace = pos > 0 && !/\s$/.test(input.value.slice(0, pos));
    const ins = (needsSpace ? ' ' : '') + txt;
    input.value = input.value.slice(0, pos) + ins + input.value.slice(input.selectionEnd);
    const caret = pos + ins.length;
    input.focus();
    input.setSelectionRange(caret, caret);
    autosize();
    updateSuggest();
  };

  // Context popover
  const renderCtxPop = () => {
    const c = activeConv();
    const st = contextStats(c);
    const pct = (n) => `${Math.min(100, (n / st.max) * 100).toFixed(1)}%`;
    popCtx.innerHTML = `
      <div class="sidebar-label" style="padding:0">Kontekst</div>
      <div class="ctx-big">${fmtK(st.total)} <small>od ${fmtK(st.max)} žetonov</small></div>
      <div class="ctx-bar"><span style="width:${pct(st.system)};background:var(--c-sky-fg)"></span><span style="width:${pct(st.convo)};background:var(--honey-line)"></span><span style="width:${pct(st.files)};background:var(--c-iris-fg)"></span></div>
      <div class="ctx-legend">
        <div><i style="background:var(--c-sky-fg)"></i>Sistemska navodila<b>${fmtK(st.system)}</b></div>
        <div><i style="background:var(--honey-line)"></i>Pogovor<b>${fmtK(st.convo)}</b></div>
        <div><i style="background:var(--c-iris-fg)"></i>Priponke<b>${fmtK(st.files)}</b></div>
      </div>
      <div class="pop-row"><span>Samodejno strnjevanje</span><button type="button" class="g-switch" role="switch" aria-checked="${state.settings.compaction}" data-act="toggle-compaction" aria-label="Samodejno strnjevanje"><span class="g-switch-knob"></span></button></div>
      <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="compact-now" ${!c || c.messages.length < 3 ? 'disabled' : ''}>${ico('compress')}<span>Strni zdaj</span></button>`;
  };

  const compactNow = () => {
    const c = activeConv();
    if (!c || c.messages.length < 3) {
      toast('Pogovor je prekratek za strnjevanje.');
      return;
    }
    c.compactAt = c.messages.length - 1;
    save();
    renderMain();
    scrollBottom();
    toast('Starejši del pogovora je strnjen.');
  };

  // Model picker
  const renderPicker = () => {
    const s = state.settings;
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
    input.placeholder = cv
      ? 'Vprašaj Cvetko ali opiši nalogo …  (@ za datoteke, / za ukaze)'
      : `Vprašaj ${name} ali opiši nalogo …  (@ za datoteke, / za ukaze)`;
  };

  const renderExecSeg = () => {
    const confirm = live().confirmCommands;
    $$('#exec-seg .g-seg-btn').forEach((b) => b.setAttribute('aria-pressed', String((b.dataset.exec === 'confirm') === confirm)));
  };

  /* ======================================================================
     Navigation actions
     ====================================================================== */

  const startNewChat = (projectId) => {
    const cur = activeConv();
    state.draftProjectId = projectId !== undefined ? projectId : (cur ? cur.projectId : state.draftProjectId);
    state.activeId = null;
    ui.editMsg = null;
    if (state.draftProjectId) {
      const p = project(state.draftProjectId);
      if (p) p.open = true;
    }
    save();
    renderAll();
    input.focus();
  };

  const openConv = (id) => {
    const c = convById(id);
    if (!c) return;
    if (state.activeId !== id) ui.editMsg = null;
    state.activeId = id;
    c.unread = false;
    if (c.projectId) {
      const p = project(c.projectId);
      if (p) p.open = true;
    }
    save();
    renderAll();
    scrollBottom();
  };

  const deleteConv = (id) => {
    const c = convById(id);
    if (!c) return;
    askConfirm({
      title: 'Izbrišem pogovor?',
      text: `Pogovor „${c.title}“ bo trajno izbrisan. Datoteke v projektu ostanejo nespremenjene.`,
      ok: 'Izbriši',
    }, () => {
      clearTimeout(timers.get(id));
      timers.delete(id);
      state.convs = state.convs.filter((x) => x.id !== id);
      if (state.activeId === id) {
        state.activeId = null;
        state.draftProjectId = c.projectId;
      }
      save();
      renderAll();
      toast('Pogovor je izbrisan.');
    });
  };

  const deleteProject = (id) => {
    const p = project(id);
    if (!p) return;
    const n = state.convs.filter((c) => c.projectId === id).length;
    askConfirm({
      title: 'Odstranim projekt?',
      text: n
        ? `Projekt „${p.name}“ bo odstranjen iz Panja skupaj z ${n} ${plural(n, 'pogovorom', 'pogovoroma', 'pogovori', 'pogovori')}. Datoteke na disku ostanejo nedotaknjene.`
        : `Projekt „${p.name}“ bo odstranjen iz Panja. Datoteke na disku ostanejo nedotaknjene.`,
      ok: 'Odstrani',
    }, () => {
      const active = activeConv();
      state.convs.filter((c) => c.projectId === id).forEach((c) => { clearTimeout(timers.get(c.id)); timers.delete(c.id); });
      state.convs = state.convs.filter((c) => c.projectId !== id);
      state.projects = state.projects.filter((x) => x.id !== id);
      if ((active && active.projectId === id) || state.draftProjectId === id) {
        state.activeId = null;
        state.draftProjectId = null;
      }
      save();
      renderAll();
      toast('Projekt je odstranjen.');
    });
  };

  const commitInline = (el, cancel) => {
    if (!ui.editing) return;
    const { type, id } = ui.editing;
    ui.editing = null;
    const value = el.value.trim();
    if (!cancel && value) {
      if (type === 'project') {
        const p = project(id);
        if (p) p.name = value;
      } else {
        const c = convById(id);
        if (c) c.title = value;
      }
      save();
      renderAll();
      return;
    }
    renderSidebar();
  };

  const toggleTheme = () => {
    const s = settingsDraft || state.settings;
    s.theme = s.theme === 'dark' ? 'light' : 'dark';
    if (!settingsDraft) save();
    applyTheme();
    if (settingsDraft) renderSettings();
  };

  const copyText = async (text, msg = 'Kopirano v odložišče.') => {
    try {
      await navigator.clipboard.writeText(text);
    } catch (_) {
      const ta = document.createElement('textarea');
      ta.value = text;
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      ta.remove();
    }
    toast(msg);
  };

  /* ======================================================================
     Generic dialog
     ====================================================================== */

  let dialogCtx = null;
  const openDialog = ({ title, icon = '', mono = false, wide = false, body, foot, onSubmit, onMount }) => {
    $('#dialog-title').textContent = title;
    $('#dialog-title').classList.toggle('mono', mono);
    $('#dialog-icon').innerHTML = icon;
    $('#dialog-body').innerHTML = body;
    $('#dialog-body').classList.toggle('dialog-body--flush', wide);
    $('#dialog-foot').innerHTML = foot;
    $('.dialog', dialogEl).classList.toggle('dialog--wide', wide);
    dialogCtx = { onSubmit };
    openOverlay(dialogEl);
    if (onMount) onMount();
    else setTimeout(() => { const f = $('#dialog-body input, #dialog-body textarea'); if (f) f.focus(); }, 40);
  };
  const closeDialog = () => {
    closeOverlay(dialogEl);
    dialogCtx = null;
  };
  const dialogError = (msg) => {
    const el = $('#dialog-err');
    if (!el) return;
    el.textContent = msg;
    el.hidden = !msg;
  };

  // File viewer + diff viewer
  const openFile = (path, change) => {
    const p = currentProject();
    const icon = `<span class="step-ico ${change ? 'mc-amber' : 'mc-sky'}">${ico(change ? 'edit' : 'file')}</span>`;
    let body;
    if (change) {
      body = codeHtml(change.lines, true);
    } else {
      const content = p ? DATA.files[`${p.id}:${path}`] : null;
      if (content) body = codeHtml(content, false, true);
      else if (/\.(pdf|jpe?g|png|gif|webp)$/i.test(path)) body = emptyBox('image', 'Predogled te vrste datoteke bo na voljo, ko bo Panj povezan z daemonom.');
      else body = emptyBox('file', 'Vsebina datoteke se bo naložila iz daemona, ko bo ta povezan.');
    }
    const idx = change ? activeConv().changes.indexOf(change) : -1;
    const foot = `
      <span class="card-sub mono">${esc(p ? `${p.path || p.name}\\${path.replace(/\//g, '\\')}` : path)}</span>
      <button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="copy-path" data-path="${esc(path)}">${ico('copy')}<span>Kopiraj pot</span></button>
      ${change && change.state === 'pending'
        ? `<button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="reject-change" data-i="${idx}" data-close="1">Zavrni</button>
           <button type="button" class="g-btn g-btn--primary g-btn--sm" data-act="accept-change" data-i="${idx}" data-close="1">${ico('check')}<span>Sprejmi</span></button>`
        : `<button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="close-dialog">Zapri</button>`}`;
    openDialog({ title: path, icon, mono: true, wide: true, body, foot, onMount: () => {} });
  };

  // New project
  let pendingTree = null;
  const openNewProject = () => {
    pendingTree = null;
    openDialog({
      title: 'Nov projekt',
      icon: `<span class="step-ico mc-cobalt">${ico('folder')}</span>`,
      body: `
        <label class="field"><span class="field-label">Ime projekta</span><input class="g-input" id="np-name" name="np-name" placeholder="npr. obdelava-dokumentov" maxlength="60" /></label>
        <div class="field">
          <span class="field-label">Mapa</span>
          <div class="input-wrap"><input class="g-input mono" id="np-path" name="np-path" placeholder="C:\\Projekti\\ime-projekta" /><button type="button" class="g-btn g-btn--matte" data-act="np-browse">Prebrskaj …</button></div>
          <span class="field-hint" id="np-hint">Cvetka bo brala in pisala samo znotraj te mape.</span>
        </div>
        <div class="field-error" id="dialog-err" hidden></div>`,
      foot: `<button type="button" class="g-btn g-btn--ghost" data-act="close-dialog">Prekliči</button><button type="button" class="g-btn g-btn--primary" data-act="dialog-submit">Ustvari projekt</button>`,
      onSubmit: () => {
        const name = $('#np-name').value.trim();
        const path = $('#np-path').value.trim();
        if (!name) { dialogError('Vpiši ime projekta.'); $('#np-name').focus(); return; }
        if (state.projects.some((p) => p.name.toLowerCase() === name.toLowerCase())) { dialogError('Projekt s tem imenom že obstaja.'); return; }
        const p = { id: `p${uid()}`, name, path: path || name, open: true, files: pendingTree || [] };
        state.projects.push(p);
        closeDialog();
        startNewChat(p.id);
        toast(`Projekt ${name} je dodan.`);
      },
    });
  };

  // Build a [depth, type, name] tree from a folder picked with webkitdirectory.
  const treeFromFiles = (fileList) => {
    const root = {};
    Array.from(fileList).slice(0, 400).forEach((f) => {
      const parts = (f.webkitRelativePath || f.name).split('/').slice(1);
      if (parts.some((x) => x === 'node_modules' || x === '.git' || x === '__pycache__')) return;
      let node = root;
      parts.forEach((part, i) => {
        if (i === parts.length - 1) node[part] = /\.(png|jpe?g|gif|webp)$/i.test(part) ? 'i' : 'f';
        else node = (node[part] = typeof node[part] === 'object' ? node[part] : {});
      });
    });
    const out = [];
    const walk = (node, depth) => {
      const keys = Object.keys(node).sort((a, b) => {
        const da = typeof node[a] === 'object';
        const db = typeof node[b] === 'object';
        return da === db ? a.localeCompare(b, 'sl') : (da ? -1 : 1);
      });
      keys.forEach((k) => {
        if (typeof node[k] === 'object') {
          out.push([depth, 'd', k]);
          walk(node[k], depth + 1);
        } else out.push([depth, node[k], k]);
      });
    };
    walk(root, 0);
    return out.slice(0, 300);
  };

  folderInput.addEventListener('change', () => {
    const files = folderInput.files;
    if (!files.length) return;
    const folder = (files[0].webkitRelativePath || '').split('/')[0];
    pendingTree = treeFromFiles(files);
    if (!$('#np-name').value.trim()) $('#np-name').value = folder;
    if (!$('#np-path').value.trim()) $('#np-path').value = folder;
    $('#np-hint').textContent = `Izbrana mapa ${folder} · ${files.length} ${plural(files.length, 'datoteka', 'datoteki', 'datoteke', 'datotek')}.`;
    folderInput.value = '';
  });

  /* ======================================================================
     Settings
     ====================================================================== */

  let settingsSection = 'models';
  const sui = { test: null, update: null, showKey: false, fetchingModels: false, modelsErr: null };

  const switchHtml = (bind, value, label) =>
    `<button type="button" class="g-switch" role="switch" aria-checked="${!!value}" data-bind="${bind}" aria-label="${esc(label)}"><span class="g-switch-knob"></span></button>`;

  const rowSwitch = (bind, title, sub) => `
    <div class="setting-row">
      <div class="setting-row-text"><b>${title}</b><span>${sub}</span></div>
      ${switchHtml(bind, getPath(settingsDraft, bind), title)}
    </div>`;

  const rowNumber = (bind, title, sub, unit) => `
    <div class="setting-row">
      <div class="setting-row-text"><b>${title}</b><span>${sub}</span></div>
      <div class="btn-row"><input class="g-input mono" type="number" min="1" name="${bind}" data-bind="${bind}" data-type="number" value="${esc(getPath(settingsDraft, bind))}" />${unit ? `<span class="card-sub">${unit}</span>` : ''}</div>
    </div>`;

  const sectionHead = (title, sub) => `<div><div class="modal-section-title">${title}</div><div class="modal-section-sub">${sub}</div></div>`;

  const SECTIONS = {
    models: () => {
      const s = settingsDraft;
      const id = s.provider;
      const meta = PROVIDERS[id];
      const fields = meta.fields.map((f) => {
        const fm = FIELDS[f];
        const bind = `providers.${id}.${f}`;
        const val = getPath(s, bind) ?? '';
        if (fm.secret) {
          return `<div class="field"><span class="field-label">${fm.label}</span>
            <div class="input-wrap"><input class="g-input mono" type="${sui.showKey ? 'text' : 'password'}" name="${bind}" data-bind="${bind}" value="${esc(val)}" placeholder="${esc(meta.keyPlaceholder || 'API ključ')}" autocomplete="off" />
            <button type="button" class="g-btn g-btn--matte g-icon-btn" data-act="toggle-key" title="${sui.showKey ? 'Skrij' : 'Pokaži'}" aria-label="Pokaži ključ">${ico('eye')}</button></div>
            <span class="field-hint">${fm.hint}</span></div>`;
        }
        if (f === 'model' && !meta.local) {
          const p = s.providers[id];
          const hasKey = !!(p.key || '').trim();
          const models = Array.isArray(p.models) ? p.models : [];
          let trigHtml;
          if (!hasKey) trigHtml = '<span class="g-dropdown-placeholder">Najprej vpiši API ključ</span>';
          else if (sui.fetchingModels) trigHtml = '<span class="g-dropdown-placeholder">Nalagam modele …</span>';
          else if (val) trigHtml = `<span class="mono">${esc(val)}</span>`;
          else trigHtml = '<span class="g-dropdown-placeholder">Izberi model …</span>';
          const menuHtml = models.length
            ? models.map((m) => `<button type="button" class="g-dropdown-opt mono" aria-selected="${m === val}" data-act="dd-pick" data-value="${esc(m)}"><span>${esc(m)}</span>${ico('check', 'g-dropdown-check')}</button>`).join('')
            : `<div class="g-dropdown-empty">${esc(sui.modelsErr || 'Klikni gumb za osvežitev, da se naložijo modeli z API-ja.')}</div>`;
          const hintHtml = !hasKey
            ? '<span class="field-hint" id="cloud-model-hint">Modeli se naložijo z API-ja, ko vpišeš API ključ.</span>'
            : sui.modelsErr
              ? `<span class="field-error" id="cloud-model-hint">${esc(sui.modelsErr)}</span>`
              : '<span class="field-hint" id="cloud-model-hint">Izberi model s seznama, pridobljenega iz API-ja.</span>';
          return `<div class="field"><span class="field-label">${fm.label}</span>
            <div class="input-wrap">
              <div class="g-dropdown" data-open="false" data-dd="${bind}">
                <button type="button" class="g-dropdown-trigger" id="cloud-model-trigger" data-act="dd-toggle" ${!hasKey ? 'disabled' : ''}>${trigHtml}${ico('chev', 'g-dropdown-chev')}</button>
                <div class="g-dropdown-menu">${menuHtml}</div>
              </div>
              <button type="button" class="g-btn g-btn--matte g-icon-btn" data-act="fetch-models" title="Naloži razpoložljive modele" aria-label="Naloži razpoložljive modele" ${!hasKey || sui.fetchingModels ? 'disabled' : ''}>${ico('refresh')}</button>
            </div>
            ${hintHtml}</div>`;
        }
        return `<label class="field"><span class="field-label">${fm.label}</span>
          <input class="g-input${fm.mono ? ' mono' : ''}" ${fm.number ? 'type="number" data-type="number"' : ''} name="${bind}" data-bind="${bind}" value="${esc(val)}" />
          ${fm.hint ? `<span class="field-hint">${fm.hint}</span>` : ''}</label>`;
      });
      const t = sui.test;
      const banner = t
        ? `<span class="banner-state" data-state="${t.state}">${t.state === 'testing' ? hexFlower() : ico(t.state === 'ok' ? 'check' : t.state === 'err' ? 'x' : 'info')}${esc(t.msg)}</span>`
        : `<span class="banner-state">${ico('info')}Preizkusi, ali se strežnik odziva.</span>`;
      const fbOptions = Object.keys(PROVIDERS).filter((x) => x !== id);
      const fb = fbOptions.includes(s.fallbackProvider) ? s.fallbackProvider : fbOptions[0];
      return `
        ${sectionHead('Ponudnik modela', 'Cvetka prek llama.cpp je privzeta. Ostali ponudniki so na voljo kot rezerva ali za primerjavo.')}
        <div class="provider-grid">${Object.entries(PROVIDERS).map(([pid, pm]) => `
          <button type="button" class="provider" aria-pressed="${pid === id}" data-act="set-provider" data-provider="${pid}">${pm.label}<small>${pm.sub}</small></button>`).join('')}
        </div>
        ${fields.join('')}
        <div class="g-banner">${banner}<button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="test-conn" ${t && t.state === 'testing' ? 'disabled' : ''}>Preizkusi povezavo</button></div>
        <div class="setting-group">
          ${id === 'llamacpp' || id === 'ollama' ? rowSwitch('vision', 'Slikovni vhod', 'Cvetka bere slike, skenirane dokumente in račune.') : ''}
          ${rowSwitch('fallback', 'Rezervni ponudnik', 'Če izbrani ponudnik ne odgovori, uporabi drugega.')}
          ${s.fallback ? `
          <div class="setting-row">
            <div class="setting-row-text"><b>Rezerva</b><span>Ponudnik, ki prevzame, ko glavni ne odgovori.</span></div>
            <div class="g-dropdown" data-open="false" data-dd="fallbackProvider" style="width:210px">
              <button type="button" class="g-dropdown-trigger" data-act="dd-toggle"><span>${PROVIDERS[fb].label}</span>${ico('chev', 'g-dropdown-chev')}</button>
              <div class="g-dropdown-menu">${fbOptions.map((x) => `<button type="button" class="g-dropdown-opt" aria-selected="${x === fb}" data-act="dd-pick" data-value="${x}">${PROVIDERS[x].label}${ico('check', 'g-dropdown-check')}</button>`).join('')}</div>
            </div>
          </div>` : ''}
        </div>`;
    },
    behavior: () => `
      ${sectionHead('Vedenje agenta', 'Kako samostojno Cvetka dela v tvojem projektu.')}
      <div class="setting-group">
        ${rowSwitch('confirmCommands', 'Potrjevanje ukazov', 'Pred vsakim ukazom v terminalu vpraša za dovoljenje. Enako kot »S potrditvijo« v polju za pisanje.')}
        ${rowSwitch('sandbox', 'Samo znotraj projekta', 'Agent ne sme brati ali pisati izven mape projekta.')}
        ${rowSwitch('compaction', 'Samodejno strnjevanje konteksta', 'Ko se kontekst napolni, starejši del pogovora povzame.')}
        ${rowSwitch('showThinking', 'Pokaži razmišljanje', 'Razmišljanje modela je privzeto razprto.')}
        ${rowSwitch('sound', 'Zvok ob koncu', 'Kratek zvok, ko Cvetka konča odgovor.')}
        ${rowNumber('maxIterations', 'Največ korakov', 'Koliko orodij sme agent uporabiti za eno nalogo.', '')}
        ${rowNumber('cmdTimeout', 'Časovna omejitev ukaza', 'Po tem času se ukaz v terminalu prekine.', 's')}
      </div>`,
    security: () => {
      const list = settingsDraft.allow;
      const n = list.length;
      return `
        ${sectionHead('Dovoljeni ukazi', 'Ti ukazi se izvedejo brez vprašanja tudi v načinu »S potrditvijo«. Ujema se začetek ukaza.')}
        <div class="input-wrap"><input class="g-input mono" id="allow-input" name="allow-input" placeholder="npr. npm test" /><button type="button" class="g-btn g-btn--matte" data-act="allow-add">${ico('plus')}<span>Dodaj</span></button></div>
        ${n ? `
          <div class="allow-head">
            <span>${n} ${plural(n, 'dovoljen ukaz', 'dovoljena ukaza', 'dovoljeni ukazi', 'dovoljenih ukazov')}</span>
            <button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="allow-clear">Počisti vse</button>
          </div>
          <div class="list-card">${list.map((a, i) => `
            <div class="allow-item">
              <span class="allow-cmd mono">${esc(a)}</span>
              <button type="button" class="icon-act icon-act--danger" data-act="allow-remove" data-i="${i}" title="Odstrani" aria-label="Odstrani ${esc(a)}">${ico('trash')}</button>
            </div>`).join('')}
          </div>` : emptyBox('shield', 'Ni dovoljenih ukazov.')}`;
    },
    look: () => `
      ${sectionHead('Videz', 'Spremembe vidiš takoj. Shranijo se, ko klikneš Shrani.')}
      <div class="setting-group">
        <div class="setting-row">
          <div class="setting-row-text"><b>Tema</b><span>Svetel kamen ali temen ogljik.</span></div>
          <div class="g-segment" role="group" aria-label="Tema">
            <button type="button" class="g-seg-btn" aria-pressed="${settingsDraft.theme === 'light'}" data-act="set-theme" data-value="light">Svetla</button>
            <button type="button" class="g-seg-btn" aria-pressed="${settingsDraft.theme === 'dark'}" data-act="set-theme" data-value="dark">Temna</button>
          </div>
        </div>
        <div class="setting-row">
          <div class="setting-row-text"><b>Velikost vmesnika</b><span>Tudi s Ctrl + in Ctrl −, Ctrl 0 vrne na 125 %.</span></div>
          <div class="g-segment" role="group" aria-label="Velikost vmesnika">
            ${SCALES.map((v) => `<button type="button" class="g-seg-btn" aria-pressed="${Math.abs(settingsDraft.scale - v) < 0.001}" data-act="set-scale" data-value="${v}">${Math.round(v * 100)} %</button>`).join('')}
          </div>
        </div>
        <div class="setting-row">
          <div class="setting-row-text"><b>Podatki predogleda</b><span>Vrne projekte, pogovore in nastavitve v začetno stanje.</span></div>
          <button type="button" class="g-btn g-btn--danger g-btn--sm" data-act="reset-demo">Ponastavi</button>
        </div>
      </div>`,
    mcp: () => `
      ${sectionHead('MCP strežniki', 'Zunanja orodja, ki jih Cvetka lahko uporablja prek protokola Model Context Protocol.')}
      ${settingsDraft.mcp.length ? `<div class="list-card">${settingsDraft.mcp.map((m) => `
        <div class="list-item">
          <span class="step-ico mc-cobalt">${ico('plug')}</span>
          <div class="list-item-text"><b>${esc(m.name)}</b><span class="mono">${esc(`${m.cmd} ${m.args}`.trim())}</span></div>
          <button type="button" class="icon-act" data-act="mcp-edit" data-id="${m.id}" title="Uredi" aria-label="Uredi">${ico('edit')}</button>
          <button type="button" class="icon-act icon-act--danger" data-act="mcp-delete" data-id="${m.id}" title="Odstrani" aria-label="Odstrani">${ico('trash')}</button>
          <button type="button" class="g-switch" role="switch" aria-checked="${m.enabled}" data-act="mcp-toggle" data-id="${m.id}" aria-label="Vklopi ${esc(m.name)}"><span class="g-switch-knob"></span></button>
        </div>`).join('')}</div>` : emptyBox('plug', 'Ni dodanih strežnikov.')}
      <div><button type="button" class="g-btn g-btn--matte" data-act="mcp-edit">${ico('plus')}<span>Dodaj strežnik</span></button></div>`,
    skills: () => `
      ${sectionHead('Veščine', 'Navodila, ki jih Cvetka uporabi, ko so pomembna za nalogo.')}
      ${settingsDraft.skills.length ? `<div class="list-card">${settingsDraft.skills.map((k) => `
        <div class="list-item">
          <span class="step-ico mc-iris">${ico('book')}</span>
          <div class="list-item-text"><b>${esc(k.name)}</b><span>${esc(k.desc)}</span></div>
          <button type="button" class="icon-act" data-act="skill-edit" data-id="${k.id}" title="Uredi" aria-label="Uredi">${ico('edit')}</button>
          <button type="button" class="icon-act icon-act--danger" data-act="skill-delete" data-id="${k.id}" title="Odstrani" aria-label="Odstrani">${ico('trash')}</button>
          <button type="button" class="g-switch" role="switch" aria-checked="${k.enabled}" data-act="skill-toggle" data-id="${k.id}" aria-label="Vklopi ${esc(k.name)}"><span class="g-switch-knob"></span></button>
        </div>`).join('')}</div>` : emptyBox('book', 'Ni dodanih veščin.')}
      <div><button type="button" class="g-btn g-btn--matte" data-act="skill-edit">${ico('plus')}<span>Dodaj veščino</span></button></div>`,
    keys: () => {
      const k = (...keys) => keys.map((x) => `<kbd>${x}</kbd>`).join('');
      const rows = [
        ['Iskanje in ukazi', k('Ctrl', 'K')], ['Nov pogovor', k('Ctrl', 'N')], ['Leva plošča', k('Ctrl', 'B')],
        ['Desna plošča', k('Ctrl', 'J')], ['Nastavitve', k('Ctrl', ',')], ['Pošlji sporočilo', k('Enter')],
        ['Nova vrstica', k('Shift', 'Enter')], ['Ustavi odgovor', k('Esc')], ['Povečaj ali pomanjšaj vmesnik', `${k('Ctrl', '+')}${k('Ctrl', '−')}`],
        ['Privzeta velikost', k('Ctrl', '0')], ['Preimenuj izbrani pogovor', k('F2')], ['Izbriši izbrani pogovor', k('Delete')],
        ['Omeni datoteko', k('@')], ['Ukazi v polju za pisanje', k('/')],
      ];
      return `${sectionHead('Bližnjice', 'Bližnjice na tipkovnici v Panju.')}
        <div class="shortcut-list">${rows.map(([a, b]) => `<div><span>${a}</span><span>${b}</span></div>`).join('')}</div>`;
    },
    updates: () => {
      const u = sui.update;
      return `
        ${sectionHead('Posodobitve', 'Panj preveri posodobitve ob zagonu in jih namesti ob naslednjem zagonu.')}
        <div class="g-banner">
          <span class="banner-state" data-state="${u ? u.state : ''}">${u && u.state === 'testing' ? hexFlower() : ico(u && u.state === 'ok' ? 'check' : 'info')}${esc(u ? u.msg : 'Različica 0.1.0 (predogled)')}</span>
          <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="check-updates" ${u && u.state === 'testing' ? 'disabled' : ''}>Preveri zdaj</button>
        </div>
        <div class="setting-group">${rowSwitch('autoUpdate', 'Samodejne posodobitve', 'Novo različico prenese v ozadju in preveri njen podpis SHA-256.')}</div>`;
    },
    about: () => `
      <div class="about">
        <svg class="logo" viewBox="0 0 24 24" aria-hidden="true"><polygon class="logo-rim" points="12,2.2 20.5,7.1 20.5,16.9 12,21.8 3.5,16.9 3.5,7.1" /><polygon class="logo-cell" points="12,8 15.5,10 15.5,14 12,16 8.5,14 8.5,10" /></svg>
        ${sectionHead('Panj 0.1.0', 'Slovenski lokalni AI harness za družino modelov Micka.')}
        <div class="list-card" style="width:100%">
          <div class="list-item"><div class="list-item-text"><b>Modeli Micka in Cvetka</b><span>CJVT, Univerza v Ljubljani · licenca Apache-2.0</span></div></div>
          <div class="list-item"><div class="list-item-text"><b>Lokalno izvajanje</b><span>llama.cpp, Ollama ali LM Studio na tvojem računalniku</span></div></div>
          <div class="list-item"><div class="list-item-text"><b>Podatki</b><span>Pogovori in nastavitve ostanejo na tvojem računalniku</span></div></div>
        </div>
      </div>`,
  };

  const settingsDirty = () => settingsDraft && JSON.stringify(settingsDraft) !== JSON.stringify(state.settings);

  const renderSettings = () => {
    if (!settingsDraft) return;
    $$('#settings-nav [data-stab]').forEach((b) => b.toggleAttribute('aria-current', b.dataset.stab === settingsSection));
    $$('#settings-nav [data-stab][aria-current]').forEach((b) => b.setAttribute('aria-current', 'page'));
    const body = $('#settings-body');
    const scrollTop = body.dataset.section === settingsSection ? body.scrollTop : 0;
    body.innerHTML = `<div class="insp-panel">${SECTIONS[settingsSection]()}</div>`;
    body.dataset.section = settingsSection;
    body.scrollTop = scrollTop;
    updateSettingsFoot();
  };

  const updateSettingsFoot = () => {
    const dirty = settingsDirty();
    $('#settings-status').innerHTML = dirty
      ? '<span class="dirty-note">Neshranjene spremembe</span>'
      : 'Nastavitve se shranijo v <span class="mono">~/.panj/nastavitve.json</span>';
    $('#settings-save').disabled = !dirty;
  };

  const openSettings = (section) => {
    closePops();
    settingsDraft = clone(state.settings);
    settingsSection = section || settingsSection || 'models';
    sui.test = null;
    sui.update = null;
    sui.showKey = false;
    sui.fetchingModels = false;
    sui.modelsErr = null;
    $('#settings-body').dataset.section = '';
    renderSettings();
    openOverlay(settingsEl);
  };

  const discardSettings = () => {
    settingsDraft = null;
    closeOverlay(settingsEl);
    applyTheme();
    applyScale();
    renderExecSeg();
  };

  const closeSettings = () => {
    if (settingsDirty()) {
      askConfirm({ title: 'Zavržem spremembe?', text: 'Nastavitve, ki jih nisi shranil, bodo izgubljene.', ok: 'Zavrzi' }, discardSettings);
      return;
    }
    discardSettings();
  };

  const saveSettings = () => {
    if (!settingsDraft) return;
    state.settings = settingsDraft;
    settingsDraft = null;
    closeOverlay(settingsEl);
    save();
    applyTheme();
    applyScale();
    renderAll();
    toast('Nastavitve so shranjene.');
  };

  const testConnection = async () => {
    const s = settingsDraft;
    const id = s.provider;
    const meta = PROVIDERS[id];
    if (!meta.local) {
      sui.test = providerReady(s, id)
        ? { state: 'info', msg: 'Ponudniki v oblaku se preizkusijo prek daemona, ki še ni povezan.' }
        : { state: 'err', msg: 'Najprej vpiši API ključ.' };
      renderSettings();
      return;
    }
    const base = (s.providers[id].url || '').replace(/\/+$/, '');
    sui.test = { state: 'testing', msg: `Preverjam ${base} …` };
    renderSettings();
    try {
      const ctrl = new AbortController();
      const to = setTimeout(() => ctrl.abort(), 3000);
      await fetch(base + meta.health, { mode: 'no-cors', signal: ctrl.signal, cache: 'no-store' });
      clearTimeout(to);
      sui.test = { state: 'ok', msg: `Strežnik na ${base} se odziva.` };
    } catch (_) {
      sui.test = { state: 'err', msg: `Strežnik na ${base} se ne odziva. Ali je ${meta.label} zagnan?` };
    }
    if (settingsDraft) renderSettings();
  };

  const fetchModels = async (id) => {
    const p = settingsDraft && settingsDraft.providers[id];
    const key = p ? (p.key || '').trim() : '';
    if (!key) return;
    sui.fetchingModels = true;
    sui.modelsErr = null;
    renderSettings();
    try {
      const ctrl = new AbortController();
      const to = setTimeout(() => ctrl.abort(), 5000);
      let models = [];
      if (id === 'openai') {
        const base = (p.url || 'https://api.openai.com/v1').replace(/\/+$/, '');
        const r = await fetch(`${base}/models`, { headers: { Authorization: `Bearer ${key}` }, signal: ctrl.signal });
        if (!r.ok) throw new Error();
        const d = await r.json();
        models = (d.data || []).map((m) => m.id).filter(Boolean).sort();
      } else if (id === 'gemini') {
        const r = await fetch(`https://generativelanguage.googleapis.com/v1beta/models?key=${encodeURIComponent(key)}`, { signal: ctrl.signal });
        if (!r.ok) throw new Error();
        const d = await r.json();
        models = (d.models || []).map((m) => (m.name || '').replace(/^models\//, '')).filter(Boolean).sort();
      } else if (id === 'anthropic') {
        const r = await fetch('https://api.anthropic.com/v1/models', {
          headers: { 'x-api-key': key, 'anthropic-version': '2023-06-01' },
          signal: ctrl.signal,
        });
        if (!r.ok) throw new Error();
        const d = await r.json();
        models = (d.data || []).map((m) => m.id).filter(Boolean);
      }
      clearTimeout(to);
      if (settingsDraft && settingsDraft.providers[id]) {
        settingsDraft.providers[id].models = models;
        if (!settingsDraft.providers[id].model && models.length) settingsDraft.providers[id].model = models[0];
        if (!models.length) sui.modelsErr = 'API ni vrnil nobenega modela.';
      }
    } catch (_) {
      sui.modelsErr = 'Modelov ni bilo mogoče naložiti (preveri API ključ ali poveži daemon).';
    } finally {
      sui.fetchingModels = false;
      if (settingsDraft && settingsSection === 'models') renderSettings();
    }
  };

  const openMcpEditor = (id) => {
    const m = id ? settingsDraft.mcp.find((x) => x.id === id) : { name: '', cmd: '', args: '', env: '' };
    openDialog({
      title: id ? 'Uredi MCP strežnik' : 'Nov MCP strežnik',
      icon: `<span class="step-ico mc-cobalt">${ico('plug')}</span>`,
      body: `
        <label class="field"><span class="field-label">Ime</span><input class="g-input" id="mcp-name" name="mcp-name" value="${esc(m.name)}" placeholder="npr. git" /></label>
        <div class="form-row-2">
          <label class="field"><span class="field-label">Ukaz</span><input class="g-input mono" id="mcp-cmd" name="mcp-cmd" value="${esc(m.cmd)}" placeholder="npx" /></label>
          <label class="field"><span class="field-label">Argumenti</span><input class="g-input mono" id="mcp-args" name="mcp-args" value="${esc(m.args)}" placeholder="-y paket" /></label>
        </div>
        <label class="field"><span class="field-label">Okoljske spremenljivke</span><textarea class="g-input mono" id="mcp-env" name="mcp-env" rows="3" placeholder="KLJUC=vrednost">${esc(m.env)}</textarea><span class="field-hint">Ena spremenljivka na vrstico.</span></label>
        <div class="field-error" id="dialog-err" hidden></div>`,
      foot: `<button type="button" class="g-btn g-btn--ghost" data-act="close-dialog">Prekliči</button><button type="button" class="g-btn g-btn--primary" data-act="dialog-submit">${id ? 'Shrani' : 'Dodaj'}</button>`,
      onSubmit: () => {
        const name = $('#mcp-name').value.trim();
        const cmd = $('#mcp-cmd').value.trim();
        if (!name || !cmd) { dialogError('Ime in ukaz sta obvezna.'); return; }
        const data = { name, cmd, args: $('#mcp-args').value.trim(), env: $('#mcp-env').value.trim() };
        if (id) Object.assign(m, data);
        else settingsDraft.mcp.push({ id: `m${uid()}`, enabled: true, ...data });
        closeDialog();
        renderSettings();
      },
    });
  };

  const openSkillEditor = (id) => {
    const k = id ? settingsDraft.skills.find((x) => x.id === id) : { name: '', desc: '', body: '' };
    openDialog({
      title: id ? 'Uredi veščino' : 'Nova veščina',
      icon: `<span class="step-ico mc-iris">${ico('book')}</span>`,
      body: `
        <label class="field"><span class="field-label">Ime</span><input class="g-input" id="sk-name" name="sk-name" value="${esc(k.name)}" placeholder="npr. Slovenski pravopis" /></label>
        <label class="field"><span class="field-label">Kdaj se uporabi</span><input class="g-input" id="sk-desc" name="sk-desc" value="${esc(k.desc)}" placeholder="Kratek opis za Cvetko" /></label>
        <label class="field"><span class="field-label">Navodila</span><textarea class="g-input" id="sk-body" name="sk-body" rows="6">${esc(k.body)}</textarea></label>
        <div class="field-error" id="dialog-err" hidden></div>`,
      foot: `<button type="button" class="g-btn g-btn--ghost" data-act="close-dialog">Prekliči</button><button type="button" class="g-btn g-btn--primary" data-act="dialog-submit">${id ? 'Shrani' : 'Dodaj'}</button>`,
      onSubmit: () => {
        const name = $('#sk-name').value.trim();
        const body = $('#sk-body').value.trim();
        if (!name || !body) { dialogError('Ime in navodila sta obvezna.'); return; }
        const data = { name, desc: $('#sk-desc').value.trim(), body };
        if (id) Object.assign(k, data);
        else settingsDraft.skills.push({ id: `s${uid()}`, enabled: true, ...data });
        closeDialog();
        renderSettings();
      },
    });
  };

  const addAllow = () => {
    const el = $('#allow-input');
    const v = el.value.trim();
    if (!v) return;
    if (!settingsDraft.allow.includes(v)) settingsDraft.allow.push(v);
    renderSettings();
    $('#allow-input').focus();
  };

  /* ======================================================================
     Command palette
     ====================================================================== */

  const pal = { items: [], sel: 0 };

  const paletteActions = () => [
    { icon: 'plus', label: 'Nov pogovor', hint: 'Ctrl+N', run: () => startNewChat() },
    { icon: 'folder', label: 'Nov projekt', run: () => openNewProject() },
    { icon: 'sliders', label: 'Nastavitve', hint: 'Ctrl+,', run: () => openSettings() },
    { icon: 'hex', label: 'Ponudnik modela', run: () => openSettings('models') },
    { icon: 'moon', label: 'Preklopi temo', run: () => toggleTheme() },
    { icon: 'panelLeft', label: 'Skrij ali pokaži levo ploščo', hint: 'Ctrl+B', run: () => togglePanel('left') },
    { icon: 'panel', label: 'Skrij ali pokaži desno ploščo', hint: 'Ctrl+J', run: () => togglePanel('right') },
    { icon: 'plus', label: 'Povečaj vmesnik', hint: 'Ctrl++', run: () => stepScale(1) },
    { icon: 'compress', label: 'Pomanjšaj vmesnik', hint: 'Ctrl+−', run: () => stepScale(-1) },
    { icon: 'keyboard', label: 'Bližnjice', run: () => openSettings('keys') },
  ];

  const renderPalette = () => {
    const q = $('#palette-input').value.trim().toLowerCase();
    const groups = [];
    const convs = state.convs
      .filter((c) => !q || c.title.toLowerCase().includes(q))
      .sort((a, b) => b.updated - a.updated)
      .slice(0, q ? 12 : 5)
      .map((c) => {
        const p = project(c.projectId);
        return { icon: 'file', label: c.title, hint: p ? p.name : 'Brez projekta', run: () => openConv(c.id) };
      });
    const projects = state.projects
      .filter((p) => q && p.name.toLowerCase().includes(q))
      .map((p) => ({ icon: 'folder', label: p.name, hint: 'Nov pogovor v projektu', run: () => startNewChat(p.id) }));
    const actions = paletteActions().filter((a) => !q || a.label.toLowerCase().includes(q));
    if (convs.length) groups.push([q ? 'Pogovori' : 'Nedavni pogovori', convs]);
    if (projects.length) groups.push(['Projekti', projects]);
    if (actions.length) groups.push(['Dejanja', actions]);
    pal.items = groups.flatMap(([, items]) => items);
    if (pal.sel >= pal.items.length) pal.sel = Math.max(0, pal.items.length - 1);
    let i = 0;
    $('#palette-list').innerHTML = pal.items.length
      ? groups.map(([label, items]) => `<div class="sidebar-label">${label}</div>${items.map((it) => {
        const idx = i++;
        return `<button type="button" class="palette-item" role="option" data-act="pal-run" data-i="${idx}" aria-selected="${idx === pal.sel}">${ico(it.icon)}<span>${esc(it.label)}</span>${it.hint ? `<small>${esc(it.hint)}</small>` : ''}</button>`;
      }).join('')}`).join('')
      : `<div class="palette-empty">Ni zadetkov za „${esc(q)}“.</div>`;
    const sel = $('.palette-item[aria-selected="true"]', paletteEl);
    if (sel) sel.scrollIntoView({ block: 'nearest' });
  };

  const openPalette = () => {
    closePops();
    pal.sel = 0;
    $('#palette-input').value = '';
    renderPalette();
    openOverlay(paletteEl);
    setTimeout(() => $('#palette-input').focus(), 30);
  };
  const closePalette = () => closeOverlay(paletteEl);
  const runPalette = (i) => {
    const it = pal.items[i];
    if (!it) return;
    closePalette();
    it.run();
  };

  const togglePanel = (side) => {
    const key = side === 'left' ? 'leftOpen' : 'rightOpen';
    state.ui[key] = !state.ui[key];
    applyLayout();
    save();
  };

  /* ======================================================================
     Click handling
     ====================================================================== */

  const handleAct = (act, el, e) => {
    const c = activeConv();
    switch (act) {
      // Top bar
      case 'toggle-theme': toggleTheme(); return true;
      case 'toggle-left': togglePanel('left'); return true;
      case 'toggle-right': togglePanel('right'); return true;
      case 'open-palette': openPalette(); return true;
      case 'open-settings': openSettings(el.dataset.section); return true;
      case 'close-settings': closeSettings(); return true;
      case 'save-settings': saveSettings(); return true;

      // Sidebar
      case 'new-chat': startNewChat(); return true;
      case 'new-in-project': closeCtx(); startNewChat(el.dataset.pid); return true;
      case 'new-project': closeCtx(); openNewProject(); return true;
      case 'toggle-project': {
        const p = project(el.dataset.pid);
        if (p) { p.open = !p.open; save(); renderSidebar(); }
        return true;
      }
      case 'rename-project': closeCtx(); ui.editing = { type: 'project', id: el.dataset.pid }; renderSidebar(); return true;
      case 'delete-project': closeCtx(); deleteProject(el.dataset.pid); return true;
      case 'open-conv': closeCtx(); openConv(el.dataset.cid); return true;
      case 'rename-conv': closeCtx(); ui.editing = { type: 'conv', id: el.dataset.cid }; renderSidebar(); return true;
      case 'delete-conv': closeCtx(); deleteConv(el.dataset.cid); return true;

      // Confirm
      case 'confirm-ok': { const cb = confirmCb; closeConfirm(); if (cb) cb(); return true; }
      case 'confirm-cancel': closeConfirm(); return true;

      // Dialog
      case 'close-dialog': closeDialog(); return true;
      case 'dialog-submit': if (dialogCtx && dialogCtx.onSubmit) dialogCtx.onSubmit(); return true;
      case 'np-browse': folderInput.click(); return true;
      case 'copy-path': {
        const p = currentProject();
        const path = el.dataset.path;
        copyText(p ? `${p.path || p.name}\\${path.replace(/\//g, '\\')}` : path, 'Pot je kopirana.');
        return true;
      }

      // Thread
      case 'toggle-think':
      case 'toggle-step': {
        const box = el.closest(act === 'toggle-think' ? '.think' : '.step');
        box.dataset.open = box.dataset.open === 'true' ? 'false' : 'true';
        return true;
      }
      case 'open-file': openFile(el.dataset.path); return true;
      case 'copy-msg': {
        const body = el.closest('.msg-agent-body');
        const text = $$('.prose, .facts, .g-table-wrap, .quote, .codeblock pre', body).map((n) => n.innerText.trim()).join('\n\n');
        copyText(text);
        return true;
      }
      case 'copy-user': if (c) copyText(c.messages[+el.dataset.idx].text || ''); return true;
      case 'copy-code': copyText(el.closest('.codeblock').querySelector('pre').innerText); return true;
      case 'edit-msg': if (c) { ui.editMsg = { cid: c.id, idx: +el.dataset.idx }; renderMain(); } return true;
      case 'edit-cancel': ui.editMsg = null; renderMain(); return true;
      case 'edit-save': {
        if (!c) return true;
        const idx = +el.dataset.idx;
        const text = $('#edit-msg-input').value.trim();
        if (!text) { toast('Sporočilo ne sme biti prazno.'); return true; }
        c.messages[idx].text = text;
        c.messages = c.messages.slice(0, idx + 1);
        if (c.compactAt && c.compactAt > idx) c.compactAt = 0;
        ui.editMsg = null;
        runAgent(c, text);
        renderAll();
        scrollBottom();
        return true;
      }
      case 'regenerate': {
        if (!c) return true;
        const idx = +el.dataset.idx;
        const prevUser = [...c.messages.slice(0, idx)].reverse().find((m) => m.role === 'user');
        c.messages = c.messages.slice(0, idx);
        runAgent(c, prevUser ? prevUser.text : '');
        renderAll();
        scrollBottom();
        return true;
      }
      case 'approval-once':
      case 'approval-always':
      case 'approval-deny': {
        if (!c) return true;
        const m = c.messages[+el.dataset.idx];
        if (!m || !m.approval) return true;
        const cmd = m.approval.cmd;
        if (act === 'approval-deny') {
          m.approval.state = 'denied';
          m.parts.push({ t: 'steps', items: [{ k: 'run', t: cmd, r: 'zavrnjeno', denied: true }] });
          m.parts.push({ t: 'p', text: 'Ukaza nisem zagnala. Povej, kako naj nadaljujem.' });
        } else {
          if (act === 'approval-always' && !state.settings.allow.includes(cmd)) {
            state.settings.allow.push(cmd);
            toast(`Ukaz ${cmd} je dodan med dovoljene.`);
          }
          m.approval.state = 'approved';
          runCommand(c, m, cmd);
        }
        save();
        renderAll();
        return true;
      }
      case 'reject-all':
        if (c) {
          const paths = c.changes.filter((ch) => ch.state === 'pending').map((ch) => ch.path);
          c.changes = c.changes.filter((ch) => ch.state !== 'pending');
          save(); renderMain(); renderInspector();
          if (paths.length) toast(`Razveljavljeno: ${paths.join(', ')}`);
        }
        return true;
      case 'accept-all':
        if (c) {
          c.changes.forEach((ch) => { ch.state = 'accepted'; });
          save(); renderMain(); renderInspector();
          toast('Vse spremembe so sprejete.');
        }
        return true;
      case 'accept-change':
        if (c && c.changes[+el.dataset.i]) {
          c.changes[+el.dataset.i].state = 'accepted';
          if (el.dataset.close) closeDialog();
          save(); renderMain(); renderInspector();
          toast('Spremembe so sprejete.');
        }
        return true;
      case 'reject-change':
        if (c && c.changes[+el.dataset.i]) {
          const [ch] = c.changes.splice(+el.dataset.i, 1);
          if (el.dataset.close) closeDialog();
          save(); renderMain(); renderInspector();
          toast(`Spremembe v ${ch.path} so razveljavljene.`);
        }
        return true;
      case 'open-diff':
        if (c && c.changes[+el.dataset.i]) openFile(c.changes[+el.dataset.i].path, c.changes[+el.dataset.i]);
        return true;
      case 'clear-terminal':
        if (c) { c.terminal = []; save(); renderInspector(); }
        return true;

      // Composer
      case 'send': send(); return true;
      case 'stop': stopReply(); return true;
      case 'toggle-attach': {
        const open = popAttach.dataset.open !== 'true';
        closePops(popAttach);
        popAttach.dataset.open = String(open);
        return true;
      }
      case 'pick-files': closePops(); fileInput.click(); return true;
      case 'pick-image': closePops(); imageInput.click(); return true;
      case 'start-mention': closePops(); insertAtCaret('@'); return true;
      case 'start-slash':
        closePops();
        input.value = '/';
        input.focus();
        input.setSelectionRange(1, 1);
        updateSuggest();
        return true;
      case 'sugg-pick': pickSuggest(+el.dataset.i); return true;
      case 'remove-attach': {
        const [a] = attachments.splice(+el.dataset.i, 1);
        if (a && a.url) URL.revokeObjectURL(a.url);
        renderAttach();
        return true;
      }
      case 'toggle-pick': {
        const open = modelPick.dataset.open !== 'true';
        closePops(modelPick);
        modelPick.dataset.open = String(open);
        return true;
      }
      case 'pick-provider': {
        const id = el.dataset.provider;
        if (!providerReady(state.settings, id)) {
          closePops();
          openSettings('models');
          settingsDraft.provider = id;
          renderSettings();
          return true;
        }
        state.settings.provider = id;
        save();
        closePops();
        renderPicker();
        updateContextRing();
        toast(`Model: ${modelName(state.settings, id)}`);
        return true;
      }
      case 'toggle-ctx': {
        const open = popCtx.dataset.open !== 'true';
        closePops(popCtx);
        if (open) renderCtxPop();
        popCtx.dataset.open = String(open);
        return true;
      }
      case 'toggle-compaction':
        state.settings.compaction = !state.settings.compaction;
        save();
        renderCtxPop();
        return true;
      case 'compact-now': closePops(); compactNow(); return true;

      // Palette
      case 'pal-run': runPalette(+el.dataset.i); return true;

      // Settings internals
      case 'set-provider':
        settingsDraft.provider = el.dataset.provider;
        sui.test = null;
        sui.showKey = false;
        sui.fetchingModels = false;
        sui.modelsErr = null;
        renderSettings();
        return true;
      case 'toggle-key': sui.showKey = !sui.showKey; renderSettings(); return true;
      case 'fetch-models': fetchModels(settingsDraft.provider); return true;
      case 'test-conn': testConnection(); return true;
      case 'set-theme': settingsDraft.theme = el.dataset.value; applyTheme(); renderSettings(); return true;
      case 'set-scale': settingsDraft.scale = +el.dataset.value; applyScale(); renderSettings(); return true;
      case 'allow-add': addAllow(); return true;
      case 'allow-remove': settingsDraft.allow.splice(+el.dataset.i, 1); renderSettings(); return true;
      case 'allow-clear':
        if (settingsDraft.allow.length > 3) {
          askConfirm({ title: 'Počistim vse dovoljene ukaze?', text: `Odstranjenih bo ${settingsDraft.allow.length} dovoljenih ukazov, ko shraniš nastavitve.`, ok: 'Počisti' }, () => {
            settingsDraft.allow = [];
            renderSettings();
          });
        } else {
          settingsDraft.allow = [];
          renderSettings();
        }
        return true;
      case 'mcp-edit': openMcpEditor(el.dataset.id); return true;
      case 'mcp-toggle': {
        const m = settingsDraft.mcp.find((x) => x.id === el.dataset.id);
        if (m) { m.enabled = !m.enabled; renderSettings(); }
        return true;
      }
      case 'mcp-delete': {
        const m = settingsDraft.mcp.find((x) => x.id === el.dataset.id);
        if (m) askConfirm({ title: 'Odstranim MCP strežnik?', text: `Strežnik „${m.name}“ bo odstranjen, ko shraniš nastavitve.`, ok: 'Odstrani' }, () => {
          settingsDraft.mcp = settingsDraft.mcp.filter((x) => x.id !== m.id);
          renderSettings();
        });
        return true;
      }
      case 'skill-edit': openSkillEditor(el.dataset.id); return true;
      case 'skill-toggle': {
        const k = settingsDraft.skills.find((x) => x.id === el.dataset.id);
        if (k) { k.enabled = !k.enabled; renderSettings(); }
        return true;
      }
      case 'skill-delete': {
        const k = settingsDraft.skills.find((x) => x.id === el.dataset.id);
        if (k) askConfirm({ title: 'Odstranim veščino?', text: `Veščina „${k.name}“ bo odstranjena, ko shraniš nastavitve.`, ok: 'Odstrani' }, () => {
          settingsDraft.skills = settingsDraft.skills.filter((x) => x.id !== k.id);
          renderSettings();
        });
        return true;
      }
      case 'check-updates':
        sui.update = { state: 'testing', msg: 'Preverjam posodobitve …' };
        renderSettings();
        setTimeout(() => {
          sui.update = { state: 'ok', msg: 'Imaš najnovejšo različico (0.1.0).' };
          if (settingsDraft && settingsSection === 'updates') renderSettings();
        }, 1200);
        return true;
      case 'dd-toggle': {
        const dd = el.closest('.g-dropdown');
        const open = dd.dataset.open !== 'true';
        closePops(dd);
        dd.dataset.open = String(open);
        return true;
      }
      case 'dd-pick': {
        const dd = el.closest('.g-dropdown');
        setPath(settingsDraft, dd.dataset.dd, el.dataset.value);
        renderSettings();
        return true;
      }
      case 'reset-demo':
        askConfirm({ title: 'Ponastavim podatke predogleda?', text: 'Vsi projekti, pogovori in nastavitve se vrnejo v začetno stanje.', ok: 'Ponastavi' }, () => {
          timers.forEach((t) => clearTimeout(t));
          timers.clear();
          state = DATA.seed();
          settingsDraft = null;
          closeOverlay(settingsEl);
          save();
          applyTheme(); applyScale(); applyLayout(); renderAll();
          toast('Podatki predogleda so ponastavljeni.');
        });
        return true;
      default:
        return false;
    }
  };

  document.addEventListener('click', (e) => {
    if (!ctxMenu.contains(e.target)) closeCtx();
    const inPop = e.target.closest('.popover, .model-pick, .g-dropdown, [data-act="toggle-attach"], [data-act="toggle-ctx"]');
    if (!inPop) closePops();
    if (e.target.closest('.inline-input')) return;

    // Backdrop clicks close the top overlay
    if (e.target === confirmEl) { closeConfirm(); return; }
    if (e.target === dialogEl) { closeDialog(); return; }
    if (e.target === paletteEl) { closePalette(); return; }
    if (e.target === settingsEl) { closeSettings(); return; }

    const el = e.target.closest('[data-act], [data-suggest], [data-stab], [data-tab], [data-exec], .g-switch[data-bind]');
    if (!el) return;

    if (el.dataset.act && handleAct(el.dataset.act, el, e)) return;

    if (el.dataset.suggest) {
      input.value = el.dataset.suggest;
      autosize();
      input.focus();
      return;
    }
    if (el.dataset.stab) {
      settingsSection = el.dataset.stab;
      renderSettings();
      return;
    }
    if (el.dataset.tab) {
      state.ui.tab = el.dataset.tab;
      save();
      renderInspector();
      return;
    }
    if (el.dataset.exec) {
      state.settings.confirmCommands = el.dataset.exec === 'confirm';
      save();
      renderExecSeg();
      toast(state.settings.confirmCommands ? 'Cvetka bo pred ukazi vprašala za dovoljenje.' : 'Cvetka bo ukaze izvajala samodejno.');
      return;
    }
    if (el.matches('.g-switch[data-bind]') && settingsDraft) {
      const bind = el.dataset.bind;
      setPath(settingsDraft, bind, !getPath(settingsDraft, bind));
      renderSettings();
      if (bind === 'confirmCommands') renderExecSeg();
    }
  });

  // Settings text/number inputs
  $('#settings-body').addEventListener('input', (e) => {
    const el = e.target.closest('[data-bind]');
    if (!el || !settingsDraft || el.matches('.g-switch')) return;
    let v = el.value;
    if (el.dataset.type === 'number') v = v === '' ? 0 : Number(v);
    setPath(settingsDraft, el.dataset.bind, v);
    if (el.dataset.bind.endsWith('.url')) sui.test = null;
    if (el.dataset.bind.endsWith('.key')) {
      const hasKey = !!String(v).trim();
      const id = settingsDraft.provider;
      const p = settingsDraft.providers[id];
      const trig = $('#cloud-model-trigger');
      const fetchBtn = $('[data-act="fetch-models"]', settingsEl);
      const hint = $('#cloud-model-hint');
      if (trig) {
        trig.disabled = !hasKey;
        const labelHtml = !hasKey
          ? '<span class="g-dropdown-placeholder">Najprej vpiši API ključ</span>'
          : p.model
            ? `<span class="mono">${esc(p.model)}</span>`
            : '<span class="g-dropdown-placeholder">Izberi model …</span>';
        trig.innerHTML = `${labelHtml}${ico('chev', 'g-dropdown-chev')}`;
      }
      if (fetchBtn) fetchBtn.disabled = !hasKey || sui.fetchingModels;
      if (hint) {
        hint.className = hasKey && sui.modelsErr ? 'field-error' : 'field-hint';
        hint.textContent = !hasKey
          ? 'Modeli se naložijo z API-ja, ko vpišeš API ključ.'
          : (sui.modelsErr || 'Izberi model s seznama, pridobljenega iz API-ja.');
      }
    }
    updateSettingsFoot();
  });
  $('#settings-body').addEventListener('keydown', (e) => {
    if (e.target.id === 'allow-input' && e.key === 'Enter') {
      e.preventDefault();
      addAllow();
    }
  });

  // Dialog: Enter submits single-line inputs
  dialogEl.addEventListener('keydown', (e) => {
    if (e.key === 'Enter' && e.target.matches('input') && dialogCtx && dialogCtx.onSubmit) {
      e.preventDefault();
      dialogCtx.onSubmit();
    }
  });

  // Palette keyboard
  $('#palette-input').addEventListener('input', () => { pal.sel = 0; renderPalette(); });
  $('#palette-input').addEventListener('keydown', (e) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); pal.sel = Math.min(pal.items.length - 1, pal.sel + 1); renderPalette(); }
    if (e.key === 'ArrowUp') { e.preventDefault(); pal.sel = Math.max(0, pal.sel - 1); renderPalette(); }
    if (e.key === 'Enter') { e.preventDefault(); runPalette(pal.sel); }
  });
  $('#palette-list').addEventListener('mousemove', (e) => {
    const it = e.target.closest('.palette-item');
    if (it && +it.dataset.i !== pal.sel) {
      pal.sel = +it.dataset.i;
      $$('.palette-item', paletteEl).forEach((b) => b.setAttribute('aria-selected', String(+b.dataset.i === pal.sel)));
    }
  });

  // Right-click menus on sidebar rows
  sideList.addEventListener('contextmenu', (e) => {
    const row = e.target.closest('.project-row, .conv-row[data-cid]');
    if (!row || e.target.closest('.inline-input')) return;
    e.preventDefault();
    closePops();
    if (row.dataset.pid) {
      const data = `data-pid="${row.dataset.pid}"`;
      openCtx(e.clientX, e.clientY, [
        { act: 'new-in-project', icon: 'plus', label: 'Nov pogovor v projektu', data },
        { act: 'rename-project', icon: 'edit', label: 'Preimenuj', data },
        '-',
        { act: 'delete-project', icon: 'trash', label: 'Odstrani projekt', data, danger: true },
      ]);
    } else {
      const data = `data-cid="${row.dataset.cid}"`;
      openCtx(e.clientX, e.clientY, [
        { act: 'open-conv', icon: 'file', label: 'Odpri', data },
        { act: 'rename-conv', icon: 'edit', label: 'Preimenuj', data },
        '-',
        { act: 'delete-conv', icon: 'trash', label: 'Izbriši', data, danger: true },
      ]);
    }
  });

  // Sidebar keyboard + inline rename
  sideList.addEventListener('keydown', (e) => {
    const inl = e.target.closest('.inline-input');
    if (inl) {
      if (e.key === 'Enter') { e.preventDefault(); commitInline(inl, false); }
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); commitInline(inl, true); }
      return;
    }
    const row = e.target.closest('.row[role="button"]');
    if (!row || e.target !== row) return;
    if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); row.click(); }
    if (e.key === 'Delete') {
      if (row.dataset.cid) deleteConv(row.dataset.cid);
      else if (row.dataset.pid) deleteProject(row.dataset.pid);
    }
    if (e.key === 'F2') {
      e.preventDefault();
      ui.editing = row.dataset.cid ? { type: 'conv', id: row.dataset.cid } : { type: 'project', id: row.dataset.pid };
      renderSidebar();
    }
  });
  sideList.addEventListener('focusout', (e) => {
    const inl = e.target.closest && e.target.closest('.inline-input');
    if (inl && inl.isConnected) commitInline(inl, false);
  });

  // Step heads are role=button divs
  thread.addEventListener('keydown', (e) => {
    const head = e.target.closest('.step-head[role="button"]');
    if (head && e.target === head && (e.key === 'Enter' || e.key === ' ')) {
      e.preventDefault();
      head.click();
    }
    if (e.target.id === 'edit-msg-input') {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        const btn = $('[data-act="edit-save"]', thread);
        if (btn) btn.click();
      }
      if (e.key === 'Escape') {
        e.stopPropagation();
        ui.editMsg = null;
        renderMain();
      }
    }
  });

  sideSearch.addEventListener('input', () => {
    ui.query = sideSearch.value;
    renderSidebar();
  });
  sideSearch.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && sideSearch.value) {
      e.stopPropagation();
      sideSearch.value = '';
      ui.query = '';
      renderSidebar();
    }
  });

  // Composer input
  input.addEventListener('input', () => { autosize(); updateSuggest(); });
  input.addEventListener('click', updateSuggest);
  input.addEventListener('keydown', (e) => {
    if (ui.sugg && popSuggest.dataset.open === 'true') {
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
  input.addEventListener('paste', (e) => {
    const files = e.clipboardData && e.clipboardData.files;
    if (files && files.length) {
      e.preventDefault();
      addFiles(files);
    }
  });

  fileInput.addEventListener('change', () => { if (fileInput.files.length) addFiles(fileInput.files); fileInput.value = ''; });
  imageInput.addEventListener('change', () => { if (imageInput.files.length) addFiles(imageInput.files); imageInput.value = ''; });

  // Drag & drop files onto the main column
  const main = $('.main');
  main.addEventListener('dragover', (e) => {
    if (Array.from(e.dataTransfer.types || []).includes('Files')) {
      e.preventDefault();
      composer.classList.add('is-drop');
    }
  });
  main.addEventListener('dragleave', (e) => {
    if (!main.contains(e.relatedTarget)) composer.classList.remove('is-drop');
  });
  main.addEventListener('drop', (e) => {
    e.preventDefault();
    composer.classList.remove('is-drop');
    if (e.dataTransfer.files.length) addFiles(e.dataTransfer.files);
  });

  /* ======================================================================
     Global keyboard
     ====================================================================== */

  document.addEventListener('keydown', (e) => {
    const ctrl = e.ctrlKey || e.metaKey;
    if (ctrl && !e.altKey) {
      const k = e.key.toLowerCase();
      if (k === 'k') { e.preventDefault(); if (isOpen(paletteEl)) closePalette(); else openPalette(); return; }
      if (k === 'n') { e.preventDefault(); startNewChat(); return; }
      if (k === 'b') { e.preventDefault(); togglePanel('left'); return; }
      if (k === 'j') { e.preventDefault(); togglePanel('right'); return; }
      if (k === ',') { e.preventDefault(); openSettings(); return; }
      if (k === '=' || k === '+') { e.preventDefault(); stepScale(1); return; }
      if (k === '-') { e.preventDefault(); stepScale(-1); return; }
      if (k === '0') { e.preventDefault(); setScale(1.25); return; }
    }
    if (e.key !== 'Escape') return;
    if (!ctxMenu.hidden) { closeCtx(); return; }
    const pops = [popAttach, popSuggest, popCtx, modelPick].some((p) => p.dataset.open === 'true') || $('.g-dropdown[data-open="true"]');
    if (pops) { closePops(); return; }
    if (isOpen(confirmEl)) { closeConfirm(); return; }
    if (isOpen(dialogEl)) { closeDialog(); return; }
    if (isOpen(paletteEl)) { closePalette(); return; }
    if (isOpen(settingsEl)) { closeSettings(); return; }
    if (ui.editMsg) { ui.editMsg = null; renderMain(); return; }
    stopReply();
  });

  // Keep relative times fresh
  setInterval(renderSidebar, 60 * 1000);

  /* ======================================================================
     Boot
     ====================================================================== */

  applyTheme();
  applyScale();
  applyLayout();
  renderAll();
  scrollBottom();
})();
