# mcp-timescale

CIMD is enabled by default. DCR is deprecated by MCP 2026-07-28 and remains a
compatibility fallback; see the [OAuth registration guide](../../docs/oauth-client-registration.md).

Read-only MCP server for TimescaleDB and PostgreSQL databases, acting on the caller identity

**Homepage:** <https://github.com/giantswarm/mcp-timescale>

## Maintainers

| Name | Email | Url |
| ---- | ------ | --- |
| Giant Swarm |  | <https://giantswarm.io> |

## Source Code

* <https://github.com/giantswarm/mcp-timescale>

## Requirements

Kubernetes: `>=1.27.0-0`

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| image.repository | string | `"gsoci.azurecr.io/giantswarm/mcp-timescale"` | Image repository. |
| image.tag | string | `""` | Image tag; defaults to .Chart.AppVersion. |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| replicaCount | int | `1` | Replica count. One is enough with forwarded tokens (no OAuth state is shared); for more than one replica with interactive logins set oauth.authorizationServer.storage.type to valkey. |
| replicas | string | `nil` | Deprecated: use replicaCount. When set, it overrides replicaCount. |
| resources | object | `{"limits":{"cpu":"500m","memory":"512Mi"},"requests":{"cpu":"100m","memory":"128Mi"}}` | Container resources. requests and limits take any resource name, so a cluster policy that wants ephemeral-storage on pods with an emptyDir (the server's /tmp) can be satisfied from values (e.g. Kyverno's require-emptydir-requests-and-limits). |
| service.type | string | `"ClusterIP"` |  |
| service.port | int | `8080` |  |
| service.metricsPort | string | `nil` | Deprecated: use observability.metrics.port. When set, it overrides observability.metrics.port. |
| ingress.enabled | bool | `false` |  |
| ingress.className | string | `""` |  |
| ingress.host | string | `""` |  |
| ingress.tls.enabled | bool | `false` |  |
| ingress.tls.secretName | string | `""` |  |
| databases | list | `[]` | Databases the server may connect to. Each entry becomes one database in databases.yaml; credentials come from a Secret mounted read-only (for a Zalando postgres-operator cluster that is the <role>.<cluster>.credentials.postgresql.acid.zalan.do Secret of a reader role). Optional keys: description, port (5432), sslmode (require), sslRootCertSecretRef {name, key} for verify-ca/verify-full, allowedGroups, allowedUsers (empty = every authenticated caller), maxRows (500, max 5000), statementTimeout (30s), maxConnections (4), insert {tables: [schema.table], secretRef {name, usernameKey, passwordKey}, host, port} to enable timescale_insert_row on the listed tables through a role that may only INSERT into them (host and port default to the database's, set host to the primary when the reads go to a replica). |
| mcp | object | `{"allowedHosts":[],"allowedOrigins":[]}` | MCP transport settings. |
| mcp.allowedHosts | list | `[]` | Host header values the server is reached by besides loopback (MCP_ALLOWED_HOSTS). Once set, every request's Host must be listed: name the public host when a proxy in the same pod forwards to a loopback listener and keeps the original Host. |
| mcp.allowedOrigins | list | `[]` | Browser origins (scheme://host[:port]) allowed to call the MCP endpoint besides its own (MCP_ALLOWED_ORIGINS). |
| oauth.enabled | bool | `true` |  |
| oauth.resourceServer.resource | string | `""` | Protected resource identifier (OAUTH_RESOURCE); defaults to the issuer. |
| oauth.resourceServer.additionalResources | list | `[]` | Further protected resources (OAUTH_ADDITIONAL_RESOURCES). |
| oauth.resourceServer.authorizationServers | list | `[]` | Authorization servers advertised in the protected resource metadata (OAUTH_AUTHORIZATION_SERVERS). Required with authorizationServer.enabled false. |
| oauth.resourceServer.trustedIssuers | list | `[]` | Issuers whose JWTs /mcp accepts besides this server's own tokens (OAUTH_TRUSTED_ISSUERS). certificateAuthority mounts a CA for the JWKS. |
| oauth.resourceServer.requireResourceAccessTokens | bool | `false` | Accept only access tokens issued for this resource (OAUTH_REQUIRE_RESOURCE_ACCESS_TOKENS). |
| oauth.authorizationServer.enabled | bool | `true` | Run the /oauth/* endpoints. false accepts only trustedIssuers tokens (OAUTH_ENABLE_AUTHORIZATION_SERVER=false). |
| oauth.authorizationServer.issuer | string | `""` | This server's issuer, its own /oauth/* base (OAUTH_ISSUER). Defaults to https://<fullname>.<global.domain>. |
| oauth.authorizationServer.upstream.type | string | `""` | Provider people sign in with; defaults to global.identity.type, then dex. |
| oauth.authorizationServer.upstream.issuer | string | `""` | Dex issuer (OAUTH_DEX_ISSUER_URL); defaults to global.identity.issuerUrl. |
| oauth.authorizationServer.upstream.client.id | string | `""` | Client ID at the provider; defaults to global.identity.clientId. |
| oauth.authorizationServer.upstream.client.secretKeyRef | object | `{"key":"client-secret","name":""}` | Secret holding the client secret; defaults to global.identity.existingSecret, key <type>-client-secret. |
| oauth.authorizationServer.upstream.certificateAuthority | object | `{"secretKeyRef":{"key":"ca.crt","name":""}}` | CA bundle for the provider (OAUTH_DEX_CA_FILE). |
| oauth.authorizationServer.dynamicClientRegistration.enabled | bool | `true` | Dynamic Client Registration (OAUTH_ENABLE_DYNAMIC_CLIENT_REGISTRATION). |
| oauth.authorizationServer.dynamicClientRegistration.initialAccessToken | object | `{"secretKeyRef":{"key":"token","name":""}}` | Initial access token required to register (OAUTH_INITIAL_ACCESS_TOKEN_FILE). |
| oauth.authorizationServer.dynamicClientRegistration.trustedRedirectSchemes | list | `[]` | URI schemes accepted at public client registration without a registration access token, e.g. cursor, vscode (OAUTH_TRUSTED_REDIRECT_SCHEMES). |
| oauth.authorizationServer.clientIDMetadataDocuments.enabled | bool | `true` | Client ID Metadata Documents (OAUTH_ENABLE_CLIENT_ID_METADATA_DOCUMENTS). |
| oauth.authorizationServer.sessionIDHMACKey | object | `{"secretKeyRef":{"key":"session-id-hmac-key","name":""}}` | 32-byte HMAC key for derived session IDs (OAUTH_SESSION_ID_HMAC_KEY); unset, mcp-oauth derives them with SHA-256. |
| oauth.authorizationServer.storage.type | string | `"memory"` | OAuth state store. memory: per-pod, lost on restart, not shared across replicas, sufficient when clients arrive with forwarded tokens. valkey: required for more than one replica with interactive logins. |
| oauth.authorizationServer.storage.valkey.address | string | `""` | Valkey address (OAUTH_VALKEY_ADDR). |
| oauth.authorizationServer.storage.valkey.passwordSecretRef.name | string | `""` |  |
| oauth.authorizationServer.storage.valkey.passwordSecretRef.key | string | `"password"` |  |
| oauth.authorizationServer.storage.valkey.tls | bool | `true` | TLS to Valkey (OAUTH_VALKEY_TLS). |
| oauth.authorizationServer.storage.encryptionKey | object | `{"secretKeyRef":{"key":"encryption-key","name":""}}` | 32-byte AES-GCM key encrypting tokens at rest (OAUTH_ENCRYPTION_KEY), base64 or hex. Unset, tokens are stored in plaintext. |
| oauth.provider | string | `""` | Deprecated: use authorizationServer.upstream.type. |
| oauth.issuerURL | string | `""` | Deprecated: use authorizationServer.issuer. |
| oauth.audience | string | `""` | Deprecated, no effect. |
| oauth.scopes | list | `[]` | Deprecated, no effect. |
| oauth.allowInsecureHTTP | bool | `false` | Deprecated, no effect. |
| oauth.allowLocalhostRedirectURIs | bool | `false` | Deprecated and ignored. Native-app loopback redirect URIs are always accepted on any port (RFC 8252 section 7.3). Non-loopback redirect URIs require HTTPS unless an explicit redirect policy permits HTTP. Scheduled for removal in v0.9.0 or on 2027-02-17, whichever comes first. |
| oauth.allowPrivateIPJWKS | bool | `false` | Deprecated, no effect: the configured issuer host may resolve to a private address without it. |
| oauth.allowPrivateURLs | bool | `false` | Obsolete; true is rejected. The false compatibility value is scheduled for removal in v0.9.0 or on 2027-02-17, whichever comes first. |
| oauth.dex | object | `{"clientIDSecretRef":{"key":"client-id","name":""},"clientSecretSecretRef":{"key":"client-secret","name":""},"issuerURL":""}` | Deprecated: use authorizationServer.upstream.issuer and authorizationServer.upstream.client. |
| oauth.trustedAudiences | list | `[]` | Deprecated: use resourceServer.trustedIssuers. The Dex client IDs whose ID tokens are accepted when forwarded (OAUTH_TRUSTED_AUDIENCES). |
| oauth.trustedRedirectSchemes | list | `[]` | Deprecated: use authorizationServer.dynamicClientRegistration.trustedRedirectSchemes. |
| oauth.encryptionKeySecretRef | object | `{"key":"encryption-key","name":""}` | Deprecated: use authorizationServer.storage.encryptionKey. |
| oauth.sessionIDHMACKeySecretRef | object | `{"key":"session-id-hmac-key","name":""}` | Deprecated: use authorizationServer.sessionIDHMACKey. |
| storage | object | `{"kind":"","valkey":{"address":"","passwordSecretRef":{"key":"password","name":""},"tls":null}}` | Deprecated: use oauth.authorizationServer.storage. A kind, address, password or tls set here overrides the new key. |
| httpRoute.enabled | bool | `false` | Expose the service through a Gateway API HTTPRoute. |
| httpRoute.parentRefs | list | `[]` | parentRefs of the HTTPRoute (required when enabled). |
| httpRoute.hostnames | list | `[]` | Hostnames matched by the route. |
| httpRoute.annotations | object | `{}` | Annotations on the HTTPRoute. |
| httpRoute.labels | object | `{}` | Labels on the HTTPRoute. |
| httpRoute.backendTrafficPolicy | object | `{"annotations":{},"enabled":false,"labels":{},"timeout":"0s"}` | Envoy Gateway BackendTrafficPolicy on the route; 0s disables the request timeout that would otherwise cut long-lived MCP streams. |
| gatewayAPI | object | `{"backendTrafficPolicy":{"annotations":{},"enabled":false,"labels":{},"timeout":""},"enabled":false,"httpRoute":{"annotations":{},"hostnames":[],"labels":{},"parentRefs":[]}}` | Deprecated: use httpRoute. Values set here apply where httpRoute leaves them empty. |
| serviceMonitor.enabled | bool | `true` | Render a ServiceMonitor for the metrics port; also needs observability.metrics.enabled. |
| serviceMonitor.interval | string | `"30s"` |  |
| serviceMonitor.scrapeTimeout | string | `"10s"` |  |
| serviceMonitor.labels | object | `{}` |  |
| networkPolicy | object | `{"allowPublicHTTPS":true,"egressAllowlist":[],"enabled":false}` | NetworkPolicy permitting DNS and public HTTPS with OAuth enabled. Off by default because the databases and Dex are reached by DNS name and a NetworkPolicy cannot express that; when enabling it, allow TCP 5432 to the database namespaces and the private Dex endpoint. Example:   egressAllowlist:     - to:         - namespaceSelector:             matchLabels: {kubernetes.io/metadata.name: timescale-demo}       ports:         - protocol: TCP           port: 5432     - to:         - ipBlock: {cidr: 0.0.0.0/0}       ports:         - protocol: TCP           port: 443 |
| networkPolicy.allowPublicHTTPS | bool | `true` | Allow public TCP/443 for OAuth discovery and CIMD metadata when OAuth is enabled. |
| podDisruptionBudget | object | `{"enabled":false,"minAvailable":1}` | PodDisruptionBudget. Off by default because replicaCount is 1 (minAvailable 1 would block node drains); enable together with replicaCount >= 2. |
| autoscaling.enabled | bool | `false` |  |
| autoscaling.minReplicas | int | `2` |  |
| autoscaling.maxReplicas | int | `6` |  |
| autoscaling.targetCPUUtilizationPercentage | int | `70` |  |
| observability.otel.endpoint | string | `""` | OTLP endpoint traces are exported to. Empty exports nothing. |
| observability.otel.protocol | string | `"grpc"` | OTLP protocol. |
| observability.otel.headers | string | `""` | OTLP headers (OTEL_EXPORTER_OTLP_HEADERS). |
| observability.otel.resourceAttributes | string | `""` | Extra resource attributes, comma-separated key=value. |
| observability.otel.sampler | string | `"parentbased_traceidratio"` | Trace sampler (OTEL_TRACES_SAMPLER). |
| observability.otel.samplerArg | string | `"0.1"` | Sampler argument (OTEL_TRACES_SAMPLER_ARG). |
| observability.metrics.enabled | bool | `true` | Serve Prometheus metrics on GET /metrics of the metrics port, including mcp_server_operation_duration_seconds per tool. Off, OTEL_METRICS_EXPORTER=none. |
| observability.metrics.port | int | `9091` | Port of the metrics listener, apart from the MCP port so a route or the OAuth guard never covers it. |
| otel | object | `{"endpoint":"","protocol":"http/protobuf"}` | Deprecated: use observability.otel. With observability.otel.endpoint empty, an endpoint set here exports with this protocol and no sampler. |
| extraEnv | list | `[]` | Any additional non-secret env vars. |
| extraEnvFromSecretRefs | list | `[]` | Any Secret refs to mount as env vars ({envName, name, key}). |
| podSecurityContext.runAsNonRoot | bool | `true` |  |
| podSecurityContext.runAsUser | int | `65532` |  |
| podSecurityContext.runAsGroup | int | `65532` |  |
| podSecurityContext.fsGroup | int | `65532` |  |
| podSecurityContext.seccompProfile.type | string | `"RuntimeDefault"` |  |
| securityContext.runAsNonRoot | bool | `true` |  |
| securityContext.runAsUser | int | `65532` |  |
| securityContext.runAsGroup | int | `65532` |  |
| securityContext.readOnlyRootFilesystem | bool | `true` |  |
| securityContext.allowPrivilegeEscalation | bool | `false` |  |
| securityContext.capabilities.drop[0] | string | `"ALL"` |  |
| serviceAccount.create | bool | `true` |  |
| serviceAccount.name | string | `""` |  |
| serviceAccount.annotations | object | `{}` |  |
| serviceAccount.automountServiceAccountToken | bool | `false` | The server never talks to the Kubernetes API; no token is mounted. |
| nodeSelector | object | `{}` |  |
| tolerations | list | `[]` |  |
| affinity | object | `{}` |  |
| topologySpreadConstraints | list | `[]` |  |
| nameOverride | string | `""` |  |
| fullnameOverride | string | `""` |  |
