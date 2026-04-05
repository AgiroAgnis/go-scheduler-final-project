# TODO Scheduler - Веб-планировщик задач

## Описание проекта

Веб-приложение для управления задачами (TODO-лист) с поддержкой повторяющихся задач. Позволяет создавать, редактировать, выполнять и удалять задачи, а также настраивать правила их повторения (ежедневно, ежегодно, по определённым дням недели или месяца).

Стек: Go (stdlib `net/http`), SQLite (`modernc.org/sqlite`), JWT-аутентификация (`golang-jwt/jwt/v5`), Контейнеризация (`Docker`), статический фронтенд.

## Выполненные задания со звёздочкой

| # | Задание | Статус |
|---|---------|--------|
| 1 | Порт сервера через переменную окружения `TODO_PORT` | Да |
| 2 | Путь к БД через переменную окружения `TODO_DBFILE` | Да |
| 3 | Правила повторения `w <дни>` и `m <дни> [месяцы]` | Да |
| 4 | Специальные дни `-1` (последний), `-2` (предпоследний) | Да |
| 5 | Поиск задач по заголовку/комментарию и дате (`/api/tasks?search=`) | Да |
| 6 | JWT-аутентификация через `TODO_PASSWORD` + middleware | Да |
| 7 | Docker-образ для деплоя | Да |

## Запуск локально

### Требования
- Go 1.23+
- SQLite (драйвер встроен, установка не требуется)

#### Опциональные требования
- Docker

### Быстрый старт

```bash
# 1. Установка зависимостей
go mod download

# 2. Сборка
go build -o scheduler_server .

# 3. Запуск (порт 7540 по умолчанию)
./scheduler_server
# Или в фоновом режиме:
./scheduler_server &

# 4. Откройте в браузере:
#    http://localhost:7540/

# 5. Остановить сервер:
kill $(lsof -ti :7540)
# или нажать Ctrl+C, если запущен в терминале
```

### Переменные окружения

| Переменная | Описание | По умолчанию |
|---|---|---|
| `TODO_PORT` | Порт веб-сервера | `7540` |
| `TODO_DBFILE` | Путь к файлу SQLite | `scheduler.db` |
| `TODO_PASSWORD` | Пароль для аутентификации (пусто = без авторизации) | `` |

### Пример с аутентификацией

```bash
TODO_PASSWORD=mysecret ./scheduler_server
# Перенаправит на /login.html, после ввода пароля - JWT-токен в cookie
```

## Запуск тестов

```bash
# Убедитесь, что сервер запущен (или запустите в фоне)
./scheduler_server &

# Все тесты
go test -v ./tests

# Отдельные тесты
go test -run ^TestApp$ ./tests        # Шаг 1 - веб-сервер
go test -run ^TestDB$ ./tests         # Шаг 2 - БД
go test -run ^TestNextDate$ ./tests   # Шаг 3 - правила повторения
go test -run ^TestAddTask$ ./tests    # Шаг 4 - добавление задачи
go test -run ^TestTasks$ ./tests      # Шаг 5 - список задач
go test -run ^TestEditTask$ ./tests   # Шаг 6 - редактирование
go test -run ^TestDone$ ./tests       # Шаг 7 - выполнение
go test -run ^TestDelTask$ ./tests    # Шаг 7 - удаление
```

### Настройки tests/settings.go

| Переменная | Описание |
|---|---|
| `Port` | Порт сервера (если не задан TODO_PORT) |
| `DBFile` | Путь к БД (если не задан TODO_DBFILE) |
| `FullNextDate` | `true` - тестировать правила `w` и `m` |
| `Search` | `true` - тестировать поиск по `/api/tasks?search=` |
| `Token` | JWT-токен для тестов с аутентификацией |

## Структура проекта

```
├── main.go                # Точка входа, инициализация БД, сервер
├── go.mod / go.sum        # Зависимости
├── Dockerfile             # Многоэтапная сборка Docker
├── pkg/
│   ├── api/               # HTTP-обработчики
│   │   ├── api.go         # Регистрация маршрутов, маршрутизатор /api/task
│   │   ├── addtask.go     # POST /api/task
│   │   ├── edittask.go    # GET/PUT /api/task
│   │   ├── deletetask.go  # DELETE /api/task
│   │   ├── donetask.go    # POST /api/task/done
│   │   ├── tasks.go       # GET /api/tasks
│   │   ├── nextdate.go    # NextDate() + GET /api/nextdate
│   │   ├── signin.go      # POST /api/signin + auth middleware
│   │   ├── utils.go       # writeJSON, checkDate
│   │   └── const.go       # Константы
│   └── db/                # Работа с БД
│       ├── db.go          # Init(), Close()
│       ├── task.go        # Task, AddTask, GetTask, UpdateTask, DeleteTask, UpdateDate
│       └── tasks.go       # Tasks() - список задач
├── web/                   # Фронтенд (HTML, CSS, JS)
└── tests/                 # Тесты
```

## API-эндпоинты

| Метод | Путь | Описание | Авторизация |
|---|---|---|---|
| GET | `/api/nextdate?now=&date=&repeat=` | Вычислить следующую дату | Нет |
| POST | `/api/task` | Добавить задачу | Да |
| GET | `/api/task?id=N` | Получить задачу | Да |
| PUT | `/api/task` | Редактировать задачу | Да |
| DELETE | `/api/task?id=N` | Удалить задачу | Да |
| GET | `/api/tasks?search=` | Список задач | Да |
| POST | `/api/task/done?id=N` | Выполнить задачу | Да |
| POST | `/api/signin` | Авторизация (получить JWT) | Нет |

## Docker

### Сборка

```bash
docker build -t scheduler:latest .
```

### Запуск

```bash
docker run -d \
  --name scheduler \
  -p 7540:7540 \
  -e TODO_PASSWORD=secret \
  -v $(pwd)/scheduler.db:/app/scheduler.db \
  scheduler:latest
```

После запуска откройте: `http://localhost:7540/`

### Параметры запуска контейнера

| Флаг | Описание |
|---|---|
| `-p 7540:7540` | Проброс порта |
| `-e TODO_PASSWORD=...` | Пароль для авторизации (опционально) |
| `-e TODO_PORT=...` | Порт внутри контейнера |
| `-v ./scheduler.db:/app/scheduler.db` | Сохранение БД на хосте |
