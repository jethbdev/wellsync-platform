package testsuite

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
	g := rg.Group("/projects/:projectId/suites")
	g.GET("", h.ListSuites)
	g.POST("", h.CreateSuite)
	g.GET("/:suiteId", h.GetSuite)
	g.PATCH("/:suiteId", h.UpdateSuite)
	g.DELETE("/:suiteId", h.DeleteSuite)
}

// ListSuites godoc
// @Summary      List suites
// @Tags         testsuites
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Success      200        {object}  TestSuiteListEnvelope
// @Router       /projects/{projectId}/suites [get]
func (h *Handler) ListSuites(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListSuites(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestSuiteListEnvelope{Data: []TestSuiteResponse{}, Meta: ListMeta{Total: 0}})
}

// CreateSuite godoc
// @Summary      Create suite
// @Tags         testsuites
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        body       body      CreateSuiteRequest  true  "Suite payload"
// @Success      201        {object}  TestSuiteEnvelope
// @Router       /projects/{projectId}/suites [post]
func (h *Handler) CreateSuite(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateSuite(reqCtx, 0, &TestSuite{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, TestSuiteEnvelope{Data: TestSuiteResponse{}})
}

// GetSuite godoc
// @Summary      Get suite
// @Tags         testsuites
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Success      200        {object}  TestSuiteEnvelope
// @Router       /projects/{projectId}/suites/{suiteId} [get]
func (h *Handler) GetSuite(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.GetSuite(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestSuiteEnvelope{Data: TestSuiteResponse{}})
}

// UpdateSuite godoc
// @Summary      Update suite
// @Tags         testsuites
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        suiteId    path      integer                 true  "Suite ID"
// @Param        body       body      UpdateSuiteRequest  true  "Update payload"
// @Success      200        {object}  TestSuiteEnvelope
// @Router       /projects/{projectId}/suites/{suiteId} [patch]
func (h *Handler) UpdateSuite(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateSuite(reqCtx, 0, 0, &TestSuite{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestSuiteEnvelope{Data: TestSuiteResponse{}})
}

// DeleteSuite godoc
// @Summary      Delete suite
// @Tags         testsuites
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Success      204        "No Content"
// @Router       /projects/{projectId}/suites/{suiteId} [delete]
func (h *Handler) DeleteSuite(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteSuite(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}
