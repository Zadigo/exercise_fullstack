package app

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/go-co-op/gocron"
)

type CheckResponse struct {
	Status string `json:"status"`
}

func (a *App) checkBackends() {
	backends := []string{
		"http://127.0.0.1:8080/health",
	}

	go func() {
		log.Default().Print("🔍 Starting Django backends health checks...")

		a.checkScheduler = gocron.NewScheduler(time.UTC)
		a.checkScheduler.Every(1).Minute().Do(func(j gocron.Job) {
			for _, backend := range backends {
				go func(backend string) {
					urlObject, _ := url.Parse(backend)
					request := http.Request{Method: http.MethodGet, URL: urlObject}

					response, _ := http.DefaultClient.Do(&request)

					err := json.NewDecoder(response.Body).Decode(&CheckResponse{})
					if err != nil {
						log.Printf("❌ Error decoding response from %s: %v", backend, err)
					}

					if response.StatusCode != http.StatusOK {
						log.Printf("❌ Backend %s is unhealthy. Status code: %d", backend, response.StatusCode)
						return
					}

					log.Printf("✅ Backend %s is healthy", backend)
				}(backend)
			}
		})

		a.checkScheduler.StartAsync()
	}()
}
