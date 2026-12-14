// Panj · left sidebar (projects, conversations, search, inline rename, context menu).

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, esc, ago, plural } = P.u;
  const { ico, hexFlower } = P.icons;
  const { dom, ui, getState, project, convById, activeConv, save } = P.store;
  const { toast, askConfirm, openCtx, closePops } = P.uiHelpers;

  const inlineInput = (kind, id, value, placeholder) =>
    `<input class="inline-input" name="inline-${kind}" data-inline="${kind}" data-id="${id || ''}" value="${esc(value || '')}" placeholder="${esc(placeholder)}" maxlength="80" />`;

  const convRow = (c) => {
    const state = getState();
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
    const state = getState();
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
    if (!q || loose.length) {
      if (loose.length) shownAny = true;
      html += `<div class="side-head"><span class="sidebar-label">Brez projekta</span>
        <button type="button" class="icon-act" data-act="new-loose-chat" title="Nov pogovor brez projekta" aria-label="Nov pogovor brez projekta">${ico('plus')}</button></div>
        ${loose.map(convRow).join('')}`;
    }

    if (q && !shownAny) {
      html = `<div class="row-empty">Ni zadetkov za „${esc(ui.query)}“.</div>`;
    }

    dom.sideList.innerHTML = html;

    const inl = $('.inline-input', dom.sideList);
    if (inl) {
      inl.focus();
      inl.select();
    }
  };

  const startNewChat = (projectId) => {
    const state = getState();
    const cur = activeConv();
    state.draftProjectId = projectId !== undefined ? projectId : (cur ? cur.projectId : state.draftProjectId);
    state.activeId = null;
    ui.editMsg = null;
    if (state.draftProjectId) {
      const p = project(state.draftProjectId);
      if (p) p.open = true;
    }
    save();
    P.renderAll();
    dom.input.focus();
  };

  const openConv = (id) => {
    const state = getState();
    const c = convById(id);
    if (!c) return;
    if (state.activeId !== id) ui.editMsg = null;
    state.activeId = id;
    c.unread = false;
    if (c.projectId) {
      const p = project(c.projectId);
      if (p) {
        p.open = true;
        if (P.api.isOnline() && !p.files.length) P.api.loadProjectFiles(p);
      }
    }
    save();
    P.renderAll();
    P.thread.scrollBottom();
    if (P.api.isOnline()) P.api.refreshContext(c);
  };

  const deleteConv = (id) => {
    const state = getState();
    const c = convById(id);
    if (!c) return;
    askConfirm({
      title: 'Izbrišem pogovor?',
      text: `Pogovor „${c.title}“ bo trajno izbrisan. Datoteke v projektu ostanejo nespremenjene.`,
      ok: 'Izbriši',
    }, () => {
      P.api.clearTimers(id);
      P.api.deleteConv(c);
      state.convs = state.convs.filter((x) => x.id !== id);
      if (state.activeId === id) {
        state.activeId = null;
        state.draftProjectId = c.projectId;
      }
      save();
      P.renderAll();
      toast('Pogovor je izbrisan.');
    });
  };

  const deleteProject = (id) => {
    const state = getState();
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
      P.api.removeProject(p);
      state.convs.filter((c) => c.projectId === id).forEach((c) => P.api.clearTimers(c.id));
      state.convs = state.convs.filter((c) => c.projectId !== id);
      state.projects = state.projects.filter((x) => x.id !== id);
      if ((active && active.projectId === id) || state.draftProjectId === id) {
        state.activeId = null;
        state.draftProjectId = null;
      }
      save();
      P.renderAll();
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
        if (p) {
          p.name = value;
          P.api.renameProject(p, value);
        }
      } else {
        const c = convById(id);
        if (c) {
          c.title = value;
          P.api.renameConv(c, value);
        }
      }
      save();
      P.renderAll();
      return;
    }
    renderSidebar();
  };

  // Right-click menus on sidebar rows
  dom.sideList.addEventListener('contextmenu', (e) => {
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
  dom.sideList.addEventListener('keydown', (e) => {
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

  dom.sideList.addEventListener('focusout', (e) => {
    const inl = e.target.closest && e.target.closest('.inline-input');
    if (inl && inl.isConnected) commitInline(inl, false);
  });

  dom.sideSearch.addEventListener('input', () => {
    ui.query = dom.sideSearch.value;
    renderSidebar();
  });

  dom.sideSearch.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && dom.sideSearch.value) {
      e.stopPropagation();
      dom.sideSearch.value = '';
      ui.query = '';
      renderSidebar();
    }
  });

  P.sidebar = { renderSidebar, startNewChat, openConv, deleteConv, deleteProject };
})();
