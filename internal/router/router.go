package router

import (
	"github.com/DanielMino19/notifyhub/internal/channel"
	"github.com/DanielMino19/notifyhub/internal/contact"
	"github.com/DanielMino19/notifyhub/internal/message"
	"github.com/DanielMino19/notifyhub/internal/tenant"
	"github.com/gofiber/fiber/v2"
)

// Handlers groups all domain handlers.
type Handlers struct {
	Tenant  *tenant.Handler
	Contact *contact.Handler
	Channel *channel.Handler
	Message *message.Handler
}

// Setup registers all API routes on the given Fiber app.
func Setup(app *fiber.App, h Handlers) {
	api := app.Group("/api")

	// Tenants
	tenants := api.Group("/tenants")
	tenants.Post("/", h.Tenant.CreateTenant)
	tenants.Get("/", h.Tenant.ListTenants)
	tenants.Get("/:id", h.Tenant.GetTenantByID)
	tenants.Delete("/:id", h.Tenant.DeleteTenant)

	// Contacts
	contacts := tenants.Group("/:tenant_id/contacts")
	contacts.Post("/", h.Contact.CreateContact)
	contacts.Get("/", h.Contact.ListContacts)
	contacts.Get("/:id", h.Contact.GetContactByID)
	contacts.Delete("/:id", h.Contact.DeleteContact)
	contacts.Post("/:id/channels", h.Contact.AddContactChannel)
	contacts.Get("/:id/channels", h.Contact.ListContactChannels)
	contacts.Delete("/:id/channels/:channel_id", h.Contact.DeleteContactChannel)

	// Channels
	channels := tenants.Group("/:tenant_id/channels")
	channels.Post("/", h.Channel.CreateChannel)
	channels.Get("/", h.Channel.ListChannels)
	channels.Get("/:id", h.Channel.GetChannelByID)
	channels.Delete("/:id", h.Channel.DeleteChannel)
	channels.Post("/:id/credentials", h.Channel.AddCredential)
	channels.Get("/:id/credentials", h.Channel.ListCredentials)
	channels.Delete("/:id/credentials/:cred_id", h.Channel.DeleteCredential)

	// Messages
	msgs := tenants.Group("/:tenant_id/messages")
	msgs.Post("/", h.Message.CreateMessage)
	msgs.Get("/", h.Message.ListMessages)
	msgs.Get("/:id", h.Message.GetMessageByID)
	msgs.Delete("/:id", h.Message.DeleteMessage)
	msgs.Post("/:id/targets", h.Message.AddTarget)
	msgs.Get("/:id/targets", h.Message.ListTargets)
	msgs.Get("/:id/targets/:target_id", h.Message.GetTargetByID)
	msgs.Get("/:id/targets/:target_id/attempts", h.Message.ListAttempts)
	msgs.Post("/:id/send", h.Message.SendMessage)
}
