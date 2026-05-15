package testrun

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
	suiteRuns := rg.Group("/projects/:projectId/suites/:suiteId/runs")
	suiteRuns.POST("", h.CreateSuiteRun)
	suiteRuns.GET("", h.ListSuiteRuns)
	suiteRuns.GET("/:runId", h.GetSuiteRun)
	suiteRuns.DELETE("/:runId", h.DeleteSuiteRun)

	caseRuns := rg.Group("/projects/:projectId/suites/:suiteId/cases/:caseId/runs")
	caseRuns.POST("", h.CreateCaseRun)
	caseRuns.GET("/:caseRunId", h.GetCaseRun)
	caseRuns.GET("/:caseRunId/recording", h.GetCaseRunRecording)
}

// CreateSuiteRun godoc
// @Summary      Create suite run
// @Tags         testruns
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        suiteId    path      integer                 true  "Suite ID"
// @Param        body       body      CreateSuiteRunRequest  true  "Run payload"
// @Success      201        {object}  TestSuiteRunEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/runs [post]
func (h *Handler) CreateSuiteRun(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateSuiteRun(reqCtx, 0, 0, &TestSuiteRun{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, TestSuiteRunEnvelope{Data: TestSuiteRunResponse{}})
}

// ListSuiteRuns godoc
// @Summary      List suite runs
// @Tags         testruns
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Success      200        {object}  TestSuiteRunListEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/runs [get]
func (h *Handler) ListSuiteRuns(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListSuiteRuns(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestSuiteRunListEnvelope{Data: []TestSuiteRunResponse{}, Meta: ListMeta{Total: 0}})
}

// GetSuiteRun godoc
// @Summary      Get suite run
// @Tags         testruns
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Param        runId      path  integer  true  "Run ID"
// @Success      200        {object}  TestSuiteRunEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/runs/{runId} [get]
func (h *Handler) GetSuiteRun(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.GetSuiteRun(reqCtx, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestSuiteRunEnvelope{Data: TestSuiteRunResponse{}})
}

// DeleteSuiteRun godoc
// @Summary      Delete suite run
// @Tags         testruns
// @Param        projectId  path  integer  true  "Project ID"
// @Param        suiteId    path  integer  true  "Suite ID"
// @Param        runId      path  integer  true  "Run ID"
// @Success      204        "No Content"
// @Router       /projects/{projectId}/suites/{suiteId}/runs/{runId} [delete]
func (h *Handler) DeleteSuiteRun(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteSuiteRun(reqCtx, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}

// CreateCaseRun godoc
// @Summary      Create case run
// @Tags         testruns
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        suiteId    path      integer                 true  "Suite ID"
// @Param        caseId     path      integer                 true  "Case ID"
// @Param        body       body      CreateCaseRunRequest  true  "Case run payload"
// @Success      201        {object}  TestCaseRunEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId}/runs [post]
func (h *Handler) CreateCaseRun(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateCaseRun(reqCtx, 0, 0, 0, &TestCaseRun{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, TestCaseRunEnvelope{Data: TestCaseRunResponse{}})
}

// GetCaseRun godoc
// @Summary      Get case run
// @Tags         testruns
// @Produce      json
// @Param        projectId   path  integer  true  "Project ID"
// @Param        suiteId     path  integer  true  "Suite ID"
// @Param        caseId      path  integer  true  "Case ID"
// @Param        caseRunId   path  integer  true  "Case run ID"
// @Success      200         {object}  TestCaseRunEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId}/runs/{caseRunId} [get]
func (h *Handler) GetCaseRun(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.GetCaseRun(reqCtx, 0, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestCaseRunEnvelope{Data: TestCaseRunResponse{}})
}

// GetCaseRunRecording godoc
// @Summary      Get case run recording
// @Tags         testruns
// @Produce      json
// @Param        projectId   path  integer  true  "Project ID"
// @Param        suiteId     path  integer  true  "Suite ID"
// @Param        caseId      path  integer  true  "Case ID"
// @Param        caseRunId   path  integer  true  "Case run ID"
// @Success      200         {object}  TestCaseRunRecordingEnvelope
// @Router       /projects/{projectId}/suites/{suiteId}/cases/{caseId}/runs/{caseRunId}/recording [get]
func (h *Handler) GetCaseRunRecording(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.GetCaseRunRecording(reqCtx, 0, 0, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, TestCaseRunRecordingEnvelope{Data: TestCaseRunRecordingResponse{}})
}
