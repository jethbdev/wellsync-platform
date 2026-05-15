package testcase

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
	g := rg.Group("/projects/:projectId/suites/:suiteId/cases")
	g.GET("", h.ListCases)
	g.POST("", h.CreateCase)
	g.GET("/:caseId", h.GetCase)
	g.PATCH("/:caseId", h.UpdateCase)
	g.DELETE("/:caseId", h.DeleteCase)
	g.GET("/:caseId/comments", h.ListComments)
	g.POST("/:caseId/comments", h.CreateComment)
	g.DELETE("/:caseId/comments/:commentId", h.DeleteComment)
}

// ListCases godoc
// @Summary      List cases
// @Tags         testcases
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Success      200        {object}  TestCaseListEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases [get]
func (h *Handler) ListCases(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListCases(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestCaseListEnvelope{Data: []TestCaseResponse{}, Meta: ListMeta{Total: 0}})
}

// CreateCase godoc
// @Summary      Create case
// @Tags         testcases
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        suiteId    path      integer                 true  "Suite ID"
// @Param        body       body      CreateCaseRequest  true  "Case payload"
// @Success      201        {object}  TestCaseEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases [post]
func (h *Handler) CreateCase(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateCase(reqCtx, 0, 0, &TestCase{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, TestCaseEnvelope{Data: TestCaseResponse{}})
}

// GetCase godoc
// @Summary      Get case
// @Tags         testcases
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Param        caseId     path  integer  true  "Case ID"
// @Success      200        {object}  TestCaseEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId} [get]
func (h *Handler) GetCase(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.GetCase(reqCtx, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestCaseEnvelope{Data: TestCaseResponse{}})
}

// UpdateCase godoc
// @Summary      Update case
// @Tags         testcases
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        suiteId    path      integer                 true  "Suite ID"
// @Param        caseId     path      integer                 true  "Case ID"
// @Param        body       body      UpdateCaseRequest  true  "Update payload"
// @Success      200        {object}  TestCaseEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId} [patch]
func (h *Handler) UpdateCase(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateCase(reqCtx, 0, 0, 0, &TestCase{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestCaseEnvelope{Data: TestCaseResponse{}})
}

// DeleteCase godoc
// @Summary      Delete case
// @Tags         testcases
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Param        caseId     path  integer  true  "Case ID"
// @Success      204        "No Content"
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId} [delete]
func (h *Handler) DeleteCase(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteCase(reqCtx, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}

// ListComments godoc
// @Summary      List case comments
// @Description  Requires project membership.
// @Tags         comments
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Param        caseId     path  integer  true  "Case ID"
// @Success      200        {object}  TestCaseCommentListEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId}/comments [get]
func (h *Handler) ListComments(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListComments(reqCtx, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestCaseCommentListEnvelope{Data: []TestCaseCommentResponse{}, Meta: ListMeta{Total: 0}})
}

// CreateComment godoc
// @Summary      Create case comment
// @Description  Requires project membership.
// @Tags         comments
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        suiteId    path      integer                 true  "Suite ID"
// @Param        caseId     path      integer                 true  "Case ID"
// @Param        body       body      CreateCommentRequest  true  "Comment payload"
// @Success      201        {object}  TestCaseCommentEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId}/comments [post]
func (h *Handler) CreateComment(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateComment(reqCtx, 0, 0, 0, &TestCaseComment{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, TestCaseCommentEnvelope{Data: TestCaseCommentResponse{}})
}

// DeleteComment godoc
// @Summary      Delete case comment
// @Description  Requires project membership.
// @Tags         comments
// @Param        projectId   path  integer  true  "Project ID"
// @Param        suiteId     path  integer  true  "Suite ID"
// @Param        caseId      path  integer  true  "Case ID"
// @Param        commentId   path  integer  true  "Comment ID"
// @Success      204         "No Content"
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId}/comments/{commentId} [delete]
func (h *Handler) DeleteComment(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteComment(reqCtx, 0, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}
