// @title           NotifyHub API
// @version         1.0
// @description     Multi-tenant notification and message delivery API
// @host            localhost:3000
// @BasePath        /
package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/gofiber/swagger"

	_ "github.com/DanielMino19/notifyhub/docs"
	"github.com/DanielMino19/notifyhub/internal/channel"
	"github.com/DanielMino19/notifyhub/internal/config"
	"github.com/DanielMino19/notifyhub/internal/contact"
	"github.com/DanielMino19/notifyhub/internal/database"
	"github.com/DanielMino19/notifyhub/internal/message"
	"github.com/DanielMino19/notifyhub/internal/router"
	"github.com/DanielMino19/notifyhub/internal/tenant"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatal("invalid configuration: ", err)
	}

	db := database.NewPostgres(cfg.DBUrl)

	app := fiber.New()

	// Tenant
	tenantRepo := tenant.NewRepository(db)
	tenantSvc := tenant.NewService(tenantRepo)
	tenantHandler := tenant.NewHandler(tenantSvc)

	// Contact
	contactRepo := contact.NewRepository(db)
	contactSvc := contact.NewService(contactRepo)
	contactHandler := contact.NewHandler(contactSvc)

	// Channel
	channelRepo := channel.NewRepository(db)
	channelSvc := channel.NewService(channelRepo, cfg.EncryptionKey)
	channelHandler := channel.NewHandler(channelSvc)

	// Message
	messageRepo := message.NewRepository(db)
	messageSvc := message.NewService(messageRepo, cfg)
	messageHandler := message.NewHandler(messageSvc)

	app.Get("/swagger/*", fiberSwagger.HandlerDefault)
	router.Setup(app, router.Handlers{
		Tenant:  tenantHandler,
		Contact: contactHandler,
		Channel: channelHandler,
		Message: messageHandler,
	})

	log.Println("Server running on :" + cfg.Port)
	log.Println("Swagger docs at   : http://localhost:" + cfg.Port + "/swagger/index.html")
	log.Fatal(app.Listen(":" + cfg.Port))
}
