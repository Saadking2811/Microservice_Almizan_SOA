# Al Mizan — API Gateway (Microservices Edition)

A reverse-proxy API gateway for Al Mizan's microservices architecture. The gateway is the **single entry point** for all clients — it verifies identity and forwards requests to the appropriate service.

## Architecture

```
Client
  │
  ▼
API Gateway (:3000)          jwt verify + logging + rate limiting
  ├── /auth/*        →  Auth Service         (:3001)
  ├── /users/*       →  User Service         (:3002)
  └── /notifications/*  →  Notification Service (:3003)
```

### Responsibilities

| Concern | Owner |
|---|---|
| JWT verification | **Gateway** |
| Rate limiting | **Gateway** |
| Security headers | **Gateway** |
| Request/response logging | **Gateway** |
| Correlation IDs | **Gateway** |
| Business logic | **Each Service** |
| Role/permission enforcement | **Each Service** (gateway does coarse blocking only) |

### How identity is propagated

The gateway verifies the JWT once and forwards identity to services as **trusted headers** — services don't need their own JWT verification:

| Header | Value |
|---|---|
| `X-User-ID` | `sub` claim from JWT |
| `X-User-Role` | `role` claim from JWT |
| `X-User-Email` | `email` claim from JWT |
| `X-Request-ID` | Unique correlation ID |
| `X-Forwarded-By` | `al-mizan-gateway` |

## Project Structure

```
src/
├── config/
│   └── services.js      # Service registry — URLs, prefixes, public routes
├── middleware/
│   ├── auth.js          # JWT verification + role guard
│   ├── proxy.js         # Reverse proxy factory with error handling
│   └── logging.js       # requestId, httpLogger, errorLogger
├── routes/
│   └── index.js         # Wires auth + proxy per service
├── utils/
│   ├── jwt.js           # Token verification
│   └── logger.js        # Winston logger
└── server.js            # Express app entry point
```

## Getting Started

### Local development (without Docker)

```bash
npm install
cp .env.example .env    # configure your service URLs + JWT_SECRET

# Start your services (auth on :3001, user on :3002, notification on :3003)
npm run dev             # gateway on :3000
```

### With Docker Compose (includes stub services)

```bash
cp .env.example .env
docker compose up --build
```

The stub services respond with `{ service, path, method }` so you can test routing immediately without real services.

## Routing & Public Routes

Configure services and their public (unauthenticated) routes in `src/config/services.js`:

```js
auth: {
  url: process.env.AUTH_SERVICE_URL,
  prefix: '/auth',
  public: ['/login', '/register', '/refresh'],   // ← no JWT needed
}
```

## Adding a New Service

1. Add a new entry to `src/config/services.js`
2. Add `SERVICE_URL` to `.env.example`
3. Add the route in `src/routes/index.js`:

```js
router.use(
  services.myService.prefix,
  authenticate('myService'),
  createServiceProxy('myService', services.myService.url, services.myService.timeout)
);
```

## API Reference

### Gateway-owned endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/health` | None | Gateway health check |

### Proxied endpoints

| Prefix | Service | Auth Required |
|---|---|---|
| `/auth/*` | Auth Service | Only for non-public routes |
| `/users/*` | User Service | Yes |
| `/notifications/*` | Notification Service | Yes |

## Next Steps

- [ ] Add a Redis-backed token blocklist for logout/revocation
- [ ] Add per-user rate limiting (vs current global limit)
- [ ] Add a `/gateway/services` status endpoint that health-checks each service
- [ ] Add OpenTelemetry tracing for distributed request tracing across services
- [ ] Add circuit breaker (e.g. `opossum`) to fail fast when a service is down
