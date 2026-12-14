// Panj · generic modal dialog, file/diff viewer, and New Project dialog.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const DATA = P.data;
  const { $, uid, esc, plural } = P.u;
  const { ico } = P.icons;
  const { dom, getState, activeConv, currentProject } = P.store;
  const { toast, openOverlay, closeOverlay } = P.uiHelpers;

  let dialogCtx = null;
  let pendingTree = null;

  const openDialog = ({ title, icon = '', mono = false, wide = false, body, foot, onSubmit, onMount }) => {
    $('#dialog-title').textContent = title;
    $('#dialog-title').classList.toggle('mono', mono);
    $('#dialog-icon').innerHTML = icon;
    $('#dialog-body').innerHTML = body;
    $('#dialog-body').classList.toggle('dialog-body--flush', wide);
    $('#dialog-foot').innerHTML = foot;
    $('.dialog', dom.dialogEl).classList.toggle('dialog--wide', wide);
    dialogCtx = { onSubmit };
    openOverlay(dom.dialogEl);
    if (onMount) onMount();
    else setTimeout(() => { const f = $('#dialog-body input, #dialog-body textarea'); if (f) f.focus(); }, 40);
  };

  const closeDialog = () => {
    closeOverlay(dom.dialogEl);
    dialogCtx = null;
  };

  const submitDialog = () => {
    if (dialogCtx && dialogCtx.onSubmit) dialogCtx.onSubmit();
  };

  const dialogError = (msg) => {
    const el = $('#dialog-err');
    if (!el) return;
    el.textContent = msg;
    el.hidden = !msg;
  };

  const openFile = (path, change) => {
    const p = currentProject();
    const { codeHtml } = P.thread;
    const { emptyBox } = P.inspector;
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

  const openNewProject = () => {
    const state = getState();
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
        P.sidebar.startNewChat(p.id);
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

  dom.folderInput.addEventListener('change', () => {
    const files = dom.folderInput.files;
    if (!files.length) return;
    const folder = (files[0].webkitRelativePath || '').split('/')[0];
    pendingTree = treeFromFiles(files);
    if (!$('#np-name').value.trim()) $('#np-name').value = folder;
    if (!$('#np-path').value.trim()) $('#np-path').value = folder;
    $('#np-hint').textContent = `Izbrana mapa ${folder} · ${files.length} ${plural(files.length, 'datoteka', 'datoteki', 'datoteke', 'datotek')}.`;
    dom.folderInput.value = '';
  });

  dom.dialogEl.addEventListener('keydown', (e) => {
    if (e.key === 'Enter' && e.target.matches('input') && dialogCtx && dialogCtx.onSubmit) {
      e.preventDefault();
      dialogCtx.onSubmit();
    }
  });

  P.dialogs = { openDialog, closeDialog, submitDialog, dialogError, openFile, openNewProject };
})();
