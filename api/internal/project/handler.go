package project

import (
	"net/http"
	"strconv"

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
	g := rg.Group("/projects")
	g.GET("", h.ListProjects)
	g.POST("", h.CreateProject)
	g.GET("/:projectId", h.GetProject)
	g.PATCH("/:projectId", h.UpdateProject)
	g.DELETE("/:projectId", h.DeleteProject)

	g.GET("/:projectId/members", h.ListMembers)
	g.POST("/:projectId/members", h.AddMember)
	g.PATCH("/:projectId/members/:userId", h.UpdateMember)
	g.DELETE("/:projectId/members/:userId", h.RemoveMember)

	g.GET("/:projectId/environments", h.ListEnvironments)
	g.POST("/:projectId/environments", h.CreateEnvironment)
	g.PATCH("/:projectId/environments/:envId", h.UpdateEnvironment)
	g.DELETE("/:projectId/environments/:envId", h.DeleteEnvironment)

	g.GET("/:projectId/variables", h.ListVariables)
	g.POST("/:projectId/variables", h.CreateVariable)
	g.PUT("/:projectId/variables/:varId", h.UpdateVariable)
	g.DELETE("/:projectId/variables/:varId", h.DeleteVariable)

	g.GET("/:projectId/functions", h.ListFunctions)
	g.POST("/:projectId/functions", h.CreateFunction)
	g.PUT("/:projectId/functions/:fnId", h.UpdateFunction)
	g.DELETE("/:projectId/functions/:fnId", h.DeleteFunction)
}

// ListProjects godoc
// @Summary      List projects
// @Tags         projects
// @Produce      json
// @Success      200  {object}  ProjectListEnvelope
// @Router       /projects [get]
func (h *Handler) ListProjects(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	userID := ctx.GetUint("user_id")

	projects, err := h.svc.ListProjects(reqCtx, userID)

	if replyErr(ctx, err) {
		return
	}

	res := make([]ProjectResponse, 0, len(projects))

	for _, p := range projects {
		res = append(res, ProjectResponse{
			ID:      p.ID,
			Name:    p.Name,
			BaseURL: p.BaseURL,
			OwnerID: p.OwnerID,
		})
	}

	ctx.JSON(http.StatusOK, ProjectListEnvelope{Data: res, Meta: ListMeta{Total: len(projects)}})
}

// CreateProject godoc
// @Summary      Create project
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        body  body      CreateProjectRequest  true  "Project payload"
// @Success      201   {object}  ProjectEnvelope
// @Router       /projects [post]
func (h *Handler) CreateProject(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	var req CreateProjectRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	}

	userID := ctx.GetUint("user_id")

	project, err := h.svc.CreateProject(reqCtx, userID, &req)
	if replyErr(ctx, err) {
		return
	}

	ctx.JSON(http.StatusCreated, ProjectEnvelope{Data: ProjectResponse{
		ID:      project.ID,
		Name:    project.Name,
		BaseURL: project.BaseURL,
		OwnerID: project.OwnerID,
	}})
}

// GetProject godoc
// @Summary      Get project
// @Tags         projects
// @Produce      json
// @Param        projectId  path      integer  true  "Project ID"
// @Success      200        {object}  ProjectEnvelope
// @Router       /projects/{projectId} [get]
func (h *Handler) GetProject(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	idStr := ctx.Param("projectId")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid id"})
	}

	project, err := h.svc.GetProject(reqCtx, uint(id))

	if replyErr(ctx, err) {
		return
	}

	ctx.JSON(http.StatusOK, ProjectEnvelope{Data: ProjectResponse{
		ID:      project.ID,
		Name:    project.Name,
		BaseURL: project.BaseURL,
		OwnerID: project.OwnerID,
	}})
}

