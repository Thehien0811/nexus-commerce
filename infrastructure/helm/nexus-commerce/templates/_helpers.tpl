{{- define "nexus.labels" -}}
app.kubernetes.io/name: nexus-commerce
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "nexus.image" -}}
{{- $root := .root -}}
{{- printf "%s/%s:%s" $root.Values.global.imageRegistry .name (toString $root.Values.global.imageTag) -}}
{{- end }}

{{- define "nexus.namespace" -}}
{{- .Values.global.namespace | default "nexus" -}}
{{- end }}

{{- define "nexus.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- .Values.serviceAccount.name -}}
{{- else -}}
default
{{- end -}}
{{- end }}
