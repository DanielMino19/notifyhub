package contact

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Handler holds the HTTP handlers for the contact domain.
type Handler struct {
	svc *Service
}

// NewHandler returns a new Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func pagination(c *fiber.Ctx) (limit, offset int) {
	limit, _ = strconv.Atoi(c.Query("limit", "20"))
	offset, _ = strconv.Atoi(c.Query("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return
}

// CreateContact godoc
// @Summary      Create contact
// @Description  Create a new contact for a tenant
// @Tags         contacts
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string                true  "Tenant UUID"
// @Param        body       body      CreateContactRequest  true  "Contact data"
// @Success      201        {object}  Contact
// @Failure      400        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/contacts [post]
func (h *Handler) CreateContact(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	var body CreateContactRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}
	contact, err := h.svc.CreateContact(c.Context(), tenantID, body.Name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(contact)
}

// ListContacts godoc
// @Summary      List contacts
// @Description  Get all contacts for a tenant with pagination
// @Tags         contacts
// @Produce      json
// @Param        tenant_id  path   string  true   "Tenant UUID"
// @Param        limit      query  int     false  "Max number of results (default 20)"
// @Param        offset     query  int     false  "Offset for pagination (default 0)"
// @Success      200  {object}  PaginatedContacts
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/contacts [get]
func (h *Handler) ListContacts(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	limit, offset := pagination(c)
	contacts, total, err := h.svc.ListContacts(c.Context(), tenantID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if contacts == nil {
		contacts = []Contact{}
	}
	return c.JSON(PaginatedContacts{Data: contacts, Total: total, Limit: limit, Offset: offset})
}

// GetContactByID godoc
// @Summary      Get contact by ID
// @Description  Get a single contact by UUID
// @Tags         contacts
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant UUID"
// @Param        id         path      string  true  "Contact UUID"
// @Success      200  {object}  Contact
// @Failure      404  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/contacts/{id} [get]
func (h *Handler) GetContactByID(c *fiber.Ctx) error {
	contact, err := h.svc.GetContactByID(c.Context(), c.Params("tenant_id"), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
	}
	return c.JSON(contact)
}

// DeleteContact godoc
// @Summary      Delete contact
// @Description  Delete a contact by UUID
// @Tags         contacts
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Contact UUID"
// @Success      204
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/contacts/{id} [delete]
func (h *Handler) DeleteContact(c *fiber.Ctx) error {
	if err := h.svc.DeleteContact(c.Context(), c.Params("tenant_id"), c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// AddContactChannel godoc
// @Summary      Add contact channel
// @Description  Add a communication channel (email, sms, whatsapp) to a contact
// @Tags         contacts
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string                       true  "Tenant UUID"
// @Param        id         path      string                       true  "Contact UUID"
// @Param        body       body      CreateContactChannelRequest  true  "Channel data"
// @Success      201  {object}  ContactChannel
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/contacts/{id}/channels [post]
func (h *Handler) AddContactChannel(c *fiber.Ctx) error {
	var body CreateContactChannelRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.Type == "" || body.Value == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "type and value are required"})
	}
	ch, err := h.svc.AddContactChannel(c.Context(), c.Params("id"), body.Type, body.Value)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(ch)
}

// ListContactChannels godoc
// @Summary      List contact channels
// @Description  Get all channels for a contact
// @Tags         contacts
// @Produce      json
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Contact UUID"
// @Success      200  {array}   ContactChannel
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/contacts/{id}/channels [get]
func (h *Handler) ListContactChannels(c *fiber.Ctx) error {
	channels, err := h.svc.ListContactChannels(c.Context(), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if channels == nil {
		channels = []ContactChannel{}
	}
	return c.JSON(channels)
}

// DeleteContactChannel godoc
// @Summary      Delete contact channel
// @Description  Remove a channel from a contact
// @Tags         contacts
// @Param        tenant_id   path  string  true  "Tenant UUID"
// @Param        id          path  string  true  "Contact UUID"
// @Param        channel_id  path  string  true  "ContactChannel UUID"
// @Success      204
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/contacts/{id}/channels/{channel_id} [delete]
func (h *Handler) DeleteContactChannel(c *fiber.Ctx) error {
	if err := h.svc.DeleteContactChannel(c.Context(), c.Params("id"), c.Params("channel_id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
