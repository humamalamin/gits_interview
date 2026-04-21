package handler

import (
	"net/http"

	"gits-interview/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthorHandler struct {
	usecase domain.AuthorUsecase
}

func NewAuthorHandler(app *gin.RouterGroup, u domain.AuthorUsecase) {
	handler := &AuthorHandler{
		usecase: u,
	}
	r := app.Group("/authors")
	{
		r.GET("", handler.FindAll)
		r.GET("/:id", handler.FindByID)
		r.POST("", handler.Create)
		r.PUT("/:id", handler.Update)
		r.DELETE("/:id", handler.Delete)
	}
}

// FindAll godoc
// @Summary      List authors
// @Description  Get all authors with pagination
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        page    query     int  false  "Page number" default(1)
// @Param        limit   query     int  false  "Page limit" default(10)
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=[]domain.Author,meta=domain.Meta}
// @Router       /authors [get]
func (h *AuthorHandler) FindAll(c *gin.Context) {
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
// @Summary      Get author by ID
// @Description  Get single author directly
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Author ID"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=domain.Author}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /authors/{id} [get]
func (h *AuthorHandler) FindByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid author ID", err))
		return
	}

	author, err := h.usecase.FindByID(c.Request.Context(), id)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", author, nil, 0)
}

// Create godoc
// @Summary      Create author
// @Description  Create a new author
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        request body domain.AuthorRequest true "Author data"
// @Security     BearerAuth
// @Success      201  {object}  domain.SuccessResponse{data=domain.Author}
// @Failure      400  {object}  domain.ErrorResponse
// @Router       /authors [post]
func (h *AuthorHandler) Create(c *gin.Context) {
	var req domain.AuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	author, err := h.usecase.Create(c.Request.Context(), &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusCreated, "success", author, nil, 0)
}

// Update godoc
// @Summary      Update author
// @Description  Update existing author by ID
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id      path      string  true  "Author ID"
// @Param        request body domain.AuthorRequest true "Updated author data"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=domain.Author}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /authors/{id} [put]
func (h *AuthorHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid author ID", err))
		return
	}

	var req domain.AuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	author, err := h.usecase.Update(c.Request.Context(), id, &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", author, nil, 0)
}

// Delete godoc
// @Summary      Delete author
// @Description  Delete an author by ID
// @Tags         authors
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Author ID"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /authors/{id} [delete]
func (h *AuthorHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid author ID", err))
		return
	}

	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", nil, nil, 0)
}
