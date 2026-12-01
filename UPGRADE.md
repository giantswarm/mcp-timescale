# Upgrade notes

What an operator has to do or decide when upgrading, newest first. The
release notes on GitHub list every change; this file covers the actions.

A section is headed with the version that ships it (`## 0.10.0 — <title>`).
A pull request that adds notes heads them `## Next — <title>`; the release
renames each `Next` to its version.

## Next — chart values on model-manager's layout

The chart takes the value names of the other MCP servers. The old names keep
working, deprecated, for this release; an installation that sets only old names
renders the same manifests. Move to the new names before the release that
removes the old ones.

| Old | New |
|---|---|
| `oauth.issuerURL` | `oauth.authorizationServer.issuer` |
| `oauth.provider` | `oauth.authorizationServer.upstream.type` |
| `oauth.dex.issuerURL` | `oauth.authorizationServer.upstream.issuer` |
| `oauth.dex.clientIDSecretRef` | `oauth.authorizationServer.upstream.client.id` (a value) |
| `oauth.dex.clientSecretSecretRef` | `oauth.authorizationServer.upstream.client.secretKeyRef` |
| `oauth.trustedAudiences` | `oauth.resourceServer.trustedIssuers` |
| `oauth.encryptionKeySecretRef` | `oauth.authorizationServer.storage.encryptionKey.secretKeyRef` |
| `storage.kind`, `storage.valkey.*` | `oauth.authorizationServer.storage.type`, `.valkey.*` |
| `otel.*` | `observability.otel.*` |
| `service.metricsPort` | `observability.metrics.port` |
| `gatewayAPI.*` | `httpRoute.*` |
| `replicas` | `replicaCount` |

- **Trusted issuers and a private Dex.** `oauth.trustedAudiences` lets the sign-in
  provider's issuer host resolve to a private address. A `trustedIssuers` entry
  gets no such allowance: list a private JWKS host in the entry, or every
  forwarded token is refused with 401.

  ```yaml
  oauth:
    resourceServer:
      trustedIssuers:
        - issuer: https://dex.example.internal
          jwksURI: https://dex.example.internal/keys
          audiences: [mcp-timescale]
          openIDProvider: true
          allowPrivateIPJWKSHosts: [dex.example.internal]
  ```

- **No authorization server of its own.** When every caller brings a token from a
  trusted issuer, as muster does by forwarding or exchanging the person's ID
  token, set `oauth.authorizationServer.enabled: false` and list that issuer in
  `oauth.resourceServer.authorizationServers`. The Dex client, its secret and the
  encryption key are then not needed. `oauth.authorizationServer.issuer` stays
  set: it is the server's public URL.
- **Stateless endpoint.** `/mcp` hands out no `Mcp-Session-Id`; any replica
  answers any request.
- **Probes and metrics.** `/healthz` and `/readyz` moved to the MCP port.
  `/metrics` is served by the OpenTelemetry Prometheus exporter on
  `observability.metrics.port` (default 9091). `--metrics-addr` and
  `METRICS_ADDR` have no effect.
- **Browser and proxy access.** `/mcp` refuses cross-origin browser requests and,
  on a loopback listener, a foreign `Host`. A proxy in the same pod that keeps the
  public host needs `mcp.allowedHosts`; a web application on another origin
  needs `mcp.allowedOrigins`.

## 0.8.9 — obsolete private-URL settings

Remove `oauth.allowPrivateURLs`: `true` fails chart rendering and startup. A Dex
on a private address needs no setting; see
[the migration instructions](docs/private-jwks-migration.md).
