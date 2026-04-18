# Архитектура

## Компоненты

### 1. Orange Pi agent

- Работает на Linux.
- Вызывает системный `usbip`.
- Умеет:
  - `GET /api/v1/devices`
  - `POST /api/v1/export`

### 2. Local client

- Работает как CLI.
- Запрашивает список устройств с Orange Pi.
- Просит сервер экспортировать нужный `busid`.
- Выполняет локальный `usbip attach`.

## Почему нужен системный драйвер

USB требует:

- обработку URB;
- виртуальный host controller на клиенте;
- интеграцию с kernel USB stack.

Это не заменяется обычным TCP-сервером на Go.

## Реальный roadmap

1. Довести Linux-to-Linux сценарий.
2. Добавить auth/TLS.
3. Добавить hotplug events.
4. Добавить Windows-specific transport layer только поверх существующего драйверного стека.
