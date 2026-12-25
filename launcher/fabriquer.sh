#!/bin/bash
# Refait le launcher : textes, icône, puis le .exe Windows.
cd "$(dirname "$0")" && python3 outils/textes.py && (cd ressources && go run .) && GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -trimpath -o "sortie/Bundle Vice Launcher.exe" . && ls -la sortie
