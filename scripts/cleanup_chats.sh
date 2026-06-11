#!/bin/bash
docker exec 2mov-mongo mongosh --eval '
db = db.getSiblingDB("2mov");
// Закрываем чаты для заказов, которые уже не активны
db.chats.updateMany(
    {
        status: "active",
        $or: [
            { order_id: { $in: db.orders.distinct("_id", { status: { $in: ["completed", "cancelled"] } }) } }
        ]
    },
    { $set: { status: "closed", updated_at: new Date() } }
);
print("✅ Закрыты чаты для завершённых заказов");
'
