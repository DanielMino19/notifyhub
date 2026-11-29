package channel

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Handler holds the HTTP handlers for the channel domain.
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

// CreateChannel godoc
// @Summary      Create channel
// @Description  Create a new sending channel for a tenant
// @Tags         channels
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string                true  "Tenant UUID"
// @Param        body       body      CreateChannelRequest  true  "Channel data"
// @Success      201  {object}  Channel
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/channels [post]
func (h *Handler) CreateChannel(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	var body CreateChannelRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.Type == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "type is required"})
	}
	ch, err := h.svc.CreateChannel(c.Context(), tenantID, body.Type)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(ch)
}

// ListChannels godoc
// @Summary      List channels
// @Description  Get all channels for a tenant with pagination
// @Tags         channels
// @Produce      json
// @Param        tenant_id  path   string  true   "Tenant UUID"
// @Param        limit      query  int     false  "Max number of results (default 20)"
// @Param        offset     query  int     false  "Offset for pagination (default 0)"
// @Success      200  {object}  PaginatedChannels
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/channels [get]
func (h *Handler) ListChannels(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	limit, offset := pagination(c)
	channels, total, err := h.svc.ListChannels(c.Context(), tenantID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if channels == nil {
		channels = []Channel{}
	}
	return c.JSON(PaginatedChannels{Data: channels, Total: total, Limit: limit, Offset: offset})
}

// GetChannelByID godoc
// @Summary      Get channel by ID
// @Description  Get a single channel by UUID
// @Tags         channels
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant UUID"
// @Param        id         path      string  true  "Channel UUID"
// @Success      200  {object}  Channel
// @Failure      404  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/channels/{id} [get]
func (h *Handler) GetChannelByID(c *fiber.Ctx) error {
	ch, err := h.svc.GetChannelByID(c.Context(), c.Params("tenant_id"), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "channel not found"})
	}
	return c.JSON(ch)
}

// DeleteChannel godoc
// @Summary      Delete channel
// @Description  Delete a channel by UUID
// @Tags         channels
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Channel UUID"
// @Success      204
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/channels/{id} [delete]
func (h *Handler) DeleteChannel(c *fiber.Ctx) error {
	if err := h.svc.DeleteChannel(c.Context(), c.Params("tenant_id"), c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// AddCredential godoc
// @Summary      Add credential
// @Description  Add an encrypted credential (key/value) to a channel
// @Tags         channels
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string                   true  "Tenant UUID"
// @Param        id         path      string                   true  "Channel UUID"
// @Param        body       body      CreateCredentialRequest  true  "Credential data"
// @Success      201  {object}  ChannelCredential
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/channels/{id}/credentials [post]
func (h *Handler) AddCredential(c *fiber.Ctx) error {
	var body CreateCredentialRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.Key == "" || body.Value == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "key and value are required"})
	}
	cred, err := h.svc.AddCredential(c.Context(), c.Params("tenant_id"), c.Params("id"), body.Key, body.Value)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	// Return with value redacted after storing
	cred.Value = ""
	return c.Status(fiber.StatusCreated).JSON(cred)
}

// ListCredentials godoc
// @Summary      List credentials
// @Description  List credentials for a channel (values are redacted)
// @Tags         channels
// @Produce      json
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Channel UUID"
// @Success      200  {array}   ChannelCredential
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/channels/{id}/credentials [get]
func (h *Handler) ListCredentials(c *fiber.Ctx) error {
	creds, err := h.svc.ListCredentials(c.Context(), c.Params("tenant_id"), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if creds == nil {
		creds = []ChannelCredential{}
	}
	return c.JSON(creds)
}

// DeleteCredential godoc
// @Summary      Delete credential
// @Description  Remove a credential from a channel
// @Tags         channels
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Channel UUID"
// @Param        cred_id    path  string  true  "Credential UUID"
// @Success      204
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/channels/{id}/credentials/{cred_id} [delete]
func (h *Handler) DeleteCredential(c *fiber.Ctx) error {
	if err := h.svc.DeleteCredential(c.Context(), c.Params("tenant_id"), c.Params("id"), c.Params("cred_id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
