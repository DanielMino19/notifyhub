package message

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Handler holds the HTTP handlers for the message domain.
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

// CreateMessage godoc
// @Summary      Create message
// @Description  Create a new message for a tenant
// @Tags         messages
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string                true  "Tenant UUID"
// @Param        body       body      CreateMessageRequest  true  "Message data"
// @Success      201  {object}  Message
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages [post]
func (h *Handler) CreateMessage(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	var body CreateMessageRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.Content == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "content is required"})
	}
	msg, err := h.svc.CreateMessage(c.Context(), tenantID, body.Content)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(msg)
}

// ListMessages godoc
// @Summary      List messages
// @Description  Get all messages for a tenant with pagination
// @Tags         messages
// @Produce      json
// @Param        tenant_id  path   string  true   "Tenant UUID"
// @Param        limit      query  int     false  "Max number of results (default 20)"
// @Param        offset     query  int     false  "Offset for pagination (default 0)"
// @Success      200  {object}  PaginatedMessages
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages [get]
func (h *Handler) ListMessages(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	limit, offset := pagination(c)
	msgs, total, err := h.svc.ListMessages(c.Context(), tenantID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if msgs == nil {
		msgs = []Message{}
	}
	return c.JSON(PaginatedMessages{Data: msgs, Total: total, Limit: limit, Offset: offset})
}

// GetMessageByID godoc
// @Summary      Get message by ID
// @Description  Get a single message by UUID
// @Tags         messages
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant UUID"
// @Param        id         path      string  true  "Message UUID"
// @Success      200  {object}  Message
// @Failure      404  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages/{id} [get]
func (h *Handler) GetMessageByID(c *fiber.Ctx) error {
	msg, err := h.svc.GetMessageByID(c.Context(), c.Params("tenant_id"), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "message not found"})
	}
	return c.JSON(msg)
}

// DeleteMessage godoc
// @Summary      Delete message
// @Description  Delete a message by UUID
// @Tags         messages
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Message UUID"
// @Success      204
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages/{id} [delete]
func (h *Handler) DeleteMessage(c *fiber.Ctx) error {
	if err := h.svc.DeleteMessage(c.Context(), c.Params("tenant_id"), c.Params("id")); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// AddTarget godoc
// @Summary      Add message target
// @Description  Add a contact+channel target to a message
// @Tags         messages
// @Accept       json
// @Produce      json
// @Param        tenant_id  path      string               true  "Tenant UUID"
// @Param        id         path      string               true  "Message UUID"
// @Param        body       body      CreateTargetRequest  true  "Target data"
// @Success      201  {object}  MessageTarget
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages/{id}/targets [post]
func (h *Handler) AddTarget(c *fiber.Ctx) error {
	var body CreateTargetRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.ContactID == "" || body.ChannelID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "contact_id and channel_id are required"})
	}
	target, err := h.svc.AddTarget(c.Context(), c.Params("tenant_id"), c.Params("id"), body.ContactID, body.ChannelID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(target)
}

// ListTargets godoc
// @Summary      List message targets
// @Description  Get all targets for a message
// @Tags         messages
// @Produce      json
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Message UUID"
// @Success      200  {array}   MessageTarget
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages/{id}/targets [get]
func (h *Handler) ListTargets(c *fiber.Ctx) error {
	targets, err := h.svc.ListTargets(c.Context(), c.Params("tenant_id"), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if targets == nil {
		targets = []MessageTarget{}
	}
	return c.JSON(targets)
}

// GetTargetByID godoc
// @Summary      Get target by ID
// @Description  Get a single message target by UUID
// @Tags         messages
// @Produce      json
// @Param        tenant_id  path      string  true  "Tenant UUID"
// @Param        id         path      string  true  "Message UUID"
// @Param        target_id  path      string  true  "Target UUID"
// @Success      200  {object}  MessageTarget
// @Failure      404  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages/{id}/targets/{target_id} [get]
func (h *Handler) GetTargetByID(c *fiber.Ctx) error {
	target, err := h.svc.GetTargetByID(c.Context(), c.Params("tenant_id"), c.Params("id"), c.Params("target_id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "target not found"})
	}
	return c.JSON(target)
}

// ListAttempts godoc
// @Summary      List delivery attempts
// @Description  Get all delivery attempts for a message target
// @Tags         messages
// @Produce      json
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Message UUID"
// @Param        target_id  path  string  true  "Target UUID"
// @Success      200  {array}   DeliveryAttempt
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages/{id}/targets/{target_id}/attempts [get]
func (h *Handler) ListAttempts(c *fiber.Ctx) error {
	attempts, err := h.svc.ListAttempts(c.Context(), c.Params("tenant_id"), c.Params("id"), c.Params("target_id"))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if attempts == nil {
		attempts = []DeliveryAttempt{}
	}
	return c.JSON(attempts)
}

// SendMessage godoc
// @Summary      Send message
// @Description  Dispatch a message to all its targets. Applies idempotency and exponential backoff rules.
// @Tags         messages
// @Produce      json
// @Param        tenant_id  path  string  true  "Tenant UUID"
// @Param        id         path  string  true  "Message UUID"
// @Success      200  {array}   SendResult
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{tenant_id}/messages/{id}/send [post]
func (h *Handler) SendMessage(c *fiber.Ctx) error {
	results, err := h.svc.Send(c.Context(), c.Params("tenant_id"), c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(results)
}
