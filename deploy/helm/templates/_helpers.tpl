{{/* vim: set filetype=mustache: */}}
{{/*
The base name of every resource and of the selector label app. It was the
chart name until 1.0; the chart is published as cert-manager-webhook-all-inkl
since 1.1, but the selector is immutable and resource names are covered by the
versioning promise, so the old name stays fixed here.
*/}}
{{- define "allinkl-webhook.baseName" -}}allinkl-webhook{{- end -}}

{{/*
Expand the name of the chart.
*/}}
{{- define "allinkl-webhook.name" -}}
{{- default (include "allinkl-webhook.baseName" .) .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "allinkl-webhook.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $name := default (include "allinkl-webhook.baseName" .) .Values.nameOverride -}}
{{- if contains $name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "allinkl-webhook.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Selector labels. The Deployment selector is immutable, so these stay the
labels the chart has always selected on; changing them breaks helm upgrade.
*/}}
{{- define "allinkl-webhook.selectorLabels" -}}
app: {{ include "allinkl-webhook.name" . }}
release: {{ .Release.Name }}
{{- end -}}

{{/*
Common labels: the app.kubernetes.io set plus the selector labels.
*/}}
{{- define "allinkl-webhook.labels" -}}
helm.sh/chart: {{ include "allinkl-webhook.chart" . }}
app.kubernetes.io/name: {{ include "allinkl-webhook.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{ include "allinkl-webhook.selectorLabels" . }}
{{- end -}}

{{/*
Whether to render the PodDisruptionBudget.
*/}}
{{- define "allinkl-webhook.pdbEnabled" -}}
{{- if or .Values.podDisruptionBudget.enabled (gt (int .Values.replicaCount) 1) -}}true{{- end -}}
{{- end -}}

{{- define "allinkl-webhook.selfSignedIssuer" -}}
{{ printf "%s-selfsign" (include "allinkl-webhook.fullname" .) }}
{{- end -}}

{{- define "allinkl-webhook.rootCAIssuer" -}}
{{ printf "%s-ca" (include "allinkl-webhook.fullname" .) }}
{{- end -}}

{{- define "allinkl-webhook.rootCACertificate" -}}
{{ printf "%s-ca" (include "allinkl-webhook.fullname" .) }}
{{- end -}}

{{- define "allinkl-webhook.servingCertificate" -}}
{{ printf "%s-webhook-tls" (include "allinkl-webhook.fullname" .) }}
{{- end -}}
