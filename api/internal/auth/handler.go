package auth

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
	auth := rg.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
}

// Register godoc
// @Summary      Register user
// @Description  Creates a new user account.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      RegisterRequest  true  "Registration payload"
// @Success      201   {object}  UserEnvelope
// @Failure      400   {object}  ErrorResponse
// @Router       /auth/register [post]
func (h *Handler) Register(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	var req RegisterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	user, err := h.svc.Register(reqCtx, &req)
	if replyErr(ctx, err) {
		return
	}

	ctx.JSON(http.StatusCreated, UserEnvelope{Data: UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}})
}

// Login godoc
// @Summary      Login
// @Description  Authenticates a user and returns basic user fields in the JSON body; the session JWT is set as an HTTP-only cookie (see cookie name in server config).
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      LoginRequest    true  "Credentials"
// @Success      200   {object}  LoginEnvelope
// @Failure      401   {object}  ErrorResponse
// @Router       /auth/login [post]
func (h *Handler) Login(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	var req LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	token, user, err := h.svc.Login(reqCtx, &req)

	if replyErr(ctx, err) {
		return
	}

	setAuthCookie(ctx, token)

	ctx.JSON(http.StatusOK, LoginEnvelope{Data: LoginResponse{
		ID:    user.ID,
		Email: user.Email,
	}})
}
