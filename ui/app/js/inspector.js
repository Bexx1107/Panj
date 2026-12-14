// Panj · right inspector panel (Spremembe, Datoteke, Terminal).

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, $$, esc, plural } = P.u;
  const { ico } = P.icons;
  const { getState, activeConv, currentProject } = P.store;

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
    const state = getState();
    const c = activeConv();
    const p = currentProject();
    const { diffstat, codeHtml } = P.thread;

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

  P.inspector = { emptyBox, projectPaths, renderInspector };
})();
