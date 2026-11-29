package tenant

import (
	"github.com/gofiber/fiber/v2"
)

// CreateTenantRequest is the request body for creating a tenant.
type CreateTenantRequest struct {
	Name string `json:"name" example:"Palestra Gym"`
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// CreateTenant godoc
// @Summary      Create tenant
// @Description  Create a new tenant
// @Tags         tenants
// @Accept       json
// @Produce      json
// @Param        tenant  body      CreateTenantRequest  true  "Tenant name"
// @Success      201     {object}  Tenant
// @Failure      400     {object}  map[string]string
// @Failure      500     {object}  map[string]string
// @Router       /api/tenants [post]
func (h *Handler) CreateTenant(c *fiber.Ctx) error {
	var body CreateTenantRequest
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if body.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}

	t, err := h.svc.Create(c.Context(), body.Name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(t)
}

// ListTenants godoc
// @Summary      List tenants
// @Description  Get all tenants
// @Tags         tenants
// @Produce      json
// @Success      200  {array}   Tenant
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants [get]
func (h *Handler) ListTenants(c *fiber.Ctx) error {
	tenants, err := h.svc.GetAll(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if tenants == nil {
		tenants = []Tenant{}
	}
	return c.JSON(tenants)
}

// GetTenantByID godoc
// @Summary      Get tenant by ID
// @Description  Get a single tenant by UUID
// @Tags         tenants
// @Produce      json
// @Param        id   path      string  true  "Tenant UUID"
// @Success      200  {object}  Tenant
// @Failure      404  {object}  map[string]string
// @Router       /api/tenants/{id} [get]
func (h *Handler) GetTenantByID(c *fiber.Ctx) error {
	id := c.Params("id")
	t, err := h.svc.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "tenant not found"})
	}
	return c.JSON(t)
}

// DeleteTenant godoc
// @Summary      Delete tenant
// @Description  Delete a tenant by UUID
// @Tags         tenants
// @Param        id   path  string  true  "Tenant UUID"
// @Success      204
// @Failure      500  {object}  map[string]string
// @Router       /api/tenants/{id} [delete]
func (h *Handler) DeleteTenant(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.svc.Delete(c.Context(), id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
