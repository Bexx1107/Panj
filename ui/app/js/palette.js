// Panj · Ctrl+K command palette.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, $$, esc } = P.u;
  const { ico } = P.icons;
  const { dom, getState, project } = P.store;
  const { openOverlay, closeOverlay, closePops } = P.uiHelpers;

  const pal = { items: [], sel: 0 };

  const paletteActions = () => [
    { icon: 'plus', label: 'Nov pogovor', hint: 'Ctrl+N', run: () => P.sidebar.startNewChat() },
    { icon: 'folder', label: 'Nov projekt', run: () => P.dialogs.openNewProject() },
    { icon: 'sliders', label: 'Nastavitve', hint: 'Ctrl+,', run: () => P.settings.openSettings() },
    { icon: 'hex', label: 'Ponudnik modela', run: () => P.settings.openSettings('models') },
    { icon: 'moon', label: 'Preklopi temo', run: () => P.layout.toggleTheme() },
    { icon: 'panelLeft', label: 'Skrij ali pokaži levo ploščo', hint: 'Ctrl+B', run: () => P.layout.togglePanel('left') },
    { icon: 'panel', label: 'Skrij ali pokaži desno ploščo', hint: 'Ctrl+J', run: () => P.layout.togglePanel('right') },
    { icon: 'plus', label: 'Povečaj vmesnik', hint: 'Ctrl++', run: () => P.layout.stepScale(1) },
    { icon: 'compress', label: 'Pomanjšaj vmesnik', hint: 'Ctrl+−', run: () => P.layout.stepScale(-1) },
    { icon: 'keyboard', label: 'Bližnjice', run: () => P.settings.openSettings('keys') },
  ];

  const renderPalette = () => {
    const state = getState();
    const q = $('#palette-input').value.trim().toLowerCase();
    const groups = [];
    const convs = state.convs
      .filter((c) => !q || c.title.toLowerCase().includes(q))
      .sort((a, b) => b.updated - a.updated)
      .slice(0, q ? 12 : 5)
      .map((c) => {
        const p = project(c.projectId);
        return { icon: 'file', label: c.title, hint: p ? p.name : 'Brez projekta', run: () => P.sidebar.openConv(c.id) };
      });
    const projects = state.projects
      .filter((p) => q && p.name.toLowerCase().includes(q))
      .map((p) => ({ icon: 'folder', label: p.name, hint: 'Nov pogovor v projektu', run: () => P.sidebar.startNewChat(p.id) }));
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
    const sel = $('.palette-item[aria-selected="true"]', dom.paletteEl);
    if (sel) sel.scrollIntoView({ block: 'nearest' });
  };

  const openPalette = () => {
    closePops();
    pal.sel = 0;
    $('#palette-input').value = '';
    renderPalette();
    openOverlay(dom.paletteEl);
    setTimeout(() => $('#palette-input').focus(), 30);
  };

  const closePalette = () => closeOverlay(dom.paletteEl);

  const runPalette = (i) => {
    const it = pal.items[i];
    if (!it) return;
    closePalette();
    it.run();
  };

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
      $$('.palette-item', dom.paletteEl).forEach((b) => b.setAttribute('aria-selected', String(+b.dataset.i === pal.sel)));
    }
  });

  P.palette = { openPalette, closePalette, renderPalette, runPalette };
})();
