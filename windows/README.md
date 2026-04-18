# Windows part

Отдельный Windows-клиент для работы с Orange Pi через lease API и админ-панель на `:81`.

Что делает:

- читает настройки из `.env`
- показывает список устройств
- резервирует устройство через `POST /api/v1/leases`
- вызывает внешний importer-командный слой для реального подключения в Windows
- сохраняет локальный state в `.state/<busid>.json`
- освобождает устройство через `DELETE /api/v1/leases`
- умеет работать как долгоживущий процесс `serve`, который держит lease и переподключает устройство после сбоев
- в режиме `serve` без списка `busid` регистрируется в админке и применяет назначения USB, выданные сервером

Важно:

- этот модуль сам не создаёт Windows USB driver
- реальное "как будто локальное USB" зависит от внешнего importer/tooling, которое ты подключишь через:
  - `REMOTE_USB_ATTACH_COMMAND`
  - `REMOTE_USB_DETACH_COMMAND`
- приложенные PowerShell-скрипты рассчитаны на установленный Windows USB/IP client (`usbip.exe` в `PATH`, например из `usbip-win2`)
- по умолчанию `.env` уже указывает `USBIP_EXE=C:\Program Files\USBip\usbip.exe`, так что свежая установка `usbip-win2` подхватывается без ручной правки `PATH`

## Настройка

```powershell
copy .env.example .env
```

Заполни `.env`.

Ожидаемая схема:

- `REMOTE_USB_SERVER_URL=http://orange-pi:81`
- Windows-клиент работает только с админ-сервером на `:81`
- админ-сервер сам проксирует lease/device API к агенту на `:82`
- назначения устройств клиенту делаются через веб-интерфейс и кнопку `Применить`

## Команды

```powershell
go run ./cmd/remote-usb-windows -env .env list
go run ./cmd/remote-usb-windows -env .env attach 6-1
go run ./cmd/remote-usb-windows -env .env release 6-1
go run ./cmd/remote-usb-windows -env .env hold 6-1
go run ./cmd/remote-usb-windows -env .env serve 6-1 6-2
go run ./cmd/remote-usb-windows -env .env serve
```

## Placeholder'ы в командах

- `{host}`
- `{port}`
- `{busid}`
- `{transport}`

## Пример

Приложенный importer-слой использует `usbip.exe`, если он есть в `PATH`:

```dotenv
REMOTE_USB_ATTACH_COMMAND=powershell -ExecutionPolicy Bypass -File scripts\\attach-usbip.ps1 -ServerHost {host} -Port {port} -BusID {busid}
REMOTE_USB_DETACH_COMMAND=powershell -ExecutionPolicy Bypass -File scripts\\detach-usbip.ps1 -ServerHost {host} -Port {port} -BusID {busid}
```

Скрипты:

- делают `usbip attach -r <host> -b <busid>`
- ищут импортированный VHCI-порт через `usbip port` и делают `usbip detach -p <port>`
- падают с явной ошибкой, если `usbip.exe` не установлен

## Режим сервиса

Для старого ручного режима можно задать список устройств:

```dotenv
REMOTE_USB_MANAGED_BUSIDS=6-1,6-2
```

После этого можно держать все указанные устройства одной командой:

```powershell
go run ./cmd/remote-usb-windows -env .env serve
```

Или передать `busid` прямо в CLI:

```powershell
go run ./cmd/remote-usb-windows -env .env serve 6-1
```

Если `REMOTE_USB_MANAGED_BUSIDS` пустой и `serve` вызван без аргументов, клиент:

- отправляет heartbeat на `/api/usb/clients/heartbeat`
- появляется в админке как клиент Windows
- получает от сервера список назначенных `busid`
- сам подключает новые устройства и отключает снятые назначения

`serve`:

- запускает отдельный hold-цикл на каждый `busid`
- при потере lease или ошибке attach пытается переподключиться через `REMOTE_USB_RETRY_DELAY_SECONDS`
- на `Ctrl+C` освобождает устройство и удаляет локальный state