// UpdateProject godoc
// @Summary      Update project
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        body       body      UpdateProjectRequest  true  "Update payload"
// @Success      200        {object}  ProjectEnvelope
// @Router       /projects/{projectId} [patch]
func (h *Handler) UpdateProject(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateProject(reqCtx, 0, &Project{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectEnvelope{Data: ProjectResponse{}})
}

// DeleteProject godoc
// @Summary      Delete project
// @Tags         projects
// @Param        projectId  path  integer  true  "Project ID"
// @Success      204  "No Content"
// @Router       /projects/{projectId} [delete]
func (h *Handler) DeleteProject(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteProject(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}

// ListMembers godoc
// @Summary      List project members
// @Tags         projects
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Success      200  {object}  ProjectMemberListEnvelope
// @Router       /projects/{projectId}/members [get]
func (h *Handler) ListMembers(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListMembers(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectMemberListEnvelope{Data: []ProjectMemberResponse{}, Meta: ListMeta{Total: 0}})
}

// AddMember godoc
// @Summary      Add project member
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        body       body      AddMemberRequest  true  "Member payload"
// @Success      201        {object}  ProjectMemberEnvelope
// @Router       /projects/{projectId}/members [post]
func (h *Handler) AddMember(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.AddMember(reqCtx, 0, &ProjectMember{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, ProjectMemberEnvelope{Data: ProjectMemberResponse{}})
}

// UpdateMember godoc
// @Summary      Update project member
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        userId     path      integer                 true  "User ID"
// @Param        body       body      UpdateMemberRequest  true  "Update payload"
// @Success      200        {object}  ProjectMemberEnvelope
// @Router       /projects/{projectId}/members/{userId} [patch]
func (h *Handler) UpdateMember(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateMember(reqCtx, 0, 0, &ProjectMember{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectMemberEnvelope{Data: ProjectMemberResponse{}})
}

// RemoveMember godoc
// @Summary      Remove project member
// @Tags         projects
// @Param        projectId  path  integer  true  "Project ID"
// @Param        userId     path  integer  true  "User ID"
// @Success      204  "No Content"
// @Router       /projects/{projectId}/members/{userId} [delete]
func (h *Handler) RemoveMember(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.RemoveMember(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}

// ListEnvironments godoc
// @Summary      List environments
// @Tags         projects
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Success      200        {object}  ProjectEnvironmentListEnvelope
// @Router       /projects/{projectId}/environments [get]
func (h *Handler) ListEnvironments(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListEnvironments(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectEnvironmentListEnvelope{Data: []ProjectEnvironmentResponse{}, Meta: ListMeta{Total: 0}})
}

// CreateEnvironment godoc
// @Summary      Create environment
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        body       body      CreateEnvironmentRequest  true  "Environment payload"
// @Success      201        {object}  ProjectEnvironmentEnvelope
// @Router       /projects/{projectId}/environments [post]
func (h *Handler) CreateEnvironment(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateEnvironment(reqCtx, 0, &ProjectEnvironment{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, ProjectEnvironmentEnvelope{Data: ProjectEnvironmentResponse{}})
}

// UpdateEnvironment godoc
// @Summary      Update environment
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        envId      path      integer                 true  "Environment ID"
// @Param        body       body      UpdateEnvironmentRequest  true  "Update payload"
// @Success      200        {object}  ProjectEnvironmentEnvelope
// @Router       /projects/{projectId}/environments/{envId} [patch]
func (h *Handler) UpdateEnvironment(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateEnvironment(reqCtx, 0, 0, &ProjectEnvironment{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectEnvironmentEnvelope{Data: ProjectEnvironmentResponse{}})
}

// DeleteEnvironment godoc
// @Summary      Delete environment
// @Tags         projects
// @Param        projectId  path  integer  true  "Project ID"
// @Param        envId      path  integer  true  "Environment ID"
// @Success      204  "No Content"
// @Router       /projects/{projectId}/environments/{envId} [delete]
func (h *Handler) DeleteEnvironment(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteEnvironment(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}

// ListVariables godoc
// @Summary      List project variables
// @Tags         projects
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Success      200        {object}  ProjectVariableListEnvelope
// @Router       /projects/{projectId}/variables [get]
func (h *Handler) ListVariables(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListVariables(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectVariableListEnvelope{Data: []ProjectVariableResponse{}, Meta: ListMeta{Total: 0}})
}

// CreateVariable godoc
// @Summary      Create variable
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        body       body      CreateVariableRequest  true  "Variable payload"
// @Success      201        {object}  ProjectVariableEnvelope
// @Router       /projects/{projectId}/variables [post]
func (h *Handler) CreateVariable(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateVariable(reqCtx, 0, &ProjectVariable{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, ProjectVariableEnvelope{Data: ProjectVariableResponse{}})
}

// UpdateVariable godoc
// @Summary      Update variable
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        varId      path      integer                 true  "Variable ID"
// @Param        body       body      UpdateVariableRequest  true  "Update payload"
// @Success      200        {object}  ProjectVariableEnvelope
// @Router       /projects/{projectId}/variables/{varId} [put]
func (h *Handler) UpdateVariable(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateVariable(reqCtx, 0, 0, &ProjectVariable{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectVariableEnvelope{Data: ProjectVariableResponse{}})
}

// DeleteVariable godoc
// @Summary      Delete variable
// @Tags         projects
// @Param        projectId  path  integer  true  "Project ID"
// @Param        varId      path  integer  true  "Variable ID"
// @Success      204  "No Content"
// @Router       /projects/{projectId}/variables/{varId} [delete]
func (h *Handler) DeleteVariable(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteVariable(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}

// ListFunctions godoc
// @Summary      List project functions
// @Tags         projects
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Success      200        {object}  ProjectFunctionListEnvelope
// @Router       /projects/{projectId}/functions [get]
func (h *Handler) ListFunctions(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListFunctions(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectFunctionListEnvelope{Data: []ProjectFunctionResponse{}, Meta: ListMeta{Total: 0}})
}

// CreateFunction godoc
// @Summary      Create function
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        body       body      CreateFunctionRequest  true  "Function payload"
// @Success      201        {object}  ProjectFunctionEnvelope
// @Router       /projects/{projectId}/functions [post]
func (h *Handler) CreateFunction(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateFunction(reqCtx, 0, &ProjectFunction{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, ProjectFunctionEnvelope{Data: ProjectFunctionResponse{}})
}

// UpdateFunction godoc
// @Summary      Update function
// @Tags         projects
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        fnId       path      integer                 true  "Function ID"
// @Param        body       body      UpdateFunctionRequest  true  "Update payload"
// @Success      200        {object}  ProjectFunctionEnvelope
// @Router       /projects/{projectId}/functions/{fnId} [put]
func (h *Handler) UpdateFunction(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateFunction(reqCtx, 0, 0, &ProjectFunction{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ProjectFunctionEnvelope{Data: ProjectFunctionResponse{}})
}

// DeleteFunction godoc
// @Summary      Delete function
// @Tags         projects
// @Param        projectId  path  integer  true  "Project ID"
// @Param        fnId       path  integer  true  "Function ID"
// @Success      204  "No Content"
// @Router       /projects/{projectId}/functions/{fnId} [delete]
func (h *Handler) DeleteFunction(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteFunction(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}
