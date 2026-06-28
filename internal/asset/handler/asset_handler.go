package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-boilerplate/internal/asset/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
)

type AssetHandler struct {
	uc usecase.AssetUsecase
}

func NewAssetHandler(uc usecase.AssetUsecase) *AssetHandler {
	return &AssetHandler{uc: uc}
}

// UploadPlaceAsset godoc
// @Summary      Upload a photo for a place
// @Tags         assets
// @Accept       multipart/form-data
// @Produce      json
// @Param        placeID    path      string  true  "Place ID"
// @Param        file       formData  file    true  "Image file (jpeg/png/webp, max 5MB)"
// @Param        is_primary formData  bool    false "Set as primary photo"
// @Param        is_public  formData  bool    false "Accessible without auth (default: true)"
// @Success      201        {object}  response.Response[entity.MinimalAsset]
// @Failure      400        {object}  response.Response[any]
// @Failure      413        {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /places/{placeID}/assets [post]
func (h *AssetHandler) UploadPlaceAsset(c *gin.Context) {
	placeID := c.Param("placeID")
	if placeID == "" {
		response.BadRequest(c, "place id is required", nil)
		return
	}

	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required", nil)
		return
	}
	defer file.Close()

	if header.Size > usecase.MaxFileSize {
		c.JSON(http.StatusRequestEntityTooLarge, response.Response[any]{
			Success: false,
			Message: "file exceeds 5MB limit",
		})
		return
	}

	contentType := header.Header.Get("Content-Type")
	if err := usecase.ValidateMime(contentType); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	isPublic := c.PostForm("is_public") != "false" // default true for place assets
	isPrimary := c.PostForm("is_primary") == "true"

	asset, err := h.uc.UploadForPlace(c.Request.Context(), usecase.UploadParams{
		Body:       file,
		Size:       header.Size,
		MimeType:   contentType,
		FileName:   header.Filename,
		PlaceID:    &placeID,
		UploaderID: claims.UserID,
		IsPublic:   isPublic,
		IsPrimary:  isPrimary,
	})
	if err != nil {
		if apperror.IsCode(err, "VALIDATION_ERROR") {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalError(c, "upload failed")
		return
	}

	response.Created(c, "asset uploaded successfully", asset)
}

// DeleteAsset godoc
// @Summary      Delete an asset (soft delete, uploader only)
// @Tags         assets
// @Produce      json
// @Param        id   path      string  true  "Asset ID"
// @Success      200  {object}  response.Response[any]
// @Failure      403  {object}  response.Response[any]
// @Failure      404  {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /assets/{id} [delete]
func (h *AssetHandler) DeleteAsset(c *gin.Context) {
	assetID := c.Param("id")

	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}

	if err := h.uc.Delete(c.Request.Context(), assetID, claims.UserID); err != nil {
		switch {
		case apperror.IsCode(err, "NOT_FOUND"):
			response.NotFound(c, "asset not found")
		case apperror.IsCode(err, "FORBIDDEN"):
			response.Forbidden(c, err.Error())
		default:
			response.InternalError(c, "delete failed")
		}
		return
	}

	response.NoContent(c, "asset deleted successfully")
}
