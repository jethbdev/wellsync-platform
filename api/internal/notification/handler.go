package notification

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

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/notifications")
	g.GET("", h.ListNotifications)
	g.PATCH("/:notificationId/read", h.MarkAsRead)
	g.PATCH("/read-all", h.MarkAllAsRead)
	g.DELETE("/:notificationId", h.DeleteNotification)
}

// ListNotifications godoc
// @Summary      List notifications
// @Tags         notifications
// @Produce      json
// @Param        read    query    boolean  false  "Filter by read state"
// @Param        limit   query    integer  false  "Maximum items to return"
// @Success      200     {object}  NotificationListEnvelope
// @Router       /notifications [get]
func (h *Handler) ListNotifications(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListNotifications(reqCtx, 0, nil, 30); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, NotificationListEnvelope{Data: []NotificationResponse{}, Meta: ListMeta{Total: 0}})
}

// MarkAsRead godoc
// @Summary      Mark notification as read
// @Tags         notifications
// @Produce      json
// @Param        notificationId  path      integer  true  "Notification ID"
// @Success      200             {object}  NotificationEnvelope
// @Router       /notifications/{notificationId}/read [patch]
func (h *Handler) MarkAsRead(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.MarkAsRead(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, NotificationEnvelope{Data: NotificationResponse{}})
}

// MarkAllAsRead godoc
// @Summary      Mark all notifications read
// @Tags         notifications
// @Produce      json
// @Success      200  {object}  MarkAllAsReadEnvelope
// @Router       /notifications/read-all [patch]
func (h *Handler) MarkAllAsRead(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.MarkAllAsRead(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, MarkAllAsReadEnvelope{Data: MarkAllAsReadResponse{}})
}

// DeleteNotification godoc
// @Summary      Delete notification
// @Tags         notifications
// @Param        notificationId  path  integer  true  "Notification ID"
// @Success      204  "No Content"
// @Router       /notifications/{notificationId} [delete]
func (h *Handler) DeleteNotification(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteNotification(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}
