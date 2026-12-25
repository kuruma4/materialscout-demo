# MaterialScout Demo

Небольшой стек для поиска и сравнения предложений поставщиков: React + TypeScript frontend, Go REST API и PostgreSQL с детерминированными демо-данными.

## Docker Compose

Требуются Docker Desktop и Compose v2:

```bash
docker compose up --build
```

Откройте http://localhost:8080. Сервисы: PostgreSQL (`db`) с volume `postgres_data`, Go API (`backend`) и nginx frontend (`frontend`). Backend ждёт готовность БД, применяет `backend/migrations/001_init.sql` и `002_seed.sql` при старте. Healthchecks доступны для всех сервисов; API health: `/health`.

```bash
docker compose down       # остановить
docker compose down -v    # остановить и удалить демо-базу
```

## Локальная разработка

### API

Нужен PostgreSQL и переменные `DATABASE_URL` либо `PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGDATABASE`, `PGSSLMODE`:

```bash
cd backend
DATABASE_URL='postgres://materialscout:materialscout@localhost:5432/materialscout?sslmode=disable' go run ./cmd/server
```

API применяет миграции и seed из `backend/migrations` автоматически. Для другого расположения миграций задайте `MIGRATIONS_DIR`.

### Frontend

```bash
npm install
npm run dev
```

Vite проксирует `/api` и `/health` на `http://localhost:8080`. Production nginx делает тот же proxy к сервису `backend`.

Для офлайн-демо без API:

```bash
npm run build
```

После сборки `scripts/make-offline.mjs` сохраняет IIFE/classic-script режим, а `dist/index.html` можно открыть двойным кликом. Корневой `index.html` перенаправляет file-запросы в `dist`.

## REST API

- `GET /health` — состояние API и PostgreSQL.
- `GET /api/dashboard` — счётчики материалов, поставщиков, офферов и заявок.
- `GET /api/materials?q=` — поиск материалов.
- `GET /api/offers?q=` — предложения по материалу/спецификации.
- `POST /api/search` с `{ "query": "AISI 304" }` — поиск и запись в `search_history`.

SQL-запросы используют параметры; область демо намеренно ограничена поиском, dashboard и seed-данными.

## Технологии

- Frontend: React, TypeScript, Vite, Lucide React.
- Backend: Go, `net/http`, `database/sql`, драйвер PostgreSQL `lib/pq`.
- Данные: PostgreSQL 16, миграции SQL и повторно применяемый seed.
- Развёртывание: Docker Compose, отдельные Dockerfiles, nginx reverse proxy.
- Проверки: Go unit-тесты логики оценки, TypeScript typecheck и Vite production build.

## Ограничения демо

Название AI Search описывает целевой сценарий проекта. В этой версии реализован поиск по локальному каталогу и сравнению синтетических предложений; внешние сайты не опрашиваются, LLM не подключена, авторизации и production-hardening нет. Функция оценки предложения покрыта тестами, но текущая выдача API упорядочена по цене.

## Ожидания к вкладу в проект

Тестирование, документация, презентация и управление задачами важны, но сами по себе не являются самостоятельным функциональным модулем. Для оценки выше 3 участник должен реализовать и интегрировать работающий пользовательский сценарий или компонент backend/frontend/БД.
