package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// Middleware-функція для логування запитів у консоль
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Логуємо час, метод (GET/POST) та шлях запиту
		log.Printf("[%s] %s %s\n", time.Now().Format("2006-01-02 15:04:05"), r.Method, r.URL.Path)
		next(w, r)
	}
}

// Головний обробник для нашої сторінки
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Встановлюємо заголовок, щоб браузер розумів, що це HTML і правильно відображав кирилицю
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Обробка параметрів URL (наприклад: ?device=Щит_1)
	deviceName := r.URL.Query().Get("device")
	if deviceName == "" {
		deviceName = "Головний ввідний щит (за замовчуванням)"
	}

	// Генерація тексту сторінки через fmt.Fprintf
	fmt.Fprintf(w, "<h1>Система захисту від перенапруг</h1>")
	fmt.Fprintf(w, "<h2>Моніторинг стану обладнання</h2>")
	fmt.Fprintf(w, "<p><strong>Пристрій:</strong> %s</p>", deviceName)
	fmt.Fprintf(w, "<p><strong>Статус:</strong> В НОРМІ (Перенапруг не зафіксовано)</p>")
}

func main() {
	// Призначаємо обробник для кореневого шляху "/" з використанням логування
	http.HandleFunc("/", loggingMiddleware(homeHandler))

	port := ":8080"
	log.Printf("Сервер успішно запущено. Відкрийте браузер за адресою: http://localhost%s\n", port)

	// Запуск простого сервера на localhost:8080
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal("Помилка запуску сервера: ", err)
	}
}