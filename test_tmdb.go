package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	apiKey := os.Getenv("TMDB_API_KEY")
	
	if apiKey == "" {
		fmt.Println("❌ TMDB_API_KEY не найден в .env")
		return
	}

	fmt.Printf("🔑 TMDB API Key: %s\n\n", apiKey)

	// Тест 1: Поиск фильма "Inception"
	fmt.Println("📡 Тест 1: Поиск фильма 'Inception'...")
	url := fmt.Sprintf("https://api.themoviedb.org/3/search/movie?api_key=%s&query=Inception&language=ru-RU", apiKey)
	
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("❌ Ошибка запроса: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	
	if resp.StatusCode != 200 {
		fmt.Printf("❌ Ошибка API (код %d): %s\n", resp.StatusCode, string(body))
		return
	}

	var result map[string]interface{}
	json.Unmarshal(body, &result)
	
	results := result["results"].([]interface{})
	if len(results) == 0 {
		fmt.Println("❌ Результаты не найдены")
		return
	}

	fmt.Printf("✅ Найдено фильмов: %d\n\n", len(results))
	
	// Показываем первые 3 результата
	for i, item := range results {
		if i >= 3 {
			break
		}
		movie := item.(map[string]interface{})
		title := movie["title"]
		overview := movie["overview"]
		releaseDate := movie["release_date"]
		rating := movie["vote_average"]
		
		fmt.Printf("🎬 %d. %s (%v)\n", i+1, title, releaseDate)
		fmt.Printf("   ⭐ Рейтинг: %.1f\n", rating)
		if overview != nil && overview != "" {
			overviewStr := overview.(string)
			if len(overviewStr) > 100 {
				overviewStr = overviewStr[:100] + "..."
			}
			fmt.Printf("   📝 %s\n", overviewStr)
		}
		fmt.Println()
	}

	fmt.Println("✅ TMDB API работает корректно!")
}
