<p align="center">
  <img src="assets/panj_icon.png" alt="Panj logo" width="84" />
</p>

<h1 align="center">Panj</h1>

<p align="center">
  Slovenski namizni AI agent ter delovni prostor za pogovor in programiranje za <strong>poljubne lokalne in oblačne modele</strong> (<code>llama.cpp</code>, Ollama, LM Studio, OpenAI, Anthropic, Google Gemini) — z optimiziranimi profili za slovenske modele (<a href="https://micka-ai.si/">Micka / Cvetka</a>, <a href="https://huggingface.co/MediaAtlas/Skorec-35B-A3B-Slovenian">Škorec</a> idr.).
</p>

<p align="center">
  <img src="assets/screenshot.jpg" alt="Panj namizni vmesnik" width="900" />
</p>

## Kaj vključuje

- **Namizno okno in lokalni strežnik:** okno za Windows (`Panj.exe`, Rust + Wry/WebView2) ter lokalni strežnik Go (`panjd.exe` na `127.0.0.1:9758`).
- **Optimizirani profili za slovenske modele:** pripravljene prednastavitve za modele, kot sta [Cvetka-R1-27B (Micka)](https://micka-ai.si/) (24k kontekst, temperatura 0,6, `top_p` 0,95, slikovni vhod in ločevanje miselnih blokov od odgovora) in [Škorec-35B-A3B-Slovenian](https://huggingface.co/MediaAtlas/Skorec-35B-A3B-Slovenian).
- **Podprti ponudniki modelov:** deluje s poljubnimi modeli prek lokalnih strežnikov `llama.cpp` (GGUF + `mmproj` za slike), `Ollama` (lokalno ali v oblaku z API ključem) in `LM Studio`, ter prek `OpenAI`-združljivih API-jev, `Anthropic` in `Google Gemini`.
- **Projektni način in hitri pogovori:** delo z lokalno mapo projekta (branje in urejanje datotek, pregled sprememb/diffov, drevo datotek, terminal z možnostjo potrjevanja ali samodejnega izvajanja ukazov) ter ločeni hitri pogovori brez projekta.
- **Orodja in razširitve:** spletno iskanje, pregledovanje priloženih slik, lokalni spomin med sejami, podpora za strežnike MCP in uporabniške veščine (*skills*).
- **Kontekst in poraba:** samodejno preverjanje velikosti kontekstnega okna pri lokalnih strežnikih, razčlenitev konteksta, spremljanje porabljenih žetonov ter ročno in samodejno strnjevanje pogovora.
- **Čarovnik za prvi zagon:** ob prvem zagonu Panj preveri, ali na računalniku že teče `llama.cpp`, Ollama ali LM Studio, in uporabnika v enem koraku pripelje do delujočega pogovora — s kratkimi navodili, kaj zagnati, če noben strežnik še ne teče.
- **Slovenski vmesnik:** vmesnik v slovenščini, svetla in temna tema ter vgrajen slovenski črkovalnik (`sl-SI`).

## Trenutno stanje in omejitve

- Zgodnja izdaja, trenutno zgrajena in preizkušena samo na Windows.
- Iz družine [Micka](https://micka-ai.si/) (CJVT UL) je trenutno na voljo **Cvetka** prek `llama.cpp`; ostali modeli družine (Zofka, Trezika, Gizela) še niso izdani.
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

Najnovejšo različico za Windows (prenosljivi ZIP paket skupaj s `SHA256SUMS.txt`) prenesi s strani [GitHub Releases](https://github.com/Bexx1107/Panj/releases/latest), razpakiraj mapo in zaženi `Panj.exe`.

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

### Čarovnik za prvi zagon

Ob zagonu Panj preveri tri lokalne strežnike hkrati (`llama.cpp` na `127.0.0.1:8080`, Ollama na `127.0.0.1:11434`, LM Studio na `127.0.0.1:1234`) in iz rezultata sestavi naslednji korak:

- **Pripravljen model** — gumb »Začni pogovor« izbrani strežnik shrani v nastavitve in zanj uveljavi pripravljeni profil (npr. Cvetka), nato odpre nov pogovor.
- **Strežnik teče, modela še ni** — prikaže ukaz za prenos oziroma nalaganje modela (npr. `ollama pull llama3.2`) in gumb »Znova preveri«.
- **Nič ne teče** — pove, kaj zagnati, in ponudi preskok na ročne nastavitve.

Če je shranjena nastavitev že delujoča, se čarovnik ne odpre samodejno; kadar koli ga zaženeš v **Nastavitvah › Modeli**.

Strežniku sta na voljo dve točki:

| Točka | Namen |
| --- | --- |
| `GET /api/panj/onboarding` | Preveri lokalne strežnike in vrne poročilo z možnostmi, priporočilom in naslednjim korakom (`chat`, `start`, `install`). |
| `POST /api/panj/onboarding/apply` | Shrani izbrani lokalni strežnik in model (`{"provider": "ollama", "model": "llama3.2:latest"}`) ter po potrebi uveljavi profil modela. |
