# Webcam Control Panel

## Камера

- Модель из `v4l2`: `Web Camera: Web Camera`
- Драйвер: `uvcvideo`
- Серийный номер: `241015140801`
- Шина: `usb-5311000.usb-1`
- Текущий режим при проверке: `1920x1080`, `MJPG`, `30 fps`

Доступные видеорежимы:

- `MJPG`: `1920x1080`, `1280x720`, `800x600`, `640x480`, `640x360` при `30 fps`
- `YUYV`: `1920x1080` при `5 fps`, `1280x720` при `10 fps`, `800x600` при `20 fps`, `640x480` и `640x360` при `30 fps`

## Система

- Хост: `orangepi3`
- ОС: `Debian GNU/Linux 13 (trixie)`
- Ядро: `Linux 5.4.65-sunxi64`
- Архитектура: `aarch64`
- Локальный IP в домашней сети: `192.168.1.101`

## Что сделано

- Поднят Angular-интерфейс на TypeScript со строгими проверками
- Подключён Taiga UI
- Сделан backend на Node.js + Express для работы с `v4l2-ctl`
- Реализовано превью кадра через `ffmpeg`
- Реализовано изменение всех доступных V4L2-контролов камеры
- Реализовано переключение доступных форматов, разрешений и FPS
- Все файлы приложения удержаны меньше `500` строк

## Команды

```bash
npm install
npm run build
npm start
```

По умолчанию сервер слушает `0.0.0.0:8080`.

## Workflow для Orange Pi

- Код правим и проверяем на основной машине разработки.
- Сборку `npm run build`, проверки, коммиты и `git push` делаем тоже на основной машине.
- Для задач по датчику расстояния и странице `/distance` основной runtime сейчас на `ogange-zero` (`10.44.0.3`, хост `orangepizero2`), путь `/opt/app/webcam`, сервис `webcam.service`.
- На устройстве не рассчитываем на `git pull` внутри `/opt/app/webcam`, пока рабочий git-репозиторий там отдельно не подтверждён; выкладываем актуальные файлы с основной машины и только потом перезапускаем сервис.

Минимальный цикл выката на Orange Pi:

```bash
# на основной машине
npm run check
git add -A
git commit -m "..."
git push origin main

# на целевом устройстве
# пример: root@10.44.0.3:/opt/app/webcam
# сначала копируем актуальные файлы, затем:
systemctl restart webcam.service
systemctl status --no-pager webcam.service
```

Для слабых плат и SD-карт используем production-вариант без watcher'а и без stdout/stderr логов:

```bash
./scripts/install-prod-service.sh enable
./scripts/install-prod-service.sh status
```

Этот unit:

- запускает уже готовый `dist/server/server/index.js`
- не пересобирает проект на устройстве
- не опрашивает файлы на изменения
- складывает временные файлы кадров в `/run/webcam-tmp` (`tmpfs`)
- отправляет stdout/stderr в `null`, чтобы сервис не шумел в журнал

## Автозапуск и автообновление

Скрипт `scripts/autostart.sh` управляет `systemd`-сервисом:

```bash
./scripts/autostart.sh enable
./scripts/autostart.sh disable
./scripts/autostart.sh status
./scripts/autostart.sh logs
```

После `enable` сервис:

- стартует при загрузке системы
- автоматически поднимается снова при падении процесса
- раз в несколько секунд отслеживает изменения в `src`, `server`, `public` и конфигурации
- сам делает `npm run build` и перезапускает приложение только после успешной сборки

Если новая сборка не проходит, продолжает работать предыдущая версия.
