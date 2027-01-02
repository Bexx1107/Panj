// Panj · first-run onboarding wizard: probes local model servers and walks
// the user straight into a working chat.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { $, esc } = P.u;
  const { ico, hexFlower } = P.icons;
  const { dom, getState, save } = P.store;
  const { toast, openOverlay, closeOverlay } = P.uiHelpers;

  const FLAG = 'panj.onboarding.v1';
  const PROBE_TIMEOUT = 15000;

  // Mirrors the severity palette used by the llama.cpp diagnostics block.
  const SEV = {
    ok: { cls: 'mc-iris', icon: 'check' },
    warn: { cls: 'mc-amber', icon: 'info' },
    err: { cls: 'mc-coral', icon: 'x' },
  };

  const ob = {
    state: 'idle', // idle | probing | done | err
    report: null,
    chosen: null, // { provider, model, baseUrl }
    msg: '',
    err: '',
    applying: false,
  };

  const seen = () => {
    try { return localStorage.getItem(FLAG) === '1'; } catch (_) { return false; }
  };
  const markSeen = () => {
    try { localStorage.setItem(FLAG, '1'); } catch (_) { /* storage unavailable */ }
  };

  const chosenFrom = (rep) => {
    const rec = rep && rep.recommended;
    return rec ? { provider: rec.provider, model: rec.model, baseUrl: rec.base_url || '' } : null;
  };

  const loadReport = async () => {
    const rep = await P.api.req('GET', '/api/panj/onboarding', undefined, PROBE_TIMEOUT);
    ob.report = rep;
    ob.state = 'done';
    ob.msg = '';
    ob.chosen = chosenFrom(rep);
  };

  const probe = async () => {
    ob.state = 'probing';
    ob.err = '';
    render();
    try {
      await loadReport();
    } catch (err) {
      ob.state = 'err';
      ob.msg = `Preverjanje ni uspelo: ${err.message || 'neznana napaka'}`;
    }
    render();
  };

  const optionRow = (o) => {
    const chosen = !!ob.chosen && ob.chosen.provider === o.provider;
    const kind = o.ready ? 'ok' : o.reachable ? 'warn' : 'err';
    const sev = SEV[kind];
    const line = o.ready
      ? `Pripravljen — ${o.model}`
      : (o.issue || (o.reachable ? 'Strežnik teče, vendar model še ni pripravljen.' : 'Ni odgovora.'));
    const models = o.ready && Array.isArray(o.models) && o.models.length > 1
      ? `<div class="onboard-models">${o.models.map((m) => `<button type="button" class="g-btn g-btn--matte g-btn--sm" aria-pressed="${!!chosen && ob.chosen.model === m}" data-act="onboard-pick" data-provider="${esc(o.provider)}" data-model="${esc(m)}" data-url="${esc(o.base_url || '')}">${esc(m)}</button>`).join('')}</div>`
      : '';
    const pick = o.ready
      ? `<button type="button" class="g-btn ${chosen ? 'g-btn--primary' : 'g-btn--matte'} g-btn--sm" data-act="onboard-pick" data-provider="${esc(o.provider)}" data-model="${esc(o.model)}" data-url="${esc(o.base_url || '')}">${chosen ? ico('check') : ''}<span>${chosen ? 'Izbrano' : 'Izberi'}</span></button>`
      : '';
    return `<div class="list-item">
      <span class="step-ico ${sev.cls}">${ico(sev.icon)}</span>
      <div class="list-item-text">
        <b>${esc(o.label || o.provider)}</b>
        <span>${esc(line)}</span>
        ${o.notice ? `<span>${esc(o.notice)}</span>` : ''}
        ${!o.ready && o.fix ? `<span>${esc(o.fix)}</span>` : ''}
        ${models}
        ${!o.ready && o.fix_command ? `<div class="fix-cmd"><code class="inline mono">${esc(o.fix_command)}</code><button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="copy-fix" data-text="${esc(o.fix_command)}">${ico('copy')}<span>Kopiraj</span></button></div>` : ''}
      </div>
      ${pick}
    </div>`;
  };

  const bannerHtml = () => {
    if (ob.state === 'probing') {
      return `<div class="g-banner"><span class="banner-state">${hexFlower()}<span>Preverjam, kateri lokalni strežnik modelov teče …</span></span></div>`;
    }
    if (ob.state === 'err') {
      return `<div class="g-banner"><span class="banner-state" data-state="err">${ico('x')}${esc(ob.msg)}</span></div>`;
    }
    const rep = ob.report || {};
    const ok = rep.status === 'ready';
    return `<div class="g-banner"><span class="banner-state" data-state="${ok ? 'ok' : ''}">${ico(ok ? 'check' : 'info')}${esc(rep.summary || '')}</span></div>
      ${rep.detail ? `<div class="onboard-detail">${esc(rep.detail)}</div>` : ''}`;
  };

  const bodyHtml = () => {
    const head = `<div><div class="modal-section-title">Dobrodošel v Panju</div><div class="modal-section-sub">Panj preveri, kateri lokalni strežnik modelov že teče na tem računalniku. Ničesar ne naloži in ničesar ne pošlje v splet.</div></div>`;
    if (ob.state !== 'done' || !ob.report) return head + bannerHtml() + (ob.err ? `<div class="field-error">${esc(ob.err)}</div>` : '');
    const options = Array.isArray(ob.report.options) ? ob.report.options : [];
    return `${head}${bannerHtml()}
      ${options.length ? `<div class="list-card onboard-options">${options.map(optionRow).join('')}</div>` : ''}
      ${ob.err ? `<div class="field-error">${esc(ob.err)}</div>` : ''}`;
  };

  const footHtml = () => {
    const busy = ob.state === 'probing';
    const ready = ob.state === 'done' && !!ob.chosen;
    return `<button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="onboard-skip">Preskoči</button>
      <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="onboard-refresh" ${busy ? 'disabled' : ''}>${ico('refresh')}<span>Znova preveri</span></button>
      ${ready
        ? `<button type="button" class="g-btn g-btn--primary g-btn--sm" data-act="onboard-apply" ${ob.applying ? 'disabled' : ''}>${ob.applying ? hexFlower() : ico('check')}<span>Začni pogovor</span></button>`
        : `<button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="onboard-settings">${ico('sliders')}<span>Odpri nastavitve</span></button>`}`;
  };

  const render = () => {
    if (!dom.onboardEl) return;
    $('#onboard-icon').innerHTML = `<span class="step-ico mc-iris">${ico('hex')}</span>`;
    $('#onboard-body').innerHTML = bodyHtml();
    $('#onboard-foot').innerHTML = footHtml();
  };

  const open = () => {
    openOverlay(dom.onboardEl);
    probe();
  };

  const close = () => closeOverlay(dom.onboardEl);

  const skip = () => {
    markSeen();
    close();
    toast('Čarovnik lahko znova zaženeš v Nastavitvah › Modeli.');
  };

  const pick = (el) => {
    const provider = el.dataset.provider;
    const model = el.dataset.model;
    if (!provider || !model) return;
    ob.chosen = { provider, model, baseUrl: el.dataset.url || '' };
    ob.err = '';
    render();
  };

  const apply = async () => {
    if (!ob.chosen || ob.applying) return;
    const chosen = ob.chosen;
    ob.applying = true;
    ob.err = '';
    render();
    try {
      const res = await P.api.req('POST', '/api/panj/onboarding/apply', {
        provider: chosen.provider,
        model: chosen.model,
        base_url: chosen.baseUrl || '',
      }, 10000);
      const state = getState();
      if (res && res.settings) state.settings = P.bridge.daemonSettingsToUI(res.settings, state.settings);
      save();
      markSeen();
      ob.applying = false;
      close();
      P.layout.applyTheme();
      P.renderAll();
      P.sidebar.startNewChat();
      toast(res && res.preset
        ? `${chosen.model} je nastavljen s pripravljenim profilom.`
        : `${chosen.model} je nastavljen.`);
    } catch (err) {
      ob.applying = false;
      ob.err = `Nastavitve ni bilo mogoče shraniti: ${err.message || 'neznana napaka'}`;
      render();
    }
  };

  // Runs once after the daemon bootstrap: existing working setups never see the
  // wizard, everything else is walked straight to a ready chat.
  const maybeAutoOpen = async () => {
    if (!dom.onboardEl || seen() || !P.api.isOnline()) return;
    try {
      await loadReport();
    } catch (_) {
      return; // daemon not ready; stay quiet
    }
    if (!ob.report || ob.report.configured) return;
    openOverlay(dom.onboardEl);
    render();
  };

  P.onboarding = { state: ob, open, close, skip, pick, apply, probe, maybeAutoOpen };
})();
