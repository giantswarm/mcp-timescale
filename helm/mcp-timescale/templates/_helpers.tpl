{{/*
Cut a Kubernetes name or label value to 63 characters and drop trailing
characters that are not alphanumeric. Names and label values must end on
[A-Za-z0-9]; the usual `trunc 63 | trimSuffix "-"` only handles a trailing
"-" and leaves a trailing "." (or "_") behind when the cut lands on one --
the API server then rejects every object that carries the value. Branch
builds trigger this through helm.sh/chart: app-build-suite versions the
chart <semver>-dev.<branch>.<date>.<time>.h<sha>, and for one branch-name
length per dot the 63rd character is a dot (giantswarm/mcp-timescale#7).
sprig's regexReplaceAll takes (regex, input, replacement), so the input is
passed explicitly instead of piped.
*/}}
{{- define "mcp-timescale.trunc63" -}}
{{- regexReplaceAll "[^A-Za-z0-9]+$" (trunc 63 .) "" -}}
{{- end -}}

{{- define "mcp-timescale.name" -}}
{{- include "mcp-timescale.trunc63" (default .Chart.Name .Values.nameOverride) -}}
{{- end -}}

{{- define "mcp-timescale.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- include "mcp-timescale.trunc63" .Values.fullnameOverride -}}
{{- else -}}
{{- $name := default .Chart.Name .Values.nameOverride -}}
{{- if contains $name .Release.Name -}}
{{- include "mcp-timescale.trunc63" .Release.Name -}}
{{- else -}}
{{- include "mcp-timescale.trunc63" (printf "%s-%s" .Release.Name $name) -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{- define "mcp-timescale.labels" -}}
app.kubernetes.io/name: {{ include "mcp-timescale.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
application.giantswarm.io/team: {{ index .Chart.Annotations "io.giantswarm.application.team" | quote }}
helm.sh/chart: {{ include "mcp-timescale.trunc63" (printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_") }}
{{- end -}}

{{- define "mcp-timescale.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mcp-timescale.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "mcp-timescale.serviceAccountName" -}}
{{- $sa := (default dict .Values.serviceAccount) -}}
{{- if $sa.create -}}
{{- default (include "mcp-timescale.fullname" .) $sa.name -}}
{{- else -}}
{{- default "default" $sa.name -}}
{{- end -}}
{{- end -}}

{{- define "mcp-timescale.image" -}}
{{- $tag := default .Chart.AppVersion .Values.image.tag -}}
{{- printf "%s:%s" .Values.image.repository $tag -}}
{{- end -}}

{{/*
The replica count: the deprecated replicas when set, else replicaCount.
*/}}
{{- define "mcp-timescale.replicas" -}}
{{- if kindIs "invalid" .Values.replicas }}{{ .Values.replicaCount }}{{ else }}{{ .Values.replicas }}{{ end -}}
{{- end -}}

{{/*
The platform identity contract (global.identity), an empty dict when absent.
*/}}
{{- define "mcp-timescale.globalIdentity" -}}
{{- dig "identity" (dict) (.Values.global | default dict) | toJson }}
{{- end -}}

{{/*
The OAuth settings the chart renders, as JSON. Each comes from the shared
layout (oauth.resourceServer, oauth.authorizationServer), else from the
deprecated key it replaces, else from global.identity:
  issuer            authorizationServer.issuer, issuerURL, https://<fullname>.<global.domain>
  provider          authorizationServer.upstream.type, provider, global.identity.type, dex
  upstreamIssuer    authorizationServer.upstream.issuer, dex.issuerURL, global.identity.issuerUrl
  clientID          authorizationServer.upstream.client.id (a value), else
  clientIDSecret    dex.clientIDSecretRef (a Secret key), else global.identity.clientId
  clientSecret      authorizationServer.upstream.client.secretKeyRef, dex.clientSecretSecretRef,
                    global.identity.existingSecret (key <provider>-client-secret)
  upstreamCA        authorizationServer.upstream.certificateAuthority.secretKeyRef
  trustedIssuers    resourceServer.trustedIssuers
  redirectSchemes   authorizationServer.dynamicClientRegistration.trustedRedirectSchemes, trustedRedirectSchemes
  encryptionKey     authorizationServer.storage.encryptionKey.secretKeyRef, encryptionKeySecretRef
  sessionIDHMACKey  authorizationServer.sessionIDHMACKey.secretKeyRef, sessionIDHMACKeySecretRef
  storage           storage.kind when set, else authorizationServer.storage.type
  valkey            address and password from the new key, else storage.valkey;
                    tls from storage.valkey.tls when set, else the new key
A mount is {volume, secret or configMap, key, dir}; a file is dir/key.
*/}}
{{- define "mcp-timescale.oauth" -}}
{{- $o := .Values.oauth -}}
{{- $as := $o.authorizationServer -}}
{{- $up := $as.upstream -}}
{{- $rs := $o.resourceServer -}}
{{- $g := include "mcp-timescale.globalIdentity" . | fromJson -}}
{{- $domain := dig "domain" "" (.Values.global | default dict) -}}
{{- $derived := "" -}}
{{- if $domain }}{{ $derived = printf "https://%s.%s" (include "mcp-timescale.fullname" .) $domain }}{{ end -}}
{{- $r := dict "authorizationServer" $as.enabled "mounts" list -}}
{{- $_ := set $r "issuer" ($as.issuer | default $o.issuerURL | default $derived) -}}
{{- $provider := $up.type | default $o.provider | default (dig "type" "" $g) | default "dex" -}}
{{- $_ = set $r "provider" $provider -}}
{{- $_ = set $r "upstreamIssuer" ($up.issuer | default $o.dex.issuerURL | default (dig "issuerUrl" "" $g)) -}}
{{- if $up.client.id -}}
{{- $_ = set $r "clientID" $up.client.id -}}
{{- else if $o.dex.clientIDSecretRef.name -}}
{{- $_ = set $r "clientIDSecret" (dict "name" $o.dex.clientIDSecretRef.name "key" ($o.dex.clientIDSecretRef.key | default "client-id")) -}}
{{- else -}}
{{- $_ = set $r "clientID" (dig "clientId" "" $g) -}}
{{- end -}}
{{- if $up.client.secretKeyRef.name -}}
{{- $_ = set $r "clientSecret" (dict "name" $up.client.secretKeyRef.name "key" ($up.client.secretKeyRef.key | default "client-secret")) -}}
{{- else if $o.dex.clientSecretSecretRef.name -}}
{{- $_ = set $r "clientSecret" (dict "name" $o.dex.clientSecretSecretRef.name "key" ($o.dex.clientSecretSecretRef.key | default "client-secret")) -}}
{{- else if dig "existingSecret" "" $g -}}
{{- $_ = set $r "clientSecret" (dict "name" (dig "existingSecret" "" $g) "key" (printf "%s-client-secret" $provider)) -}}
{{- end -}}
{{- if $up.certificateAuthority.secretKeyRef.name -}}
{{- $ca := dict "volume" "idp-ca" "secret" $up.certificateAuthority.secretKeyRef.name "key" ($up.certificateAuthority.secretKeyRef.key | default "ca.crt") "dir" "/etc/mcp-timescale/idp-ca" -}}
{{- $_ = set $r "upstreamCA" $ca -}}
{{- $_ = set $r "mounts" (append $r.mounts $ca) -}}
{{- end -}}
{{- $issuers := list -}}
{{- range $i, $entry := $rs.trustedIssuers -}}
{{- $out := omit $entry "certificateAuthority" -}}
{{- with $entry.certificateAuthority -}}
{{- $ca := dict "volume" (printf "trusted-issuer-ca-%d" $i) "dir" (printf "/etc/mcp-timescale/trusted-issuer-ca/%d" $i) -}}
{{- if .secretKeyRef -}}
{{- $_ := set $ca "secret" (required (printf "oauth.resourceServer.trustedIssuers[%d].certificateAuthority.secretKeyRef.name is required" $i) .secretKeyRef.name) -}}
{{- $_ = set $ca "key" (.secretKeyRef.key | default "ca.crt") -}}
{{- else -}}
{{- $_ := set $ca "configMap" (required (printf "oauth.resourceServer.trustedIssuers[%d].certificateAuthority needs secretKeyRef or configMapKeyRef" $i) (dig "configMapKeyRef" "name" "" .)) -}}
{{- $_ = set $ca "key" (dig "configMapKeyRef" "key" "" . | default "ca.crt") -}}
{{- end -}}
{{- $_ := set $out "caFile" (printf "%s/%s" $ca.dir $ca.key) -}}
{{- $_ = set $r "mounts" (append $r.mounts $ca) -}}
{{- end -}}
{{- $issuers = append $issuers $out -}}
{{- end -}}
{{- $_ = set $r "trustedIssuers" $issuers -}}
{{- if not $as.enabled -}}
{{- if not $issuers -}}
{{- fail "oauth.authorizationServer.enabled false accepts only trusted issuer tokens: set oauth.resourceServer.trustedIssuers" -}}
{{- end -}}
{{- if not $rs.authorizationServers -}}
{{- fail "oauth.authorizationServer.enabled false needs oauth.resourceServer.authorizationServers: MCP clients discover the authorization server from the protected resource metadata (RFC 9728), and this server then runs none" -}}
{{- end -}}
{{- end -}}
{{- with $as.dynamicClientRegistration.initialAccessToken.secretKeyRef -}}
{{- if .name -}}
{{- $m := dict "volume" "oauth-registration" "secret" .name "key" (.key | default "token") "dir" "/etc/mcp-timescale/oauth-registration" -}}
{{- $_ = set $r "initialAccessToken" $m -}}
{{- $_ = set $r "mounts" (append $r.mounts $m) -}}
{{- end -}}
{{- end -}}
{{- $_ = set $r "redirectSchemes" ($as.dynamicClientRegistration.trustedRedirectSchemes | default $o.trustedRedirectSchemes) -}}
{{- $st := $as.storage -}}
{{- $old := .Values.storage -}}
{{- if $st.encryptionKey.secretKeyRef.name -}}
{{- $_ = set $r "encryptionKey" $st.encryptionKey.secretKeyRef -}}
{{- else if $o.encryptionKeySecretRef.name -}}
{{- $_ = set $r "encryptionKey" $o.encryptionKeySecretRef -}}
{{- end -}}
{{- if $as.sessionIDHMACKey.secretKeyRef.name -}}
{{- $_ = set $r "sessionIDHMACKey" $as.sessionIDHMACKey.secretKeyRef -}}
{{- else if $o.sessionIDHMACKeySecretRef.name -}}
{{- $_ = set $r "sessionIDHMACKey" $o.sessionIDHMACKeySecretRef -}}
{{- end -}}
{{- $_ = set $r "storage" ($old.kind | default $st.type | default "memory") -}}
{{- $valkey := dict "address" ($st.valkey.address | default $old.valkey.address) -}}
{{- if $st.valkey.passwordSecretRef.name -}}
{{- $_ = set $valkey "password" $st.valkey.passwordSecretRef -}}
{{- else if $old.valkey.passwordSecretRef.name -}}
{{- $_ = set $valkey "password" $old.valkey.passwordSecretRef -}}
{{- end -}}
{{- $_ = set $valkey "tls" (ternary $st.valkey.tls $old.valkey.tls (kindIs "invalid" $old.valkey.tls)) -}}
{{- $_ = set $r "valkey" $valkey -}}
{{- toJson $r -}}
{{- end -}}

{{/*
The metrics port: the deprecated service.metricsPort when set, else
observability.metrics.port.
*/}}
{{- define "mcp-timescale.metricsPort" -}}
{{- if kindIs "invalid" .Values.service.metricsPort }}{{ .Values.observability.metrics.port }}{{ else }}{{ .Values.service.metricsPort }}{{ end -}}
{{- end -}}

{{/*
The OTLP trace export, as JSON: observability.otel when its endpoint is set;
else the deprecated otel.endpoint with otel.protocol and no sampler or
resource attributes; else {}.
*/}}
{{- define "mcp-timescale.otel" -}}
{{- $new := .Values.observability.otel -}}
{{- if $new.endpoint -}}
{{- toJson (merge (dict "full" true) $new) -}}
{{- else if .Values.otel.endpoint -}}
{{- toJson (dict "endpoint" .Values.otel.endpoint "protocol" (.Values.otel.protocol | default "http/protobuf")) -}}
{{- else -}}
{}
{{- end -}}
{{- end -}}

{{/*
The HTTPRoute, as JSON: each field from httpRoute, else from the deprecated
gatewayAPI block.
*/}}
{{- define "mcp-timescale.httpRoute" -}}
{{- $n := .Values.httpRoute -}}
{{- $o := .Values.gatewayAPI -}}
{{- $nb := $n.backendTrafficPolicy -}}
{{- $ob := $o.backendTrafficPolicy -}}
{{- $r := dict
  "enabled" (or $n.enabled $o.enabled)
  "parentRefs" ($n.parentRefs | default $o.httpRoute.parentRefs)
  "hostnames" ($n.hostnames | default $o.httpRoute.hostnames)
  "labels" ($n.labels | default $o.httpRoute.labels)
  "annotations" ($n.annotations | default $o.httpRoute.annotations)
  "backendTrafficPolicy" (dict
    "enabled" (or $nb.enabled $ob.enabled)
    "timeout" ($ob.timeout | default $nb.timeout | default "0s")
    "labels" ($nb.labels | default $ob.labels)
    "annotations" ($nb.annotations | default $ob.annotations)) -}}
{{- toJson $r -}}
{{- end -}}
