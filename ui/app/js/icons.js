// Panj · Pack 05 line icons (24px grid, 1.65 stroke, round caps) & hex loader.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});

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
    chart: '<path d="M4.75 19.25h14.5M7.5 16V11M12 16V6.75M16.5 16v-3"/>',
    winMin: '<path d="M6 12h12"/>',
    winMax: '<rect x="6" y="6" width="12" height="12" rx="1"/>',
    winClose: '<path d="M6.5 6.5l11 11M17.5 6.5l-11 11"/>',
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

  P.icons = { ICONS, ico, hydrateIcons, hexFlower };
})();
