// Panj · provider probing, settings sync, usage metrics & updates.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const { PROVIDERS, providerReady } = P.providers;
  const { getState, getDraft, setDraft, activeConv, save } = P.store;
  const { req, isOnline, refreshContext } = P.api;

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
    if (isOnline()) {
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

  const checkLlamaHealth = async (sui, onUpdate) => {
    const s = getDraft();
    if (!s) return;
    const p = (s.providers && s.providers.llamacpp) || {};
    if (!isOnline()) {
      sui.llama = { state: 'err', msg: 'Preverjanje Cvetke teče prek daemona, ki še ni povezan.' };
      onUpdate();
      return;
    }
    sui.llama = { state: 'testing', msg: 'Preverjam llama.cpp in Cvetko …' };
    onUpdate();
    try {
      const report = await req('POST', '/api/panj/llama-health', {
        base_url: p.url || '',
        model: p.model || '',
        mmproj: p.mmproj || '',
        vision: s.vision !== false,
      });
      if (getDraft()) {
        sui.llama = { state: 'done', msg: report.summary || 'Preverjanje je končano.', report };
        onUpdate();
      }
    } catch (err) {
      if (getDraft()) {
        sui.llama = { state: 'err', msg: `Preverjanje ni uspelo: ${err.message}` };
        onUpdate();
      }
    }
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
      if (isOnline()) {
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
    if (!isOnline()) return;
    await req('POST', '/api/harness/mode', { agent_mode: confirmCommands ? 'Supervised' : 'Autonomous' }).catch(() => {});
  };

  const syncProvider = async (s) => {
    if (!isOnline() || !s) return;
    const prov = P.bridge.toDaemonProvider(s.provider);
    const model = s.providers[s.provider]?.model || '';
    await req('PUT', '/api/config', { provider: prov, model }).catch(() => {});
    refreshContext(activeConv());
  };

  const syncCompaction = async (enabled) => {
    if (!isOnline()) return;
    await req('PUT', '/api/config', { enable_compaction: !!enabled }).catch(() => {});
  };

  const saveSettings = async (next, prev) => {
    if (!isOnline()) return;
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

  const fetchUsage = async () => {
    if (!isOnline()) return null;
    const c = activeConv();
    const q = c && c.serverId ? `?conv_id=${encodeURIComponent(c.serverId)}` : '';
    return req('GET', `/api/harness/usage${q}`);
  };

  const clearUsage = async () => {
    if (!isOnline()) return null;
    return req('DELETE', '/api/harness/usage');
  };

  const getUpdateStatus = async () => {
    if (!isOnline()) return null;
    return req('GET', '/api/harness/updates');
  };

  const checkUpdates = async () => {
    if (!isOnline()) return null;
    return req('POST', '/api/harness/updates/check', {});
  };

  const applyModelPreset = async (sui, onUpdate, id) => {
    const s = getDraft();
    if (!s || !id) return;
    if (!isOnline()) {
      sui.preset = { state: 'err', msg: 'Profil se uveljavi prek daemona, ki še ni povezan.' };
      onUpdate();
      return;
    }
    sui.preset = { state: 'testing', msg: 'Uveljavljam profil Cvetka-R1-27B …' };
    onUpdate();
    try {
      const res = await req('POST', '/api/panj/model-presets/apply', { id });
      const preset = (res && res.preset) || {};
      const cur = getDraft();
      if (cur) {
        const merged = P.bridge.daemonSettingsToUI((res && res.settings) || {}, cur);
        const lp = merged.providers && merged.providers.llamacpp;
        if (lp) {
          if (preset.model) lp.model = preset.model;
          if (preset.mmproj) lp.mmproj = preset.mmproj;
          if (preset.provider === 'llamacpp' && !String(lp.url || '').trim()) lp.url = 'http://127.0.0.1:8080';
        }
        setDraft(merged);
        const ctx = preset.context_window ? `${Math.round(preset.context_window / 1000)}k kontekst` : 'kontekst';
        const vision = preset.vision ? 'slikovni vhod vklopljen' : 'slikovni vhod izklopljen';
        sui.preset = { state: 'done', msg: `Profil ${preset.name || id} je uveljavljen: ${ctx}, ${vision}, miselni bloki ločeni od odgovora.` };
        sui.llama = null;
      }
      onUpdate();
      refreshContext(activeConv());
    } catch (err) {
      if (getDraft()) {
        sui.preset = { state: 'err', msg: `Profila ni bilo mogoče uveljaviti: ${err.message}` };
        onUpdate();
      }
    }
  };

  Object.assign(P.api, {
    testConnection, checkLlamaHealth, fetchModels, saveSettings, applyModelPreset, syncMode, syncProvider, syncCompaction,
    fetchUsage, clearUsage, getUpdateStatus, checkUpdates,
  });
})();
