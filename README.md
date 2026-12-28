# CRM-Система для управления продавцами и транзакциями

## Описание проекта

Данный проект представляет собой RESTful API систему для управления продавцами, транзакциями и аналитикой продаж. 
Система реализована на языке Go с использованием стандартного пакета net/http и разделением приложения на слои Handler, Service и Repository. 
Для работы с большими объемами информации в аналитических запросах используется пагинация. 
Все входящие данные проходят валидацию, а возникающие ошибки централизованно обрабатываются с возвратом соответствующего HTTP-ответа клиенту.

## Функционал

### Управление продавцами (/sellers)

- Получение списка продавцов
- Получение информации о продавце по ID
- Создание нового продавца
- Обновление данных продавца
- Удаление продавца

### Управление транзакциями (/transactions)

- Получение списка всех транзакций
- Получение информации о транзакции по ID
- Создание транзакции
- Обновление данных транзакции
- Удаление транзакции

### Аналитика (/analytics)

- Определение самого продуктивного продавца за выбранный период
- Поиск продавцов с суммой транзакций ниже заданного значения с
 поддержкой пагинации
- Определение наиболее прибыльного временного периода (день, месяц,
 квартал, год) для конкретного продавца в заданных временных границах

## Команды сборки и запуска

1. Сборка и запуск приложения

- Запуск контейнера основной базы данных

```
docker compose up -d postgres
```

- Сборка проекта

```
go build -o bin/crm-system ./cmd/api
```

- Запуск приложения

```
./bin/crm-system
```

2. Сборка и запуск в Docker

- Запуск основной базы данных

```
docker compose up -d postgres
```

- Запуск тестовой базы данных

```
docker compose up -d postgres-test
```

- Запуск обеих баз данных

```
docker compose up -d
```

- Просмотр запущенных контейнеров
```
docker compose ps
```

## Технологический стек

- Go
- net/http: стандартный пакет для реализации HTTP API
- PostgreSQL: реляционная база данных
- pgx/v5: драйвер и пул соединений для PostgreSQL
- shopspring/decimal: точная работа с денежными значениями
- golang-migrate: управление миграциями базы данных
- Swaggo: генерация документации API
- Docker & Docker Compose: контейнеризация приложения

## Зависимости проекта

Основные зависимости (подробнее в `go.mod`):
```
github.com/jackc/pgx/v5
github.com/jackc/pgx-shopspring-decimal
github.com/shopspring/decimal
github.com/golang-migrate/migrate/v4
github.com/joho/godotenv
github.com/swaggo/swag
github.com/swaggo/http-swagger
```

## Тестирование

Тестами покрыты сервисный слой, HTTP-обработчики, middleware и репозитории PostgreSQL.

Для тестирования использовались: 
- testing и httptest: для unit-тестирования HTTP-обработчиков и middleware 
- Mock-объекты: для изолированного тестирования сервисного и HTTP-слоев 
- Отдельная тестовая база PostgreSQL: для интеграционного тестирования репозиториев

Запуск unit- и integration-тестов:

```
go test ./... -count=1
```

Запуск тестов с отображением покрытия:

```
go test ./... -cover
```

Результаты последнего запуска: 
- Service: 100% 
- Handler: 92.3% 
- -Middleware: 100% 
- Repository (PostgreSQL): 81.8%

Для интеграционных тестов необходимо запустить тестовую базу данных и установить переменную окружения `TEST_DATABASE_URL`:

```
docker compose up -d postgres-test
```

Пример установки переменной окружения в PowerShell:

```
$env:TEST_DATABASE_URL="postgres://crm_test_user:crm_test_pass@localhost:5433/crm_system_test?sslmode=disable"
```

## Документация API

Swagger UI доступен по адресу: http://localhost:8080/swagger/index.html

Для генерации документации используется команда:

```
swag init -g cmd/api/main.go -o docs/swagger
```

## API Эндпоинты

### Sellers

```
POST   /api/v1/sellers       # Создать продавца
GET    /api/v1/sellers       # Получить всех продавцов
GET    /api/v1/sellers/{id}  # Получить продавца по ID
PUT    /api/v1/sellers/{id}  # Обновить информацию о продавце по ID
DELETE /api/v1/sellers/{id}  # Удалить продавца
```

### Transactions

```
POST   /api/v1/transactions       # Создать транзакцию
GET    /api/v1/transactions       # Получить все транзакции
GET    /api/v1/transactions/{id}  # Получить транзакцию по ID
PUT    /api/v1/transactions/{id}  # Обновить транзакцию
DELETE /api/v1/transactions/{id}  # Удалить транзакцию
```

### Analytics

```
GET /api/v1/analytics/most-productive/{period}                                         # Самый продуктивный продавец
GET /api/v1/analytics/sellers/total-less-than?period=...&amount=...&page=...&size=...  # Продавцы с суммой транзакций меньше N
GET /api/v1/analytics/best-period/{sellerId}?period=...&from=...&to=...                # Лучший период продавца
```