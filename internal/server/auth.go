package server

import "github.com/gofiber/fiber/v2"

// Authenticate

// Simple -> login password (base64)

// jwt - access token и refresh token

// OAuth2 -> vk, gmail, github

func (s *Server) Authenticate(c *fiber.Ctx) error {
	return nil
}

func (s *Server) Refresh(c *fiber.Ctx) error {
	return nil
}

func (s *Server) TestHandler(c *fiber.Ctx) error {
	return nil
}
