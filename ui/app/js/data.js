// Panj · demo data for the UI prototype.
// The real harness will load all of this from the daemon (panjd).

(() => {
  'use strict';

  const P = (window.Panj = window.Panj || {});
  const HOUR = 3600 * 1000;

  const defaultSettings = () => ({
    provider: 'llamacpp',
    providers: {
      llamacpp: { url: 'http://127.0.0.1:8080', model: 'Cvetka-R1-27B-Q4_K_M.gguf', mmproj: 'mmproj-Cvetka-R1-27B-f16.gguf', models: [] },
      ollama: { url: 'http://127.0.0.1:11434', key: '', model: 'cvetka-r1:27b', models: [] },
      lmstudio: { url: 'http://127.0.0.1:1234/v1', model: 'cvetka-r1-27b', models: [] },
      openai: { url: 'https://api.openai.com/v1', key: '', model: '', models: [] },
      anthropic: { key: '', model: '', models: [] },
      gemini: { key: '', model: '', models: [] },
    },
    vision: true,
    fallback: false,
    fallbackProvider: 'ollama',
    confirmCommands: true,
    sandbox: true,
    compaction: true,
    showThinking: false,
    sound: false,
    maxIterations: 40,
    cmdTimeout: 120,
    allow: ['git status', 'git diff', 'pytest', 'python -m pytest', 'dir', 'ls'],
    theme: 'light',
    scale: 1.25,
    mcp: [
      { id: 'm1', name: 'datotečni sistem', cmd: 'npx', args: '-y @modelcontextprotocol/server-filesystem .', env: '', enabled: true },
      { id: 'm2', name: 'git', cmd: 'uvx', args: 'mcp-server-git --repository .', env: '', enabled: false },
    ],
    skills: [
      { id: 's1', name: 'Slovenski pravopis', desc: 'Preveri vejice, sklanjanje in pravopis po SP 2001.', body: 'Ko pregleduješ slovensko besedilo, preveri vejice pred veznikom »da«, sklanjanje lastnih imen in rabo velike začetnice.', enabled: true },
      { id: 's2', name: 'Računi in DDV', desc: 'Izlušči podatke z računov in preveri izračun DDV.', body: 'Z računa vedno izlušči izdajatelja, datum, znesek brez DDV, stopnjo DDV in skupni znesek. Preveri, ali se zneski seštejejo.', enabled: true },
      { id: 's3', name: 'Pregled kode', desc: 'Sistematičen pregled sprememb pred commitom.', body: 'Pred commitom preveri teste, robne primere in poimenovanje. Povzemi tveganja v treh alinejah.', enabled: false },
    ],
    autoUpdate: true,
  });

  const seed = () => {
    const t = Date.now();
    return {
      v: 2,
      settings: defaultSettings(),
      projects: [
        {
          id: 'p1', name: 'obdelava-dokumentov', path: 'C:\\Projekti\\obdelava-dokumentov', open: true,
          files: [
            [0, 'd', 'src'], [1, 'f', 'obdelava.py'], [1, 'f', 'izvoz.py'], [1, 'f', 'ocr.py'],
            [0, 'd', 'tests'], [1, 'f', 'test_branje.py'], [1, 'f', 'test_izvoz.py'],
            [0, 'd', 'vzorci'], [1, 'i', 'racun_0412.jpg'], [1, 'f', 'pogodba_najem.pdf'],
            [1, 'f', 'pogodba_vzdrzevanje.pdf'], [1, 'f', 'pogodba_gostovanje.pdf'],
            [0, 'f', 'racuni.csv'], [0, 'f', 'pyproject.toml'], [0, 'f', 'README.md'],
          ],
        },
        {
          id: 'p2', name: 'panj', path: 'C:\\Projekti\\panj', open: false,
          files: [
            [0, 'd', 'ui'], [1, 'd', 'app'], [2, 'f', 'index.html'],
            [2, 'd', 'css'], [3, 'f', 'theme.css'], [3, 'f', 'shell.css'],
            [2, 'd', 'js'], [3, 'f', 'main.js'],
            [1, 'd', 'matte-material'], [2, 'f', 'styles.css'], [0, 'f', 'README.md'],
          ],
        },
        {
          id: 'p3', name: 'diplomska-naloga', path: 'C:\\Projekti\\diplomska-naloga', open: false,
          files: [
            [0, 'd', 'poglavja'], [1, 'f', '01_uvod.md'], [1, 'f', '02_pregled.md'],
            [0, 'f', 'literatura.bib'], [0, 'f', 'diplomska.tex'],
          ],
        },
      ],
      convs: [
        {
          id: 'c1', projectId: 'p1', title: 'Popravek branja PDF', updated: t - 0.2 * HOUR,
          messages: [
            { role: 'user', text: 'Ko v `obdelava.py` berem izvožena besedila iz PDF-jev, se šumniki (č, š, ž) pokvarijo. Najdi napako, jo popravi in potem zaženi teste.' },
            {
              role: 'agent', time: '01:42', undo: true,
              parts: [
                { t: 'think', sec: 6, text: 'Če se šumniki pokvarijo v znake, kot je `Ä`, se datoteka najverjetneje bere kot latin-1 namesto UTF-8. Najprej pogledam funkcijo za branje, nato poiščem vse klice `decode(`.' },
                {
                  t: 'steps', items: [
                    { k: 'read', t: 'src/obdelava.py', r: '184 vrstic', lines: ['  38 │ def preberi_izvoz(pot: str) -> str:', '  39 │     with open(pot, "rb") as f:', '  40 │         surovo = f.read()', '  41 │     besedilo = surovo.decode("latin-1")', '  42 │     return besedilo.strip()'] },
                    { k: 'search', t: 'decode(', r: '3 zadetki', lines: ['src/obdelava.py:41      besedilo = surovo.decode("latin-1")', 'src/izvoz.py:17         return vsebina.decode("utf-8")', 'tests/test_branje.py:9  pricakovano = b"\\xc4\\x8d".decode()'] },
                    { k: 'edit', t: 'src/obdelava.py', add: 3, del: 2, open: true, lines: ['@@ -1,3 +1,4 @@', '+import unicodedata', ' import pathlib', '@@ -38,5 +39,5 @@ def preberi_izvoz(pot: str) -> str:', '     with open(pot, "rb") as f:', '         surovo = f.read()', '-    besedilo = surovo.decode("latin-1")', '-    return besedilo.strip()', '+    besedilo = surovo.decode("utf-8", errors="replace")', '+    return unicodedata.normalize("NFC", besedilo).strip()'] },
                    { k: 'run', t: 'pytest -q', r: '12 uspešnih', lines: ['............                                    [100%]', '✔ 12 passed in 0.84s'] },
                  ],
                },
                { t: 'p', text: 'Popravljeno. Datoteka se je brala kot **latin-1**, zato se je vsak šumnik razbil na dva napačna znaka. Zdaj se bere kot **UTF-8**, besedilo pa se normalizira v obliko NFC, da so č, š in ž vedno zapisani enako.' },
                { t: 'p', text: 'Vseh 12 testov je uspešnih.' },
              ],
            },
          ],
          changes: [
            { path: 'src/obdelava.py', add: 3, del: 2, state: 'pending', lines: ['@@ -1,3 +1,4 @@', '+import unicodedata', ' import pathlib', '@@ -38,5 +39,5 @@ def preberi_izvoz(pot: str) -> str:', '     with open(pot, "rb") as f:', '         surovo = f.read()', '-    besedilo = surovo.decode("latin-1")', '-    return besedilo.strip()', '+    besedilo = surovo.decode("utf-8", errors="replace")', '+    return unicodedata.normalize("NFC", besedilo).strip()'] },
          ],
          terminal: ['$ pytest -q', '............                         [100%]', '✔ 12 passed in 0.84s', '', '$ git diff --stat', ' src/obdelava.py | 5 +++--', ' 1 file changed, 3 insertions(+), 2 deletions(-)'],
        },
        {
          id: 'c2', projectId: 'p1', title: 'Povzetek pogodb v mapi', updated: t - 3 * HOUR,
          messages: [
            { role: 'user', text: 'Povzemi vse pogodbe v mapi `vzorci/` v tabelo: stranka, trajanje in mesečni znesek.' },
            {
              role: 'agent', time: '22:15',
              parts: [
                {
                  t: 'steps', items: [
                    { k: 'list', t: 'vzorci/', r: '3 pogodbe', lines: ['pogodba_najem.pdf', 'pogodba_vzdrzevanje.pdf', 'pogodba_gostovanje.pdf', 'racun_0412.jpg'] },
                    { k: 'read', t: 'vzorci/pogodba_najem.pdf', r: '4 strani' },
                    { k: 'read', t: 'vzorci/pogodba_vzdrzevanje.pdf', r: '2 strani' },
                    { k: 'read', t: 'vzorci/pogodba_gostovanje.pdf', r: '3 strani' },
                  ],
                },
                {
                  t: 'table', head: ['Pogodba', 'Stranka', 'Trajanje', 'Mesečno'],
                  rows: [
                    ['Najem poslovnega prostora', 'Kovač d. o. o.', '36 mesecev', '1.250,00 €'],
                    ['Vzdrževanje opreme', 'Servis Novak s. p.', '12 mesecev', '180,00 €'],
                    ['Gostovanje strežnika', 'Oblak d. o. o.', '24 mesecev', '64,90 €'],
                  ],
                },
                { t: 'p', text: 'Skupaj znašajo mesečne obveznosti **1.494,90 €**. Najemna pogodba se samodejno podaljša, če je ne odpoveš vsaj 90 dni pred iztekom.' },
              ],
            },
          ],
          changes: [],
          terminal: [],
        },
        {
          id: 'c3', projectId: 'p1', title: 'Razčlenitev računov (OCR)', updated: t - 26 * HOUR,
          messages: [
            { role: 'user', text: 'Iz tega računa izpiši znesek, datum in izdajatelja.', attach: [{ name: 'racun_0412.jpg', size: '412 KB', image: true }] },
            {
              role: 'agent', time: '01:44',
              parts: [
                { t: 'facts', items: [['Znesek', '48,90 €', 'mc-amber'], ['Datum', '3. 12. 2026', 'mc-sky'], ['Izdajatelj', 'Mercator d. d.', 'mc-iris']] },
                { t: 'p', text: 'Na računu je 7 postavk, DDV je obračunan po stopnji 9,5 % in 22 %. Če želiš, ga dodam v `racuni.csv`.' },
              ],
            },
            { role: 'user', text: 'Ja, dodaj ga.' },
            {
              role: 'agent', time: '01:45',
              parts: [
                { t: 'steps', items: [{ k: 'edit', t: 'racuni.csv', add: 1, del: 0, lines: ['@@ -4,3 +4,4 @@', ' 2026-11-28;Petrol d. d.;62,40', ' 2026-12-01;Hofer;23,75', '+2026-12-03;Mercator d. d.;48,90'] }] },
                { t: 'p', text: 'Dodano kot nova vrstica v `racuni.csv`.' },
              ],
            },
          ],
          changes: [{ path: 'racuni.csv', add: 1, del: 0, state: 'accepted', lines: ['@@ -4,3 +4,4 @@', ' 2026-11-28;Petrol d. d.;62,40', ' 2026-12-01;Hofer;23,75', '+2026-12-03;Mercator d. d.;48,90'] }],
          terminal: [],
        },
        {
          id: 'c4', projectId: 'p2', title: 'Ime in logotip', updated: t - 50 * HOUR,
          messages: [
            { role: 'user', text: 'Predlagaj, kako naj bo videti logotip za Panj. Naj bo preprost.' },
            {
              role: 'agent', time: '23:02',
              parts: [
                { t: 'p', text: 'Predlagam šesterokotnik z obrisom in manjšo medeno celico v sredini. Obris predstavlja panj, celica pa model, ki dela v njem.' },
                { t: 'p', text: 'Logotip deluje tudi v velikosti 16 px, zato je primeren za ikono v opravilni vrstici.' },
              ],
            },
          ],
          changes: [],
          terminal: [],
        },
        {
          id: 'c5', projectId: 'p3', title: 'Struktura poglavij', updated: t - 80 * HOUR,
          messages: [
            { role: 'user', text: 'Pomagaj mi razdeliti diplomsko nalogo o slovenskih jezikovnih modelih na poglavja.' },
            {
              role: 'agent', time: '18:30',
              parts: [
                { t: 'p', text: 'Predlagam takšno strukturo:' },
                { t: 'list', items: ['Uvod in cilji naloge', 'Pregled področja: jezikovni modeli za manjše jezike', 'Slovenski viri in korpusi (Gigafida, ccKres)', 'Družina modelov Micka in njena arhitektura', 'Evalvacija na slovenskih nalogah', 'Sklep in nadaljnje delo'] },
                { t: 'p', text: 'Če želiš, pripravim osnutek uvoda v `poglavja/01_uvod.md`.' },
              ],
            },
          ],
          changes: [],
          terminal: [],
        },
        {
          id: 'c6', projectId: null, title: 'Prevod e-pošte za stranko', updated: t - 5 * HOUR,
          messages: [
            { role: 'user', text: 'Prevedi v angleščino, ton naj bo vljuden: „Spoštovani, v prilogi vam pošiljam popravljen predračun. Prosim, da ga potrdite do petka.“' },
            {
              role: 'agent', time: '20:41',
              parts: [
                { t: 'quote', text: 'Dear Sir or Madam, please find attached the corrected pro forma invoice. I would be grateful if you could confirm it by Friday.' },
                { t: 'p', text: 'Če stranko poznaš po imenu, začni z „Dear Mr. Novak“ ali „Dear Ms. Novak“.' },
              ],
            },
          ],
          changes: [],
          terminal: [],
        },
        {
          id: 'c7', projectId: null, title: 'Regex za davčne številke', updated: t - 30 * HOUR,
          messages: [
            { role: 'user', text: 'Napiši regex za slovensko davčno številko in preveri še kontrolno števko.' },
            {
              role: 'agent', time: '21:10',
              parts: [
                { t: 'p', text: 'Regex preveri samo obliko (8 števk, prva ni 0, neobvezna predpona `SI`). Kontrolno števko je treba izračunati posebej:' },
                {
                  t: 'code', lang: 'python',
                  text: 'import re\n\nVZOREC = re.compile(r"^(SI)?[1-9]\\d{7}$")\n\n\ndef je_veljavna(davcna: str) -> bool:\n    davcna = davcna.replace(" ", "").upper()\n    if not VZOREC.match(davcna):\n        return False\n    stevke = [int(c) for c in davcna[-8:]]\n    vsota = sum(s * u for s, u in zip(stevke[:7], range(8, 1, -1)))\n    kontrolna = 11 - vsota % 11\n    if kontrolna == 11:\n        return False\n    return (0 if kontrolna == 10 else kontrolna) == stevke[7]',
                },
              ],
            },
          ],
          changes: [],
          terminal: [],
        },
      ],
      activeId: 'c1',
      draftProjectId: null,
      ui: { left: 268, right: 344, leftOpen: true, rightOpen: true, tab: 'changes' },
    };
  };

  // File contents shown in the file viewer (keyed by "<projectId>:<path>").
  const files = {
    'p1:src/obdelava.py': [
      'import unicodedata',
      'import pathlib',
      '',
      'from .ocr import prepoznaj_besedilo',
      '',
      '',
      'PODPRTE_KONCNICE = {".txt", ".pdf", ".jpg", ".png"}',
      '',
      '',
      'def je_podprta(pot: str) -> bool:',
      '    return pathlib.Path(pot).suffix.lower() in PODPRTE_KONCNICE',
      '',
      '',
      'def preberi_izvoz(pot: str) -> str:',
      '    with open(pot, "rb") as f:',
      '        surovo = f.read()',
      '    besedilo = surovo.decode("utf-8", errors="replace")',
      '    return unicodedata.normalize("NFC", besedilo).strip()',
      '',
      '',
      'def obdelaj(pot: str) -> str:',
      '    if not je_podprta(pot):',
      '        raise ValueError(f"Nepodprta datoteka: {pot}")',
      '    if pot.endswith((".jpg", ".png")):',
      '        return prepoznaj_besedilo(pot)',
      '    return preberi_izvoz(pot)',
    ],
    'p1:tests/test_branje.py': [
      'from src.obdelava import preberi_izvoz',
      '',
      '',
      'def test_sumniki(tmp_path):',
      '    pot = tmp_path / "vzorec.txt"',
      '    pot.write_bytes("čšž ČŠŽ".encode("utf-8"))',
      '    assert preberi_izvoz(str(pot)) == "čšž ČŠŽ"',
    ],
    'p1:racuni.csv': [
      'datum;izdajatelj;znesek',
      '2026-11-14;Telekom Slovenije;29,99',
      '2026-11-20;Elektro Ljubljana;84,10',
      '2026-11-28;Petrol d. d.;62,40',
      '2026-12-01;Hofer;23,75',
      '2026-12-03;Mercator d. d.;48,90',
    ],
    'p1:README.md': [
      '# obdelava-dokumentov',
      '',
      'Orodja za branje izvoženih PDF-jev, OCR računov in povzemanje pogodb.',
      '',
      '## Zagon testov',
      '',
      '    pytest -q',
    ],
    'p1:pyproject.toml': [
      '[project]',
      'name = "obdelava-dokumentov"',
      'version = "0.3.0"',
      'requires-python = ">=3.11"',
      '',
      '[tool.pytest.ini_options]',
      'testpaths = ["tests"]',
    ],
    'p2:README.md': [
      '# Panj',
      '',
      'Slovenski lokalni AI harness za družino modelov Micka.',
    ],
    'p3:poglavja/01_uvod.md': [
      '# Uvod',
      '',
      'Veliki jezikovni modeli so v zadnjih letih močno napredovali, vendar je',
      'večina razvita za angleščino. V nalogi obravnavam modele, prilagojene',
      'slovenščini, s poudarkom na družini Micka.',
    ],
  };

  P.data = { seed, defaultSettings, files };
})();
