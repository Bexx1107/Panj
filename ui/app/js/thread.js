// Panj · main conversation thread, tool steps, command approval cards, and empty view.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, esc, md, fmtK } = P.u;
  const { ico, hexFlower } = P.icons;
  const { isCvetka, shortModelName } = P.providers;
  const { dom, ui, live, activeConv, currentProject } = P.store;

  const STEP_KIND = {
    read: { ico: 'file', c: 'mc-sky', verb: 'Branje', file: true },
    search: { ico: 'search', c: 'mc-tangerine', verb: 'Iskanje' },
    edit: { ico: 'edit', c: 'mc-amber', verb: 'Urejanje', file: true },
    run: { ico: 'terminal', c: 'mc-iris', verb: 'Zagon' },
    list: { ico: 'folder', c: 'mc-cobalt', verb: 'Pregled' },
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

  const stepsSummary = (items) => {
    const n = items.length;
    const countLabel = `${n} ${P.u.plural(n, 'dejanje', 'dejanji', 'dejanja', 'dejanj')}`;
    const counts = {};
    items.forEach((st) => { counts[st.k] = (counts[st.k] || 0) + 1; });
    const verbs = [
      ['read', 'branje'],
      ['search', 'iskanje'],
      ['edit', 'urejanje'],
      ['run', 'zagon'],
      ['list', 'pregled'],
    ];
    const details = verbs.filter(([k]) => counts[k]).map(([k, v]) => `${v} ${counts[k]}`);
    return details.length ? `${countLabel} · ${details.join(', ')}` : countLabel;
  };

  const partHtml = (p, bkey, pending) => {
    switch (p.t) {
      case 'think': {
        const isOpen = live().showThinking || ui.openBlocks.has(bkey);
        const label = pending ? 'Razmišlja …' : `Razmislek (${p.sec} s)`;
        return `<div class="think" data-open="${isOpen ? 'true' : 'false'}"><button type="button" class="think-btn" data-act="toggle-think" data-bkey="${esc(bkey)}">${esc(label)} ${ico('chev')}</button><div class="think-body">${md(p.text)}</div></div>`;
      }
      case 'steps': {
        const isOpen = ui.openBlocks.has(bkey);
        return `
          <div class="steps-wrap" data-open="${isOpen ? 'true' : 'false'}">
            <button type="button" class="steps-toggle" data-act="toggle-steps-group" data-bkey="${esc(bkey)}">${ico('sliders')}<span>${esc(stepsSummary(p.items))}</span>${ico('chev')}</button>
            <div class="steps">${p.items.map(stepHtml).join('')}</div>
          </div>`;
      }
      case 'widget': {
        const wTitle = String(p.title || 'Interaktivni gradnik').trim();
        const wHtml = String(p.html || '');
        if (!wHtml.trim()) return '';
        return `
          <div class="widget-card">
            <div class="widget-head"><span>${esc(wTitle)}</span><span class="widget-badge">HTML</span></div>
            <iframe class="widget-frame" sandbox="allow-scripts" loading="lazy" referrerpolicy="no-referrer" title="${esc(wTitle)}" srcdoc="${esc(wHtml)}"></iframe>
          </div>`;
      }
      case 'h':
        return `<h3 class="prose-h prose-h--${p.level || 2}">${md(p.text)}</h3>`;
      case 'hr':
        return '<hr class="prose-hr" />';
      case 'p':
        return `<div class="prose"><p>${md(p.text)}</p></div>`;
      case 'stopped':
        return '<div class="prose prose--muted"><p>Odgovor je bil ustavljen.</p></div>';
      case 'facts':
        return `<div class="facts">${p.items.map(([k, v, c]) => `<div class="fact ${c}"><span class="fact-k">${esc(k)}</span><span class="fact-v">${esc(v)}</span></div>`).join('')}</div>`;
      case 'table':
        return `<div class="g-table-wrap"><table class="g-table"><thead><tr>${p.head.map((h) => `<th>${esc(h)}</th>`).join('')}</tr></thead><tbody>${p.rows.map((r) => `<tr>${r.map((c) => `<td>${esc(c)}</td>`).join('')}</tr>`).join('')}</tbody></table></div>`;
      case 'list': {
        const tag = p.ordered ? 'ol' : 'ul';
        const cls = p.ordered ? 'prose prose-list prose-list--ol' : 'prose prose-list';
        return `<${tag} class="${cls}">${p.items.map((i) => `<li>${md(i)}</li>`).join('')}</${tag}>`;
      }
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
      <div class="approval-head"><span class="step-ico mc-iris">${ico('terminal')}</span>Zahteva za zagon ukaza</div>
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
    const renderParts = (parts, isPending) => (parts || []).map((p, pi) => partHtml(p, `${c.id}:${idx}:${p.t}:${pi}`, isPending)).join('');
    if (m.pending) {
      const liveParts = renderParts(m.parts, true);
      const appr = (m.approval && m.approval.state === 'pending') ? approvalHtml(m, idx) : '';
      const statusText = appr ? 'Čaka na tvojo potrditev …' : 'Razmišlja …';
      body = `<div class="live-stream">${liveParts}${appr}</div><div class="working">${hexFlower()}<span>${statusText}</span></div>`;
    } else {
      body = renderParts(m.parts, false);
      if (m.approval && m.approval.state === 'pending') {
        body += approvalHtml(m, idx);
      } else {
        const tokIn = Number(m.tokensIn || 0);
        const tokOut = Number(m.tokensOut || 0);
        let tokHtml = '';
        if (tokIn > 0 || tokOut > 0) {
          const prefix = m.tokensEstimated ? '~' : '';
          const speed = m.elapsedS >= 0.2 && tokOut > 0 ? ` · ${Math.round(tokOut / m.elapsedS)} ž/s` : '';
          const tokTitle = `Vhod: ${tokIn.toLocaleString('sl-SI')} · Izhod: ${tokOut.toLocaleString('sl-SI')} žetonov${speed}`;
          tokHtml = `<span class="msg-tokens mono" title="${esc(tokTitle)}">${prefix}↑ ${fmtK(tokIn)} · ↓ ${fmtK(tokOut)}</span>`;
        }
        body += `
          <div class="msg-actions">
            <button type="button" class="g-btn g-btn--ghost" data-act="copy-msg">${ico('copy')}<span>Kopiraj</span></button>
            ${isLast ? `<button type="button" class="g-btn g-btn--ghost" data-act="regenerate" data-idx="${idx}">${ico('redo')}<span>Ponovi</span></button>` : ''}
            ${m.undo && hasPending ? `<button type="button" class="g-btn g-btn--ghost" data-act="reject-all">${ico('undo')}<span>Razveljavi spremembe</span></button>` : ''}
            ${tokHtml}
          </div>`;
      }
    }
    const activeModel = live().providers[live().provider]?.model || '';
    const mName = shortModelName(m.model || activeModel || '');
    const isCv = !mName || isCvetka(mName);
    const label = isCv ? 'Cvetka' : mName;
    const letter = isCv ? 'C' : mName.charAt(0).toUpperCase();
    const cls = isCv ? 'mc-coral' : 'mc-sky';
    return `
      <div class="msg-agent"${m.pending ? ' data-pending="true"' : ''}>
        <span class="hex ${cls}" title="${esc(label)}">${esc(letter)}</span>
        <div class="msg-agent-body">
          <div class="msg-meta"><b>${esc(label)}</b><span>${esc(m.time || '')}</span></div>
          ${body}
        </div>
      </div>`;
  };

  // Update only .live-stream & working label in place so .hexflower CSS animation never resets.
  const updateLive = (c) => {
    const pendingEl = $('.msg-agent[data-pending="true"]', dom.thread);
    const idx = c ? c.messages.length - 1 : -1;
    const m = idx >= 0 ? c.messages[idx] : null;
    if (!pendingEl || !m || !m.pending) {
      renderMain();
      return;
    }
    const liveEl = $('.live-stream', pendingEl);
    if (!liveEl) {
      renderMain();
      return;
    }
    const appr = (m.approval && m.approval.state === 'pending') ? approvalHtml(m, idx) : '';
    const onlyThink = m.parts && m.parts.length === 1 && m.parts[0].t === 'think' && !appr;
    const thinkBox = liveEl.children.length === 1 ? liveEl.firstElementChild : null;
    if (onlyThink && thinkBox && thinkBox.classList.contains('think')) {
      const thBody = $('.think-body', thinkBox);
      if (thBody) thBody.innerHTML = md(m.parts[0].text);
    } else {
      liveEl.innerHTML = `${(m.parts || []).map((p, pi) => partHtml(p, `${c.id}:${idx}:${p.t}:${pi}`, true)).join('')}${appr}`;
    }
    const statusText = appr ? 'Čaka na tvojo potrditev …' : 'Razmišlja …';
    const workSpan = $('.working > span:last-child', pendingEl);
    if (workSpan && workSpan.textContent !== statusText) workSpan.textContent = statusText;
  };

  const greeting = () => {
    const h = new Date().getHours();
    if (h >= 5 && h < 10) return 'Dobro jutro.';
    if (h >= 10 && h < 18) return 'Dober dan.';
    return 'Dober večer.';
  };

  // Token stats: prefer real daemon context stats when available.
  const contextStats = (c) => {
    const def = ui.ctxDefaults || { max: 32768, system: 0, source: 'default' };
    if (c && c.contextUsage && c.contextUsage.max > 0) return c.contextUsage;
    const max = def.max || 32768;
    const system = def.system || 0;
    const source = def.source || 'default';
    if (!c) return { system: 0, convo: 0, files: 0, total: 0, max, source };
    const from = c.compactAt || 0;
    const msgs = c.messages.slice(from);
    const convo = Math.round(JSON.stringify(msgs.map((m) => [m.text, m.parts])).length / 3.6) + (from ? 600 : 0);
    const files = msgs.reduce((n, m) => n + (m.attach || []).reduce((k, a) => k + (a.image ? 850 : 1200), 0), 0);
    return { system, convo, files, total: system + convo + files, max, source };
  };

  const updateContextRing = () => {
    const c = activeConv();
    const st = contextStats(c);
    const pct = c ? Math.min(100, Math.round((st.total / st.max) * 100)) : 0;
    const circ = 37.7;
    $('#ctx-ring .ring-fill').setAttribute('stroke-dashoffset', String(circ - (circ * pct) / 100));
    $('#ctx-pct').textContent = `${pct} %`;
    if (dom.popCtx.dataset.open === 'true') P.composer.renderCtxPop();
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
      dom.viewThread.hidden = true;
      dom.viewEmpty.hidden = false;
      $('#greeting').textContent = greeting();
      $('#empty-sub').textContent = p
        ? `Nov pogovor v projektu ${p.name}.`
        : 'Kaj delamo danes? Izbrani model teče lokalno ali prek API-ja.';
    } else {
      dom.viewEmpty.hidden = true;
      dom.viewThread.hidden = false;
      dom.thread.innerHTML = c.messages.map((m, i) => {
        const note = c.compactAt && i === c.compactAt ? '<div class="compact-note">Starejši del pogovora je strnjen v povzetek</div>' : '';
        return note + (m.role === 'user' ? userHtml(m, i, c) : agentHtml(m, i, c));
      }).join('') + (c.compactAt && c.compactAt >= c.messages.length && c.messages.length > 0
        ? '<div class="compact-note">Starejši del pogovora je strnjen v povzetek</div>'
        : '');
      const ed = $('#edit-msg-input');
      if (ed) {
        ed.focus();
        ed.setSelectionRange(ed.value.length, ed.value.length);
      }
    }
    updateContextRing();
    updateSendButton();
  };

  const scrollBottom = () => { dom.viewThread.scrollTop = dom.viewThread.scrollHeight; };

  // Step heads are role=button divs; inline edit handles Enter/Esc
  dom.thread.addEventListener('keydown', (e) => {
    const head = e.target.closest('.step-head[role="button"]');
    if (head && e.target === head && (e.key === 'Enter' || e.key === ' ')) {
      e.preventDefault();
      head.click();
    }
    if (e.target.id === 'edit-msg-input') {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        const btn = $('[data-act="edit-save"]', dom.thread);
        if (btn) btn.click();
      }
      if (e.key === 'Escape') {
        e.stopPropagation();
        ui.editMsg = null;
        renderMain();
      }
    }
  });

  P.thread = {
    diffstat, codeHtml, attachChip, contextStats,
    updateContextRing, updateSendButton, updateLive, renderMain, scrollBottom,
  };
})();
