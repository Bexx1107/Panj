// Panj · backend boundary (live panjd Go daemon + offline preview fallback).

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { clockNow, uid } = P.u;
  const { PROVIDERS, providerReady } = P.providers;
  const { getState, getDraft, live, project, convById, activeConv, save } = P.store;

  const PREVIEW_REPLY = 'Panj še ni povezan z modelom, zato je to samo predogled odgovora. Ko bo daemon zagnan, bo tukaj odgovorila Cvetka.';

  const COMMAND_RULES = [
    [/git/i, 'git status'],
    [/npm|node/i, 'npm test'],
    [/namesti|pip|odvisnost/i, 'pip install -r requirements.txt'],
    [/test|zaženi|zazeni|poženi|pozeni|ukaz|build|prevedi kodo/i, 'pytest -q'],
  ];

  const timers = new Map();
  const livePollers = new Map();
  let daemonOnline = false;

  const isOnline = () => daemonOnline;

  const req = async (method, path, body, timeoutMs = 0) => {
    const opts = {
      method,
      headers: { 'Content-Type': 'application/json' },
      cache: 'no-store',
    };
    if (body !== undefined) opts.body = JSON.stringify(body);
    let ctrl;
    let to;
    if (timeoutMs > 0) {
      ctrl = new AbortController();
      opts.signal = ctrl.signal;
      to = setTimeout(() => ctrl.abort(), timeoutMs);
    }
    try {
      const r = await fetch(path, opts);
      const data = await r.json().catch(() => ({}));
      if (!r.ok) {
        throw new Error(data.error || data.message || `HTTP ${r.status}`);
      }
      return data;
    } finally {
      if (to) clearTimeout(to);
    }
  };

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

  const stopPoller = (id) => {
    if (livePollers.has(id)) {
      clearInterval(livePollers.get(id));
      livePollers.delete(id);
    }
  };

  const clearTimers = (id) => {
    if (id !== undefined) {
      clearTimeout(timers.get(id));
      timers.delete(id);
      stopPoller(id);
      return;
    }
    timers.forEach((t) => clearTimeout(t));
    timers.clear();
    livePollers.forEach((p) => clearInterval(p));
    livePollers.clear();
  };

  const refreshContext = async (c) => {
    if (!daemonOnline) return;
    try {
      const s = getState().settings;
      const model = s.providers[s.provider]?.model || '';
      const q = new URLSearchParams();
      if (c && c.serverId) q.set('conv_id', c.serverId);
      if (model) q.set('model', model);
      const u = await req('GET', `/api/harness/context?${q.toString()}`);
      const max = Number(u.context_limit || 32768);
      const system = Number(u.system_prompt_tokens || 0) + Number(u.tools_tokens || 0) + Number(u.memory_tokens || 0);
      const source = String(u.context_limit_source || 'default');
      P.store.ui.ctxDefaults = { max, system, source };
      if (c) {
        const convo = Number(u.history_user_tokens || 0) + Number(u.history_agent_tokens || 0);
        const files = Number(u.history_tools_tokens || 0);
        c.contextUsage = { system, convo, files, total: Number(u.total_context_tokens || system + convo + files), max, source, measured: !!u.measured };
      }
      if (!c || getState().activeId === c.id) P.thread.updateContextRing();
    } catch (_) { /* keep local estimate */ }
  };

  const loadProjectFiles = async (p) => {
    if (!daemonOnline || !p || !p.path) return;
    try {
      const data = await req('GET', `/api/harness/files?workspace=${encodeURIComponent(p.path)}`);
      p.files = P.bridge.workspaceFilesToTree(data.files || []);
      save();
      if (P.store.currentProject()?.id === p.id) P.inspector.renderInspector();
    } catch (_) { /* ignore missing dir */ }
  };

  const readProjectFile = async (p, relPath) => {
    if (!daemonOnline || !p) return null;
    return req('GET', `/api/harness/file?workspace=${encodeURIComponent(p.path)}&path=${encodeURIComponent(relPath)}`);
  };

  const bootstrap = async () => {
    try {
      await req('GET', '/api/health', undefined, 1500);
      daemonOnline = true;
    } catch (_) {
      daemonOnline = false;
      return;
    }

    try {
      const state = getState();
      const [cfg, harness, mcpRes, skillsRes] = await Promise.all([
        req('GET', '/api/config'),
        req('GET', '/api/harness/state'),
        req('GET', '/api/harness/mcp').catch(() => ({ servers: [] })),
        req('GET', '/api/harness/skills').catch(() => ({ skills: [] })),
      ]);

      const nextSettings = P.bridge.daemonSettingsToUI(cfg, state.settings);
      if (Array.isArray(mcpRes.servers)) nextSettings.mcp = P.bridge.daemonMCPToUI(mcpRes.servers);
      if (Array.isArray(skillsRes.skills)) nextSettings.skills = P.bridge.daemonSkillsToUI(skillsRes.skills);
      state.settings = nextSettings;

      const prevByPath = new Map((state.projects || []).map((p) => [String(p.path || '').toLowerCase(), p]));
      const hState = harness.state || {};
      const workspaces = Array.isArray(hState.workspaces) ? hState.workspaces : [];
      const activeWS = String(hState.active_workspace || '').toLowerCase();

      state.projects = workspaces
        .filter((w) => w && w.path && !P.bridge.isQuickWorkspace(w.path))
        .map((w) => {
          const prev = prevByPath.get(String(w.path).toLowerCase());
          const isActiveWS = String(w.path).toLowerCase() === activeWS;
          const files = isActiveWS && Array.isArray(harness.workspace_files)
            ? P.bridge.workspaceFilesToTree(harness.workspace_files)
            : (prev?.files || []);
          return {
            id: prev?.id || `p_${uid()}`,
            name: w.name || w.path.split(/[\\/]/).pop() || 'Projekt',
            path: w.path,
            open: prev ? !!prev.open : isActiveWS,
            files,
          };
        });

      const projByPath = new Map(state.projects.map((p) => [String(p.path).toLowerCase(), p]));
      const rawConvs = Array.isArray(hState.conversations) ? hState.conversations : [];
      state.convs = rawConvs
        .map((c) => P.bridge.daemonConvToUI(c, projByPath))
        .sort((a, b) => b.updated - a.updated);

      if (state.activeId && !state.convs.some((c) => c.id === state.activeId)) {
        state.activeId = state.convs.length ? state.convs[0].id : null;
      } else if (!state.activeId && state.convs.length && !state.draftProjectId) {
        state.activeId = state.convs[0].id;
      }

      save();
      P.layout.applyTheme();
      P.layout.applyScale();
      P.renderAll();
      P.thread.scrollBottom();

      refreshContext(activeConv());
      const curProj = P.store.currentProject();
      if (curProj && !curProj.files.length) loadProjectFiles(curProj);
    } catch (_) {
      /* keep current UI state if partial failure */
    }
  };

  const runCommand = (c, reply, cmd) => {
    const out = 'Daemon ni povezan, zato ukaz v predogledu ni bil zagnan.';
    reply.parts.push({ t: 'steps', items: [{ k: 'run', t: cmd, r: 'predogled', lines: [out] }] });
    reply.parts.push({ t: 'p', text: PREVIEW_REPLY });
    c.terminal.push(`$ ${cmd}`, out, '');
  };

  const runOfflineAgent = (c, text) => {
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

  const applyLiveSnapshot = (c, reply, snap, autoApproved, tracker) => {
    const tcs = Array.isArray(snap.toolCalls) ? snap.toolCalls : (Array.isArray(snap.tool_calls) ? snap.tool_calls : []);
    const appr = snap.pending_command_approval;
    const diffs = Array.isArray(snap.diffs) ? snap.diffs : [];

    if (appr) {
      const cmd = String(appr.command || appr.cmd || '');
      const cwd = String(appr.workspace || appr.cwd || '~');
      const allow = getState().settings.allow || [];
      const matched = allow.some((a) => cmd === a || cmd.startsWith(`${a} `));
      if (matched && !autoApproved.has(appr.id || cmd)) {
        autoApproved.add(appr.id || cmd);
        req('POST', '/api/harness/command/approve', { approved: true, switch_to_autonomous: false }).catch(() => {});
      } else if (!matched) {
        reply.approval = { id: appr.id || '', cmd, cwd, state: 'pending' };
      }
    } else if (reply.approval && reply.approval.state === 'pending') {
      reply.approval = null;
    }

    const liveKey = JSON.stringify([snap.thinking || '', snap.text || '', tcs.length, diffs.length, appr ? (appr.id || appr.command || '') : '']);
    if (tracker && tracker.lastLiveKey === liveKey) return;
    if (tracker) tracker.lastLiveKey = liveKey;

    const parts = [];
    const thinking = String(snap.thinking || '').trim();
    if (thinking) parts.push({ t: 'think', sec: Math.max(1, Math.round(Number(snap.elapsed_s || 1))), text: thinking });
    if (tcs.length) parts.push({ t: 'steps', items: tcs.map(P.bridge.toolCallToStep) });
    if (snap.text) parts.push(...P.bridge.markdownToParts(snap.text));
    reply.parts = parts;

    const diffsKey = diffs.length ? JSON.stringify(diffs.map((d) => [d.path, d.additions, d.deletions])) : '';
    const diffsChanged = !tracker || tracker.lastDiffsKey !== diffsKey;
    if (diffs.length) {
      c.changes = diffs.map(P.bridge.fileDiffToChange);
    }

    if (getState().activeId === c.id) {
      const vt = P.store.dom.viewThread;
      const nearBottom = (vt.scrollHeight - vt.scrollTop - vt.clientHeight) < 120;
      P.thread.updateLive(c);
      if (diffsChanged) {
        if (tracker) tracker.lastDiffsKey = diffsKey;
        P.inspector.renderInspector();
      }
      if (nearBottom) P.thread.scrollBottom();
    }
  };

  const runAgent = async (c, text, rawAttachments = []) => {
    if (!daemonOnline) {
      runOfflineAgent(c, text);
      return;
    }
    const state = getState();
    const s = state.settings;
    const p = project(c.projectId);
    const activeModel = s.providers[s.provider]?.model || '';
    const reply = { role: 'agent', model: activeModel, time: clockNow(), pending: true, parts: [] };
    c.messages.push(reply);
    c.updated = Date.now();
    save();

    let pollerKey = c.id;
    const autoApproved = new Set();
    const tracker = { lastLiveKey: '', lastDiffsKey: '' };
    let polling = false;

    try {
      if (!c.serverId) {
        const created = await req('POST', '/api/harness/conversations', {
          title: c.title || '',
          workspace: p ? p.path : '__quick__',
          mode: p ? '' : 'quick',
        });
        if (created && created.conversation && created.conversation.id) {
          const wasActive = state.activeId === c.id;
          c.serverId = created.conversation.id;
          c.id = created.conversation.id;
          if (wasActive) state.activeId = c.id;
          pollerKey = c.id;
          save();
          P.sidebar.renderSidebar();
        }
      }

      const pollId = setInterval(async () => {
        if (polling) return;
        polling = true;
        try {
          const snap = await req('GET', '/api/harness/live');
          if (snap && snap.running && reply.pending) {
            applyLiveSnapshot(c, reply, snap, autoApproved, tracker);
          }
        } catch (_) { /* ignore transient poll failure */ }
        polling = false;
      }, 60);
      livePollers.set(pollerKey, pollId);

      const { images, attachments } = await P.bridge.encodeAttachments(rawAttachments);
      const res = await req('POST', '/api/harness/chat', {
        conversation_id: c.serverId || '',
        prompt: text,
        workspace: p ? p.path : '__quick__',
        provider: P.bridge.toDaemonProvider(s.provider),
        model: activeModel,
        agent_mode: p ? (s.confirmCommands ? 'Supervised' : 'Autonomous') : 'Chat',
        images,
        attachments,
      });

      stopPoller(pollerKey);
      reply.pending = false;
      reply.approval = null;

      if (res.conversation && res.conversation.id) {
        const newId = res.conversation.id;
        const collision = state.convs.some((x) => x !== c && (x.id === newId || x.serverId === newId));
        if (!collision) {
          const wasActive = state.activeId === c.id;
          c.serverId = newId;
          if (!String(c.id).startsWith('conv_')) {
            c.id = newId;
            if (wasActive) state.activeId = c.id;
          }
          if (res.conversation.title) c.title = res.conversation.title;
          const srvCompact = Number(res.conversation.compacted_up_to || 0);
          if (srvCompact > 0) c.compactAt = Math.min(srvCompact, c.messages.length);
        }
      }

      const turn = res.turn || {};
      const mapped = P.bridge.daemonTurnToMessage({ ...turn, role: 'agent' });
      reply.turnId = mapped.turnId;
      reply.model = mapped.model || turn.model || reply.model;
      reply.time = mapped.time || clockNow();
      reply.undo = mapped.undo;
      reply.tokensIn = mapped.tokensIn || Number(res.stats?.tokens_in || 0);
      reply.tokensOut = mapped.tokensOut || Number(res.stats?.tokens_out || 0);
      reply.elapsedS = mapped.elapsedS || Number(res.stats?.elapsed_s || 0);
      reply.tokensEstimated = mapped.tokensEstimated || !!res.stats?.tokens_estimated;
      reply.parts = mapped.parts.length ? mapped.parts : [{ t: 'p', text: 'Naloga je zaključena.' }];

      if (Array.isArray(turn.diffs) && turn.diffs.length) {
        c.changes = turn.diffs.map(P.bridge.fileDiffToChange);
      }
      const tcs = Array.isArray(turn.toolCalls) ? turn.toolCalls : [];
      const termLines = P.bridge.toolCallsToTerminal(tcs);
      if (termLines.length) c.terminal.push(...termLines);
      if (p && Array.isArray(res.workspace_files)) {
        p.files = P.bridge.workspaceFilesToTree(res.workspace_files);
      }
      finishReply(c);
      refreshContext(c);
    } catch (err) {
      stopPoller(pollerKey);
      reply.pending = false;
      reply.approval = null;
      reply.parts = [{ t: 'p', text: `Napaka pri izvedbi: ${err.message}` }];
      finishReply(c);
    }
  };

  const stopReply = async () => {
    const c = activeConv();
    if (!c) return;
    const reply = c.messages.find((m) => m.pending);
    if (!reply) return;
    clearTimers(c.id);
    if (daemonOnline) {
      req('POST', '/api/harness/abort', {}).catch(() => {});
    }
    reply.pending = false;
    reply.approval = null;
    reply.parts = [{ t: 'stopped' }];
    save();
    P.renderAll();
  };

  const resolveApproval = async (c, msg, kind) => {
    if (!c || !msg || !msg.approval) return;
    const cmd = msg.approval.cmd;
    if (kind === 'always' && !getState().settings.allow.includes(cmd)) {
      getState().settings.allow.push(cmd);
      P.uiHelpers.toast(`Ukaz ${cmd} je dodan med dovoljene.`);
    }
    msg.approval.state = kind === 'deny' ? 'denied' : 'approved';
    if (!daemonOnline) {
      if (kind === 'deny') {
        msg.parts.push({ t: 'steps', items: [{ k: 'run', t: cmd, r: 'zavrnjeno', denied: true }] });
        msg.parts.push({ t: 'p', text: 'Ukaza nisem zagnala. Povej, kako naj nadaljujem.' });
      } else {
        runCommand(c, msg, cmd);
      }
      save();
      P.renderAll();
      return;
    }
    save();
    P.renderAll();
    try {
      await req('POST', '/api/harness/command/approve', { approved: kind !== 'deny', switch_to_autonomous: false });
    } catch (err) {
      P.uiHelpers.toast(`Napaka pri potrditvi: ${err.message}`);
    }
  };

  const testConnection = async (sui, onUpdate) => {
    const s = getDraft();
    const id = s.provider;
    const meta = PROVIDERS[id];
    const p = s.providers[id] || {};
    if (!meta.local && !(p.key || '').trim()) {
      sui.test = { state: 'err', msg: 'Najprej vpiši API ključ.' };
      onUpdate();
      return;
    }
    if (daemonOnline) {
      sui.test = { state: 'testing', msg: `Preverjam ${meta.label} …` };
      onUpdate();
      try {
        const res = await req('POST', '/api/panj/provider-models', {
          provider: id,
          base_url: p.url || '',
          api_key: p.key || '',
        });
        const count = Array.isArray(res.models) ? res.models.length : 0;
        if (getDraft()) {
          if (count) {
            if (Array.isArray(getDraft().providers[id].models)) getDraft().providers[id].models = [...res.models];
            const stProv = getState().settings.providers[id];
            if (stProv) { stProv.models = [...res.models]; save(); }
          }
          sui.test = { state: 'ok', msg: `Strežnik ${meta.label} se odziva (${count} modelov).` };
        }
      } catch (err) {
        if (getDraft()) sui.test = { state: 'err', msg: `Povezava ni uspela: ${err.message}` };
      }
      if (getDraft()) onUpdate();
      return;
    }

    if (!meta.local) {
      sui.test = providerReady(s, id)
        ? { state: 'info', msg: 'Ponudniki v oblaku se preizkusijo prek daemona, ki še ni povezan.' }
        : { state: 'err', msg: 'Najprej vpiši API ključ.' };
      onUpdate();
      return;
    }
    const base = (p.url || '').replace(/\/+$/, '');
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
    const meta = PROVIDERS[id];
    const p = s && s.providers[id];
    const key = p ? (p.key || '').trim() : '';
    if (!meta || (!meta.local && !key)) return;
    sui.fetchingModels = true;
    sui.modelsErr = null;
    onUpdate();
    try {
      let models = [];
      if (daemonOnline) {
        const res = await req('POST', '/api/panj/provider-models', {
          provider: id,
          base_url: p.url || '',
          api_key: key,
        });
        models = Array.isArray(res.models) ? res.models : [];
      } else {
        const ctrl = new AbortController();
        const to = setTimeout(() => ctrl.abort(), 5000);
        if (id === 'llamacpp' || id === 'lmstudio') {
          const base = (p.url || (id === 'llamacpp' ? 'http://127.0.0.1:8080' : 'http://127.0.0.1:1234')).replace(/\/+$/, '');
          const u = base.endsWith('/v1') ? `${base}/models` : `${base}/v1/models`;
          const r = await fetch(u, { signal: ctrl.signal });
          if (!r.ok) throw new Error();
          const d = await r.json();
          models = (d.data || []).map((m) => m.id).filter(Boolean).sort();
        } else if (id === 'ollama') {
          const base = (p.url || 'http://127.0.0.1:11434').replace(/\/+$/, '');
          const r = await fetch(`${base}/api/tags`, { signal: ctrl.signal });
          if (!r.ok) throw new Error();
          const d = await r.json();
          models = (d.models || []).map((m) => m.name).filter(Boolean).sort();
        } else if (id === 'openai') {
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
      }
      const cur = getDraft();
      if (cur && cur.providers[id]) {
        cur.providers[id].models = [...models];
        const stProv = getState().settings.providers[id];
        if (stProv) { stProv.models = [...models]; save(); }
        if (!cur.providers[id].model && models.length) cur.providers[id].model = models[0];
        if (!models.length) sui.modelsErr = meta.local ? 'Strežnik ni vrnil nobenega modela.' : 'API ni vrnil nobenega modela.';
      }
    } catch (err) {
      sui.modelsErr = err?.message || (meta.local ? `Strežnik ${meta.label} se ne odziva.` : 'Modelov ni bilo mogoče naložiti (preveri API ključ).');
    } finally {
      sui.fetchingModels = false;
      onUpdate();
    }
  };

  const syncMode = async (confirmCommands) => {
    if (!daemonOnline) return;
    await req('POST', '/api/harness/mode', { agent_mode: confirmCommands ? 'Supervised' : 'Autonomous' }).catch(() => {});
  };

  const syncProvider = async (s) => {
    if (!daemonOnline || !s) return;
    const prov = P.bridge.toDaemonProvider(s.provider);
    const model = s.providers[s.provider]?.model || '';
    await req('PUT', '/api/config', { provider: prov, model }).catch(() => {});
    refreshContext(activeConv());
  };

  const syncCompaction = async (enabled) => {
    if (!daemonOnline) return;
    await req('PUT', '/api/config', { enable_compaction: !!enabled }).catch(() => {});
  };

  const saveSettings = async (next, prev) => {
    if (!daemonOnline) return;
    await req('PUT', '/api/config', P.bridge.uiSettingsToDaemon(next));

    const prevMcp = new Map((prev?.mcp || []).map((m) => [m.name, m]));
    const nextMcpNames = new Set((next.mcp || []).map((m) => m.name));
    for (const [name] of prevMcp) {
      if (name && !nextMcpNames.has(name)) {
        await req('DELETE', `/api/harness/mcp/${encodeURIComponent(name)}`).catch(() => {});
      }
    }
    for (const m of (next.mcp || [])) {
      const env = {};
      String(m.env || '').split(/\r?\n/).forEach((line) => {
        const idx = line.indexOf('=');
        if (idx > 0) env[line.slice(0, idx).trim()] = line.slice(idx + 1).trim();
      });
      await req('POST', '/api/harness/mcp', {
        name: m.name,
        command: m.cmd,
        args: String(m.args || '').trim() ? String(m.args).trim().split(/\s+/) : [],
        env,
        enabled: !!m.enabled,
      }).catch(() => {});
    }

    const prevSkillNames = new Set((prev?.skills || []).map((s) => s.name));
    const nextSkillNames = new Set((next.skills || []).map((s) => s.name));
    for (const name of prevSkillNames) {
      if (name && !nextSkillNames.has(name)) {
        await req('DELETE', `/api/harness/skills/${encodeURIComponent(name)}`).catch(() => {});
      }
    }
    for (const sk of (next.skills || [])) {
      await req('POST', '/api/harness/skills', {
        name: sk.name,
        description: sk.desc || '',
        instructions: sk.body || '',
        scope: sk.scope || 'global',
      }).catch(() => {});
    }
    refreshContext(activeConv());
  };

  const browseFolder = async () => {
    if (!daemonOnline) return null;
    try {
      const res = await req('POST', '/api/harness/workspaces/browse', {});
      return res.status === 'ok' && res.path ? res.path : null;
    } catch (_) {
      return null;
    }
  };

  const addProject = async (path, name) => {
    if (!daemonOnline) return null;
    return req('POST', '/api/harness/workspaces', { path, name });
  };

  const renameProject = async (p, name) => {
    if (!daemonOnline || !p?.path) return;
    await req('POST', '/api/harness/workspaces/rename', { path: p.path, name }).catch(() => {});
  };

  const removeProject = async (p) => {
    if (!daemonOnline || !p?.path) return;
    await req('POST', '/api/harness/workspaces/remove', { path: p.path }).catch(() => {});
  };

  const renameConv = async (c, title) => {
    if (!daemonOnline || !c?.serverId) return;
    await req('PATCH', `/api/harness/conversations/${encodeURIComponent(c.serverId)}`, { title }).catch(() => {});
  };

  const deleteConv = async (c) => {
    if (!daemonOnline || !c?.serverId) return;
    await req('DELETE', `/api/harness/conversations/${encodeURIComponent(c.serverId)}`).catch(() => {});
  };

  const compactConv = async (c) => {
    if (!daemonOnline || !c?.serverId) return null;
    return req('POST', '/api/harness/compact', { conv_id: c.serverId });
  };

  const undoTurn = async (c) => {
    if (!daemonOnline || !c?.serverId) return null;
    return req('POST', '/api/harness/undo', { conv_id: c.serverId });
  };

  const fetchUsage = async () => {
    if (!daemonOnline) return null;
    const c = activeConv();
    const q = c && c.serverId ? `?conv_id=${encodeURIComponent(c.serverId)}` : '';
    return req('GET', `/api/harness/usage${q}`);
  };

  const clearUsage = async () => {
    if (!daemonOnline) return null;
    return req('DELETE', '/api/harness/usage');
  };

  const checkUpdates = async () => {
    if (!daemonOnline) return null;
    return req('POST', '/api/harness/updates/check', {});
  };

  P.api = {
    isOnline, bootstrap, runAgent, stopReply, runCommand, resolveApproval,
    playDone, clearTimers, testConnection, fetchModels,
    saveSettings, syncMode, syncProvider, syncCompaction,
    browseFolder, addProject, renameProject, removeProject, loadProjectFiles, readProjectFile,
    renameConv, deleteConv, compactConv, undoTurn, refreshContext, fetchUsage, clearUsage, checkUpdates,
  };
})();
