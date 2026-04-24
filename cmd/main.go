package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	appNotification "github.com/tomygp97/notification-challenge/internal/application/notification"
	appUser "github.com/tomygp97/notification-challenge/internal/application/user"
	httpNotification "github.com/tomygp97/notification-challenge/internal/http/notification"
	httpUser "github.com/tomygp97/notification-challenge/internal/http/user"
	"github.com/tomygp97/notification-challenge/internal/infrastructure/crypto"
	"github.com/tomygp97/notification-challenge/internal/infrastructure/mysql"
	"github.com/tomygp97/notification-challenge/internal/infrastructure/senders"
	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
	"github.com/tomygp97/notification-challenge/internal/server"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	db, err := mysql.Connect()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ Successful connection with MySQL")
	defer db.Close()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	jwtManager := crypto.NewJWTManager(os.Getenv("JWT_SECRET"), 24*time.Hour)
	userRepo := mysql.NewUserRepository(db)
	hasher := crypto.NewBcryptPasswordHasher(bcrypt.DefaultCost)
	userService := appUser.NewService(userRepo, hasher)
	userHandler := httpUser.NewHandler(userService, jwtManager)

	notificationRepo := mysql.NewNotificationRepository(db)
	emailSender := senders.NewEmailSender(userRepo)
	smsSender := senders.NewSMSSender()
	pushSender := senders.NewPushSender()
	multiSender := senders.NewMultiSender(map[domainNotification.Channel]appNotification.Sender{
		domainNotification.ChannelEmail: emailSender,
		domainNotification.ChannelSMS:   smsSender,
		domainNotification.ChannelPush:  pushSender,
	})

	notificationService := appNotification.NewService(notificationRepo, userRepo, multiSender)
	notificationHandler := httpNotification.NewHandler(notificationService)

	handlers := &server.HTTPHandler{User: userHandler, Notification: notificationHandler}
	authMiddleware := server.AuthMiddleware(jwtManager, userRepo)
	router := server.NewRouter(handlers, authMiddleware)

	srv := server.New(":8080", logger, router)

	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	if err := srv.Shutdown(context.Background()); err != nil {
		log.Fatal(err)
	}

	logger.Info("Server stopped")
}
