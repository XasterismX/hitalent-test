# org-api

REST API для управления организационной структурой: подразделения и сотрудники.

## Стек

- **Go 1.22** — `net/http` (ServeMux с pattern matching)
- **PostgreSQL 16**
- **GORM** — ORM
- **goose** — миграции
- **Docker + docker-compose**
- **testify** — тесты

## Архитектура

```
cmd/api/          — точка входа
internal/
  domain/         — модели и ошибки (чистая бизнес-логика)
  repository/     — интерфейсы + GORM-реализации
  service/        — бизнес-логика (валидация, проверки)
  delivery/http/  — handler, middleware, router
configs/          — подключение к БД
migrations/       — SQL-миграции goose
```

## Быстрый старт

```bash
docker-compose up --build
```

API будет доступен на `http://localhost:8080`.

## Запуск тестов

```bash
go test ./...
```

---

## API

### Создать подразделение

```
POST /departments/
Content-Type: application/json

{
  "name": "Engineering",
  "parent_id": null
}
```

### Создать сотрудника

```
POST /departments/{id}/employees/
Content-Type: application/json

{
  "full_name": "Иван Иванов",
  "position": "Senior Go Developer",
  "hired_at": "2024-01-15"
}
```

### Получить подразделение (с деревом и сотрудниками)

```
GET /departments/{id}?depth=3&include_employees=true
```

- `depth` — глубина вложенных подразделений (1–5, по умолчанию 1)
- `include_employees` — включать список сотрудников (по умолчанию true)

### Обновить подразделение

```
PATCH /departments/{id}
Content-Type: application/json

{
  "name": "Platform Engineering",
  "parent_id": 2
}
```

Чтобы переместить в корень — передать `"parent_id": null`.

### Удалить подразделение

```
DELETE /departments/{id}?mode=cascade
DELETE /departments/{id}?mode=reassign&reassign_to_department_id=5
```

- `cascade` — удалить подразделение, всех сотрудников и дочерние подразделения
- `reassign` — перевести сотрудников в другое подразделение, затем удалить

---

## Бизнес-правила

- Имена подразделений уникальны в пределах одного родителя
- Нельзя создать циклическую зависимость в дереве
- Нельзя сделать подразделение родителем себя
- Глубина дерева при получении: 1–5 (ограничено на уровне сервиса)
