# Sneak Link

A lightweight, open‑source tool for secure link-based access control with **built-in observability and monitoring features**.  
After verifying a URL "knock" on a shared link, Sneak Link issues a cookie that grants access to a protected service. No IP whitelisting required.

**Supports NextCloud, Immich, Paperless-ngx, Seafile and Photoprism**, plus any number of [custom services](#custom-services) configured through environment variables.

## Key features

- URL‑knocking trigger to initiate and verify access
- Token stored in cookie for session validation*
- Rate limiting and security event tracking
- No IP whitelisting required

*Paperless serves the document directly on the share URL - no session is granted, direct access restricted to paths with /share/-prefix

### **Built-in observability**
- **Real-time web dashboard** with system metrics and analytics
- **Prometheus metrics endpoint** for monitoring integration
- **Historical data tracking** with SQLite persistence
- **Session analytics** and request logging

### **Easy deployment**
- Minimal dependencies and simple setup
- Docker support with pre-built images
- Extensible architecture for additional services

## Dashboard and metrics

Sneak Link includes a simple monitoring dashboard that provides real-time insights into your system's performance, security events, and user activity.

![Sneak Link Dashboard](dashboard-screenshot.png)

**Dashboard features:**
- Real-time system metrics
- Active session tracking with geolocation data
- Dark/light mode support for comfortable viewing

**Prometheus integration:**
- Standard Prometheus metrics format at `/metrics` endpoint
- HTTP request metrics (count, duration, status codes)
- Security and rate limiting metrics
- Service-specific validation tracking
- System uptime and performance monitoring
- Ready for Grafana dashboards and alerting

## Usage scenario

You want to share content from your self-hosted services (photos, documents, files) with external users, family, friends, or clients, without requiring them to set up VPNs or exposing your services directly to the internet.

### Network setup

**Local network:**
- eg. `nextcloud.yourdomain.com` resolves to internal services via local DNS
- your self-hosted service responds to web traffic to that domain name

**Public internet:**
- eg. `nextcloud.yourdomain.com` resolves to your public IP
- sneak-link responds to web traffic to that domain name
- sneak-link is configured to proxy traffic to your private services based on hostname using local DNS

### Access flow

1. **Create share links**: You create share links in your services for content you want to share:
   - NextCloud: `/s/AbCdEf123` (shared folder or file)
   - Immich: `/share/XyZ789` (photo album)
   - Paperless-ngx: `/share/secret123` (specific document)
   - Seafile `"/f/AbCdEf123", "/d/AbCdEf123", "/u/d/AbCdEf123"`
   - Photoprism: `/s/k2yta5ims0` (photo collection)

2. **URL knocking**: You send the complete URL to someone who needs access:
   - `https://nextcloud.yourdomain.com/s/AbCdEf123`
   - `https://immich.yourdomain.com/share/XyZ789`
   - `https://paperless.yourdomain.com/share/secret123`
   - `https://photoprism.yourdomain.com/s/k2yta5ims0`

3. **Validation**: When recipients click the link:
   - sneak-link receives the request and identifies the service by hostname
   - Validates the share exists by checking if your private service returns HTTP status 200
   - If the share doesn't exist (HTTP status 404 or 401), access is denied
   - Rate limiting prevents brute force attempts on share URLs

4. **Access granted**: For valid shares:
   - NextCloud/Immich/Seafile/Photoprism: sneak-link issues a service-specific cookie for full app access
   - Paperless-ngx: Direct proxy without cookies (single-request access only)
   - User is transparently proxied to your service instance

### Security benefits

- **No IP whitelisting**: External users don't need static IPs or VPN access
- **Valid shares only**: Only existing share links grant access
- **Rate limiting**: Prevents brute force attacks on share URLs
- **Session management**: Cookie-based access with configurable expiration
- **Private network**: NextCloud and Immich remains on private network, not directly exposed

This approach enables secure external sharing from your self-hosted services without compromising security or requiring technical expertise from recipients.

## Quick start

### Prerequisites
- NextCloud, Immich, Paperless, Seafile, and/or Photoprism instance running on your private network
- Domain name with split-brain DNS control
- Docker installed

### Running with Docker

1. Generate a secure signing key:
   ```bash
   SIGNING_KEY=$(pwgen -n 32 1)
   ```

2. Run sneak-link using the pre-built image:
   ```bash
   docker run -d \
     --name sneak-link \
     -p 8080:8080 \
     -p 9090:9090 \
     -p 3000:3000 \
     -v sneak-link-data:/data \
     -e NEXTCLOUD_URL=https://nextcloud.yourdomain.com \
     -e IMMICH_URL=https://immich.yourdomain.com \
     -e PAPERLESS_URL=https://paperless.yourdomain.com \
     -e SEAFILE_URL=https://seafile.yourdomain.com \
     -e PHOTOPRISM_URL=https://photoprism.yourdomain.com \
     -e SIGNING_KEY=$SIGNING_KEY \
     ghcr.io/felixandersen/sneak-link:latest
   ```

3. Configure your reverse proxy to forward public HTTPS traffic to port 8080

**Note**: sneak-link runs the proxy service on HTTP internally (port 8080). A reverse proxy (nginx, Caddy, Traefik, etc.) must handle HTTPS termination and forward HTTP traffic to sneak-link.

That's it!

## Configuration

### Environment variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `NEXTCLOUD_URL` | No* | - | NextCloud instance URL |
| `IMMICH_URL` | No* | - | Immich instance URL |
| `SEAFILE_URL` | No* | - | Seafile instance URL |
| `PAPERLESS_URL` | No* | - | Paperless-ngx instance URL |
| `PHOTOPRISM_URL` | No* | - | Photoprism instance URL |
| `CUSTOM_<NAME>_URL` | No* | - | A custom service; see [Custom services](#custom-services) |
| `SIGNING_KEY` | Yes | - | Secret key for signing authentication tokens |
| `LISTEN_PORT` | No | 8080 | Port for the HTTP server |
| `COOKIE_MAX_AGE` | No | 86400 | Cookie expiration time in seconds |
| `RATE_LIMIT_REQUESTS` | No | 10 | Maximum requests per IP per window |
| `RATE_LIMIT_WINDOW` | No | 300 | Rate limiting window in seconds |
| `LOG_LEVEL` | No | info | Log level (debug, info, warn, error) |
| `METRICS_PORT` | No | 9090 | Port for Prometheus metrics endpoint |
| `DASHBOARD_PORT` | No | 3000 | Port for web dashboard |
| `DB_PATH` | No | /data/sneak-link.db | SQLite database path for metrics storage |
| `METRICS_RETENTION_DAYS` | No | 30 | Data retention period in days |

*At least one service URL must be configured. Each service needs its own hostname, since requests are routed by `Host` header.

### Custom services

Any web app whose share links live under a known path prefix can be protected without code changes. Define one group of variables per service. `<NAME>` is uppercase letters and digits only, and its lowercase form is the service's label in logs, metrics and the dashboard. You can define as many groups as you like.

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `CUSTOM_<NAME>_URL` | Yes | - | Service URL; its hostname is the routing key |
| `CUSTOM_<NAME>_SHARE_PATHS` | Yes | - | Comma-separated path prefixes that count as share knocks, e.g. `/s/,/share/` |
| `CUSTOM_<NAME>_VALIDATE_METHOD` | No | `status` | How a knock is checked against the service: `status`, `head`, `get` or `text` |
| `CUSTOM_<NAME>_VALID_STATUSES` | No | `200` | Comma-separated status codes that mean "valid share" |
| `CUSTOM_<NAME>_FULL_ACCESS_AFTER_KNOCK` | No | `true` | `true`: a valid knock sets a cookie that grants access to the whole app. `false`: only share paths are ever proxied |
| `CUSTOM_<NAME>_TEXT_FOR_VALID_SHARE` | With `text` | - | Comma-separated strings; the share is valid if the response body contains any of them |

Validation methods:

- `status`: `GET` the share path **without following redirects** and accept it if the status is in `VALID_STATUSES`. Use this for apps that answer a valid link with a redirect (set `VALID_STATUSES=302`).
- `head` / `get`: `HEAD` / `GET` the share path, following redirects, and check the final status.
- `text`: `GET` the share path and look for one of `TEXT_FOR_VALID_SHARE` in the body, for apps that return 200 even for missing shares.

Example: one app that redirects valid share links, and one that needs a body check:

```bash
CUSTOM_VIEWER_URL=https://viewer.yourdomain.com
CUSTOM_VIEWER_SHARE_PATHS=/s/
CUSTOM_VIEWER_VALID_STATUSES=302

CUSTOM_WIKI_URL=https://wiki.yourdomain.com
CUSTOM_WIKI_SHARE_PATHS=/share/
CUSTOM_WIKI_VALIDATE_METHOD=text
CUSTOM_WIKI_TEXT_FOR_VALID_SHARE=shared-page
```

Sneak Link refuses to start if a `CUSTOM_*` variable is misspelled, a name clashes with a built-in service, or two services share a hostname.

### Observability endpoints

- **Dashboard**: `http://your-host:3000/` - Web interface for monitoring and analytics
- **Metrics**: `http://your-host:9090/metrics` - Prometheus-compatible metrics endpoint
- **Health Check**: `http://your-host:9090/health` - Service health status

The SQLite database stores historical data at the configured `DB_PATH` and can be mounted as a volume in Docker for persistence.

## Security considerations

⚠️ **Use at your own discretion. This is new software and has not been widely used in production yet.**

- **Share URL Security**: Relies on your self-hosted service generating cryptographically secure random share URLs. Weak entropy or other vulnerabilities in the share URLs compromises the security model.
- **Rate Limiting**: IP-based rate limiting can be bypassed with distributed attacks. Consider additional protection at the reverse proxy level.
- **Session Management**: Cookies persist until expiration even if the original NextCloud or Immich share is deleted. No automatic session invalidation.
- **Session Isolation**: After accessing a valid share link, users gain full access to the service's login portal and can potentially access other content. Sneak Link does not implement service-specific session isolation or access controls beyond the initial share validation.
- **Cookie Compliance**: Uses cookies for authentication. Consider privacy laws (GDPR, etc.) if deploying for business use or public access.
- **Logging Privacy**: Access logs contain IP addresses and usage patterns. Implement appropriate log retention and privacy policies.

## Logging

sneak-link outputs structured JSON logs with the following event types:

- **access**: HTTP request logs with IP, method, path, status, duration
- **security**: Security events like rate limiting, invalid tokens, unauthorized access
- **validation**: Share validation attempts with results

Example log output:
```json
{"level":"info","msg":"HTTP request","time":"2024-01-01T12:00:00Z","type":"access","ip":"1.2.3.4","method":"GET","path":"/s/AbCdEf123","status":200,"duration":45}
{"level":"warn","msg":"Security event","time":"2024-01-01T12:00:01Z","type":"security","event":"rate_limit_exceeded","ip":"1.2.3.4","details":"requests: 11, window: 5m0s"}
```
