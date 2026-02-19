package handler

import (
	"errors"
	"strconv"

	"github.com/banking-superapp/accounts-service/service"
	"github.com/gofiber/fiber/v2"
)

type AccountHandler struct {
	svc service.AccountService
}

func NewAccountHandler(svc service.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

func (h *AccountHandler) GetAccounts(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	if userID == "" {
		return respond(c, fiber.StatusUnauthorized, nil, "unauthorized")
	}

	summary, err := h.svc.GetAccounts(c.Context(), userID)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}

	return respond(c, fiber.StatusOK, summary, "")
}

func (h *AccountHandler) GetAccount(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	accountID := c.Params("id")

	account, err := h.svc.GetAccount(c.Context(), userID, accountID)
	if err != nil {
		if errors.Is(err, service.ErrAccountNotFound) {
			return respond(c, fiber.StatusNotFound, nil, "account not found")
		}
		if errors.Is(err, service.ErrUnauthorized) {
			return respond(c, fiber.StatusForbidden, nil, "forbidden")
		}
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}

	return respond(c, fiber.StatusOK, account, "")
}

func (h *AccountHandler) GetTransactions(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	accountID := c.Params("id")

	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "20"), 10, 64)

	txns, total, err := h.svc.GetTransactions(c.Context(), userID, accountID, page, limit)
	if err != nil {
		if errors.Is(err, service.ErrAccountNotFound) {
			return respond(c, fiber.StatusNotFound, nil, "account not found")
		}
		if errors.Is(err, service.ErrUnauthorized) {
			return respond(c, fiber.StatusForbidden, nil, "forbidden")
		}
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}

	return respond(c, fiber.StatusOK, fiber.Map{
		"transactions": txns,
		"total":        total,
		"page":         page,
		"limit":        limit,
	}, "")
}

func (h *AccountHandler) ToggleMask(c *fiber.Ctx) error {
	userID := c.Get("X-User-ID")
	accountID := c.Params("id")

	account, err := h.svc.ToggleMask(c.Context(), userID, accountID)
	if err != nil {
		if errors.Is(err, service.ErrAccountNotFound) {
			return respond(c, fiber.StatusNotFound, nil, "account not found")
		}
		if errors.Is(err, service.ErrUnauthorized) {
			return respond(c, fiber.StatusForbidden, nil, "forbidden")
		}
		return respond(c, fiber.StatusInternalServerError, nil, err.Error())
	}

	return respond(c, fiber.StatusOK, fiber.Map{"masked": account.Masked}, "")
}

func respond(c *fiber.Ctx, status int, data interface{}, errMsg string) error {
	if errMsg != "" {
		return c.Status(status).JSON(fiber.Map{"success": false, "error": errMsg})
	}
	return c.Status(status).JSON(fiber.Map{"success": true, "data": data})
}
