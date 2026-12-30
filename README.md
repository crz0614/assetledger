# AssetLedger

Offline-first commercial licensing auditor for web and design delivery packages.

Studios ship ZIP folders full of fonts, hero images, Google Fonts snippets, and `package.json` trees. A single unlicensed Helvetica file or a `fonts.googleapis.com` stylesheet can turn a client handover into a legal and GDPR problem. AssetLedger scans a **local directory, ZIP archive, or live URL**, classifies every asset into four deterministic buckets, and exports a **white-label bilingual (EN/ZH) Compliance Certificate** you can print to PDF.

Zero external runtime dependencies. One Go binary. Local web UI included.

## Quickstart

```bash
go build -o assetledger ./cmd/assetledger
./assetledger scan ./delivery --brand "Northwind" --client "Contoso" --format html --out certificate.html
```

Open `certificate.html` and print to PDF.

## What it audits

| Surface | What AssetLedger actually reads |
|---|---|
| Fonts | TTF/OTF `name` + `OS/2` `fsType` tables, WOFF (zlib SFNT), WOFF2 headers/filenames/CSS |
| Ruleset | High-risk commercial families (Helvetica, Gotham, 方正, 汉仪, 微软雅黑, …) and commercial-OK OFL/Apache families (Inter, 思源黑体, 霞鹜文楷, …) |
| Remote fonts | `@font-face`, `<link>`, `@import`, Google Fonts and other CDNs, with GDPR self-hosting guidance |
| Images | PNG `tEXt`/`iTXt`, JPEG EXIF/XMP/IPTC, WebP EXIF/XMP, SVG metadata, SHA-256 |
| Dependencies | `package.json`, `go.mod`, `LICENSE*` — flags GPL/AGPL and non-commercial licenses |
| Ledger | Local `assetledger.ledger.json` rights records keyed by SHA-256 |

### Four buckets

- `commercial_ok` — open or ledger-approved commercial use
- `attribution_required` — ship the notice / source obligation
- `no_redistribution` — restricted embedding or commercial files without a grant
- `source_unknown` — no license evidence yet

Default `scan` exits **2** when any `no_redistribution` finding exists. `--strict` also exits 2 on `source_unknown`.

## CLI

```bash
# Directory, ZIP, or URL
assetledger scan ./site --format text|json|md|html --out report.html \
  --brand "Northwind" --client "Contoso" --lang bilingual

assetledger scan ./delivery.zip --strict
assetledger scan https://example.com --format json

# Rights ledger
assetledger ledger init
assetledger ledger approve ./fonts/Brand.woff2 \
  --license "Commercial webfont, PO-1842" \
  --note "Cleared for Contoso microsite"

# Local web UI
assetledger serve --addr 127.0.0.1:8787
```

## Web UI

`assetledger serve` starts an embedded UI on `http://127.0.0.1:8787`:

- Scan an uploaded ZIP, a local path, or a live URL
- Set white-label brand / client names
- Filter findings by bucket or GDPR
- Download JSON / Markdown, open the HTML certificate, print to PDF
- Approve cleared files into the local ledger

Loading, success, failure, and empty states are handled in the UI.

## Sample output

```text
AssetLedger 0.1.0
Target: ./delivery (directory)
Verdict: FAIL — redistribution blocked / 不通过 — 存在禁止再分发资产
Counts: commercial_ok=2 attribution_required=0 no_redistribution=1 source_unknown=1 gdpr=1 total=4

[no_redistribution] High-risk commercial font: Helvetica
  fonts/Helvetica.ttf
  - name.family=Helvetica
  - OS/2 fsType=0x0002 (restricted_license)
  remediation: Remove Helvetica from the package or record a webfont grant in the ledger.
```

## White-label PDF certificate

1. Run `scan --format html --brand … --client … --lang bilingual --out certificate.html`
2. Open the HTML file
3. Print → Save as PDF

The certificate includes the brand/client header, executive verdict badge, summary counts, four-bucket breakdown, SHA-256 asset manifest, GDPR notes, and a sign-off block. `@media print` styles keep the page A4-ready.

## Tests

```bash
go vet ./...
go test -race ./...
go build ./...
```

Fixtures are generated in-process: synthetic OFL installable TTFs, restricted `fsType` fonts, WOFF wrappers, ZIP archives, Google Fonts HTML/CSS, ledger matching, CLI exit codes, and `serve` HTTP handlers.

## Roadmap

- Full WOFF2 table decompression
- SPDX license resolution from lockfiles and module caches
- Optional signed ledger entries
- Batch scanning of multi-site delivery folders

## License

MIT
