# remote-usb

Проект разделён на 3 части:

- `orangepi` — код для Orange Pi: Go-агент и веб-админка.
- `windows` — Windows-клиент, который регистрируется в админке и применяет USB-назначения.
- `macos` — macOS-клиент.

## Текущий runtime

- Orange Pi хост: `root@192.168.1.101`
- SSH ключ на основной машине: `W:\politsin`
- SSH вход:

```powershell
ssh -i W:\politsin root@192.168.1.101
```

- Orange Pi agent код и бинарь: `/opt/app/remote-usb-orangepi`
- Orange Pi admin runtime: `/opt/app/webcam`
- Admin state: `/opt/app/webcam/data/remote-usb-admin-state.json`

## Сервисы на Orange Pi

- `remote-usb-agent.service` — Go-агент на `:82`
- `webcam.service` — Node/Express админка на `:81`
- `usbipd.service` — системный `usbipd`

Проверка и перезапуск:

```bash
systemctl status --no-pager remote-usb-agent.service webcam.service usbipd.service
systemctl restart remote-usb-agent.service
systemctl restart webcam.service
curl http://127.0.0.1:82/healthz
curl http://127.0.0.1:81/api/usb/state
```

## Логи

- Orange Pi agent log: `/root/remote-usb-agent.log`
- Orange Pi admin log: `/root/webcam-service.log`
- Windows client live logs:
  - `windows/logs/service-live.out.log`
  - `windows/logs/service-live.err.log`
