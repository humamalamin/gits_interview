package handler

import (
	"net/http"

	"gits-interview/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BookHandler struct {
	usecase domain.BookUsecase
}

func NewBookHandler(app *gin.RouterGroup, u domain.BookUsecase) {
	handler := &BookHandler{
		usecase: u,
	}
	r := app.Group("/books")
	{
		r.GET("", handler.FindAll)
		r.GET("/:id", handler.FindByID)
		r.POST("", handler.Create)
		r.PUT("/:id", handler.Update)
		r.DELETE("/:id", handler.Delete)
	}
}

// FindAll godoc
// @Summary      List books
// @Description  Get all books with optional filters
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        page         query     int     false  "Page number" default(1)
// @Param        limit        query     int     false  "Page limit" default(10)
// @Param        search       query     string  false  "Search by title"
// @Param        author_id    query     string  false  "Filter by Author ID"
// @Param        publisher_id query     string  false  "Filter by Publisher ID"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=[]domain.Book,meta=domain.Meta}
// @Router       /books [get]
func (h *BookHandler) FindAll(c *gin.Context) {
	var pagination domain.Pagination
	_ = c.ShouldBindQuery(&pagination)

	filter := &domain.BookFilter{
		SearchQuery: c.Query("search"),
	}
	
	if aID := c.Query("author_id"); aID != "" {
		if parsed, err := uuid.Parse(aID); err == nil {
			filter.AuthorID = parsed
		}
	}
	
	if pID := c.Query("publisher_id"); pID != "" {
		if parsed, err := uuid.Parse(pID); err == nil {
			filter.PublisherID = parsed
		}
	}

	items, total, err := h.usecase.FindAll(c.Request.Context(), filter, &pagination)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", items, &pagination, total)
}

// FindByID godoc
// @Summary      Get book by ID
// @Description  Get single book
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Book ID"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=domain.Book}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /books/{id} [get]
func (h *BookHandler) FindByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid book ID", err))
		return
	}

	book, err := h.usecase.FindByID(c.Request.Context(), id)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", book, nil, 0)
}

// Create godoc
// @Summary      Create book
// @Description  Create a new book linking an author and a publisher
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        request body domain.BookRequest true "Book info payload"
// @Security     BearerAuth
// @Success      201  {object}  domain.SuccessResponse{data=domain.Book}
// @Failure      400  {object}  domain.ErrorResponse
// @Router       /books [post]
func (h *BookHandler) Create(c *gin.Context) {
	var req domain.BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	book, err := h.usecase.Create(c.Request.Context(), &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusCreated, "success", book, nil, 0)
}

// Update godoc
// @Summary      Update book
// @Description  Update existing book
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id      path      string  true  "Book ID"
// @Param        request body domain.BookRequest true "Updated book info"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse{data=domain.Book}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /books/{id} [put]
func (h *BookHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid book ID", err))
		return
	}

	var req domain.BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	book, err := h.usecase.Update(c.Request.Context(), id, &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", book, nil, 0)
}

// Delete godoc
// @Summary      Delete book
// @Description  Delete a book
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Book ID"
// @Security     BearerAuth
// @Success      200  {object}  domain.SuccessResponse
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      404  {object}  domain.ErrorResponse
// @Router       /books/{id} [delete]
func (h *BookHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		HandleAppError(c, domain.NewAppError(domain.ErrInvalidID, "Invalid book ID", err))
		return
	}

	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "success", nil, nil, 0)
}
