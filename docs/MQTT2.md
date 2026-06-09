# MQTT в 2MOV — правильная настройка

## 1. Брокер (Mosquitto)

Запускается **один раз** как Docker-контейнер:

`bash
docker run -d --name mosquitto --restart unless-stopped -p 1883:1883 eclipse-mosquitto
`

После перезагрузки сервера контейнер поднимется сам (благодаря `--restart unless-stopped`).

## 2. Топики

| Топик | Кто публикует | Кто подписан | Назначение |
|-------|---------------|--------------|------------|
| `status/{client_id}` | Водительский бот | Клиентский бот, Telegram-бот | Статусы заказа |
| `chat/{user_id}` | Любой бот | Получатель | Сообщения чата |

## 3. Проверка работы

### Подписка на все статусы (отладка)

`bash
docker exec mosquitto mosquitto_sub -h localhost -t "status/+" -v
`

### Публикация тестового статуса

`bash
docker exec mosquitto mosquitto_pub -h localhost -t "status/205014674" -m "accepted"
`

## 4. Что делать после перезагрузки сервера

1. Проверить, что контейнер запущен:

`bash
docker ps | grep mosquitto
`

2. Если нет — запустить:

`bash
docker start mosquitto
`

3. Проверить, что клиентские боты подписаны:

`bash
docker logs 2mov-bot | grep "MQTT status subscription added"
docker logs 2mov-bot-driver | grep "MQTT driver subscribed"
`

## 5. Частые проблемы

- **Статусы не приходят клиенту** → Проверить подписку в клиентском боте (`Subscribe("status/+")`)
- **Водитель не получает сообщения** → Проверить подписку в водительском боте (`Subscribe("chat/+")`)
- **Mosquitto не запускается** → Проверить, не занят ли порт 1883: `ss -tlnp | grep 1883`
