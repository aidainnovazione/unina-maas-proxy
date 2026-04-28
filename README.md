# maas-proxy

API gateway for the MaaS (Mobility as a Service) platform. Sits in front of the back-end Go microservices (`trip-manager`, `notification-manager`, `ticket-manager`, `poi-manager`, `car-pooling`, OTP, …) and provides:

- **OAuth2 / OIDC authentication** via [Casdoor](https://casdoor.org/) (or any OIDC provider) — JWT validation against a JWKS endpoint, `Authorization: Bearer <token>` propagated to upstream services.
- **Configurable upstream routing** — declared per-client in `configuration.yaml`, with per-route auth and skip-paths.
- **Geocoding façade** — switchable between Nominatim (free) and Google Maps Places.
- **Calendar provider proxy** — Microsoft Graph OAuth flow for calendar integration.
- **Static UI hosting** — serves the bundled web client and exposes runtime config to it via `/api/config`.

## Tech stack

- Go 1.24
- [Echo](https://echo.labstack.com/) HTTP framework
- [Casdoor Go SDK](https://github.com/casdoor/casdoor-go-sdk) for token introspection
- Zap logging
- [goreleaser](https://goreleaser.com/) for release builds

## Repository layout

```
cmd/
  main.go               Service entrypoint
  res/configuration.yaml  Default config (placeholders only — see Configuration)
  assets/                Bundled static assets (logos, icons, etc.)
docker/
  Dockerfile
  res/configuration.yaml  Docker-specific config overlay
internal/
  config/                Config loader (Viper)
  controllers/           HTTP routing, upstream proxying
  middleware/            Auth, logging, CORS
pkg/
  casdoor/               Casdoor JWT verification helpers
  logger/                Zap wrappers
proxy.http               Example HTTP requests (REST Client)
.goreleaser.yaml         Release build config
Makefile                 Build targets
```

## Quickstart

```bash
# 1. Configure
cp .env.example .env
# fill in your Casdoor client_id, client_secret, base URL

# 2. Edit cmd/res/configuration.yaml — replace REPLACE_ME for clientId/clientSecret
#    and set the Casdoor URLs to your provider.

# 3. Run upstream services (see ../maas-go for trip-manager / notification-manager / …)

# 4. Build and run the proxy
go build -o maas-proxy ./cmd
./maas-proxy
```

The proxy listens on port `8080` by default. Configure CORS origins via `service.allowedOrigins` in `configuration.yaml`.

## Configuration

`cmd/res/configuration.yaml` is loaded at startup. Key sections:

| Section | Purpose |
|---|---|
| `service` | Bind address, port, allowed CORS origins, TLS, static-file path |
| `authentication.oauth2` | Casdoor / OIDC: issuer, JWKS, login/logout/token endpoints, `clientId`, `clientSecret`, `organization`, `applicationName` |
| `map` | Initial map view + base tile layer for the bundled client |
| `geocodingProvider` | `nominatim` (default) or `google` |
| `geocoding.nominatim` / `geocoding.googleMaps` | Provider-specific config (Google requires an API key) |
| `calendarProviders.microsoft` | OAuth client config for Microsoft Calendar integration |
| `deepLinks` | App-level deep-link URLs surfaced through `/api/config` |
| `clients` | **Upstream service routing.** Each entry declares `url`, `pathPrefix`, `authentication: true/false`, and optional `skipPaths` |
| `features` | Feature flags surfaced to the client |
| `uiSettings` | Logos / favicon paths |

### Adding a new upstream

```yaml
clients:
  my-new-service:
    url: "http://localhost:9099"
    pathPrefix: "/myservice"
    authentication: true        # require a valid Casdoor JWT
    skipPaths:
      - "/myservice/api/v1/health"
```

Requests to `<proxy>/myservice/...` will be forwarded to `http://localhost:9099/...` with the `Authorization` header preserved.

## Development

```bash
make release        # goreleaser snapshot build
make publish        # goreleaser publish (skips validate/announce)
```

A small request collection is in [`proxy.http`](./proxy.http) — replace the placeholder `client_id`/`client_secret`/credentials with your own.

## License

See [`LICENSE`](./LICENSE) (add one before publishing).
