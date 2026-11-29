package main

import (
	"context"
	"log"

	"github.com/DanielMino19/notifyhub/internal/channel"
	"github.com/DanielMino19/notifyhub/internal/config"
	"github.com/DanielMino19/notifyhub/internal/contact"
	"github.com/DanielMino19/notifyhub/internal/crypto"
	"github.com/DanielMino19/notifyhub/internal/database"
	"github.com/DanielMino19/notifyhub/internal/message"
	"github.com/DanielMino19/notifyhub/internal/tenant"
)

var seedTenants = []string{
	"Palestra Gym",
	"CrossFit Box Norte",
	"Yoga Studio Zen",
	"Swimming Club Aqua",
	"Fitness Club Elite",
	"Pilates Studio Flex",
	"Martial Arts Dojo",
	"Cycling Hub Veloce",
	"Boxing Academy Pro",
	"Dance Studio Move",
}

func main() {
	cfg := config.Load()
	db := database.NewPostgres(cfg.DBUrl)
	defer db.Close()

	ctx := context.Background()

	tenantRepo := tenant.NewRepository(db)
	contactRepo := contact.NewRepository(db)
	channelRepo := channel.NewRepository(db)
	messageRepo := message.NewRepository(db)

	log.Println("Starting seed...")

	for i, name := range seedTenants {
		t, err := tenantRepo.Create(ctx, name)
		if err != nil {
			log.Printf("  SKIP tenant %s: %v\n", name, err)
			continue
		}
		log.Printf("  tenant OK  %s  (%s)\n", t.Name, t.ID)

		// --- Contacts ---
		contactNames := []string{"Alice", "Bob"}
		contactEmails := []string{
			"alice@example.com",
			"bob@example.com",
		}
		contactPhones := []string{"+15550000001", "+15550000002"}

		for j, cName := range contactNames {
			c, err := contactRepo.CreateContact(ctx, t.ID, cName)
			if err != nil {
				log.Printf("    SKIP contact %s: %v\n", cName, err)
				continue
			}
			log.Printf("    contact OK  %s  (%s)\n", c.Name, c.ID)

			_, _ = contactRepo.AddContactChannel(ctx, c.ID, "email", contactEmails[j])
			_, _ = contactRepo.AddContactChannel(ctx, c.ID, "sms", contactPhones[j])
			_, _ = contactRepo.AddContactChannel(ctx, c.ID, "whatsapp", contactPhones[j])
		}

		// --- Channels ---
		channelTypes := []string{"email", "sms", "whatsapp"}
		for _, chType := range channelTypes {
			ch, err := channelRepo.CreateChannel(ctx, t.ID, chType)
			if err != nil {
				log.Printf("    SKIP channel %s: %v\n", chType, err)
				continue
			}
			log.Printf("    channel OK  %s  (%s)\n", ch.Type, ch.ID)

			// Add a fake credential
			enc, err := crypto.Encrypt(cfg.EncryptionKey, "fake-credential-"+chType)
			if err != nil {
				log.Fatalf("encrypt seed credential: %v", err)
			}
			_, _ = channelRepo.AddCredential(ctx, ch.ID, "api_key", enc)
		}

		// --- Message (only first 2 tenants to keep seed short) ---
		if i >= 2 {
			continue
		}
		msg, err := messageRepo.CreateMessage(ctx, t.ID, "Hello! This is a notification from "+t.Name+". Your appointment is tomorrow.")
		if err != nil {
			log.Printf("    SKIP message: %v\n", err)
			continue
		}
		log.Printf("    message OK  (%s)\n", msg.ID)
	}

	log.Println("Seed completed.")
}
