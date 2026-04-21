package handler

import (
	"net/http"

	"gits-interview/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PublisherHandler struct {
	usecase domain.PublisherUsecase
}

func NewPublisherHandler(app *gin.RouterGroup, u domain.PublisherUsecase) {
	handler := &PublisherHandler{
		usecase: u,
	}
	r := app.Group("/publishers")
	{
		r.GET("", handler.FindAll)
		r.GET("/:id", handler.FindByID)
		r.POST("", handler.Create)
		r.PUT("/:id", handler.Update)
		r.DELETE("/:id", handler.Delete)
	}
}

// FindAll godoc
// @Summary      List publishers
// @Description  Get all publishers with pagination
// @Tags         publishers
// @Accept       json
// @Produce      json
// @Param        page    query     int  false  "Page number" default(1)
// @Param        limit   query     int  false  "Page limit" default(10)
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=[]domain.Publisher,meta=domain.Meta}
// @Router       /publishers [get]
func (h *PublisherHandler) FindAll(c *gin.Context) {
	var pagination domain.Pagination
	_ = c.ShouldBindQuery(&pagination)

	items, total, err := h.usecase.FindAll(c.Request.Context(), &pagination)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", items, &pagination, total)
}

// FindByID godoc
// @Summary      Get publisher by ID
// @Description  Get single publisher
// @Tags         publishers
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Publisher ID"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=domain.Publisher}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /publishers/{id} [get]
func (h *PublisherHandler) FindByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid publisher ID", err))
		return
	}

	publisher, err := h.usecase.FindByID(c.Request.Context(), id)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", publisher, nil, 0)
}

// Create godoc
// @Summary      Create publisher
// @Description  Create a new publisher
// @Tags         publishers
// @Accept       json
// @Produce      json
// @Param        request body domain.PublisherRequest true "Publisher data"
// @Security     BearerAuth
// @Success      201  {object}  domain.SuccessResponse{data=domain.Publisher}
// @Failure      400  {object}  domain.ErrorResponse
// @Router       /publishers [post]
func (h *PublisherHandler) Create(c *gin.Context) {
	var req domain.PublisherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	publisher, err := h.usecase.Create(c.Request.Context(), &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusCreated, "success", publisher, nil, 0)
}

// Update godoc
// @Summary      Update publisher
// @Description  Update existing publisher
// @Tags         publishers
// @Accept       json
// @Produce      json
// @Param        id      path      string  true  "Publisher ID"
// @Param        request body domain.PublisherRequest true "Updated publisher data"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=domain.Publisher}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /publishers/{id} [put]
func (h *PublisherHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid publisher ID", err))
		return
	}

	var req domain.PublisherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	publisher, err := h.usecase.Update(c.Request.Context(), id, &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", publisher, nil, 0)
}

// Delete godoc
// @Summary      Delete publisher
// @Description  Delete a publisher by ID
// @Tags         publishers
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Publisher ID"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /publishers/{id} [delete]
func (h *PublisherHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid publisher ID", err))
		return
	}

	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", nil, nil, 0)
}
