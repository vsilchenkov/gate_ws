# Тестирование в проекте Gate WS

## Обзор

Этот документ описывает стратегию тестирования для проекта Gate WS - высокопроизводительного WebSocket-шлюза для отправки и получения сообщений в распределённой системе.

## Типы тестов

### 1. Unit-тесты

Unit-тесты проверяют отдельные компоненты системы изолированно.

#### Компоненты с unit-тестами

- **Handler** - тестирование HTTP-обработчиков
- **Service** - тестирование бизнес-логики
- **Storage** - тестирование работы с хранилищем данных
- **Lib** - тестирование вспомогательных библиотек (JWT, кэширование)

#### Запуск unit-тестов

```bash

# Запуск всех unit-тестов
go test ./...

# Запуск unit-тестов для конкретного пакета
go test ./app/internal/handler

# Запуск с выводом подробной информации
go test -v ./app/internal/handler

# Запуск с измерением покрытия кода
go test -cover ./app/internal/handler
```

### 2. Интеграционные тесты

Интеграционные тесты проверяют взаимодействие между несколькими компонентами системы.

#### Доступные интеграционные тесты

- **WebSocket интеграция** - проверка полного цикла аутентификации и подключения WebSocket
- **Сообщения** - проверка потока сообщений от HTTP-запроса до доставки клиенту

#### Запуск интеграционных тестов

```bash

# Запуск всех интеграционных тестов с выводом результата
go test -count=1 -p=1 -tags=integration ./... -v 2>&1

# Запуск интеграционных тестов handler
go test -tags=integration ./app/internal/handler

# Запуск конкретного интеграционного теста
go test -tags=integration ./app/internal/handler -run TestScenario_WebsocketAuthAndConnect
```

## Тестирование производительности

Для тестирования производительности WebSocket-соединений доступен интеграционный тест, который может подключать большое количество клиентов:

```bash

# Запуск с настраиваемым количеством клиентов
WS_CLIENTS=100 go test -tags=integration ./app/internal/handler -run TestScenario_WebsocketAuthAndConnect

# Настройка времени ожидания для каждого соединения
WS_WAIT_SECONDS=10 go test -tags=integration ./app/internal/handler -run TestScenario_WebsocketAuthAndConnect
```

## Запуск всех тестов

```bash
# Запуск всех тестов (unit + integration)
go test ./...
WS_WAIT_SECONDS=6 go test -count=1 -p=1 -tags=integration ./... -v 2>&1
```
