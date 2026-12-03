# To-Do App

REST API для управления пользователями и их задачами на Go. Позволяет создавать задачи, редактировать их, отмечать выполненными и получать статистику.

## Возможности

- Создание, просмотр, редактирование и удаление пользователей и задач.
- Фильтрация задач по пользователю и пагинация списков.
- Статистика: количество созданных и выполненных задач, процент выполнения и среднее время выполнения.
- Фильтрация статистики по пользователю и периоду.

## Стек

Go 1.26, PostgreSQL, pgx, net/http, Zap, validator, envconfig, Docker Compose, golang-migrate, Make.

## Структура проекта

- `cmd/todoapp` — точка входа приложения.
- `internal/core` — конфигурация, доменные модели, работа с БД, логирование и HTTP-сервер.
- `internal/features` — модули users, tasks и statistics.
- `migrations` — SQL-миграции базы данных.

В каждом модуле выделены слои transport (HTTP-обработчики), service (бизнес-логика) и repository (работа с базой данных). Реализованы валидация запросов, логирование, обработка ошибок и graceful shutdown.

## Запуск

Для запуска нужны Go 1.26, Docker с Docker Compose и Make.

```bash
git clone https://github.com/viktoriakarta/golang-todoapp.git
cd golang-todoapp
cp .env.example .env
make env-up
```

После запуска PostgreSQL применить миграции и запустить приложение:

```bash
make migrate-up
make env-port-forward
make todoapp-run
```

Приложение доступно по адресу `http://localhost:5050/api/v1`.

Для запуска приложения в Docker вместо двух последних команд можно использовать `make todoapp-deploy`.

## API

Все маршруты имеют префикс `/api/v1`.

| Метод | Путь | Описание |
|---|---|---|
| POST | /users | Создать пользователя |
| GET | /users | Получить список пользователей |
| GET | /users/{id} | Получить пользователя |
| PATCH | /users/{id} | Обновить пользователя |
| DELETE | /users/{id} | Удалить пользователя |
| POST | /tasks | Создать задачу |
| GET | /tasks | Получить список задач |
| GET | /tasks/{id} | Получить задачу |
| PATCH | /tasks/{id} | Обновить задачу |
| DELETE | /tasks/{id} | Удалить задачу |
| GET | /statistics | Получить статистику |

## Примеры запросов

Создание пользователя:

```bash
curl -X POST http://localhost:5050/api/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"full_name":"Иван Иванов"}'
```

Создание задачи (указать ID созданного пользователя):

```bash
curl -X POST http://localhost:5050/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Изучить Go","author_user_id":1}'
```

Получение задач пользователя:

```bash
curl 'http://localhost:5050/api/v1/tasks?user_id=1&limit=10&offset=0'
```

Получение статистики:

```bash
curl 'http://localhost:5050/api/v1/statistics?user_id=1'
```

Статистика также поддерживает параметры `from` и `to` в формате YYYY-MM-DD.

Проект учебный, без пользовательского интерфейса и авторизации.
