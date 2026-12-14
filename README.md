# Panj

Slovenski lokalni AI harness za družino modelov **Micka** (Cvetka, Zofka, Trezika, Gizela), ki jo razvija CJVT Univerze v Ljubljani.

> Status: faza dizajna. Najprej nastaja vmesnik (GUI), daemon pride potem in se zgleduje po Unjessu (Go daemon + Rust Wry desktop + Go CLI/TUI).

## Struktura

```
panj/
└── ui/
    ├── matte-material/   # Pack 05 · Matte Grain Material (osnovni gradniki, nespremenjeni)
    └── app/              # Panj vmesnik
        ├── index.html
        ├── css/          # theme, shell, thread, composer, inspector, overlays
        └── js/           # data, icons, util, providers, state, api, layout, sidebar,
                          # thread, inspector, composer, dialogs, settings, palette, main
```

## Predogled

Odpri `ui/app/index.html` v brskalniku (Chrome / Edge).

## Dizajnska pravila

- Osnova je **Matte Grain Material** (zrnata matirana tekstura, robovi 5–6 px). Paket se ne spreminja, prilagoditve so v `ui/app/css/`.
- Glavni poudarek je **med**: `#D99A1E` (svetla tema), `#F2C14E` (temna tema), tekst na medu je temen (`#1A1203`).
- Panj se začuti, ne kriči: šesterokotnik samo pri logotipu, avatarjih modelov in indikatorju razmišljanja. Satovje je komaj vidno (pod 5 %) in samo na praznem zaslonu in v glavi stranske vrstice.
- Rdeča barva je samo za brisanje, napake in odstranjene vrstice v diffu.
- Vmesnik je samo v slovenščini.

## Modeli

| Model | Vloga | Stanje |
|---|---|---|
| Cvetka R1 · 27B | Glavni model: besedilo, slike, OCR | Privzeta (llama.cpp, GGUF + mmproj) |
| Zofka | Embeddingi in razvrščanje (RAG) | Še ni izdana |
| Trezika | Usmerjanje in klicanje orodij | Še ni izdana |
| Gizela | Raziskovanje, povezovanje virov | Še ni izdana |

Ostali ponudniki (Ollama, LM Studio, OpenAI-združljivi, Anthropic, Gemini) so v nastavitvah, kot v Unjessu.
