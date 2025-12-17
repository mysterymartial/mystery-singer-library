#!/bin/bash
# Setup script to generate alertmanager.yml from template with environment variables

set -e

# Load environment variables from .env file
if [ -f ../.env ]; then
    export $(cat ../.env | grep -v '^#' | xargs)
fi

# Check if required variables are set
if [ -z "$ALERT_EMAIL" ] || [ -z "$ALERT_EMAIL_PASSWORD" ] || [ -z "$ALERT_SMTP_HOST" ]; then
    echo "Error: Required environment variables not set"
    echo "Please ensure .env file exists with ALERT_EMAIL, ALERT_EMAIL_PASSWORD, ALERT_SMTP_HOST"
    exit 1
fi

# Use envsubst to substitute environment variables in template
if command -v envsubst &> /dev/null; then
    envsubst < alertmanager.yml.template > alertmanager.yml
    echo "✅ Generated alertmanager.yml from template"
else
    echo "⚠️  envsubst not found. Using sed for substitution..."
    # Fallback to sed (less robust but works)
    sed "s|\${ALERT_EMAIL}|${ALERT_EMAIL}|g; s|\${ALERT_EMAIL_PASSWORD}|${ALERT_EMAIL_PASSWORD}|g; s|\${ALERT_SMTP_HOST}|${ALERT_SMTP_HOST}|g; s|\${ALERT_SMTP_PORT}|${ALERT_SMTP_PORT:-587}|g; s|\${ALERT_APP_NAME}|${ALERT_APP_NAME:-mystery-singer-library}|g" alertmanager.yml.template > alertmanager.yml
    echo "✅ Generated alertmanager.yml from template (using sed)"
fi

echo "✅ Alertmanager configuration ready!"



