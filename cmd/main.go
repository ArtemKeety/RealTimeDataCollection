package main

import (
	bt "EnergyProject/internal/background_task"
	"EnergyProject/internal/database"
	"EnergyProject/internal/handler"
	"EnergyProject/internal/repo"
	"EnergyProject/internal/service"
	sStorage "EnergyProject/internal/session_storage"
	"EnergyProject/server"
	"EnergyProject/utils"
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	cfg, err := utils.Load()
	if err != nil {
		panic("Error read console" + err.Error())
	}

	if err := godotenv.Load(); err != nil {
		log.Printf("warning: .env not loaded: %v", err)
	}

	workerTime, err := time.ParseDuration(os.Getenv("WORKER_TIME"))
	if err != nil {
		panic(err.Error())
	}

	log.Println("Starting server...")

	conf, err := database.NewDbConfigConfig()
	if err != nil {
		panic("Error creating database config: " + err.Error())
	}

	db, err := database.InitDB(conf)
	if err != nil {
		panic("Error initializing database: " + err.Error())
	}
	defer database.CloseDB(db)

	redisClient, err := database.NewRedisClient()
	if err != nil {
		panic("Error initializing redis: " + err.Error())
	}
	defer database.CloseRedisClient(redisClient)

	r := repo.NewRepository(db)
	txMgr := repo.NewTransactionManager(db)
	session := sStorage.NewStorage(redisClient)
	s := service.NewService(r, session, txMgr)
	h := handler.NewHandler(s)
	middleware := handler.NewMiddleware(s)

	app, err := h.InitRouter(middleware)
	if err != nil {
		panic("Error with init app" + err.Error())
	}

	srv := server.NewServer(app)

	go func() {
		if err := srv.Start(cfg); err != nil {
			log.Fatalf("Error starting server: %v", err)
		}
	}()

	backgroundCtx, backgroundCancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}
	for i := 0; i < cfg.CBW; i++ {
		backgroundTask := bt.NewBackgroundTask(s)
		wg.Add(1)
		go backgroundTask.MeasurementWorker(backgroundCtx, wg, workerTime)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	backgroundCancel()
	wg.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.ShutDown(ctx); err != nil {
		log.Fatalf("Error with shutdown server %v", err)
	}

}
