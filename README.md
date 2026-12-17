<div align="center">

# MALIS

**Deutsch** · [English](README.en.md) · [Español](README.es.md)

**MedizinArtikelLagerungsInventurSystem**:
ein selbst gehostetes Lager- und Bestellsystem für ehrenamtliche Organisationen.

Mitglieder bestellen, was sie brauchen, das Lagerteam gibt es aus, und Bestand,
Rechnungen und Benachrichtigungen ziehen automatisch nach.

### [▶ Live-Demo ausprobieren](https://n0tascooby.github.io/MALIS/)

*Läuft komplett im Browser mit erfundenen Daten, ganz ohne Konto. Unten rechts
kannst du zwischen Administrator, Lagerteam und Mitglied wechseln.*

![Angular](https://img.shields.io/badge/Angular-22-DD0031?logo=angular&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14-4169E1?logo=postgresql&logoColor=white)
![OpenID Connect](https://img.shields.io/badge/Login-OpenID%20Connect-F78C40?logo=openid&logoColor=white)
![Lizenz](https://img.shields.io/badge/Lizenz-GPL--3.0-blue)

<img src="docs/screenshots/orders.png" alt="Bestellübersicht" width="850">

</div>

## Funktionen

- **Bestellen** in zwei Kategorien (zum Beispiel Sanitätsmaterial und Kleidung),
  mit Warenkorb für Smartphone und Desktop
- **Ausgaben**, vollständig oder in Teilen, mit Verlauf je Bestellung
- **Bestand** mit Mindestbeständen, Preisen und druckbarer Inventurliste
- **Ausbuchungen** für abgelaufenes Material
- **Rechnungen und Sammellisten** als PDF, Rechnungen auch per E-Mail
- **Kostenstellen**, auf die Bestellungen gebucht werden
- **Rollen** für Mitglieder, Lagerteam und Administratoren
- **E-Mail-Warteschlange** mit Wiederholversuchen und wöchentlicher Erinnerung an
  offene Bestellungen
- **Eigenes Branding**: Name, Texte, Kategorien, Farbe und Logos, ohne neu zu bauen

## Screenshots

| Bestelldetails und Ausgabe | Bestand |
|---|---|
| <img src="docs/screenshots/order-details.png" alt="Bestelldetails"> | <img src="docs/screenshots/inventory.png" alt="Bestand"> |

| Neue Bestellung | Anmeldung |
|---|---|
| <img src="docs/screenshots/new-order.png" alt="Neue Bestellung"> | <img src="docs/screenshots/login.png" alt="Anmeldung"> |

<div align="center">
<img src="docs/screenshots/mobile-orders.png" alt="Bestellübersicht auf dem Smartphone" width="280">
</div>

## Architektur

```mermaid
flowchart LR
    B[Browser] --> P[Reverse Proxy]
    P -->|statische Dateien| F[Angular-App<br>nginx]
    P -->|/api, /auth| G[Go-Backend]
    G --> D[(PostgreSQL)]
    G -->|SMTP| M[Mailserver]
    G <-->|OpenID Connect| I[Identity Provider]
```

## Lokal starten

Du brauchst Docker mit Compose und für das Frontend Node 24.

```bash
docker compose up --build           # Backend, PostgreSQL, dex (Login), MailHog
cd frontend && npm ci && npm start  # in einem zweiten Terminal
```

Öffne <http://localhost:4200> und melde dich als `admin@malis.local` mit dem
Passwort `admin` an. Vervollständige dein Profil und lade dann Beispieldaten:

```bash
docker exec -i postgres psql -U postgres -d MALIS < backend/scripts/seed-dev.sql
```

| Dienst | Adresse |
|---|---|
| App | <http://localhost:4200> |
| API-Dokumentation | <http://localhost:8080/swagger/index.html> |
| Abgefangene E-Mails (MailHog) | <http://localhost:8025> |

Die Entwicklungsumgebung in [docker-compose.yml](docker-compose.yml) nutzt feste
Passwörter und einen Wegwerf-Login-Provider. **Nicht produktiv verwenden.**

## Produktivbetrieb

Jeder Push auf `main` veröffentlicht zwei Images in der GitHub Container Registry:

    ghcr.io/n0tascooby/malis/backend
    ghcr.io/n0tascooby/malis/frontend

1. Kopiere den Ordner [deploy/](deploy/) auf deinen Server.
2. Kopiere jede `enviroments/*.env.example` nach `*.env` und fülle sie aus. Jeder
   OpenID-Connect-Provider funktioniert.
3. Kopiere `.env.example` nach `.env`.
4. `docker compose up -d`, hinter einem Reverse Proxy mit TLS (Details am Anfang
   von [deploy/docker-compose.yml](deploy/docker-compose.yml)).

Backups, Updates und Serverumzüge beschreibt
[docs/operations.md](docs/operations.md) (Englisch).

## Branding

Namen, Texte, Bestellkategorien, Adresse und Farben sind
`BRAND_*`-Umgebungsvariablen
([Beispiel](deploy/enviroments/branding.env.example)); Logos kommen nach
[branding/](branding/README.md). Für Englisch oder eigene Formulierungen kommt
dort eine `strings.json` dazu ([languages](languages/README.md), Englisch).

## Projektstruktur

| Ordner | Inhalt |
|---|---|
| [backend/](backend/ReadME.md) | Go-API, Datenbankmigrationen, PDF und E-Mail |
| [frontend/](frontend/ReadME.md) | Angular-App und statische Demo |
| [deploy/](deploy/) | Beispiel für den Produktivbetrieb |
| [scripts/](scripts/) | Datenbank-Backup und -Wiederherstellung |

## Lizenz

[GNU General Public License v3.0](LICENSE)
