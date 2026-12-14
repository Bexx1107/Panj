// Panj · theme, UI scale, panel toggles, and draggable side panel resizers.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, $$ } = P.u;
  const { ICONS } = P.icons;
  const { DEFAULT_W, LIMITS, SCALES, MIN_MAIN, dom, getState, getDraft, live, scale, save } = P.store;
  const { toast } = P.uiHelpers;

  const applyTheme = () => {
    const dark = live().theme === 'dark';
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    dom.app.classList.toggle('pane--dark', dark);
    dom.app.classList.toggle('pane--light', !dark);
    const themeIco = $('#theme-ico');
    if (themeIco) themeIco.innerHTML = ICONS[dark ? 'sun' : 'moon'];
  };

  const applyLayout = () => {
    const state = getState();
    let leftW = state.ui.leftOpen ? state.ui.left : 0;
    let rightW = state.ui.rightOpen ? state.ui.right : 0;
    const shellW = dom.shell.offsetWidth;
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
    dom.shell.style.setProperty('--left-w', `${leftW}px`);
    dom.shell.style.setProperty('--right-w', `${rightW}px`);
    dom.app.dataset.left = state.ui.leftOpen ? 'open' : 'closed';
    dom.app.dataset.right = state.ui.rightOpen ? 'open' : 'closed';
  };

  const applyScale = () => {
    dom.app.style.setProperty('--ui-scale', String(scale()));
    applyLayout();
  };

  const clampW = (side, w) => {
    const state = getState();
    const [mn, mx] = LIMITS[side];
    const other = side === 'left'
      ? (state.ui.rightOpen ? state.ui.right : 0)
      : (state.ui.leftOpen ? state.ui.left : 0);
    const availMax = dom.shell.offsetWidth ? Math.max(mn, dom.shell.offsetWidth - other - MIN_MAIN) : mx;
    return Math.max(mn, Math.min(mx, availMax, Math.round(w)));
  };

  const startResize = (side, e) => {
    if (e.button !== 0) return;
    e.preventDefault();
    const state = getState();
    const handle = e.currentTarget;
    const rect = dom.shell.getBoundingClientRect();
    // getBoundingClientRect and clientX are in zoomed (visual) pixels;
    // widths are stored in CSS pixels of the zoomed .app.
    const z = rect.width / dom.shell.offsetWidth || 1;
    dom.app.classList.add('is-resizing');
    handle.classList.add('is-active');
    const move = (ev) => {
      const w = side === 'left' ? (ev.clientX - rect.left) / z : (rect.right - ev.clientX) / z;
      state.ui[side] = clampW(side, w);
      applyLayout();
    };
    const up = () => {
      dom.app.classList.remove('is-resizing');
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
      getState().ui[side] = DEFAULT_W[side];
      applyLayout();
      save();
    });
    h.addEventListener('keydown', (e) => {
      if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
      e.preventDefault();
      const state = getState();
      const grow = (e.key === 'ArrowRight') === (side === 'left');
      state.ui[side] = clampW(side, state.ui[side] + (grow ? 16 : -16));
      applyLayout();
      save();
    });
  });

  window.addEventListener('resize', applyLayout);

  const setScale = (value) => {
    const draft = getDraft();
    const s = draft || getState().settings;
    s.scale = value;
    if (!draft) save();
    applyScale();
    if (draft) P.settings.renderSettings();
    toast(`Velikost vmesnika: ${Math.round(value * 100)} %`);
  };

  const stepScale = (dir) => {
    const cur = scale();
    let i = SCALES.findIndex((v) => Math.abs(v - cur) < 0.001);
    if (i < 0) i = 2;
    const next = SCALES[Math.max(0, Math.min(SCALES.length - 1, i + dir))];
    if (next !== cur) setScale(next);
  };

  const toggleTheme = () => {
    const draft = getDraft();
    const s = draft || getState().settings;
    s.theme = s.theme === 'dark' ? 'light' : 'dark';
    if (!draft) save();
    applyTheme();
    if (draft) P.settings.renderSettings();
  };

  const togglePanel = (side) => {
    const state = getState();
    const key = side === 'left' ? 'leftOpen' : 'rightOpen';
    state.ui[key] = !state.ui[key];
    applyLayout();
    save();
  };

  P.layout = { applyTheme, applyScale, applyLayout, clampW, setScale, stepScale, toggleTheme, togglePanel };
})();
