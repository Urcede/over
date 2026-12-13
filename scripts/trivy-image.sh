#!/usr/bin/env bash

set -euo pipefail

# Путь к Docker-образу в формате tar
IMAGE_ARCHIVE="${1:?Укажи путь к архиву Docker-образа}"

# Проверяем наличие архива
if [[ ! -s "$IMAGE_ARCHIVE" ]]; then
    echo "Архив отсутствует или пуст"
    exit 1
fi

# Поддерживаемая архитектура
if [[ "$(uname -m)" != "x86_64" ]]; then
    echo "Этот скрипт рассчитан на Linux x86_64"
    exit 1
fi

# Фиксированная версия Trivy
TRIVY_VERSION="0.77.0"

# SHA256 официального архива
TRIVY_SHA256="c9504e6ff8184b91e8e7266c84ad8538f76347f1e5488e07cb083855883cd9a6"

# Временный каталог
WORKDIR=$(mktemp -d)

# Удаление временных файлов при завершении
trap 'rm -f -- "$WORKDIR/trivy" "$WORKDIR/trivy.tar.gz"; rmdir -- "$WORKDIR"' EXIT

echo "Downloading Trivy ${TRIVY_VERSION}"

curl -fsSL --retry 3 --max-time 180 \
    "https://github.com/aquasecurity/trivy/releases/download/v${TRIVY_VERSION}/trivy_${TRIVY_VERSION}_Linux-64bit.tar.gz" \
    -o "$WORKDIR/trivy.tar.gz"

echo "Verifying SHA256"

echo "$TRIVY_SHA256  $WORKDIR/trivy.tar.gz" \
    | sha256sum -c -

# Извлекаем исполняемый файл
tar -xzf "$WORKDIR/trivy.tar.gz" \
    -C "$WORKDIR" trivy

# Проверяем версию
"$WORKDIR/trivy" --version

echo "Starting Docker image security scan"

# Проверяем зависимости образа
"$WORKDIR/trivy" image \
    --input "$IMAGE_ARCHIVE" \
    --scanners vuln \
    --severity HIGH,CRITICAL \
    --exit-code 42 \
    --timeout 8m \
    --no-progress

echo "Security scan passed"
