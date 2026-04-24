package api

import "net/http"

// CORSMiddleware позволяет фронтенду делать запросы к нашему Go API
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Разрешаем запросы с любых доменов (для разработки)
		// В проде здесь должен быть ваш домен: "https://my-frontend.com"
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// Разрешаем основные методы
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")

		// Разрешаем заголовки, которые обычно шлёт браузер
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Если это предварительный запрос (OPTIONS), возвращаем ответ без выполнения хендлера
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Передаём управление дальше реальному хендлеру (например, Mux'у)
		next.ServeHTTP(w, r)
	})
}
