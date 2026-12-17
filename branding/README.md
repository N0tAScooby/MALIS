# Branding

Put your own images here. Every file is optional; the neutral defaults are used
for anything missing. Names and colours are set with the `BRAND_*` variables.

| File | Used for |
|---|---|
| `logo.png` | login page (on white) |
| `logo-light.png` | toolbar and e-mail header (on a dark/coloured background) |
| `favicon.png` | browser tab, 32x32 |
| `category1.svg`, `category2.svg` | icons of the two order categories (on white) |
| `category1-light.svg`, `category2-light.svg` | the same on the order buttons (coloured) |
| `logo-pdf.png` or `logo-pdf.jpg` | PDF header; without it the name is printed |
| `strings.json` | another language or your own texts, see [languages](../languages/README.md) |

This folder is mounted read-only into both containers. The files must be
readable by everyone (`chmod 644`).
