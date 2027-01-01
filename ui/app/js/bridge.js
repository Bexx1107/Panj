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

  // Convert assistant markdown text into structured Panj thread parts.
  const markdownToParts = (raw) => {
    const text = String(raw || '').replace(/\r\n/g, '\n').trim();
    if (!text) return [];
    const parts = [];
    const lines = text.split('\n');
    let i = 0;

    while (i < lines.length) {
      const line = lines[i];
      const trimmed = line.trim();
      if (!trimmed) { i += 1; continue; }

      // Fenced code block
      const fence = /^```([a-zA-Z0-9_-]*)\s*$/.exec(trimmed);
      if (fence) {
        const lang = fence[1] || 'text';
        const codeLines = [];
        i += 1;
        while (i < lines.length && !/^```\s*$/.test(lines[i].trim())) {
          codeLines.push(lines[i]);
          i += 1;
        }
        if (i < lines.length) i += 1;
        parts.push({ t: 'code', lang, text: codeLines.join('\n') });
        continue;
      }

      // Heading (# .. ####)
      const heading = /^(#{1,4})\s+(.+?)\s*#*$/.exec(trimmed);
      if (heading) {
        parts.push({ t: 'h', level: heading[1].length, text: heading[2] });
        i += 1;
        continue;
      }

      // Horizontal rule
      if (/^(?:---+|\*\*\*+|___+)$/.test(trimmed)) {
        parts.push({ t: 'hr' });
        i += 1;
        continue;
      }

      // GFM Table
      if (line.includes('|') && i + 1 < lines.length && /^\s*\|?\s*:?-{2,}/.test(lines[i + 1])) {
        const splitRow = (ln) => ln.trim().replace(/^\|/, '').replace(/\|$/, '').split('|').map((c) => c.trim());
        const head = splitRow(line);
        const rows = [];
        i += 2;
        while (i < lines.length && lines[i].includes('|') && lines[i].trim()) {
          rows.push(splitRow(lines[i]));
          i += 1;
        }
        parts.push({ t: 'table', head, rows });
        continue;
      }

      // Unordered list
      if (/^\s*[-*•]\s+/.test(line)) {
        const items = [];
        while (i < lines.length && /^\s*[-*•]\s+/.test(lines[i])) {
          items.push(lines[i].replace(/^\s*[-*•]\s+/, '').trim());
          i += 1;
        }
        parts.push({ t: 'list', ordered: false, items });
        continue;
      }

      // Ordered list
      if (/^\s*\d+\.\s+/.test(line)) {
        const items = [];
        while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
          items.push(lines[i].replace(/^\s*\d+\.\s+/, '').trim());
          i += 1;
        }
        parts.push({ t: 'list', ordered: true, items });
        continue;
      }

      // Blockquote
      if (/^\s*>\s?/.test(line)) {
        const qLines = [];
        while (i < lines.length && /^\s*>\s?/.test(lines[i])) {
          qLines.push(lines[i].replace(/^\s*>\s?/, ''));
          i += 1;
        }
        parts.push({ t: 'quote', text: qLines.join('\n').trim() });
        continue;
      }

      // Paragraph (stops cleanly before blank line or next block syntax)
      const pLines = [];
      while (i < lines.length) {
        const cur = lines[i];
        const t = cur.trim();
        if (!t) break;
        if (pLines.length && (
          /^```/.test(t) ||
          /^(#{1,4})\s+/.test(t) ||
          /^(?:---+|\*\*\*+|___+)$/.test(t) ||
          /^\s*[-*•]\s+/.test(cur) ||
          /^\s*\d+\.\s+/.test(cur) ||
          /^\s*>\s?/.test(cur) ||
          (cur.includes('|') && i + 1 < lines.length && /^\s*\|?\s*:?-{2,}/.test(lines[i + 1]))
        )) break;
        pLines.push(cur);
        i += 1;
      }
      if (pLines.length) parts.push({ t: 'p', text: pLines.join('\n').trim() });
    }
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
      let add = lines.filter((l) => l.startsWith('+') && !l.startsWith('+++')).length;
      const del = lines.filter((l) => l.startsWith('-') && !l.startsWith('---')).length;
      if (add === 0 && del === 0) {
        const m = String(tc?.result || '').match(/Successfully wrote\s+(\d+)\s+line/i);
        if (m) add = Number(m[1]);
      }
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

  // Fallback splitter for historical turns saved before ThinkStreamParser handled plain "thought\n".
  const splitPlainThought = (rawText) => {
    const s = String(rawText || '').replace(/\r\n/g, '\n');
    const m = /^\s*thought(?:\n| )([\s\S]*)$/.exec(s);
    if (!m) return { thinking: '', text: s };
    const paras = m[1].split(/\n{2,}/);
    const isThought = (p, idx) => {
      const tr = p.trim();
      if (!tr || /^[#`>-]|^\*\s|^---/.test(tr)) return false;
      if (idx === 0) return true;
      return /^(the user|user |i should|i need|i will|i can|i'll|i'm |let me|let's|no tools|first,|second,|wait,|okay,|now i|looking at|since the user|this is a|according to|we need|we should)/i.test(tr) ||
        /(in slovenian|without tools|friendly response)/i.test(tr);
    };
    let split = 0;
    while (split < paras.length && isThought(paras[split], split)) split += 1;
    if (split >= paras.length && paras.length > 1) split = paras.length - 1;
    return {
      thinking: paras.slice(0, split).join('\n\n').trim(),
      text: paras.slice(split).join('\n\n').trim(),
    };
  };

  const daemonTurnToMessage = (turn) => {
    if (!turn) return null;
    if (turn.role === 'user') {
      const attach = [];
      (Array.isArray(turn.images) ? turn.images : []).forEach((img) => {
        if (!img) return;
        const rawUrl = String(img.data_url || '');
        const validUrl = /^data:image\/[^;]+;base64,[A-Za-z0-9+/=]{16,}/.test(rawUrl) ? rawUrl : null;
        attach.push({
          name: String(img.name || 'slika.png'),
          size: img.size ? fmtSize(Number(img.size)) : '',
          image: true,
          url: validUrl,
        });
      });
      (Array.isArray(turn.attachments) ? turn.attachments : []).forEach((att) => {
        if (!att) return;
        attach.push({
          name: String(att.name || 'datoteka'),
          size: att.size ? fmtSize(Number(att.size)) : '',
          image: false,
          url: null,
        });
      });
      return { role: 'user', text: String(turn.text || turn.content || ''), attach };
    }
    const parts = [];
    let thinking = String(turn.thinking || '').trim();
    let bodyText = String(turn.text || turn.content || '');
    if (!thinking && /^\s*thought(?:\n| )/.test(bodyText)) {
      const split = splitPlainThought(bodyText);
      thinking = split.thinking;
      bodyText = split.text;
    }
    if (thinking) {
      parts.push({ t: 'think', sec: Math.max(1, Math.round(Number(turn.elapsed_s || 1))), text: thinking });
    }
    const tcs = Array.isArray(turn.toolCalls) ? turn.toolCalls : (Array.isArray(turn.tool_calls) ? turn.tool_calls : []);
    if (tcs.length) {
      parts.push({ t: 'steps', items: tcs.map(toolCallToStep) });
      tcs.forEach((tc) => {
        if (tc?.name !== 'render_ui_widget' || tc?.status === 'error') return;
        const args = tc?.arguments || {};
        const html = String(args.html || args.content || args.markup || '').trim();
        if (!html) return;
        parts.push({ t: 'widget', title: String(args.title || args.name || 'Interaktivni gradnik').trim(), html });
      });
    }
    parts.push(...markdownToParts(bodyText));
    const diffs = Array.isArray(turn.diffs) ? turn.diffs : [];
    return {
      role: 'agent',
      turnId: turn.id || '',
      model: String(turn.model || ''),
      time: turn.timestamp || clockNow(),
      undo: diffs.length > 0 || (Array.isArray(turn.snapshots) && turn.snapshots.length > 0),
      tokensIn: Number(turn.tokens_in || 0),
      tokensOut: Number(turn.tokens_out || 0),
      elapsedS: Number(turn.elapsed_s || 0),
      tokensEstimated: !!turn.tokens_estimated,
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
    const compactedUpTo = Number(conv?.compacted_up_to || 0);
    return {
      id: conv.id,
      serverId: conv.id,
      projectId: proj ? proj.id : null,
      workspace: ws,
      title: String(conv.title || 'Nov pogovor'),
      updated: updSec ? updSec * 1000 : Date.now(),
      compactAt: compactedUpTo > 0 ? Math.min(compactedUpTo, messages.length) : 0,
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
    if (typeof d.ollama_api_key === 'string') s.providers.ollama.key = d.ollama_api_key;
    if (typeof d.confirm_commands === 'boolean') s.confirmCommands = d.confirm_commands;
    if (typeof d.strict_workspace_sandbox === 'boolean') s.sandbox = d.strict_workspace_sandbox;
    if (typeof d.enable_compaction === 'boolean') s.compaction = d.enable_compaction;
    if (typeof d.enable_completion_sound === 'boolean') s.sound = d.enable_completion_sound;
    if (typeof d.max_iterations === 'number' && d.max_iterations > 0) s.maxIterations = d.max_iterations;
    if (typeof d.command_timeout === 'number' && d.command_timeout > 0) s.cmdTimeout = d.command_timeout;
    if (typeof d.auto_update_enabled === 'boolean') s.autoUpdate = d.auto_update_enabled;
    if (typeof d.vision_enabled === 'boolean') s.vision = d.vision_enabled;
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
      ollama_api_key: s.providers.ollama.key || '',
      lmstudio_base_url: s.providers.lmstudio.url || 'http://127.0.0.1:1234',
      openai_base_url: s.providers.openai.url || 'https://api.openai.com/v1',
      openai_api_key: s.providers.openai.key || '',
      anthropic_api_key: s.providers.anthropic.key || '',
      google_api_key: s.providers.gemini.key || '',
      confirm_commands: !!s.confirmCommands,
      strict_workspace_sandbox: !!s.sandbox,
      enable_compaction: !!s.compaction,
      enable_completion_sound: !!s.sound,
      vision_enabled: s.vision !== false,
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

  const SUPPORTED_IMAGE_MIMES = new Set(['image/jpeg', 'image/png', 'image/gif']);

  const transcodeImageToJpeg = (dataUrl, maxDim = 1600) => new Promise((resolve) => {
    const img = new Image();
    img.onload = () => {
      try {
        let w = img.naturalWidth || img.width;
        let h = img.naturalHeight || img.height;
        if (!w || !h) { resolve(null); return; }
        if (Math.max(w, h) > maxDim) {
          const k = maxDim / Math.max(w, h);
          w = Math.max(1, Math.round(w * k));
          h = Math.max(1, Math.round(h * k));
        }
        const canvas = document.createElement('canvas');
        canvas.width = w;
        canvas.height = h;
        const ctx = canvas.getContext('2d');
        ctx.drawImage(img, 0, 0, w, h);
        resolve(canvas.toDataURL('image/jpeg', 0.92));
      } catch (_) {
        resolve(null);
      }
    };
    img.onerror = () => resolve(null);
    img.src = dataUrl;
  });

  const readFilePayload = (item) => new Promise((resolve) => {
    const f = item?.file;
    if (!f) { resolve(null); return; }
    const reader = new FileReader();
    reader.onerror = () => resolve(null);
    reader.onload = async () => {
      const dataUrl = String(reader.result || '');
      if (item.image) {
        let mime = String(f.type || '').toLowerCase();
        let finalUrl = dataUrl;
        if (!SUPPORTED_IMAGE_MIMES.has(mime)) {
          const jpgUrl = await transcodeImageToJpeg(dataUrl);
          if (jpgUrl) {
            finalUrl = jpgUrl;
            mime = 'image/jpeg';
          } else if (!mime) {
            mime = 'image/png';
          }
        }
        resolve({ kind: 'image', name: item.name, mime_type: mime, data_url: finalUrl });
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
      if (it.kind === 'image') images.push({ name: it.name, mime_type: it.mime_type, data: it.data_url, data_url: it.data_url });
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
