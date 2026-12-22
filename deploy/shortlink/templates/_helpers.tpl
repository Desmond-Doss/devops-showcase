{{- define "shortlink.selector" -}}
app.kubernetes.io/name: shortlink
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "shortlink.labels" -}}
{{ include "shortlink.selector" . }}
app.kubernetes.io/part-of: devops-showcase
{{- end }}
