package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func replyErr(ctx *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
	return true
}

type Handler struct{ svc Service }

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	users.GET("/me", h.GetMe)
	users.PATCH("/me", h.UpdateMe)
	users.PATCH("/me/password", h.ChangePassword)
}

// GetMe godoc
// @Summary      Current user profile
// @Description  Returns the authenticated user.
// @Tags         users
// @Produce      json
// @Success      200  {object}  UserEnvelope
// @Failure      401  {object}  ErrorResponse
// @Router       /users/me [get]
func (h *Handler) GetMe(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	userID := ctx.GetUint("user_id")

	user, err := h.svc.GetMe(reqCtx, userID)

	if replyErr(ctx, err) {
		return
	}

	ctx.JSON(http.StatusOK, UserEnvelope{Data: UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}})
}

// UpdateMe godoc
// @Summary      Update profile
// @Description  Updates the authenticated user.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body      UpdateMeRequest  true  "Update payload"
// @Success      200  "OK (empty body)"
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /users/me [patch]
func (h *Handler) UpdateMe(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	userID := ctx.GetUint("user_id")

	var req UpdateMeRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if err := h.svc.UpdateMe(reqCtx, userID, &req); replyErr(ctx, err) {
		return
	}

	ctx.Status(http.StatusOK)
}

// ChangePassword godoc
// @Summary      Change password
// @Description  Changes the authenticated user's password.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body      ChangePasswordRequest  true  "Password change payload"
// @Success      204  "No Content"
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Router       /users/me/password [patch]
func (h *Handler) ChangePassword(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	userID := ctx.GetUint("user_id")

	var req ChangePasswordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if err := h.svc.ChangePassword(reqCtx, userID, req.CurrentPassword, req.NewPassword); replyErr(ctx, err) {
		return
	}

	ctx.Status(http.StatusNoContent)
}
