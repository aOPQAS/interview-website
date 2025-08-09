package chat

import (
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

type Chat struct {
	Members []Member
	History []string
}

type Member struct {
	Conn     *websocket.Conn
	Username string
}

var Chats map[int]Chat = map[int]Chat{}

func createChat(chatID int, member Member) {
	Chats[chatID] = Chat{
		Members: []Member{member},
		History: []string{},
	}
}

func addMemberToChat(chatID int, member Member) {
	chat := Chats[chatID]
	chat.Members = append(chat.Members, member)
	Chats[chatID] = chat
}

func broadcastMessages(members []Member, mt int, msg []byte, sender *websocket.Conn) error {
	var err error
	var senderName string

	for _, m := range members {
		if m.Conn == sender {
			senderName = m.Username
			break
		}
	}

	fullMsg := fmt.Sprintf("%s: %s", senderName, msg)

	for _, m := range members {
		if m.Conn == sender {
			continue
		}

		err = m.Conn.WriteMessage(mt, []byte(fullMsg))
		if err != nil {
			log.Println("broadcastMessages:", err)
		}
	}

	return err
}

func removeMember(chatID int, conn *websocket.Conn) {
	chat, ok := Chats[chatID]
	if !ok {
		return
	}

	newMembers := []Member{}
	for _, m := range chat.Members {
		if m.Conn != conn {
			newMembers = append(newMembers, m)
		}
	}

	chat.Members = newMembers
	Chats[chatID] = chat
}

// SetupRoutes регистрирует маршруты websocket-чата в Fiber приложении
func SetupRoutes(app *fiber.App) {
	app.Use("/chat", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	app.Get("/chat/:id", websocket.New(func(c *websocket.Conn) {
		idStr := c.Params("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Println("bad id: must be int")
			return
		}

		username := c.Query("username")
		if username == "" {
			username = "Anonymous"
		}

		member := Member{
			Conn:     c,
			Username: username,
		}

		if _, ok := Chats[id]; !ok {
			createChat(id, member)
		} else {
			addMemberToChat(id, member)
		}

		var (
			mt  int
			msg []byte
		)
		for {
			if mt, msg, err = c.ReadMessage(); err != nil {
				log.Println("read:", err)
				break
			}

			log.Printf("recv: %s", msg)
			fmt.Println(Chats[id])
			err = broadcastMessages(Chats[id].Members, mt, msg, c)
			if err != nil {
				err = c.WriteMessage(mt, []byte("Failed to send message"))
				if err != nil {
					log.Println("write:", err)
					break
				}
			}
		}

		removeMember(id, c)
	}))
}
