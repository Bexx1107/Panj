<p align="center">
  <img src="assets/panj_icon.png" alt="Panj logo" width="84" />
</p>

<h1 align="center">Panj</h1>

<p align="center">
  Slovenski namizni AI agent ter delovni prostor za pogovor in programiranje, zasnovan za lokalne modele (družina <strong>Micka / Cvetka</strong> prek <code>llama.cpp</code>), Ollama, LM Studio in oblačne API-je.
</p>

<p align="center">
  <img src="assets/screenshot.jpg" alt="Panj namizni vmesnik" width="900" />
</p>

## Kaj vključuje (`v0.1.0`)

- **Namizno okno in lokalni strežnik:** okno za Windows (`Panj.exe`, Rust + Wry/WebView2) ter lokalni strežnik Go (`panjd.exe` na `127.0.0.1:9758`).
- **Profili modelov Micka:** en klik v nastavitvah uveljavi profil **Cvetka-R1-27B** (24k kontekst, temperatura 0,6, `top_p` 0,95, slikovni vhod in ločevanje miselnih blokov od odgovora).
- **Podprti ponudniki modelov:** lokalni strežniki `llama.cpp` (GGUF + `mmproj` za slike), `Ollama` (lokalno ali v oblaku z API ključem) in `LM Studio`, ter `OpenAI`-združljivi API-ji, `Anthropic` in `Google Gemini`.
- **Projektni način in hitri pogovori:** delo z lokalno mapo projekta (branje in urejanje datotek, pregled sprememb/diffov, drevo datotek, terminal z možnostjo potrjevanja ali samodejnega izvajanja ukazov) ter ločeni hitri pogovori brez projekta.
- **Orodja in razširitve:** spletno iskanje, pregledovanje priloženih slik, lokalni spomin med sejami, podpora za strežnike MCP in uporabniške veščine (*skills*).
- **Kontekst in poraba:** samodejno preverjanje velikosti kontekstnega okna pri lokalnih strežnikih, razčlenitev konteksta, spremljanje porabljenih žetonov ter ročno in samodejno strnjevanje pogovora.
- **Slovenski vmesnik:** vmesnik v slovenščini, svetla in temna tema ter vgrajen slovenski črkovalnik (`sl-SI`).

## Trenutno stanje in omejitve

- Zgodnja različica (`v0.1.0`), trenutno zgrajena in preizkušena samo na Windows.
- Iz družine Micka (CJVT UL) je na voljo **Cvetka** prek `llama.cpp`; ostali modeli (Zofka, Trezika, Gizela) še niso izdani.
- Namestitveni program (*installer*) in terminalski CLI/TUI še nista vključena; za Windows je na voljo prenosljivi ZIP paket na strani [Releases](https://github.com/Bexx1107/Panj/releases/latest).

## Struktura repozitorija

```text
panj/
├── .github/workflows/        # CI testi in samodejna izdaja za Windows
├── assets/                   # Ikona aplikacije in zaslonska slika
├── crates/panj-desktop/      # Namizna lupina za Windows (Rust + Wry/WebView2)
├── daemon/                   # Strežnik v Go (panjd): agent, orodja, LLM, MCP, API
├── ui/
│   ├── app/                  # Spletni vmesnik aplikacije (HTML, CSS, JS)
│   └── matte-material/       # Osnovni gradniki videza (styles.css)
├── build.ps1                 # Skripta za gradnjo dist/Panj.exe in dist/panjd.exe
└── version.json              # Manifest za preverjanje posodobitev
```

## Prenos (Windows)

Najnovejšo različico za Windows (`Panj-v0.1.0-win64.zip`, skupaj s `SHA256SUMS.txt`) prenesi s strani [GitHub Releases](https://github.com/Bexx1107/Panj/releases/latest), razpakiraj mapo in zaženi `Panj.exe`.

## Gradnja iz izvorne kode (Windows)

Zahteve: `Go 1.26+`, `Rust 1.85+` (edition 2024 z MSVC orodji) in `Microsoft Edge WebView2 Runtime`.

```powershell
cd daemon
go test ./internal/...
cd ..
.\build.ps1
.\dist\Panj.exe
```

## Povezava z modelom

Panj se privzeto poveže na lokalni `llama.cpp` strežnik na `http://127.0.0.1:8080`. V **Nastavitvah** (`Ctrl+,`) lahko kadar koli preklopiš na Ollama, LM Studio ali API ključ za zunanje ponudnike.
