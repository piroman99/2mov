# 2MOV — структура проекта

## Клиентский MAX-бот (`/root/2mov`)

### Основной файл
- `main.go` — 695 строк, точка входа, маршрутизация, вебхук

### Пакеты (`internal/`)
- `constants/` — константы (тестовое предупреждение, ссылки)
- `models/` — структуры (User, Session, Order)
- `repository/` — работа с БД (user, session, order)
- `utils/` — утилиты (отправка сообщений, гео, парсинг локации)
- `mymqtt/` — MQTT клиент (Init, IsConnected, Publish)
- `handlers/` — обработчики команд (start, help, profile, order)
- `s3/` — работа с S3 (Upload, GetSignedURL)

### Функции в `main.go`
- `main()` — инициализация, запуск
- `runMaxBot()` — основной цикл, админка, MQTT подписки
- `getStatusText()` — текст статуса
- `sendCallbackAnswer()` — ответ на callback
- `cancelOrderByClient()` — отмена заказа

---

## Водительский MAX-бот (`/root/2mov/bot-driver`)

### Основной файл
- `main.go` — ~300 строк, инициализация, запуск, вебхук

### Пакеты (`internal/`)
- `models/` — структуры (Order)
- `handlers/` — команды (orders, myorders) + callbacks
- `utils/` — отправка сообщений, сокращение примечаний
- `mymqtt/` — MQTT клиент

### Функции в `main.go`
- `main()` — инициализация, MQTT, запуск
- `acceptOrder()`, `cancelOrderByDriver()`, `updateOrderStatus()`, `completeOrder()`, `routeOrder()`, `routeToDelivery()`, `sendOrderStatusToDriver()`
- `sendMessage()`, `sendMaxMessage()`, `sendMessageWithButtons()`

### Функции в `handlers/commands.go`
- `HandleOrders()` — список доступных заказов
- `HandleMyOrders()` — мои активные заказы
- `HandleStart()`, `HandleHelp()` (если есть)

---

## Telegram-бот (`/opt/2mov`)

### Основной файл
- `main.go` — ~600 строк, вебхук, MQTT, команды

### Пакеты (`internal/`)
- `constants/` — константы
- `models/` — структуры (User, Session, Order)
- `utils/` — отправка сообщений, цена, гео
- `mymqtt/` — MQTT клиент (пока не вынесен?)

### Функции
- `main()` — инициализация, вебхук
- `handleMessage()` — обработка сообщений
- `handleCallback()` — обработка callback
- `handleOrderCreation()` — создание заказа (шаги)
- `findOrCreateUser()`, `saveSession()`, `getSession()`, `deleteSession()`, `saveOrder()`
- `getStatusText()` — текст статуса
- `sendMessage()` — отправка в Telegram

---

## Общие принципы
- Все функции, работающие с БД, в `repository/`
- Все утилиты (гео, парсинг, отправка) в `utils/`
- Константы — в `constants/`
- MQTT — в `mymqtt/`
- Команды и callback — в `handlers/`
