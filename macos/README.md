# macOS part

Отдельный macOS-клиент для работы с Orange Pi через lease API.

Что делает:

- читает настройки из `.env`
- показывает список устройств с Orange Pi
- резервирует устройство через `POST /api/v1/leases`
- вызывает внешний importer-командный слой для реального подключения в macOS
- сохраняет локальный state в `.state/<busid>.json`
- освобождает устройство через `DELETE /api/v1/leases`

Важно:

- этот модуль сам не создаёт macOS USB driver
- реальное "как будто локальное USB" на macOS зависит от внешнего importer/tooling
- по умолчанию приложен shell-слой под `usbip`, но он заработает только если на Mac уже есть совместимый `usbip` client

## Настройка

```sh
cp .env.example .env
```

Заполни `.env`.

## Команды

```sh
go run ./cmd/remote-usb-macos -env .env list
go run ./cmd/remote-usb-macos -env .env attach 6-1
go run ./cmd/remote-usb-macos -env .env release 6-1
go run ./cmd/remote-usb-macos -env .env hold 6-1
```

## Placeholder'ы в командах

- `{host}`
- `{port}`
- `{busid}`
- `{transport}`

## Скрипты

По умолчанию `.env` указывает на:

```dotenv
REMOTE_USB_ATTACH_COMMAND=./scripts/attach-usbip.sh --host {host} --port {port} --busid {busid}
REMOTE_USB_DETACH_COMMAND=./scripts/detach-usbip.sh --host {host} --port {port} --busid {busid}
```

Эти скрипты:

- пытаются использовать `usbip`, если он доступен в `PATH`
- не хардкодят `sudo`, так что при необходимости запускай клиент в окружении, где attach/detach уже имеет нужные права
- явно падают с диагностикой, если подходящего importer'а на macOS нет
