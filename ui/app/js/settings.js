// Panj · 9-tab settings modal, MCP & skill editors, allowlist management.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const DATA = P.data;
  const { $, $$, uid, clone, esc, plural, fmtK, copyText, getPath, setPath } = P.u;
  const { ico, hexFlower } = P.icons;
  const { PROVIDERS, FIELDS } = P.providers;
  const { SCALES, dom, getState, setState, getDraft, setDraft, save } = P.store;
  const { toast, openOverlay, closeOverlay, askConfirm, closePops } = P.uiHelpers;

  let settingsSection = 'models';
  const sui = { test: null, llama: null, preset: null, update: null, appVersion: '', versionLoaded: false, showKey: false, fetchingModels: false, modelsErr: null, usage: null, usageLoading: false, usageErr: null };

  const fmtVersionLabel = () => (sui.appVersion ? sui.appVersion : 'najnovejša');

  const loadAppVersion = async () => {
    if (sui.versionLoaded || !P.api.isOnline()) return;
    sui.versionLoaded = true;
    try {
      const res = await P.api.getUpdateStatus();
      if (res && res.current_version) {
        sui.appVersion = String(res.current_version).trim();
        if (getDraft() && (settingsSection === 'updates' || settingsSection === 'about')) {
          renderSettings();
        }
      }
    } catch {
      sui.versionLoaded = false;
    }
  };

  const fmtUsageTime = (unixSec) => {
    const ms = Number(unixSec || 0) * 1000;
    if (!ms) return '—';
    const d = new Date(ms);
    const pad = (n) => String(n).padStart(2, '0');
    return `${pad(d.getDate())}.${pad(d.getMonth() + 1)} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  };

  const fmtNum = (n) => Number(n || 0).toLocaleString('sl-SI');

  const switchHtml = (bind, value, label) =>
    `<button type="button" class="g-switch" role="switch" aria-checked="${!!value}" data-bind="${bind}" aria-label="${esc(label)}"><span class="g-switch-knob"></span></button>`;

  const rowSwitch = (bind, title, sub) => `
    <div class="setting-row">
      <div class="setting-row-text"><b>${title}</b><span>${sub}</span></div>
      ${switchHtml(bind, getPath(getDraft(), bind), title)}
    </div>`;

  const rowNumber = (bind, title, sub, unit) => `
    <div class="setting-row">
      <div class="setting-row-text"><b>${title}</b><span>${sub}</span></div>
      <div class="btn-row"><input class="g-input mono" type="number" min="1" name="${bind}" data-bind="${bind}" data-type="number" value="${esc(getPath(getDraft(), bind))}" />${unit ? `<span class="card-sub">${unit}</span>` : ''}</div>
    </div>`;

  const sectionHead = (title, sub) => `<div><div class="modal-section-title">${title}</div><div class="modal-section-sub">${sub}</div></div>`;

  const LLAMA_SEV = {
    ok: { cls: 'mc-iris', icon: 'check' },
    info: { cls: 'mc-sky', icon: 'info' },
    warn: { cls: 'mc-amber', icon: 'info' },
    error: { cls: 'mc-coral', icon: 'x' },
  };

  const llamaHealthBlock = () => {
    const h = sui.llama;
    const busy = !!h && h.state === 'testing';
    const rep = h && h.report;
    const status = rep && rep.status;
    const state = !h || h.state === 'testing' ? '' : h.state === 'done' ? (status === 'ok' ? 'ok' : status === 'error' ? 'err' : '') : 'err';
    const icon = busy ? hexFlower() : ico(h && h.state === 'done' && status === 'ok' ? 'check' : h && h.state === 'err' ? 'x' : 'info');
    const msg = h ? h.msg : 'Preveri, ali llama.cpp teče, ali ima Cvetka projektor za slike in ali je kontekst dovolj velik.';
    const findings = rep && Array.isArray(rep.findings) ? rep.findings : [];
    return `
      <div class="g-banner">
        <span class="banner-state" data-state="${state}">${icon}${esc(msg)}</span>
        <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="check-llama" ${busy ? 'disabled' : ''}>Preveri Cvetko</button>
      </div>
      ${findings.length ? `<div class="list-card llama-findings">${findings.map((f) => {
        const sev = LLAMA_SEV[f.severity] || LLAMA_SEV.info;
        return `<div class="list-item">
          <span class="step-ico ${sev.cls}">${ico(sev.icon)}</span>
          <div class="list-item-text"><b>${esc(f.title)}</b><span>${esc(f.detail)}</span>${f.fix ? `<span>${esc(f.fix)}</span>` : ''}${f.fix_command ? `<div class="fix-cmd"><code class="inline mono">${esc(f.fix_command)}</code><button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="copy-fix" data-text="${esc(f.fix_command)}">${ico('copy')}<span>Kopiraj</span></button></div>` : ''}</div>
        </div>`;
      }).join('')}</div>` : ''}`;
  };

  const presetBlock = () => {
    const p = sui.preset;
    const busy = !!p && p.state === 'testing';
    const state = !p || p.state === 'testing' ? '' : p.state === 'done' ? 'ok' : 'err';
    const icon = busy ? hexFlower() : ico(p && p.state === 'done' ? 'check' : p && p.state === 'err' ? 'x' : 'info');
    const msg = p ? p.msg : 'En klik nastavi kontekst (24k), temperaturo, slikovni vhod in razmišljanje za Cvetko.';
    return `
      <div class="g-banner">
        <span class="banner-state" data-state="${state}">${icon}${esc(msg)}</span>
        <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="apply-preset" data-id="cvetka-r1-27b" ${busy ? 'disabled' : ''}>Uveljavi Cvetka-R1-27B</button>
      </div>`;
  };

  const SECTIONS = {
    models: () => {
      const s = getDraft();
      const id = s.provider;
      const meta = PROVIDERS[id];
      const fields = meta.fields.map((f) => {
        const fm = FIELDS[f];
        const bind = `providers.${id}.${f}`;
        const val = getPath(s, bind) ?? '';
        if (fm.secret) {
          const keyLabel = meta.keyOptional ? 'API ključ (neobvezno)' : fm.label;
          const keyHint = meta.keyOptional
            ? 'Neobvezno — za modele Ollama Cloud (ollama.com). Za lokalno Ollamo pusti prazno.'
            : fm.hint;
          return `<div class="field"><span class="field-label">${keyLabel}</span>
            <div class="input-wrap"><input class="g-input mono" type="${sui.showKey ? 'text' : 'password'}" name="${bind}" data-bind="${bind}" value="${esc(val)}" placeholder="${esc(meta.keyPlaceholder || 'API ključ')}" autocomplete="off" />
            <button type="button" class="g-btn g-btn--matte g-icon-btn" data-act="toggle-key" title="${sui.showKey ? 'Skrij' : 'Pokaži'}" aria-label="Pokaži ključ">${ico('eye')}</button></div>
            <span class="field-hint">${keyHint}</span></div>`;
        }
        if (f === 'model') {
          const p = s.providers[id];
          const needsKey = !meta.local;
          const hasKey = !!(p.key || '').trim();
          const canFetch = !needsKey || hasKey;
          const models = Array.isArray(p.models) ? p.models : [];
          let trigHtml;
          if (!canFetch) trigHtml = '<span class="g-dropdown-placeholder">Najprej vpiši API ključ</span>';
          else if (sui.fetchingModels) trigHtml = '<span class="g-dropdown-placeholder">Nalagam modele …</span>';
          else if (val) trigHtml = `<span class="mono">${esc(val)}</span>`;
          else trigHtml = '<span class="g-dropdown-placeholder">Izberi model …</span>';
          const menuHtml = models.length
            ? models.map((m) => `<button type="button" class="g-dropdown-opt mono" aria-selected="${m === val}" data-act="dd-pick" data-value="${esc(m)}"><span>${esc(m)}</span>${ico('check', 'g-dropdown-check')}</button>`).join('')
            : `<div class="g-dropdown-empty">${esc(sui.modelsErr || (needsKey ? 'Klikni gumb za osvežitev, da se naložijo modeli z API-ja.' : 'Klikni osveži za nalaganje modelov s strežnika.'))}</div>`;
          const defaultHint = needsKey
            ? 'Izberi model s seznama, pridobljenega iz API-ja.'
            : (id === 'ollama'
              ? 'Prikazuje lokalne modele in (z API ključem) modele Ollama Cloud.'
              : 'Izberi model, ki ga ponuja strežnik (klikni osveži za posodobitev).');
          const hintHtml = !canFetch
            ? '<span class="field-hint" id="cloud-model-hint">Modeli se naložijo z API-ja, ko vpišeš API ključ.</span>'
            : sui.modelsErr
              ? `<span class="field-error" id="cloud-model-hint">${esc(sui.modelsErr)}</span>`
              : `<span class="field-hint" id="cloud-model-hint">${defaultHint}</span>`;
          return `<div class="field"><span class="field-label">${fm.label}</span>
            <div class="input-wrap">
              <div class="g-dropdown" data-open="false" data-dd="${bind}">
                <button type="button" class="g-dropdown-trigger" id="cloud-model-trigger" data-act="dd-toggle" ${!canFetch ? 'disabled' : ''}>${trigHtml}${ico('chev', 'g-dropdown-chev')}</button>
                <div class="g-dropdown-menu">${menuHtml}</div>
              </div>
              <button type="button" class="g-btn g-btn--matte g-icon-btn" data-act="fetch-models" title="Naloži razpoložljive modele" aria-label="Naloži razpoložljive modele" ${!canFetch || sui.fetchingModels ? 'disabled' : ''}>${ico('refresh')}</button>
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
        ${presetBlock()}
        <div class="provider-grid">${Object.entries(PROVIDERS).map(([pid, pm]) => `
          <button type="button" class="provider" aria-pressed="${pid === id}" data-act="set-provider" data-provider="${pid}">${pm.label}<small>${pm.sub}</small></button>`).join('')}
        </div>
        ${fields.join('')}
        <div class="g-banner">${banner}<button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="test-conn" ${t && t.state === 'testing' ? 'disabled' : ''}>Preizkusi povezavo</button></div>
        ${id === 'llamacpp' ? llamaHealthBlock() : ''}
        <div class="g-banner">
          <span class="banner-state">${ico('hex')}Čarovnik za prvi zagon preveri, kateri lokalni strežnik že teče, in nastavi model v enem koraku.</span>
          <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="open-onboarding">Zaženi čarovnik</button>
        </div>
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
      const list = getDraft().allow;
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
          </div>` : P.inspector.emptyBox('shield', 'Ni dovoljenih ukazov.')}`;
    },
    look: () => {
      const s = getDraft();
      return `
        ${sectionHead('Videz', 'Spremembe vidiš takoj. Shranijo se, ko klikneš Shrani.')}
        <div class="setting-group">
          <div class="setting-row">
            <div class="setting-row-text"><b>Tema</b><span>Svetel kamen ali temen ogljik.</span></div>
            <div class="g-segment" role="group" aria-label="Tema">
              <button type="button" class="g-seg-btn" aria-pressed="${s.theme === 'light'}" data-act="set-theme" data-value="light">Svetla</button>
              <button type="button" class="g-seg-btn" aria-pressed="${s.theme === 'dark'}" data-act="set-theme" data-value="dark">Temna</button>
            </div>
          </div>
          <div class="setting-row">
            <div class="setting-row-text"><b>Velikost vmesnika</b><span>Tudi s Ctrl + in Ctrl −, Ctrl 0 vrne na 125 %.</span></div>
            <div class="g-segment" role="group" aria-label="Velikost vmesnika">
              ${SCALES.map((v) => `<button type="button" class="g-seg-btn" aria-pressed="${Math.abs(s.scale - v) < 0.001}" data-act="set-scale" data-value="${v}">${Math.round(v * 100)} %</button>`).join('')}
            </div>
          </div>
          <div class="setting-row">
            <div class="setting-row-text"><b>Podatki predogleda</b><span>Vrne projekte, pogovore in nastavitve v začetno stanje.</span></div>
            <button type="button" class="g-btn g-btn--danger g-btn--sm" data-act="reset-demo">Ponastavi</button>
          </div>
        </div>`;
    },
    usage: () => {
      const u = sui.usage;
      const busy = sui.usageLoading;
      const toolbar = `
        <div class="usage-bar">
          <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="usage-refresh" ${busy ? 'disabled' : ''}>${ico('refresh')}<span>Osveži</span></button>
          <button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="usage-copy" ${!u || !u.markdown_report ? 'disabled' : ''}>${ico('copy')}<span>Kopiraj poročilo</span></button>
          <button type="button" class="g-btn g-btn--ghost g-btn--sm" data-act="usage-clear" ${!u || !(u.recent || []).length ? 'disabled' : ''}>${ico('trash')}<span>Počisti dnevnik</span></button>
        </div>`;

      let bodyHtml = '';
      if (busy && !u) {
        bodyHtml = `<div class="g-banner"><span class="banner-state">${hexFlower()}<span>Nalagam pregled porabe …</span></span></div>`;
      } else if (sui.usageErr) {
        bodyHtml = `<div class="g-banner"><span class="banner-state" data-state="err">${ico('x')}<span>${esc(sui.usageErr)}</span></span></div>`;
      } else if (!u) {
        bodyHtml = P.inspector.emptyBox('chart', 'Pregled porabe je na voljo, ko teče lokalni strežnik Panj.');
      } else {
        const day = u.day || {};
        const week = u.week || {};
        const all = u.all_time || {};
        const card = (label, b) => {
          const n = Number(b.turns_count || 0);
          return `<div class="usage-card"><span>${label}</span><b class="mono">${fmtK(Number(b.total_tokens || 0))}</b><small class="mono">↑ ${fmtK(Number(b.input_tokens || 0))} · ↓ ${fmtK(Number(b.output_tokens || 0))} · ${n} ${plural(n, 'odgovor', 'odgovora', 'odgovori', 'odgovorov')}</small></div>`;
        };
        const costVal = Number(all.cost_usd || 0) > 0 ? `$${Number(all.cost_usd).toFixed(4)}` : 'Brezplačno';
        const costSub = Number(all.cost_usd || 0) > 0 ? 'API ponudniki v oblaku' : 'Lokalni modeli';
        const costCard = `<div class="usage-card"><span>Ocenjen strošek</span><b class="mono">${costVal}</b><small>${costSub}</small></div>`;

        const byModel = Array.isArray(u.by_model) ? u.by_model : [];
        const modelsHtml = byModel.length ? `
          <div class="usage-subhead">Po modelu</div>
          <div class="list-card">
            <table class="usage-table">
              <thead><tr><th>Model</th><th>Ponudnik</th><th class="num">Odgovori</th><th class="num">↑ Vhod</th><th class="num">↓ Izhod</th><th class="num">Skupaj</th></tr></thead>
              <tbody>${byModel.map((m) => `<tr><td class="mono">${esc(m.model)}</td><td>${esc(m.provider || '—')}</td><td class="num mono">${fmtNum(m.turns_count)}</td><td class="num mono">${fmtNum(m.input_tokens)}</td><td class="num mono">${fmtNum(m.output_tokens)}</td><td class="num mono"><b>${fmtNum(m.total_tokens)}</b></td></tr>`).join('')}</tbody>
            </table>
          </div>` : '';

        const recent = Array.isArray(u.recent) ? u.recent : [];
        const logHtml = recent.length ? `
          <div class="usage-subhead">Dnevnik zahtev (${recent.length})</div>
          <div class="list-card usage-log-wrap">
            <table class="usage-table">
              <thead><tr><th>Čas</th><th>Pogovor / Model</th><th class="num">↑ Vhod</th><th class="num">↓ Izhod</th><th class="num">Skupaj</th></tr></thead>
              <tbody>${recent.map((r) => `<tr><td class="mono muted">${fmtUsageTime(r.timestamp)}</td><td><div class="usage-conv">${esc(r.conv_title || r.conv_id || 'Pogovor')}</div><div class="usage-model mono">${esc(r.model || '—')}</div></td><td class="num mono">${fmtNum(r.input_tokens)}</td><td class="num mono">${fmtNum(r.output_tokens)}</td><td class="num mono"><b>${fmtNum(r.total_tokens)}</b></td></tr>`).join('')}</tbody>
            </table>
          </div>` : P.inspector.emptyBox('chart', 'Dnevnik zahtev je še prazen.');

        const ledgerHint = `<div class="field-hint">Dnevnik: <span class="mono">${esc(u.ledger_path || '~/.panj/usage/usage_ledger.json')}</span></div>`;
        bodyHtml = `<div class="usage-grid">${card('Danes', day)}${card('Zadnjih 7 dni', week)}${card('Vse skupaj', all)}${costCard}</div>${modelsHtml}${logHtml}${ledgerHint}`;
      }

      return `${sectionHead('Poraba žetonov', 'Pregled porabe in dnevnik vseh zahtev, shranjen lokalno.')}${toolbar}${bodyHtml}`;
    },
    mcp: () => {
      const s = getDraft();
      return `
        ${sectionHead('MCP strežniki', 'Zunanja orodja, ki jih Cvetka lahko uporablja prek protokola Model Context Protocol.')}
        ${s.mcp.length ? `<div class="list-card">${s.mcp.map((m) => `
          <div class="list-item">
            <span class="step-ico mc-cobalt">${ico('plug')}</span>
            <div class="list-item-text"><b>${esc(m.name)}</b><span class="mono">${esc(`${m.cmd} ${m.args}`.trim())}</span></div>
            <button type="button" class="icon-act" data-act="mcp-edit" data-id="${m.id}" title="Uredi" aria-label="Uredi">${ico('edit')}</button>
            <button type="button" class="icon-act icon-act--danger" data-act="mcp-delete" data-id="${m.id}" title="Odstrani" aria-label="Odstrani">${ico('trash')}</button>
            <button type="button" class="g-switch" role="switch" aria-checked="${m.enabled}" data-act="mcp-toggle" data-id="${m.id}" aria-label="Vklopi ${esc(m.name)}"><span class="g-switch-knob"></span></button>
          </div>`).join('')}</div>` : P.inspector.emptyBox('plug', 'Ni dodanih strežnikov.')}
        <div><button type="button" class="g-btn g-btn--matte" data-act="mcp-edit">${ico('plus')}<span>Dodaj strežnik</span></button></div>`;
    },
    skills: () => {
      const s = getDraft();
      return `
        ${sectionHead('Veščine', 'Navodila, ki jih Cvetka uporabi, ko so pomembna za nalogo.')}
        ${s.skills.length ? `<div class="list-card">${s.skills.map((k) => `
          <div class="list-item">
            <span class="step-ico mc-iris">${ico('book')}</span>
            <div class="list-item-text"><b>${esc(k.name)}</b><span>${esc(k.desc)}</span></div>
            <button type="button" class="icon-act" data-act="skill-edit" data-id="${k.id}" title="Uredi" aria-label="Uredi">${ico('edit')}</button>
            <button type="button" class="icon-act icon-act--danger" data-act="skill-delete" data-id="${k.id}" title="Odstrani" aria-label="Odstrani">${ico('trash')}</button>
            <button type="button" class="g-switch" role="switch" aria-checked="${k.enabled}" data-act="skill-toggle" data-id="${k.id}" aria-label="Vklopi ${esc(k.name)}"><span class="g-switch-knob"></span></button>
          </div>`).join('')}</div>` : P.inspector.emptyBox('book', 'Ni dodanih veščin.')}
        <div><button type="button" class="g-btn g-btn--matte" data-act="skill-edit">${ico('plus')}<span>Dodaj veščino</span></button></div>`;
    },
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
          <span class="banner-state" data-state="${u ? u.state : ''}">${u && u.state === 'testing' ? hexFlower() : ico(u && u.state === 'ok' ? 'check' : 'info')}${esc(u ? u.msg : `Različica ${fmtVersionLabel()}`)}</span>
          <button type="button" class="g-btn g-btn--matte g-btn--sm" data-act="check-updates" ${u && u.state === 'testing' ? 'disabled' : ''}>Preveri zdaj</button>
        </div>
        <div class="setting-group">${rowSwitch('autoUpdate', 'Samodejne posodobitve', 'Novo različico prenese v ozadju in preveri njen podpis SHA-256.')}</div>`;
    },
    about: () => `
      <div class="about">
        <svg class="logo" viewBox="0 0 24 24" aria-hidden="true"><polygon class="logo-rim" points="12,2.2 20.5,7.1 20.5,16.9 12,21.8 3.5,16.9 3.5,7.1" /><polygon class="logo-cell" points="12,8 15.5,10 15.5,14 12,16 8.5,14 8.5,10" /></svg>
        ${sectionHead(sui.appVersion ? `Panj ${esc(sui.appVersion)}` : 'Panj', 'Slovenski namizni AI agent za poljubne lokalne in oblačne modele — z optimiziranimi profili za slovenske modele.')}
        <div class="list-card" style="width:100%">
          <div class="list-item"><div class="list-item-text"><b>Slovenski modeli in prednastavitve</b><span>Vključno z <a href="https://micka-ai.si/" target="_blank" rel="noopener noreferrer">Micka / Cvetka</a> (CJVT UL, Apache-2.0), <a href="https://huggingface.co/MediaAtlas/Skorec-35B-A3B-Slovenian" target="_blank" rel="noopener noreferrer">Škorec</a> (MediaAtlas) in drugimi odprtimi modeli</span></div></div>
          <div class="list-item"><div class="list-item-text"><b>Lokalno ali v oblaku</b><span>llama.cpp, Ollama, LM Studio ter OpenAI, Anthropic in Google Gemini</span></div></div>
          <div class="list-item"><div class="list-item-text"><b>Podatki</b><span>Pogovori in nastavitve ostanejo na tvojem računalniku</span></div></div>
        </div>
      </div>`,
  };

  const settingsDirty = () => getDraft() && JSON.stringify(getDraft()) !== JSON.stringify(getState().settings);

  const updateSettingsFoot = () => {
    const dirty = settingsDirty();
    $('#settings-status').innerHTML = dirty
      ? '<span class="dirty-note">Neshranjene spremembe</span>'
      : 'Nastavitve se shranijo v <span class="mono">~/.panj/nastavitve.json</span>';
    $('#settings-save').disabled = !dirty;
  };

  const renderSettings = () => {
    if (!getDraft()) return;
    $$('#settings-nav [data-stab]').forEach((b) => b.toggleAttribute('aria-current', b.dataset.stab === settingsSection));
    $$('#settings-nav [data-stab][aria-current]').forEach((b) => b.setAttribute('aria-current', 'page'));
    const body = $('#settings-body');
    const scrollTop = body.dataset.section === settingsSection ? body.scrollTop : 0;
    body.innerHTML = `<div class="insp-panel">${SECTIONS[settingsSection]()}</div>`;
    body.dataset.section = settingsSection;
    body.scrollTop = scrollTop;
    updateSettingsFoot();
  };

  const loadUsage = async () => {
    if (!P.api.isOnline()) {
      sui.usage = null;
      sui.usageErr = null;
      sui.usageLoading = false;
      if (getDraft() && settingsSection === 'usage') renderSettings();
      return;
    }
    sui.usageLoading = true;
    sui.usageErr = null;
    if (getDraft() && settingsSection === 'usage') renderSettings();
    try {
      sui.usage = await P.api.fetchUsage();
    } catch (err) {
      sui.usageErr = err?.message || 'Nalaganje porabe ni uspelo.';
    } finally {
      sui.usageLoading = false;
      if (getDraft() && settingsSection === 'usage') renderSettings();
    }
  };

  const maybeFetchModels = () => {
    const draft = getDraft();
    if (!draft || settingsSection !== 'models' || !P.api.isOnline()) return;
    const id = draft.provider;
    const meta = PROVIDERS[id];
    const p = draft.providers[id];
    const canFetch = meta && (meta.local || !!(p?.key || '').trim());
    if (canFetch && (!Array.isArray(p?.models) || !p.models.length) && !sui.fetchingModels) {
      P.api.fetchModels(id, sui, renderSettings);
    }
  };

  const openSettings = (section) => {
    closePops();
    setDraft(clone(getState().settings));
    settingsSection = section || settingsSection || 'models';
    sui.test = null;
    sui.llama = null;
    sui.update = null;
    sui.showKey = false;
    sui.fetchingModels = false;
    sui.modelsErr = null;
    sui.usageErr = null;
    $('#settings-body').dataset.section = '';
    renderSettings();
    openOverlay(dom.settingsEl);
    if (settingsSection === 'usage') loadUsage();
    else if (settingsSection === 'models') maybeFetchModels();
  };

  const discardSettings = () => {
    setDraft(null);
    closeOverlay(dom.settingsEl);
    P.layout.applyTheme();
    P.layout.applyScale();
    P.composer.renderExecSeg();
  };

  const closeSettings = () => {
    if (settingsDirty()) {
      askConfirm({ title: 'Zavržem spremembe?', text: 'Nastavitve, ki jih nisi shranil, bodo izgubljene.', ok: 'Zavrzi' }, discardSettings);
      return;
    }
    discardSettings();
  };

  const saveSettings = async () => {
    const draft = getDraft();
    if (!draft) return;
    const prev = getState().settings;
    getState().settings = draft;
    setDraft(null);
    closeOverlay(dom.settingsEl);
    save();
    P.layout.applyTheme();
    P.layout.applyScale();
    P.renderAll();
    if (P.api.isOnline()) {
      try {
        await P.api.saveSettings(draft, prev);
        toast('Nastavitve so shranjene.');
      } catch (err) {
        toast(`Napaka pri shranjevanju: ${err.message}`);
      }
      return;
    }
    toast('Nastavitve so shranjene.');
  };

  const openMcpEditor = (id) => {
    const draft = getDraft();
    const m = id ? draft.mcp.find((x) => x.id === id) : { name: '', cmd: '', args: '', env: '' };
    P.dialogs.openDialog({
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
        if (!name || !cmd) { P.dialogs.dialogError('Ime in ukaz sta obvezna.'); return; }
        const data = { name, cmd, args: $('#mcp-args').value.trim(), env: $('#mcp-env').value.trim() };
        if (id) Object.assign(m, data);
        else draft.mcp.push({ id: `m${uid()}`, enabled: true, ...data });
        P.dialogs.closeDialog();
        renderSettings();
      },
    });
  };

  const openSkillEditor = (id) => {
    const draft = getDraft();
    const k = id ? draft.skills.find((x) => x.id === id) : { name: '', desc: '', body: '' };
    P.dialogs.openDialog({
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
        if (!name || !body) { P.dialogs.dialogError('Ime in navodila sta obvezna.'); return; }
        const data = { name, desc: $('#sk-desc').value.trim(), body };
        if (id) Object.assign(k, data);
        else draft.skills.push({ id: `s${uid()}`, enabled: true, ...data });
        P.dialogs.closeDialog();
        renderSettings();
      },
    });
  };

  const addAllow = () => {
    const draft = getDraft();
    const el = $('#allow-input');
    const v = el.value.trim();
    if (!v) return;
    if (!draft.allow.includes(v)) draft.allow.push(v);
    renderSettings();
    $('#allow-input').focus();
  };

  const resetDemo = () => {
    askConfirm({ title: 'Ponastavim podatke predogleda?', text: 'Vsi projekti, pogovori in nastavitve se vrnejo v začetno stanje.', ok: 'Ponastavi' }, () => {
      P.api.clearTimers();
      setState(DATA.seed());
      setDraft(null);
      closeOverlay(dom.settingsEl);
      save();
      P.layout.applyTheme();
      P.layout.applyScale();
      P.layout.applyLayout();
      P.renderAll();
      toast('Podatki predogleda so ponastavljeni.');
    });
  };

  const clearUsageLog = () => {
    askConfirm({
      title: 'Počistim dnevnik porabe?',
      text: 'Vsi zabeleženi zapisi o porabljenih žetonih bodo trajno izbrisani.',
      ok: 'Počisti',
    }, async () => {
      try {
        await P.api.clearUsage();
        toast('Dnevnik porabe je počiščen.');
        await loadUsage();
      } catch (err) {
        toast(`Brisanje ni uspelo: ${err.message}`);
      }
    });
  };

  const copyUsageReport = () => {
    if (sui.usage && sui.usage.markdown_report) {
      copyText(sui.usage.markdown_report, 'Poročilo o porabi je kopirano.');
    }
  };

  const checkUpdates = async () => {
    sui.update = { state: 'testing', msg: 'Preverjam posodobitve …' };
    renderSettings();
    if (P.api.isOnline()) {
      try {
        const res = await P.api.checkUpdates();
        if (res?.current_version) sui.appVersion = String(res.current_version).trim();
        if (res?.update_available) {
          sui.update = { state: 'info', msg: `Na voljo je posodobitev ${res.latest_version}.` };
        } else {
          sui.update = { state: 'ok', msg: `Imaš najnovejšo različico (${fmtVersionLabel()}).` };
        }
      } catch (err) {
        sui.update = { state: 'err', msg: `Preverjanje ni uspelo: ${err.message}` };
      }
      if (getDraft() && settingsSection === 'updates') renderSettings();
      return;
    }
    setTimeout(() => {
      sui.update = { state: 'ok', msg: `Imaš najnovejšo različico (${fmtVersionLabel()}).` };
      if (getDraft() && settingsSection === 'updates') renderSettings();
    }, 1200);
  };

  // Settings text/number inputs
  $('#settings-body').addEventListener('input', (e) => {
    const draft = getDraft();
    const el = e.target.closest('[data-bind]');
    if (!el || !draft || el.matches('.g-switch')) return;
    let v = el.value;
    if (el.dataset.type === 'number') v = v === '' ? 0 : Number(v);
    setPath(draft, el.dataset.bind, v);
    if (el.dataset.bind.endsWith('.url')) {
      sui.test = null;
      sui.modelsErr = null;
    }
    if (el.dataset.bind.endsWith('.key')) {
      const id = draft.provider;
      const meta = PROVIDERS[id];
      const needsKey = !meta.local;
      if (needsKey) {
        const hasKey = !!String(v).trim();
        const p = draft.providers[id];
        const trig = $('#cloud-model-trigger');
        const fetchBtn = $('[data-act="fetch-models"]', dom.settingsEl);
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
    }
    updateSettingsFoot();
  });

  $('#settings-body').addEventListener('keydown', (e) => {
    if (e.target.id === 'allow-input' && e.key === 'Enter') {
      e.preventDefault();
      addAllow();
    }
  });

  P.settings = {
    sui,
    getSection: () => settingsSection,
    setSection: (sec) => { settingsSection = sec; renderSettings(); if (sec === 'usage') loadUsage(); else if (sec === 'models') maybeFetchModels(); else if (sec === 'updates' || sec === 'about') loadAppVersion(); },
    openSettings, closeSettings, saveSettings, renderSettings, maybeFetchModels,
    openMcpEditor, openSkillEditor, addAllow, resetDemo, checkUpdates,
    loadUsage, clearUsageLog, copyUsageReport,
  };
})();
