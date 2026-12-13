#!/usr/bin/env bash
# What shared/check.sh runs for this site alone: the page about the Helm values matches the chart in deploy/helm.
set -euo pipefail
"$(dirname "$0")/values-reference.py"
