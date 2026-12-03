## HYBRID TASK TRACKER — ТРЕКЕР ЗАДАЧ (HTTP + gRPC)
**Высокопроизводительный микросервис управления задачами на Go** — объединяет REST HTTP/JSON API и бинарный gRPC-интерфейс поверх единого слоя бизнес-логики и базы данных PostgreSQL

---

## ОПИСАНИЕ ПРОЕКТА
Сервис демонстрирует работу с мультипротокольным взаимодействием и строгими API-контрактами:

- **Два транспортных протокола одновременно:** сервис параллельно обслуживает внешние **HTTP/JSON** запросы (порт `8081`) и внутренние межсервисные вызовы по **gRPC / HTTP/2** (порт `9090`);
- **Contract-First разработка (Protobuf):** API-контракт описан в `proto/task.proto`, а Go-код сервера и клиента автоматически генерируется компилятором `protoc` при сборке Docker-образа;
- **Слоистая архитектура (Clean Architecture):** чёткое разделение на транспортный слой (`transport/http`, `transport/grpc`), бизнес-логику с валидацией (`service`) и хранилище данных (`repository`) через интерфейсы;
- **Консольный gRPC-клиент:** в состав проекта входит готовый клиент (`cmd/client`), позволяющий протестировать бинарный протокол одной командой;
- **Надёжность и тестирование:** структурированное JSON-логирование (`log/slog`), одновременный **Graceful Shutdown** для HTTP и gRPC серверов, защита от больших тел запросов и юнит-тесты CRUD-операций с моками.

---

## СТЕК ТЕХНОЛОГИЙ
- **Язык:** Go 1.23 (`net/http`, `pgx/v5`)
- **RPC и контракты:** gRPC, Protocol Buffers (`protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`)
- **База данных:** PostgreSQL 16
- **Инфраструктура:** Docker, Docker Compose (multi-stage build)
- **Тестирование:** стандартный пакет `testing` + моки репозитория

---

## БЫСТРЫЙ СТАРТ

#### 1. Клонирование репозитория:
```sh
git clone https://github.com
cd go-task-tracker
```

#### 2. Сборка и запуск контейнеров:
```sh
docker compose up --build
```
*(При сборке Docker автоматически компилирует `proto/task.proto`, запускает юнит-тесты `go test -v ./...`, применяет SQL-миграции PostgreSQL и запускает оба сервера).*

#### 3. Проверка gRPC-интерфейса (встроенный клиент):
Выполните в новом окне терминала для проверки работы порта `9090`:
```sh
docker compose exec api /client
```

#### 4. Остановка сервисов:
```sh
# Остановка контейнеров
docker compose down

# Остановка с очисткой данных БД
docker compose down -v
```

---

## API ЭНДПОИНТЫ И RPC МЕТОДЫ

#### REST HTTP API (порт `8081`)

| Метод | Путь | Описание |
| :--- | :--- | :--- |
| **`GET`** | `/health` | Проверка работоспособности сервиса (Healthcheck) |
| **`POST`** | `/tasks` | Создание новой задачи |
| **`GET`** | `/tasks` | Получение списка всех задач |
| **`GET`** | `/tasks/{id}` | Получение информации о задаче по ID |
| **`PUT`** | `/tasks/{id}` | Обновление названия и описания задачи |
| **`PATCH`** | `/tasks/{id}/complete` | Отметка о выполнении задачи (`completed = true`) |
| **`DELETE`** | `/tasks/{id}` | Удаление задачи |

#### gRPC Service (`task.v1.TaskService`, порт `9090`)
- `CreateTask(CreateTaskRequest) returns (Task)`
- `GetTask(GetTaskRequest) returns (Task)`
- `ListTasks(ListTasksRequest) returns (ListTasksResponse)`
- `UpdateTask(UpdateTaskRequest) returns (Task)`
- `CompleteTask(CompleteTaskRequest) returns (Task)`
- `DeleteTask(DeleteTaskRequest) returns (DeleteTaskResponse)`

---

## ПРИМЕРЫ РАБОТЫ С HTTP API

#### 1. Создание задачи (`POST /tasks`)

**Windows (PowerShell):**
```powershell
Invoke-RestMethod -Uri "http://localhost:8081/tasks" `
  -Method Post `
  -ContentType "application/json" `
  -Body '{"title":"Prepare for interview","description":"Study Go and gRPC"}'
```

**Linux / macOS (curl):**
```sh
curl -X POST http://localhost:8081/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Prepare for interview","description":"Study Go and gRPC"}'
```

#### 2. Завершение задачи (`PATCH /tasks/{id}/complete`)

**Windows (PowerShell):**
```powershell
Invoke-RestMethod -Uri "http://localhost:8081/tasks/1/complete" -Method Patch
```

**Linux / macOS (curl):**
```sh
curl -X PATCH http://localhost:8081/tasks/1/complete
```

#### 3. Получение списка задач (`GET /tasks`)

**Windows (PowerShell):**
```powershell
Invoke-RestMethod -Uri "http://localhost:8081/tasks"
```

**Linux / macOS (curl):**
```sh
curl http://localhost:8081/tasks
```

---

## СТРУКТУРА ПРОЕКТА

```text
go-task-tracker/
├── cmd/
│   ├── server/
│   │   └── main.go                  # Точка входа: запуск HTTP/gRPC серверов и Graceful Shutdown
│   └── client/
│       └── main.go                  # Консольный gRPC-клиент для проверки бинарного API
├── internal/
│   ├── repository/
│   │   └── postgres.go              # Слой работы с PostgreSQL (pgxpool)
│   ├── service/
│   │   ├── task.go                  # Бизнес-логика и валидация данных
│   │   └── task_test.go             # Юнит-тесты CRUD-операций с моками
│   └── transport/
│       ├── grpc/
│       │   └── server.go            # Реализация gRPC-сервера и маппинг ошибок
│       └── http/
│           └── handler.go           # REST HTTP-обработчики
├── migrations/
│   └── 001_init.sql                 # SQL-схема таблицы tasks
├── proto/
│   └── task.proto                   # Protobuf-контракт сервиса
├── Dockerfile                       # Multi-stage сборка с генерацией Protobuf и прогоном тестов
└── docker-compose.yml               # Оркестрация сервиса и PostgreSQL
```
