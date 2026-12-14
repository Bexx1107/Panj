// Panj · pure conversion helpers between panjd JSON payloads and UI state.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const DATA = P.data;
  const { clone, clockNow, fmtSize } = P.u;

  const IMG_RE = /\.(png|jpe?g|gif|webp|bmp)$/i;
  const QUICK_RE = /(?:^|[\\/])\.panj[\\/]workspaces[\\/]quick/i;

  const toDaemonProvider = (id) => (id === 'gemini' ? 'google' : id);
  const fromDaemonProvider = (id) => (id === 'google' ? 'gemini' : id);
  const isQuickWorkspace = (p) => QUICK_RE.test(String(p || ''));

  const normPath = (p) => String(p || '').replace(/\\/g, '/').replace(/^\.\//, '');

  // Convert assistant markdown text into Panj thread parts (p, code, table, list, quote).
  const markdownToParts = (raw) => {
    const text = String(raw || '').replace(/\r\n/g, '\n').trim();
    if (!text) return [];
    const parts = [];
    const pushProse = (seg) => {
      const blocks = seg.trim().split(/\n{2,}/);
      for (const blk of blocks) {
        const lines = blk.split('\n');
        if (!lines.length) continue;
        // GFM table (header | separator | rows)
        if (lines.length >= 2 && lines[0].includes('|') && /^\s*\|?\s*:?-{2,}/.test(lines[1])) {
          const splitRow = (ln) => ln.replace(/^\|/, '').replace(/\|$/, '').split('|').map((c) => c.trim());
          const head = splitRow(lines[0]);
          const rows = lines.slice(2).filter((l) => l.includes('|')).map(splitRow);
          parts.push({ t: 'table', head, rows });
          continue;
        }
        // Bullet / numbered list
        if (lines.every((l) => /^\s*(?:[-*•]|\d+\.)\s+/.test(l))) {
          parts.push({ t: 'list', items: lines.map((l) => l.replace(/^\s*(?:[-*•]|\d+\.)\s+/, '').trim()) });
          continue;
        }
        // Blockquote
        if (lines.every((l) => /^\s*>\s?/.test(l))) {
          parts.push({ t: 'quote', text: lines.map((l) => l.replace(/^\s*>\s?/, '')).join(' ') });
          continue;
        }
        const joined = lines.join('\n').trim();
        if (joined) parts.push({ t: 'p', text: joined });
      }
    };

    const fenceRe = /```([a-zA-Z0-9_-]*)\n([\s\S]*?)```/g;
    let last = 0;
    let m;
    while ((m = fenceRe.exec(text)) !== null) {
      if (m.index > last) pushProse(text.slice(last, m.index));
      parts.push({ t: 'code', lang: m[1] || 'text', text: m[2].replace(/\n$/, '') });
      last = fenceRe.lastIndex;
    }
    if (last < text.length) pushProse(text.slice(last));
    return parts;
  };

  const toolCallToStep = (tc) => {
    const name = String(tc?.name || '');
    const args = tc?.arguments || {};
    const res = String(tc?.result || '');
    const lines = res ? res.split(/\r?\n/).slice(0, 40) : [];
    const target = String(args.path || args.file_path || args.target_file || '').trim();
    const denied = tc?.status === 'error';

    if (name === 'read_file' || name === 'view_image') {
      return { k: 'read', t: target || name, r: lines.length ? `${lines.length} vrstic` : '', lines, denied };
    }
    if (name === 'write_file' || name === 'edit_file' || name === 'ast_edit_symbol' || name === 'ast_rename_symbol') {
      const add = lines.filter((l) => l.startsWith('+') && !l.startsWith('+++')).length;
      const del = lines.filter((l) => l.startsWith('-') && !l.startsWith('---')).length;
      return { k: 'edit', t: target || name, add, del, lines, denied };
    }
    if (name === 'grep_search' || name === 'find_by_name' || name === 'web_search' || name === 'read_url') {
      const q = String(args.pattern || args.query || args.url || '').trim();
      return { k: 'search', t: q || name, r: lines.length ? `${lines.length} vrstic` : '', lines, denied };
    }
    if (name === 'list_dir') {
      return { k: 'list', t: target || '.', r: lines.length ? `${lines.length} vnosov` : '', lines, denied };
    }
    const cmd = String(args.command || tc?.name || '');
    return {
      k: 'run',
      t: cmd,
      r: tc?.status === 'running' ? 'teče …' : (denied ? 'napaka' : 'končano'),
      lines,
      denied,
    };
  };

  const fileDiffToChange = (d) => ({
    path: normPath(d?.path || ''),
    add: Number(d?.additions || 0),
    del: Number(d?.deletions || 0),
    state: 'pending',
    lines: String(d?.diff || '').split(/\r?\n/),
  });

  const toolCallsToTerminal = (tcs) => {
    const out = [];
    (tcs || []).forEach((tc) => {
      if (tc?.name !== 'run_command') return;
      const cmd = String(tc?.arguments?.command || '').trim();
      if (cmd) out.push(`$ ${cmd}`);
      const res = String(tc?.result || '').trim();
      if (res) out.push(...res.split(/\r?\n/).slice(0, 60));
      out.push('');
    });
    return out;
  };

  // Convert daemon flat workspace_files array into [depth, type, name] sorted tree.
  const workspaceFilesToTree = (files) => {
    const root = {};
    (files || []).slice(0, 400).forEach((f) => {
      const rel = normPath(typeof f === 'string' ? f : f?.path);
      if (!rel) return;
      const parts = rel.split('/').filter(Boolean);
      let node = root;
      parts.forEach((part, idx) => {
        const isLast = idx === parts.length - 1;
        const isDir = isLast && (f?.isDir || f?.is_dir);
        if (isLast && !isDir) {
          node[part] = IMG_RE.test(part) ? 'i' : 'f';
        } else {
          node[part] = typeof node[part] === 'object' && node[part] !== null ? node[part] : {};
          node = node[part];
        }
      });
    });
    const out = [];
    const walk = (node, depth) => {
      const keys = Object.keys(node).sort((a, b) => {
        const da = typeof node[a] === 'object';
        const db = typeof node[b] === 'object';
        return da === db ? a.localeCompare(b, 'sl') : (da ? -1 : 1);
      });
      for (const k of keys) {
        if (out.length >= 300) break;
        if (typeof node[k] === 'object') {
          out.push([depth, 'd', k]);
          walk(node[k], depth + 1);
        } else {
          out.push([depth, node[k], k]);
        }
      }
    };
    walk(root, 0);
    return out;
  };

  const daemonTurnToMessage = (turn) => {
    if (!turn) return null;
    if (turn.role === 'user') {
      return { role: 'user', text: String(turn.text || turn.content || '') };
    }
    const parts = [];
    const thinking = String(turn.thinking || '').trim();
    if (thinking) {
      parts.push({ t: 'think', sec: Math.max(1, Math.round(Number(turn.elapsed_s || 1))), text: thinking });
    }
    const tcs = Array.isArray(turn.toolCalls) ? turn.toolCalls : (Array.isArray(turn.tool_calls) ? turn.tool_calls : []);
    if (tcs.length) {
      parts.push({ t: 'steps', items: tcs.map(toolCallToStep) });
    }
    const mdParts = markdownToParts(turn.text || turn.content || '');
    parts.push(...mdParts);
    const diffs = Array.isArray(turn.diffs) ? turn.diffs : [];
    return {
      role: 'agent',
      turnId: turn.id || '',
      time: turn.timestamp || clockNow(),
      undo: diffs.length > 0 || (Array.isArray(turn.snapshots) && turn.snapshots.length > 0),
      parts,
    };
  };

  const daemonConvToUI = (conv, projByPath) => {
    const ws = String(conv?.workspace || '').trim();
    const proj = ws && !isQuickWorkspace(ws) ? projByPath.get(ws.toLowerCase()) || null : null;
    const rawTurns = Array.isArray(conv?.turns) ? conv.turns : [];
    const messages = rawTurns.map(daemonTurnToMessage).filter(Boolean);
    if (!messages.length && Array.isArray(conv?.messages)) {
      conv.messages.forEach((m) => {
        const txt = String(m?.content || m?.text || '').trim();
        if (!txt) return;
        if (m.role === 'user') messages.push({ role: 'user', text: txt });
        else messages.push({ role: 'agent', time: '', parts: markdownToParts(txt) });
      });
    }
    let changes = [];
    let terminal = [];
    rawTurns.forEach((t) => {
      if (t.role === 'user') return;
      if (Array.isArray(t.diffs) && t.diffs.length) {
        changes = t.diffs.map(fileDiffToChange);
      }
      const tcs = Array.isArray(t.toolCalls) ? t.toolCalls : (Array.isArray(t.tool_calls) ? t.tool_calls : []);
      const termLines = toolCallsToTerminal(tcs);
      if (termLines.length) terminal.push(...termLines);
    });
    const updSec = Number(conv?.updated_at || conv?.created_at || 0);
    return {
      id: conv.id,
      serverId: conv.id,
      projectId: proj ? proj.id : null,
      workspace: ws,
      title: String(conv.title || 'Nov pogovor'),
      updated: updSec ? updSec * 1000 : Date.now(),
      messages,
      changes,
      terminal,
    };
  };

  const daemonSettingsToUI = (raw, cur) => {
    const s = clone(cur || DATA.defaultSettings());
    const d = raw || {};
    const prov = fromDaemonProvider(String(d.provider || s.provider || 'llamacpp').toLowerCase());
    if (s.providers[prov]) s.provider = prov;
    if (d.llamacpp_base_url) s.providers.llamacpp.url = d.llamacpp_base_url;
    if (d.ollama_base_url) s.providers.ollama.url = d.ollama_base_url;
    if (d.lmstudio_base_url) s.providers.lmstudio.url = d.lmstudio_base_url;
    if (d.openai_base_url) s.providers.openai.url = d.openai_base_url;
    if (d.model && s.providers[s.provider]) s.providers[s.provider].model = d.model;
    if (typeof d.openai_api_key === 'string') s.providers.openai.key = d.openai_api_key;
    if (typeof d.anthropic_api_key === 'string') s.providers.anthropic.key = d.anthropic_api_key;
    if (typeof d.google_api_key === 'string') s.providers.gemini.key = d.google_api_key;
    if (typeof d.confirm_commands === 'boolean') s.confirmCommands = d.confirm_commands;
    if (typeof d.strict_workspace_sandbox === 'boolean') s.sandbox = d.strict_workspace_sandbox;
    if (typeof d.enable_compaction === 'boolean') s.compaction = d.enable_compaction;
    if (typeof d.enable_completion_sound === 'boolean') s.sound = d.enable_completion_sound;
    if (typeof d.max_iterations === 'number' && d.max_iterations > 0) s.maxIterations = d.max_iterations;
    if (typeof d.command_timeout === 'number' && d.command_timeout > 0) s.cmdTimeout = d.command_timeout;
    if (typeof d.auto_update_enabled === 'boolean') s.autoUpdate = d.auto_update_enabled;
    return s;
  };

  const uiSettingsToDaemon = (s) => {
    const prov = toDaemonProvider(s.provider);
    const activeProv = s.providers[s.provider] || {};
    return {
      provider: prov,
      model: activeProv.model || '',
      llamacpp_base_url: s.providers.llamacpp.url || 'http://127.0.0.1:8080',
      ollama_base_url: s.providers.ollama.url || 'http://127.0.0.1:11434',
      lmstudio_base_url: s.providers.lmstudio.url || 'http://127.0.0.1:1234',
      openai_base_url: s.providers.openai.url || 'https://api.openai.com/v1',
      openai_api_key: s.providers.openai.key || '',
      anthropic_api_key: s.providers.anthropic.key || '',
      google_api_key: s.providers.gemini.key || '',
      confirm_commands: !!s.confirmCommands,
      strict_workspace_sandbox: !!s.sandbox,
      enable_compaction: !!s.compaction,
      enable_completion_sound: !!s.sound,
      max_iterations: Number(s.maxIterations) || 40,
      command_timeout: Number(s.cmdTimeout) || 120,
      auto_update_enabled: !!s.autoUpdate,
      agent_mode: s.confirmCommands ? 'Supervised' : 'Autonomous',
    };
  };

  const daemonMCPToUI = (servers) => (servers || []).map((m, i) => ({
    id: `m_${i}_${m.name}`,
    name: m.name || '',
    cmd: m.command || '',
    args: Array.isArray(m.args) ? m.args.join(' ') : '',
    env: Object.entries(m.env || {}).map(([k, v]) => `${k}=${v}`).join('\n'),
    enabled: m.enabled !== false,
  }));

  const daemonSkillsToUI = (list) => (list || []).map((sk, i) => ({
    id: `s_${i}_${sk.name}`,
    name: sk.name || '',
    desc: sk.description || '',
    body: sk.instructions || '',
    scope: sk.scope || 'global',
    enabled: true,
  }));

  const readFilePayload = (item) => new Promise((resolve) => {
    const f = item?.file;
    if (!f) { resolve(null); return; }
    const reader = new FileReader();
    reader.onerror = () => resolve(null);
    reader.onload = () => {
      const dataUrl = String(reader.result || '');
      if (item.image) {
        resolve({ kind: 'image', name: item.name, mime_type: f.type || 'image/png', data_url: dataUrl });
      } else {
        resolve({ kind: 'file', name: item.name, size: fmtSize(f.size), data_base64: dataUrl });
      }
    };
    reader.readAsDataURL(f);
  });

  const encodeAttachments = async (items) => {
    const res = await Promise.all((items || []).map(readFilePayload));
    const images = [];
    const attachments = [];
    res.forEach((it) => {
      if (!it) return;
      if (it.kind === 'image') images.push({ name: it.name, mime_type: it.mime_type, data_url: it.data_url });
      else attachments.push({ name: it.name, data_base64: it.data_base64 });
    });
    return { images, attachments };
  };

  P.bridge = {
    toDaemonProvider, fromDaemonProvider, isQuickWorkspace, normPath,
    markdownToParts, toolCallToStep, fileDiffToChange, toolCallsToTerminal,
    workspaceFilesToTree, daemonTurnToMessage, daemonConvToUI,
    daemonSettingsToUI, uiSettingsToDaemon, daemonMCPToUI, daemonSkillsToUI,
    encodeAttachments,
  };
})();
