package handlers

import (
    "context"
    "encoding/json"
    "net/http"

    "go.mongodb.org/mongo-driver/mongo"
    "2mov/internal/mymqtt"
)

func StatusHandler(db *mongo.Database, adminUsername, adminPassword, maxToken string) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        user, pass, ok := r.BasicAuth()
        if !ok || user != adminUsername || pass != adminPassword {
            w.Header().Set("WWW-Authenticate", `Basic realm="2MOV Admin"`)
            w.WriteHeader(http.StatusUnauthorized)
            return
        }

        status := make(map[string]interface{})

        // MongoDB
        err := db.Client().Ping(context.Background(), nil)
        status["mongodb"] = err == nil

        // MQTT
        status["mqtt"] = mymqtt.IsConnected()

        // MAX Bot API
        status["max_api"] = checkMaxAPI(maxToken)

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(status)
    }
}

func checkMaxAPI(token string) bool {
    req, _ := http.NewRequest("GET", "https://platform-api.max.ru/me", nil)
    req.Header.Set("Authorization", token)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return false
    }
    defer resp.Body.Close()
    return resp.StatusCode == 200
}
