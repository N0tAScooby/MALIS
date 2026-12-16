# Languages

MALIS is German out of the box. The language is set per installation: put a
`strings.json` into the branding folder and restart the backend. It covers the
web app, e-mails, PDFs and file names.

## English

```bash
cp languages/en.json branding/strings.json
chmod 644 branding/strings.json
docker compose restart backend
```

On a server with only the [deploy/](../deploy/) folder, copy `en.json` there as
`branding/strings.json`. Reload open browser tabs afterwards. To go back to
German, delete the file and restart the backend.

## Your own texts

```json
{
  "locale": "en-GB",
  "frontend": { "common.save": "Save" },
  "backend": { "pdf.total": "Total:" }
}
```

- Every part is optional. A missing text stays German, so the file can also be
  used to reword a few German texts.
- [en.json](en.json) lists every key. Copy it to start another language.
- Keep the placeholders such as `{name}` or `{count}`.
- `locale` sets how dates and numbers are written: `de-DE`, `en-GB`, `en-US`,
  `es-ES`, `fr-FR`, `it-IT` or `nl-NL`. Prices are always in euros.
- A file that is not valid JSON is ignored. The backend log says whether the
  file was loaded and lists unknown backend keys; unknown frontend keys show up
  in the browser console.
- PDFs can only print Western European characters.
- The file is public, like the rest of the branding folder.

`BRAND_*` variables win over the file. Remove a `BRAND_DESCRIPTION`,
`BRAND_LOGIN_HINT` or `BRAND_CATEGORY*` value if it should be translated.

## Changing texts in the code

The German texts are in
[de.ts](../frontend/src/app/i18n/de.ts) (web app) and
[german.go](../backend/utils/I18n/german.go) (backend). A new key also needs an
entry in `en.json`; the tests check this.
