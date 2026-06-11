#!/bin/bash

source /root/2mov/.env

USERS=$(docker exec 2mov-mongo mongosh --quiet --eval 'db = db.getSiblingDB("2mov"); db.users.countDocuments({})')
NEW_TODAY=$(docker exec 2mov-mongo mongosh --quiet --eval 'db = db.getSiblingDB("2mov"); db.users.countDocuments({created_at: {$gt: new Date(new Date().setHours(0,0,0,0))}})' )
ORDERS=$(docker exec 2mov-mongo mongosh --quiet --eval 'db = db.getSiblingDB("2mov"); db.orders.countDocuments({})')
COMPLETED_TODAY=$(docker exec 2mov-mongo mongosh --quiet --eval 'db = db.getSiblingDB("2mov"); db.orders.countDocuments({status: "completed", created_at: {$gt: new Date(new Date().setHours(0,0,0,0))}})' )

MSG="2MOV report $(date '+%Y-%m-%d'): Users: $USERS (new: $NEW_TODAY), Orders: $ORDERS (completed today: $COMPLETED_TODAY)"

curl -X POST "https://platform-api.max.ru/messages?user_id=$ADMIN_MAX_ID" \
    -H "Authorization: $MAX_BOT_TOKEN" \
    -H "Content-Type: application/json" \
    -d "{\"text\": \"$MSG\"}"

echo ""
