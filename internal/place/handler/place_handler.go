package handler

import (
	"math"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-boilerplate/internal/place/entity"
	"github.com/yourusername/go-boilerplate/internal/place/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
	"github.com/yourusername/go-boilerplate/internal/shared/validator"
)

type PlaceHandler struct {
	uc usecase.PlaceUsecase
}

func NewPlaceHandler(uc usecase.PlaceUsecase) *PlaceHandler {
	return &PlaceHandler{uc: uc}
}

type createPlaceRequest struct {
	Name        string   `json:"name"     validate:"required,min=2,max=255"`
	Slug        string   `json:"slug"     validate:"required,min=2,max=255"`
	Category    string   `json:"category" validate:"required,oneof=warteg warung_makan pkl cafe restoran fast_food food_court bakery minuman jajanan"`
	Description *string  `json:"description"`
	Address     string   `json:"address"  validate:"required"`
	City        string   `json:"city"     validate:"required"`
	Province    *string  `json:"province"`
	Lat         float64  `json:"lat"      validate:"required"`
	Lng         float64  `json:"lng"      validate:"required"`
}

type listPlacesQuery struct {
	Page     int    `form:"page"     binding:"omitempty,min=1"`
	Limit    int    `form:"limit"    binding:"omitempty,min=1,max=100"`
	City     string `form:"city"`
	Category string `form:"category" binding:"omitempty,oneof=warteg warung_makan pkl cafe restoran fast_food food_court bakery minuman jajanan"`
}

// GetByID godoc
// @Summary      Get place detail with assets
// @Tags         places
// @Produce      json
// @Param        id   path      string  true  "Place ID"
// @Success      200  {object}  response.Response[map[string]any]
// @Failure      404  {object}  response.Response[any]
// @Router       /places/{id} [get]
func (h *PlaceHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	place, err := h.uc.GetPlaceDetail(c.Request.Context(), id)
	if err != nil {
		if apperror.IsCode(err, "NOT_FOUND") {
			response.NotFound(c, "place not found")
			return
		}
		response.InternalError(c, "failed to fetch place")
		return
	}
	response.OK(c, "place fetched successfully", place)
}

// GetAll godoc
// @Summary      List places with assets (paginated)
// @Tags         places
// @Produce      json
// @Param        page     query  int     false  "Page"
// @Param        limit    query  int     false  "Limit"
// @Param        city     query  string  false  "Filter by city"
// @Param        category query  string  false  "Filter by category"
// @Success      200  {object}  response.Response[[]map[string]any]
// @Router       /places [get]
func (h *PlaceHandler) GetAll(c *gin.Context) {
	var q listPlacesQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.BadRequest(c, "invalid query parameters", nil)
		return
	}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.Limit == 0 {
		q.Limit = 10
	}

	places, meta, err := h.uc.ListPlaces(c.Request.Context(), entity.ListPlacesFilter{
		Page:     q.Page,
		Limit:    q.Limit,
		City:     q.City,
		Category: q.Category,
	})
	if err != nil {
		response.InternalError(c, "failed to fetch places")
		return
	}

	meta.TotalPage = int(math.Ceil(float64(meta.Total) / float64(q.Limit)))
	response.List(c, "places fetched successfully", places, meta)
}

// Create godoc
// @Summary      Create a new place
// @Tags         places
// @Accept       json
// @Produce      json
// @Param        body  body      createPlaceRequest  true  "Place payload"
// @Success      201   {object}  response.Response[entity.Place]
// @Failure      400   {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /places [post]
func (h *PlaceHandler) Create(c *gin.Context) {
	var req createPlaceRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	place, err := h.uc.Create(c.Request.Context(), entity.CreatePlaceInput{
		Name:        req.Name,
		Slug:        req.Slug,
		Category:    req.Category,
		Description: req.Description,
		Address:     req.Address,
		City:        req.City,
		Province:    req.Province,
		Lat:         req.Lat,
		Lng:         req.Lng,
	})
	if err != nil {
		if apperror.IsCode(err, "ALREADY_EXISTS") {
			response.Conflict(c, "slug already taken")
			return
		}
		response.InternalError(c, "failed to create place")
		return
	}

	response.Created(c, "place created successfully", place)
}
