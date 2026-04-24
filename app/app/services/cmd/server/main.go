package main

import (
	"log"
	"net/http"

	"app.services/internal/api"
	"app.services/internal/client"
	"app.services/internal/service"
)

func main() {
	// 1. Инициализируем клиент (указываем адрес Python backend, запущенный на порту 8000)
	pythonClient := client.NewAPI("http://127.0.0.1:8000/api/v1")

	// 2. Инициализируем бизнес-логику (Service)
	svc := service.NewService(pythonClient)

	// 3. Инициализируем контроллеры/хендлеры
	handler := api.NewHandler(svc)

	// 4. Поднимаем роутинг
	mux := handler.SetupRoutes()

	// 5. Оборачиваем роутер в CORS middleware
	corsMux := api.CORSMiddleware(mux)

	log.Println("Starting Go service on :8080...")
	if err := http.ListenAndServe(":8080", corsMux); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}
