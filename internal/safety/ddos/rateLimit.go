package ddos

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

type clientData struct {
	Requests int
	LastSeen time.Time
}

var (
	clients        = make(map[string]*clientData)
	mu             sync.Mutex
	rateLimit      = 10
	windowDuration = 1 * time.Second
)

func RateLimitMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.IP()

		mu.Lock()
		defer mu.Unlock()

		now := time.Now()
		client, exists := clients[ip]

		if !exists || now.Sub(client.LastSeen) > windowDuration {
			clients[ip] = &clientData{
				Requests: 1,
				LastSeen: now,
			}
		} else {
			if client.Requests >= rateLimit {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error": "Rate Limit exceeded. Try again later.",
				})
			}
			client.Requests++
		}

		// удаляем старых пользователей

		for key, data := range clients {
			if now.Sub(data.LastSeen) > windowDuration {
				delete(clients, key)
			}
		}

		return c.Next()
	}
}
