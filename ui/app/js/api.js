// Panj · backend boundary (simulated agent + direct provider checks until panjd is wired).

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { clockNow } = P.u;
  const { PROVIDERS, providerReady } = P.providers;
  const { getState, getDraft, live, project, convById, activeConv, save } = P.store;

  const PREVIEW_REPLY = 'Panj še ni povezan z modelom, zato je to samo predogled odgovora. Ko bo daemon zagnan, bo tukaj odgovorila Cvetka.';

  const COMMAND_RULES = [
    [/git/i, 'git status'],
    [/npm|node/i, 'npm test'],
    [/namesti|pip|odvisnost/i, 'pip install -r requirements.txt'],
    [/test|zaženi|zazeni|poženi|pozeni|ukaz|build|prevedi kodo/i, 'pytest -q'],
  ];

  const timers = new Map(); // convId -> timeout id (simulated agent)

  const pickCommand = (text) => {
    const rule = COMMAND_RULES.find(([re]) => re.test(text));
    return rule ? rule[1] : null;
  };

  const playDone = () => {
    if (!live().sound) return;
    try {
      const ctx = new (window.AudioContext || window.webkitAudioContext)();
      const o = ctx.createOscillator();
      const g = ctx.createGain();
      o.frequency.value = 660;
      g.gain.setValueAtTime(0.08, ctx.currentTime);
      g.gain.exponentialRampToValueAtTime(0.0001, ctx.currentTime + 0.35);
      o.connect(g).connect(ctx.destination);
      o.start();
      o.stop(ctx.currentTime + 0.36);
    } catch (_) { /* audio unavailable */ }
  };

  const finishReply = (c) => {
    const state = getState();
    c.updated = Date.now();
    if (state.activeId !== c.id) c.unread = true;
    save();
    P.sidebar.renderSidebar();
    if (state.activeId === c.id) {
      P.thread.renderMain();
      P.inspector.renderInspector();
      P.thread.scrollBottom();
    }
    playDone();
  };

  const runCommand = (c, reply, cmd) => {
    const out = 'Daemon ni povezan, zato ukaz v predogledu ni bil zagnan.';
    reply.parts.push({ t: 'steps', items: [{ k: 'run', t: cmd, r: 'predogled', lines: [out] }] });
    reply.parts.push({ t: 'p', text: PREVIEW_REPLY });
    c.terminal.push(`$ ${cmd}`, out, '');
  };

  const runAgent = (c, text) => {
    const state = getState();
    const reply = { role: 'agent', time: clockNow(), pending: true, parts: [] };
    c.messages.push(reply);
    c.updated = Date.now();
    save();

    const id = setTimeout(() => {
      timers.delete(c.id);
      if (!convById(c.id)) return;
      reply.pending = false;
      reply.time = clockNow();
      const p = project(c.projectId);
      const cmd = p ? pickCommand(text) : null;
      if (cmd) {
        const s = state.settings;
        const allowed = !s.confirmCommands || s.allow.some((a) => cmd === a || cmd.startsWith(`${a} `));
        reply.parts.push({ t: 'p', text: 'Za nadaljevanje moram zagnati ukaz v projektu.' });
        if (allowed) runCommand(c, reply, cmd);
        else reply.approval = { cmd, cwd: p.path || p.name, state: 'pending' };
      } else {
        reply.parts.push({ t: 'p', text: PREVIEW_REPLY });
      }
      finishReply(c);
    }, 1500);
    timers.set(c.id, id);
  };

  const stopReply = () => {
    const c = activeConv();
    if (!c) return;
    const reply = c.messages.find((m) => m.pending);
    if (!reply) return;
    clearTimeout(timers.get(c.id));
    timers.delete(c.id);
    reply.pending = false;
    reply.parts = [{ t: 'stopped' }];
    save();
    P.renderAll();
  };

  const clearTimers = (id) => {
    if (id !== undefined) {
      clearTimeout(timers.get(id));
      timers.delete(id);
      return;
    }
    timers.forEach((t) => clearTimeout(t));
    timers.clear();
  };

  const testConnection = async (sui, onUpdate) => {
    const s = getDraft();
    const id = s.provider;
    const meta = PROVIDERS[id];
    if (!meta.local) {
      sui.test = providerReady(s, id)
        ? { state: 'info', msg: 'Ponudniki v oblaku se preizkusijo prek daemona, ki še ni povezan.' }
        : { state: 'err', msg: 'Najprej vpiši API ključ.' };
      onUpdate();
      return;
    }
    const base = (s.providers[id].url || '').replace(/\/+$/, '');
    sui.test = { state: 'testing', msg: `Preverjam ${base} …` };
    onUpdate();
    try {
      const ctrl = new AbortController();
      const to = setTimeout(() => ctrl.abort(), 3000);
      await fetch(base + meta.health, { mode: 'no-cors', signal: ctrl.signal, cache: 'no-store' });
      clearTimeout(to);
      sui.test = { state: 'ok', msg: `Strežnik na ${base} se odziva.` };
    } catch (_) {
      sui.test = { state: 'err', msg: `Strežnik na ${base} se ne odziva. Ali je ${meta.label} zagnan?` };
    }
    if (getDraft()) onUpdate();
  };

  const fetchModels = async (id, sui, onUpdate) => {
    const s = getDraft();
    const p = s && s.providers[id];
    const key = p ? (p.key || '').trim() : '';
    if (!key) return;
    sui.fetchingModels = true;
    sui.modelsErr = null;
    onUpdate();
    try {
      const ctrl = new AbortController();
      const to = setTimeout(() => ctrl.abort(), 5000);
      let models = [];
      if (id === 'openai') {
        const base = (p.url || 'https://api.openai.com/v1').replace(/\/+$/, '');
        const r = await fetch(`${base}/models`, { headers: { Authorization: `Bearer ${key}` }, signal: ctrl.signal });
        if (!r.ok) throw new Error();
        const d = await r.json();
        models = (d.data || []).map((m) => m.id).filter(Boolean).sort();
      } else if (id === 'gemini') {
        const r = await fetch(`https://generativelanguage.googleapis.com/v1beta/models?key=${encodeURIComponent(key)}`, { signal: ctrl.signal });
        if (!r.ok) throw new Error();
        const d = await r.json();
        models = (d.models || []).map((m) => (m.name || '').replace(/^models\//, '')).filter(Boolean).sort();
      } else if (id === 'anthropic') {
        const r = await fetch('https://api.anthropic.com/v1/models', {
          headers: { 'x-api-key': key, 'anthropic-version': '2023-06-01' },
          signal: ctrl.signal,
        });
        if (!r.ok) throw new Error();
        const d = await r.json();
        models = (d.data || []).map((m) => m.id).filter(Boolean);
      }
      clearTimeout(to);
      const cur = getDraft();
      if (cur && cur.providers[id]) {
        cur.providers[id].models = models;
        if (!cur.providers[id].model && models.length) cur.providers[id].model = models[0];
        if (!models.length) sui.modelsErr = 'API ni vrnil nobenega modela.';
      }
    } catch (_) {
      sui.modelsErr = 'Modelov ni bilo mogoče naložiti (preveri API ključ ali poveži daemon).';
    } finally {
      sui.fetchingModels = false;
      onUpdate();
    }
  };

  P.api = { runAgent, stopReply, runCommand, playDone, clearTimers, testConnection, fetchModels };
})();
