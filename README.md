# URL Shortener (Модуль 3)

Сервис сокращения ссылок на Go.

## Локальный запуск

1. Склонировать репозиторий:
   ```bash
   git clone <url-репозитория>
   cd <папка-проекта>
   ```
2. Поднять базу данных PostgreSQL (например, локально или в контейнере) и создать базу `url_shortener`.
3. Создать файл `.env` в корне проекта и указать переменные окружения:
   ```env
   # Путь до файла конфигурации сервиса (обязательно)
   CONFIG_PATH=./config/local.yaml

   # Строка подключения к PostgreSQL (обязательно)
   DATABASE_URL=postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable

   # Длина генерируемого короткого alias (опционально, по умолчанию 6)
   ALIAS_LENGTH=6

   # Учетные данные для Basic Auth защищенных эндпоинтов (обязательно)
   AUTH_USER=admin
   AUTH_PASSWORD=secret
   ```

4. Запустить сервис **из корневой директории проекта** (не переходя во вложенные папки, чтобы корректно подхватились `.env` и `./config/local.yaml`):
   ```bash
   go run ./cmd/url-shortener
   ```
   Сервис запустится на `http://localhost:8082`.

## API Эндпоинты

Защищённые методы (`/url`) требуют **Basic Auth** с учетными данными из `.env` (`AUTH_USER` / `AUTH_PASSWORD`).

| Метод | Путь | Авторизация | Описание | Коды ответа |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/url` | Да | Создать короткую ссылку (`alias` опционален) | `201`, `400`, `401`, `409`, `500` |
| `GET` | `/{alias}` | Нет | Редирект на оригинальный URL | `302`, `400`, `404`, `500` |
| `PUT` | `/url` | Да | Обновить целевой URL по существующему `alias` | `200`, `400`, `401`, `404`, `500` |
| `DELETE` | `/url/{alias}` | Да | Удалить короткую ссылку | `200`, `400`, `401`, `404`, `500` |

### Примеры запросов

* **Создание ссылки:**
  ```bash
  curl -i -X POST http://localhost:8082/url \
    -u admin:secret \
    -H "Content-Type: application/json" \
    -d '{"url": "https://example.com", "alias": "exmpl"}'
  ```
* **Переход по короткой ссылке:**
  ```bash
  curl -i http://localhost:8082/exmpl
  ```
* **Обновление ссылки:**
  ```bash
  curl -i -X PUT http://localhost:8082/url \
    -u admin:secret \
    -H "Content-Type: application/json" \
    -d '{"alias": "exmpl", "url": "https://google.com"}'
  ```
* **Удаление ссылки:**
  ```bash
  curl -i -X DELETE http://localhost:8082/url/exmpl \
    -u admin:secret
  ```


## Чек-лист выполнения ДЗ
### Запуск из коробки
- [ ] Есть `docker-compose.yml`, поднимающий Postgres + сервис одной командой `docker compose up`
- [ ] Есть `.env.example` (именно так, не `example.env`) со всеми переменными
- [ ] README: клонируем -> `cp .env.example .env` -> `docker compose up` -> сервис работает. Без «допиши вот это» и «подними сам базу»
- [ ] Порты и креды совпадают между `docker-compose.yml`, `.env.example`, `README` и `config/local.yaml`

### Архитектура слоёв
- [x] Три слоя: `handler` -> `service` -> `storage`. В видео сделано `handler` -> `storage` напрямую — у нас так нельзя
- [x] Бизнес-логика (генерация alias, проверка уникальности, валидация) только в `service`. В `handler` — парсинг запроса и формирование ответа, в `storage` — только SQL
- [x] Все ручки идут через `service`, включая `redirect` (частая ошибка: `redirect` ходит сразу в `storage`)

### HTTP-статусы (без «всё через 400»)
- [x] Создание URL — `201 Created`, не `200`
- [x] Битый JSON — `400`
- [x] Alias уже занят — `409 Conflict`, не `400`
- [x] Нет авторизации — `401`
- [x] Alias не найден на редирект — `404`, не «internal error»
- [x] Внутренняя ошибка БД — `500`
- [x] Везде `render.Status(...)` перед `render.JSON(...)` — иначе клиент получит `200` на ошибку

### Тесты
- [x] Отдельные тест-функции на каждый кейс: `TestSave_Success`, `TestSave_BadRequest`, `TestSave_Conflict` — не один общий
- [x] `BadRequest` проверяет реально битый JSON, валидный JSON с пустым полем тут не подходит
- [x] Есть тесты на `delete` и `update` (не только `save` и `redirect`)
- [x] Basic Auth в тестах берёт креды из того же `.env`, что и сервис — без хардкода

### Конфиги
- [x] Никаких секретов в коде, всё через `env`
- [x] Креды в тестах = креды в `.env`
