package server

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
)

type Server struct {
	app *fiber.App
}

func NewServer(app *fiber.App) *Server {
	return &Server{
		app: app,
	}
}

func (s *Server) Start() error {
	address := fmt.Sprintf("%s:%s", os.Getenv("SERVER_HOST"), os.Getenv("SERVER_PORT"))
	if err := s.app.Listen(address); err != nil {
		return fmt.Errorf("failed to start server: %w", err)

	}
	return nil
}

func (s *Server) ShutDown(ctx context.Context) error {
	if err := s.app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("error with shutdown Db %v", err)
		return err
	}
	return nil
}
