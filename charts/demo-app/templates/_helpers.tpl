{{- define "demo.name" -}}
{{- default .Release.Name .Values.fullnameOverride -}}
{{- end -}}

{{- define "demo.selector" -}}
{{- $base := dict "app.kubernetes.io/name" .Chart.Name "app.kubernetes.io/instance" (include "demo.name" .) -}}
{{- toYaml (merge $base .Values.selectorLabels) -}}
{{- end -}}
