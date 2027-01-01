// Panj · LLM provider definitions and helpers.

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});

  const PROVIDERS = {
    llamacpp: { label: 'llama.cpp', sub: 'Lokalno · GGUF', local: true, health: '/health', fields: ['url', 'model', 'mmproj'] },
    ollama: { label: 'Ollama', sub: 'Lokalno ali v oblaku', local: true, health: '/api/tags', fields: ['url', 'key', 'model'], keyPlaceholder: 'API ključ za Ollama Cloud (neobvezno)', keyOptional: true },
    lmstudio: { label: 'LM Studio', sub: 'Lokalno', local: true, health: '/models', fields: ['url', 'model'] },
    openai: { label: 'OpenAI-združljivo', sub: 'OpenAI, Groq, Mistral …', local: false, keyPlaceholder: 'sk-…', fields: ['url', 'key', 'model'] },
    anthropic: { label: 'Anthropic', sub: 'Lastni API ključ', local: false, keyPlaceholder: 'sk-ant-…', fields: ['key', 'model'] },
    gemini: { label: 'Google Gemini', sub: 'Lastni API ključ', local: false, keyPlaceholder: 'AIza…', fields: ['key', 'model'] },
  };

  const FIELDS = {
    url: { label: 'Naslov strežnika', mono: true },
    model: { label: 'Model', mono: true },
    mmproj: { label: 'Projektor za slike (mmproj)', mono: true, hint: 'Potreben za branje slik in skeniranih dokumentov.' },
    key: { label: 'API ključ', mono: true, secret: true, hint: 'Ključ se shrani lokalno in se pošilja samo ponudniku.' },
  };

  const isCvetka = (name) => /cvetka/i.test(name || '');

  // Strip local directory paths (Windows or POSIX) and trailing .gguf for clean UI labels.
  const shortModelName = (raw) => {
    const s = String(raw || '').trim();
    if (!s) return '';
    const base = s.split(/[\\/]/).pop() || s;
    return base.replace(/\.gguf$/i, '');
  };

  const modelName = (s, id) => {
    const p = s.providers[id];
    if (PROVIDERS[id].local && isCvetka(p.model)) return 'Cvetka R1 27B';
    return shortModelName(p.model) || PROVIDERS[id].label;
  };

  const providerReady = (s, id) => (PROVIDERS[id].local
    ? true
    : Boolean((s.providers[id].key || '').trim() && (s.providers[id].model || '').trim()));

  P.providers = { PROVIDERS, FIELDS, isCvetka, shortModelName, modelName, providerReady };
})();
