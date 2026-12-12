# BASE IMAGE with an alias #
# Node 24 LTS for the Angular 22 toolchain (esbuild "application" builder).
FROM node:24-alpine AS build
WORKDIR /app

# Install exactly what package-lock.json pins (reproducible, audited versions)
COPY ./frontend/package.json ./frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY ./frontend .
RUN npm run build

FROM nginx:alpine

COPY ./frontend/nginx.conf /etc/nginx/conf.d/default.conf
# The application builder writes the browser bundle to dist/<project>/browser
COPY --from=build /app/dist/frontend/browser /usr/share/nginx/html
