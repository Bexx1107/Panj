// Panj · shared DOM, formatting, and object utilities.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});

  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));
  const uid = () => Math.random().toString(36).slice(2, 10);
  const clone = (o) => JSON.parse(JSON.stringify(o));

  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));

  const md = (s) => {
    const codeTokens = [];
    let out = esc(s).replace(/`([^`\n]+)`/g, (_, code) => {
      const idx = codeTokens.push(`<code class="inline">${code}</code>`) - 1;
      return `\x00C${idx}\x00`;
    });
    out = out
      .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>')
      .replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>')
      .replace(/(^|[\s(])\*([^\s*][^*\n]*?)\*(?=[\s).,!?:;]|$)/g, '$1<em>$2</em>')
      .replace(/\n/g, '<br />');
    return out.replace(/\x00C(\d+)\x00/g, (_, i) => codeTokens[+i] || '');
  };

  const clockNow = () => new Date().toLocaleTimeString('sl-SI', { hour: '2-digit', minute: '2-digit' });
  const fmtK = (n) => {
    const num = Number(n) || 0;
    if (num >= 1000000) {
      const v = num / 1000000;
      return `${v.toFixed(1).replace(/\.0$/, '').replace('.', ',')}M`;
    }
    if (num >= 1000) {
      const v = num / 1000;
      return `${(v >= 100 ? String(Math.round(v)) : v.toFixed(1).replace(/\.0$/, '').replace('.', ','))}k`;
    }
    return String(Math.round(num));
  };

  // Slovenian plural: 1 / 2 / 3–4 / 5+
  const plural = (n, one, two, few, many) => {
    const m = n % 100;
    if (m === 1) return one;
    if (m === 2) return two;
    if (m === 3 || m === 4) return few;
    return many;
  };

  const ago = (ts) => {
    const min = Math.floor((Date.now() - ts) / 60000);
    if (min < 1) return 'zdaj';
    if (min < 60) return `${min} min`;
    const h = Math.floor(min / 60);
    if (h < 24) return `${h} h`;
    const d = Math.floor(h / 24);
    if (d < 7) return `${d} d`;
    const dt = new Date(ts);
    return `${dt.getDate()}. ${dt.getMonth() + 1}.`;
  };

  const fmtSize = (b) => {
    if (b < 1024 * 1024) return `${Math.max(1, Math.round(b / 1024))} KB`;
    return `${(b / 1048576).toFixed(1).replace('.', ',')} MB`;
  };

  const getPath = (obj, path) => path.split('.').reduce((o, k) => (o == null ? o : o[k]), obj);

  const setPath = (obj, path, value) => {
    const keys = path.split('.');
    const last = keys.pop();
    const target = keys.reduce((o, k) => o[k], obj);
    target[last] = value;
  };

  const copyText = async (text, msg = 'Kopirano v odložišče.') => {
    try {
      await navigator.clipboard.writeText(text);
    } catch (_) {
      const ta = document.createElement('textarea');
      ta.value = text;
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      ta.remove();
    }
    if (P.uiHelpers) P.uiHelpers.toast(msg);
  };

  P.u = { $, $$, uid, clone, esc, md, clockNow, fmtK, plural, ago, fmtSize, getPath, setPath, copyText };
})();
