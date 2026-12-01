# K8s AutoDeploy Platform

Веб-платформа автоматизированного развёртывания и управления приложениями в Kubernetes «в один клик».

## Архитектура репозитория
- `backend/` — REST API, оркестрация пайплайнов и модуль конвертации `docker-compose.yml` -> Kubernetes Manifests (Go).
- `frontend/` — Пользовательский веб-интерфейс управления деплоями и мониторинга (React + TypeScript + Vite).
- `deployments/` — Docker Compose для локальной инфраструктуры (PostgreSQL, MinIO) и Helm-чарты.
- `docs/` — Техническое задание и проектная документация.

## Локальный запуск для разработки

1. **Запуск инфраструктуры (БД и S3-хранилище):**
   ```bash
   docker compose -f deployments/docker-compose.dev.yml up -d