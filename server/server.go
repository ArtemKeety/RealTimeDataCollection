package server

import (
	"EnergyProject/utils"
	"context"
	"fmt"
	"log"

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

func (s *Server) Start(сon *utils.ConfServer) error {
	if err := s.app.Listen(сon.Address()); err != nil {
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
