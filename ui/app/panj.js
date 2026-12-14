// Panj · UI mockup interactions (no backend yet).
// Icons follow the Pack 05 line style: 24px grid, 1.65 stroke, round caps.

(() => {
  'use strict';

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
    clip: '<path d="M19 11.5l-6.6 6.6a4.25 4.25 0 0 1-6-6l7.1-7.1a2.85 2.85 0 0 1 4 4l-7.05 7.05a1.4 1.4 0 0 1-2-2L15 7.5"/>',
    arrow: '<path d="M12 19V5.5M6.25 11.25L12 5.5l5.75 5.75"/>',
    undo: '<path d="M8.5 7.5L4.75 11.25 8.5 15"/><path d="M5 11.25h9.25a4.75 4.75 0 0 1 0 9.5H12"/>',
    panel: '<rect x="3.75" y="4.75" width="16.5" height="14.5" rx="1.5"/><path d="M14.5 4.75v14.5"/>',
    sun: '<circle cx="12" cy="12" r="3.75"/><path d="M12 3.5v1.75M12 18.75v1.75M3.5 12h1.75M18.75 12h1.75M6 6l1.25 1.25M16.75 16.75L18 18M6 18l1.25-1.25M16.75 7.25L18 6"/>',
    moon: '<path d="M19.25 14.5A7.75 7.75 0 0 1 9.5 4.75a7.75 7.75 0 1 0 9.75 9.75z"/>',
    hex: '<polygon points="12,3.5 19.4,7.75 19.4,16.25 12,20.5 4.6,16.25 4.6,7.75"/>',
  };

  const svgIcon = (name, extraClass) => {
    const cls = ['g-ico'];
    if (name === 'chev') cls.push('acc-chev');
    if (extraClass) cls.push(extraClass);
    return `<svg class="${cls.join(' ')}" viewBox="0 0 24 24" aria-hidden="true">${ICONS[name] || ''}</svg>`;
  };

  const hydrateIcons = (root = document) => {
    root.querySelectorAll('i[data-i]').forEach((el) => {
      const tpl = document.createElement('template');
      tpl.innerHTML = svgIcon(el.dataset.i, el.className);
      const svg = tpl.content.firstElementChild;
      if (el.id) svg.id = el.id;
      el.replaceWith(svg);
    });
  };

  // Seven-cell honeycomb “thinking” indicator. Cells light up in a ring, centre last.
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

  const app = document.getElementById('app');
  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));

  hydrateIcons();

  // ---------- Theme ----------
  const THEME_KEY = 'panj.theme';
  const applyTheme = (theme) => {
    const dark = theme === 'dark';
    app.classList.toggle('pane--dark', dark);
    app.classList.toggle('pane--light', !dark);
    const ico = document.getElementById('theme-ico');
    if (ico) ico.innerHTML = ICONS[dark ? 'sun' : 'moon'];
    $$('[data-theme-seg] .g-seg-btn').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.theme === theme)));
    try { localStorage.setItem(THEME_KEY, theme); } catch (_) { /* storage unavailable */ }
  };
  let theme = 'light';
  try { theme = localStorage.getItem(THEME_KEY) || 'light'; } catch (_) { /* storage unavailable */ }
  applyTheme(theme);

  // ---------- Greeting ----------
  const greet = () => {
    const h = new Date().getHours();
    if (h >= 5 && h < 10) return 'Dobro jutro.';
    if (h >= 10 && h < 18) return 'Dober dan.';
    return 'Dober večer.';
  };
  $('#greeting').textContent = greet();

  // ---------- Toast ----------
  const toastHost = $('#toast-host');
  let toastTimer = null;
  const toast = (text) => {
    toastHost.innerHTML = `<div class="g-toast"><span>${text}</span></div>`;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { toastHost.innerHTML = ''; }, 2600);
  };

  // ---------- Views ----------
  const viewThread = $('#view-thread');
  const viewEmpty = $('#view-empty');
  const crumbTitle = $('#crumb-title');
  // `fresh` = a conversation without any tool activity yet (new chat).
  const setInspectorFresh = (fresh) => {
    $$('[data-when]').forEach((el) => { el.hidden = (el.dataset.when === 'empty') !== fresh; });
  };
  const showView = (which) => {
    viewThread.hidden = which !== 'thread';
    viewEmpty.hidden = which !== 'empty';
    if (which === 'empty') setInspectorFresh(true);
  };

  // ---------- Settings ----------
  const settings = $('#settings');
  const openSettings = () => { settings.dataset.open = 'true'; settings.setAttribute('aria-hidden', 'false'); };
  const closeSettings = () => { settings.dataset.open = 'false'; settings.setAttribute('aria-hidden', 'true'); };
  settings.addEventListener('click', (e) => { if (e.target === settings) closeSettings(); });

  // ---------- Model picker ----------
  const modelPick = $('#model-pick');
  const closePick = () => { modelPick.dataset.open = 'false'; };

  // ---------- Composer ----------
  const input = $('#composer-input');
  const thread = $('#thread');
  const sampleThread = thread.innerHTML;
  thread.dataset.sample = 'true';
  const autosize = () => {
    input.style.height = 'auto';
    input.style.height = `${Math.min(input.scrollHeight, 220)}px`;
  };
  input.addEventListener('input', autosize);

  const escapeHtml = (s) => s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const now = () => new Date().toLocaleTimeString('sl-SI', { hour: '2-digit', minute: '2-digit' });

  const send = () => {
    const text = input.value.trim();
    if (!text) return;
    if (!viewEmpty.hidden) {
      thread.innerHTML = '';
      thread.dataset.sample = 'false';
      crumbTitle.textContent = text.length > 38 ? `${text.slice(0, 38)}…` : text;
      showView('thread');
    }
    const user = document.createElement('div');
    user.className = 'msg-user';
    user.innerHTML = `<div class="msg-user-bubble">${escapeHtml(text)}</div>`;
    thread.appendChild(user);

    const agent = document.createElement('div');
    agent.className = 'msg-agent';
    agent.innerHTML = `
      <span class="hex mc-coral">C</span>
      <div class="msg-agent-body">
        <div class="msg-meta"><b>Cvetka</b><span>${now()}</span></div>
        <div class="working">${hexFlower()}<span>Razmišlja …</span></div>
      </div>`;
    thread.appendChild(agent);
    input.value = '';
    autosize();
    viewThread.scrollTop = viewThread.scrollHeight;

    setTimeout(() => {
      const body = $('.msg-agent-body', agent);
      $('.working', body).remove();
      const p = document.createElement('div');
      p.className = 'prose';
      p.innerHTML = '<p>To je predogled vmesnika. Ko bo Panj povezan z daemonom, bo tukaj odgovorila Cvetka.</p>';
      body.appendChild(p);
      viewThread.scrollTop = viewThread.scrollHeight;
    }, 2400);
  };

  input.addEventListener('keydown', (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      send();
    }
  });

  // ---------- Delegated clicks ----------
  document.addEventListener('click', (e) => {
    const t = e.target.closest('button, [data-conv]');
    if (!modelPick.contains(e.target)) closePick();
    if (!t) return;

    // Actions
    switch (t.dataset.action) {
      case 'toggle-theme':
        applyTheme(app.classList.contains('pane--dark') ? 'light' : 'dark');
        return;
      case 'toggle-inspector':
        app.dataset.inspector = app.dataset.inspector === 'open' ? 'closed' : 'open';
        return;
      case 'open-settings':
        closePick();
        openSettings();
        return;
      case 'close-settings':
        closeSettings();
        return;
      case 'save-settings':
        closeSettings();
        toast('Nastavitve so shranjene.');
        return;
      case 'test-conn':
        toast('Povezava z llama.cpp deluje.');
        return;
      case 'new-chat':
        $$('.conv-btn').forEach((b) => b.removeAttribute('aria-current'));
        crumbTitle.textContent = 'Nov pogovor';
        showView('empty');
        input.focus();
        return;
      case 'copy':
        toast('Kopirano v odložišče.');
        return;
      case 'undo':
        toast('Spremembe v src/obdelava.py so razveljavljene.');
        return;
      case 'accept':
        toast('Spremembe so sprejete.');
        return;
      case 'search':
        $('.sidebar .g-search input').focus();
        return;
      default:
        break;
    }

    if (t.id === 'send-btn') { send(); return; }

    // Toggles
    if (t.dataset.toggle === 'think') {
      const box = t.closest('.think');
      box.dataset.open = box.dataset.open === 'true' ? 'false' : 'true';
      return;
    }
    if (t.dataset.toggle === 'step') {
      const box = t.closest('.step');
      box.dataset.open = box.dataset.open === 'true' ? 'false' : 'true';
      return;
    }
    if (t.dataset.toggle === 'model-pick') {
      modelPick.dataset.open = modelPick.dataset.open === 'true' ? 'false' : 'true';
      return;
    }
    if (t.dataset.model) {
      $$('[data-model]', modelPick).forEach((o) => o.setAttribute('aria-selected', String(o === t)));
      $('#model-pick-label').textContent = t.dataset.model;
      closePick();
      return;
    }

    // Suggestions
    if (t.dataset.suggest) {
      input.value = t.dataset.suggest;
      autosize();
      input.focus();
      return;
    }

    // Projects
    if (t.hasAttribute('data-project')) {
      t.dataset.open = t.dataset.open === 'true' ? 'false' : 'true';
      const list = t.nextElementSibling;
      if (list && list.classList.contains('conv-list')) list.hidden = t.dataset.open !== 'true';
      return;
    }

    // Conversations
    if (t.dataset.conv) {
      $$('.conv-btn').forEach((b) => b.toggleAttribute('aria-current', b === t));
      if (t.getAttribute('aria-current') !== null) t.setAttribute('aria-current', 'page');
      crumbTitle.textContent = t.textContent.trim();
      if (thread.dataset.sample !== 'true') thread.innerHTML = sampleThread;
      thread.dataset.sample = 'true';
      hydrateIcons(thread);
      setInspectorFresh(false);
      showView('thread');
      return;
    }

    // Segments (generic) + inspector tabs + theme segment
    if (t.classList.contains('g-seg-btn')) {
      const seg = t.closest('[data-segment]');
      $$('.g-seg-btn', seg).forEach((b) => b.setAttribute('aria-pressed', String(b === t)));
      if (seg.hasAttribute('data-tabs')) {
        $$('.insp-panel[data-panel]').forEach((p) => { p.hidden = p.dataset.panel !== t.dataset.tab; });
      }
      if (seg.hasAttribute('data-theme-seg')) applyTheme(t.dataset.theme);
      return;
    }

    // Settings nav
    if (t.dataset.stab) {
      $$('[data-stab]').forEach((b) => b.toggleAttribute('aria-current', b === t));
      t.setAttribute('aria-current', 'page');
      $$('[data-spanel]').forEach((p) => { p.hidden = p.dataset.spanel !== t.dataset.stab; });
      return;
    }

    // Provider cards
    if (t.classList.contains('provider')) {
      $$('.provider').forEach((b) => b.setAttribute('aria-pressed', String(b === t)));
      return;
    }

    // Switches
    if (t.classList.contains('g-switch')) {
      t.setAttribute('aria-checked', t.getAttribute('aria-checked') === 'true' ? 'false' : 'true');
    }
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      closeSettings();
      closePick();
    }
  });
})();
