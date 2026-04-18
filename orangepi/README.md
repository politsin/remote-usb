# Orange Pi remote-usb

Практический каркас для удаленного проброса USB с Orange Pi на другой компьютер.

## Что важно сразу

Сделать "1 в 1 как локальный USB" только на Go, без драйвера ядра на клиентской машине, нельзя.
Причина простая: операционная система должна увидеть виртуальный USB host controller или виртуальное USB-устройство на уровне kernel space.

Поэтому реалистичная архитектура такая:

- На Orange Pi работает Go-агент, который:
  - показывает список физических USB-устройств;
  - экспортирует устройство через системный `usbip`;
  - отдает API для локального клиента.
- На клиенте работает Go-клиент, который:
  - получает список устройств с Orange Pi;
  - просит сервер экспортировать нужное устройство;
  - выполняет локальный attach через системный `usbip`.

## Почему это не "чистая" эмуляция

По официальной документации Linux USB/IP, драйвер устройства работает на клиентской машине, а импорт делает виртуальный host controller на стороне клиента.
Это означает, что user-space программа на Go может управлять процессом, но не заменить kernel driver.

Источники:

- Linux USB/IP protocol: https://docs.kernel.org/5.17/usb/usbip_protocol.html
- Linux USB docs index: https://www.kernel.org/doc/html/latest/usb/index.html
- usbipd-win repository: https://github.com/dorssel/usbipd-win

## Что уже реализовано

- HTTP API сервер для Orange Pi.
- Обнаружение USB-устройств через `usbip list -l`.
- Экспорт устройства через `usbip bind --busid`.
- Клиент для списка устройств и attach через `usbip attach`.

## Ограничения текущего MVP

- Сервер рассчитан на Linux/Orange Pi с установленным `usbip`.
- Клиентская команда attach сейчас реализована через системный `usbip`, то есть фактически для Linux-клиента.
- Для Windows нужен отдельный проверенный стек и драйверная интеграция. Только Go-приложения недостаточно.

## Состав части Orange Pi

- `cmd/remote-usb-agent` — Go API для работы с `usbip`.
- `admin` — Angular + Express админка для просмотра и управления USB.

## Доступ к текущему устройству

- Хост: `root@192.168.1.101`
- SSH ключ на основной машине: `W:\politsin`
- Команда входа с основной машины:

```powershell
ssh -i W:\politsin root@192.168.1.101
```

## Где что лежит на Orange Pi

- Код и бинарь агента: `/opt/app/remote-usb-orangepi`
- Production runtime админки: `/opt/app/webcam`
- Файл состояния админки: `/opt/app/webcam/data/remote-usb-admin-state.json`
- Лог агента: `/root/remote-usb-agent.log`
- Лог админки: `/root/webcam-service.log`

## Сервисы на Orange Pi

- `remote-usb-agent.service` — слушает `0.0.0.0:82`
- `webcam.service` — слушает `0.0.0.0:81`
- `usbipd.service` — системный `usbipd`

Полезные команды:

```bash
systemctl status --no-pager remote-usb-agent.service webcam.service usbipd.service
systemctl restart remote-usb-agent.service
systemctl restart webcam.service
journalctl -u remote-usb-agent.service -n 100 --no-pager
curl http://127.0.0.1:82/healthz
curl http://127.0.0.1:82/api/v1/devices
curl http://127.0.0.1:81/api/usb/state
```

## Пример запуска

Orange Pi:

```bash
sudo modprobe usbip_host
sudo usbipd -D
go run ./cmd/remote-usb-agent -listen :82
```

Админка:

```bash
cd admin
npm run dev:server
npm run dev:web
```

По умолчанию админка ожидает Orange Pi API на `http://127.0.0.1:82`.
Если агент слушает другой адрес, задайте `REMOTE_USB_AGENT_URL`.

Клиент Linux:

```bash
sudo modprobe vhci_hcd
./remote-usb-client -server http://orange-pi:82 list
sudo ./remote-usb-client -server http://orange-pi:82 attach 1-1
```

## Что добавлено для будущего Windows-клиента

- Резервирование устройства через lease API.
- Отдельное server state API с declared capabilities.
- Attach target с `host/port/transport`, чтобы Windows-клиент не гадал параметры подключения.
- Более полные USB метаданные устройства: manufacturer, product name, serial, driver, class.

## Следующий шаг

Если нужен рабочий продукт именно для Windows-клиента, надо выбрать одно из двух:

1. Делать решение вокруг готового драйверного стека USB/IP для Windows.
2. Писать собственный kernel driver/virtual bus driver под Windows, а Go оставить как control plane.

В этом репозитории сейчас заложен второй уровень: нормальный control plane и Linux-first MVP.
