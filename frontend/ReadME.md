# Frontend

Angular application, needs Node 24.

    npm ci
    npm start            # http://localhost:4200, /api is proxied to :8080
    npm test
    npm run build
    npm run build:demo   # static demo without a backend, output in dist/demo

Default images are in `src/branding/`; see `../branding/README.md` to replace
them in a deployment.

The demo (`src/demo/`) runs the unchanged app against an in-browser fake backend
with fictional data and a switcher between the roles.
The demo bar switches between German and English (`?lang=en` links straight to
English). Its English comes from [languages/en.json](../languages/en.json).

`.github/workflows/deploy-demo.yml` builds it on pushes to `main` and replaces
the content of the `gh-pages` branch, which GitHub Pages serves.
