<div align="center">

# MALIS

[Deutsch](README.md) · [English](README.en.md) · **Español**

**MedizinArtikelLagerungsInventurSystem** (sí, es una sola palabra):
un sistema autoalojado de almacén y pedidos para organizaciones de voluntariado.

Los miembros piden lo que necesitan, el equipo del almacén lo entrega, y las
existencias, las facturas y los avisos se actualizan solos.

### [▶ Probar la demo en vivo](https://n0tascooby.github.io/MALIS/?lang=en)

*Funciona por completo en el navegador con datos inventados, sin cuenta. Abajo a
la derecha puedes cambiar entre administrador, equipo de almacén y miembro.*

![Angular](https://img.shields.io/badge/Angular-22-DD0031?logo=angular&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14-4169E1?logo=postgresql&logoColor=white)
![OpenID Connect](https://img.shields.io/badge/Login-OpenID%20Connect-F78C40?logo=openid&logoColor=white)
![Licencia](https://img.shields.io/badge/Licencia-GPL--3.0-blue)

<img src="docs/screenshots/orders.png" alt="Resumen de pedidos" width="850">

</div>

> MALIS viene en alemán por defecto. Incluye una traducción al inglés, ver
> [languages](languages/README.md) (en inglés).

## Funciones

- **Pedidos** en dos categorías (por ejemplo, material sanitario y ropa), con un
  carrito que funciona en el móvil y en el ordenador
- **Entregas**, completas o parciales, con historial por pedido
- **Inventario** con existencias mínimas, precios y lista de recuento imprimible
- **Bajas** de material caducado
- **Facturas y listas de recogida** en PDF, las facturas también por correo
- **Centros de coste** a los que cargar los pedidos
- **Roles** para miembros, personal de almacén y administradores
- **Cola de correo** con reintentos y un recordatorio semanal de pedidos abiertos
- **Tu propia marca**: nombre, textos, categorías, color y logotipos, sin recompilar

## Capturas de pantalla

| Detalle del pedido y entrega | Inventario |
|---|---|
| <img src="docs/screenshots/order-details.png" alt="Detalle del pedido"> | <img src="docs/screenshots/inventory.png" alt="Inventario"> |

| Nuevo pedido | Inicio de sesión |
|---|---|
| <img src="docs/screenshots/new-order.png" alt="Nuevo pedido"> | <img src="docs/screenshots/login.png" alt="Inicio de sesión"> |

<div align="center">
<img src="docs/screenshots/mobile-orders.png" alt="Resumen de pedidos en el móvil" width="280">
</div>

## Arquitectura

```mermaid
flowchart LR
    B[Navegador] --> P[Proxy inverso]
    P -->|archivos estáticos| F[App Angular<br>nginx]
    P -->|/api, /auth| G[Backend en Go]
    G --> D[(PostgreSQL)]
    G -->|SMTP| M[Servidor de correo]
    G <-->|OpenID Connect| I[Proveedor de identidad]
```

## Ejecutarlo en local

Necesitas Docker con Compose y, para el frontend, Node 24.

```bash
docker compose up --build           # backend, PostgreSQL, dex (login), MailHog
cd frontend && npm ci && npm start  # en una segunda terminal
```

Abre <http://localhost:4200> e inicia sesión como `admin@malis.local` con la
contraseña `admin`. Completa tu perfil y carga los datos de ejemplo:

```bash
docker exec -i postgres psql -U postgres -d MALIS < backend/scripts/seed-dev.sql
```

| Servicio | Dirección |
|---|---|
| Aplicación | <http://localhost:4200> |
| Documentación de la API | <http://localhost:8080/swagger/index.html> |
| Correos capturados (MailHog) | <http://localhost:8025> |

El entorno de desarrollo de [docker-compose.yml](docker-compose.yml) usa
contraseñas fijas y un proveedor de login desechable. **No lo uses en producción.**

## Despliegue

Cada push a `main` publica dos imágenes en GitHub Container Registry:

    ghcr.io/n0tascooby/malis/backend
    ghcr.io/n0tascooby/malis/frontend

1. Copia la carpeta [deploy/](deploy/) a tu servidor.
2. Copia cada `enviroments/*.env.example` a `*.env` y rellénalo. Sirve cualquier
   proveedor OpenID Connect.
3. Copia `.env.example` a `.env`.
4. `docker compose up -d`, detrás de un proxy inverso con TLS (detalles al
   principio de [deploy/docker-compose.yml](deploy/docker-compose.yml)).

Las copias de seguridad, actualizaciones y mudanzas de servidor se explican en
[docs/operations.md](docs/operations.md) (en inglés).

## Marca

Los nombres, textos, categorías, dirección y colores son variables de entorno
`BRAND_*` ([ejemplo](deploy/enviroments/branding.env.example)); los logotipos van
en [branding/](branding/README.md). Para usar inglés o tus propios textos,
añade allí un `strings.json` ([languages](languages/README.md), en inglés).

## Estructura del proyecto

| Carpeta | Contenido |
|---|---|
| [backend/](backend/ReadME.md) | API en Go, migraciones, PDF y correo |
| [frontend/](frontend/ReadME.md) | App Angular y demo estática |
| [deploy/](deploy/) | ejemplo para producción |
| [scripts/](scripts/) | copia y restauración de la base de datos |

## Licencia

[GNU General Public License v3.0](LICENSE)
