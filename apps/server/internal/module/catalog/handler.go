package catalog

import (
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"doppio/server/internal/apperr"
	"doppio/server/internal/httpx"
	"doppio/server/internal/middleware"

	"github.com/zeromicro/go-zero/rest/pathvar"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func merchantContext(r *http.Request) (merchantID, adminUserID uint64, err error) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.MerchantID == nil {
		return 0, 0, apperr.Unauthorized("请先登录")
	}
	return *claims.MerchantID, claims.AdminUserID, nil
}

func pathID(r *http.Request) (uint64, error) {
	id, err := strconv.ParseUint(pathvar.Vars(r)["id"], 10, 64)
	if err != nil || id == 0 {
		return 0, apperr.Invalid("ID 无效")
	}
	return id, nil
}

type categoryDTO struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

// ListCategories 返回当前商家门店的分类列表。
func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	merchantID, _, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	categories, err := h.svc.ListCategories(r.Context(), merchantID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]categoryDTO, 0, len(categories))
	for _, category := range categories {
		list = append(list, categoryDTO{ID: category.ID, Name: category.Name})
	}
	httpx.OK(w, map[string]any{"list": list, "total": len(list)})
}

type productDTO struct {
	ID              uint64 `json:"id"`
	Name            string `json:"name"`
	FlavorNote      string `json:"flavor_note"`
	CategoryID      uint64 `json:"category_id"`
	CategoryName    string `json:"category_name"`
	BasePriceCents  int64  `json:"base_price_cents"`
	ImageURL        string `json:"image_url"`
	TemperatureType string `json:"temperature_type"`
	Status          string `json:"status"`
	Sold7d          int64  `json:"sold_7d"`
}

func toProductDTO(product *Product) productDTO {
	return productDTO{
		ID:              product.ID,
		Name:            product.Name,
		FlavorNote:      product.FlavorNote,
		CategoryID:      product.CategoryID,
		CategoryName:    product.CategoryName,
		BasePriceCents:  product.BasePriceCents,
		ImageURL:        product.ImageURL,
		TemperatureType: product.TemperatureType,
		Status:          product.Status,
		Sold7d:          product.Sold7d,
	}
}

// ListProducts 分页查询商品，支持状态筛选与名称搜索。
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	merchantID, _, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	pagination, err := httpx.ParsePagination(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	q := r.URL.Query()
	products, total, err := h.svc.ListProducts(r.Context(), merchantID, ListProductsInput{
		Status:   strings.TrimSpace(q.Get("status")),
		Keyword:  q.Get("keyword"),
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]productDTO, 0, len(products))
	for i := range products {
		list = append(list, toProductDTO(&products[i]))
	}
	httpx.OK(w, httpx.PageData{
		List:     list,
		Total:    total,
		Page:     pagination.Page,
		PageSize: pagination.PageSize,
	})
}

// CreateProduct 新增商品并上架。
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	merchantID, _, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var in ProductInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Fail(w, err)
		return
	}
	product, err := h.svc.CreateProduct(r.Context(), merchantID, in)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Created(w, toProductDTO(product))
}

// UpdateProduct 编辑商品基础信息。
func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	merchantID, _, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	productID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var in ProductInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Fail(w, err)
		return
	}
	product, err := h.svc.UpdateProduct(r.Context(), merchantID, productID, in)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toProductDTO(product))
}

type updateProductStatusRequest struct {
	Status string `json:"status"`
}

// UpdateProductStatus 上架或下架商品。
func (h *Handler) UpdateProductStatus(w http.ResponseWriter, r *http.Request) {
	merchantID, _, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	productID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req updateProductStatusRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	product, err := h.svc.UpdateProductStatus(r.Context(), merchantID, productID, strings.TrimSpace(req.Status))
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toProductDTO(product))
}

// UploadFile 上传商品配图到本地存储并记录文件表。
func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	merchantID, adminUserID, err := merchantContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := r.ParseMultipartForm(maxUploadBytes + (1 << 20)); err != nil {
		httpx.Fail(w, apperr.Invalid("上传表单格式错误或文件过大"))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Fail(w, apperr.Invalid("请选择要上传的图片"))
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		httpx.Fail(w, apperr.Internal("读取上传文件失败", err))
		return
	}
	result, err := h.svc.SaveUpload(r.Context(), UploadInput{
		MerchantID:   merchantID,
		UploaderID:   adminUserID,
		OriginalName: header.Filename,
		Data:         data,
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{"file_id": result.FileID, "url": result.URL})
}

// ServeUpload 提供已上传图片的静态访问（/uploads/:name）。
func (h *Handler) ServeUpload(w http.ResponseWriter, r *http.Request) {
	name := pathvar.Vars(r)["name"]
	path, err := h.svc.ResolveUploadPath(name)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if _, err := os.Stat(path); err != nil {
		httpx.Fail(w, apperr.NotFound("文件不存在"))
		return
	}
	http.ServeFile(w, r, path)
}

type publicCategoryDTO struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type publicProductDTO struct {
	ID              uint64 `json:"id"`
	CategoryID      uint64 `json:"category_id"`
	Name            string `json:"name"`
	FlavorNote      string `json:"flavor_note"`
	BasePriceCents  int64  `json:"base_price_cents"`
	ImageURL        string `json:"image_url"`
	TemperatureType string `json:"temperature_type"`
}

// PublicMenu 返回顾客端门店菜单（仅营业中商家与在售商品）。
func (h *Handler) PublicMenu(w http.ResponseWriter, r *http.Request) {
	storeID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	menu, err := h.svc.ListPublicMenu(r.Context(), storeID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	categories := make([]publicCategoryDTO, 0, len(menu.Categories))
	for _, category := range menu.Categories {
		categories = append(categories, publicCategoryDTO{ID: category.ID, Name: category.Name})
	}
	products := make([]publicProductDTO, 0, len(menu.Products))
	for _, product := range menu.Products {
		products = append(products, publicProductDTO{
			ID:              product.ID,
			CategoryID:      product.CategoryID,
			Name:            product.Name,
			FlavorNote:      product.FlavorNote,
			BasePriceCents:  product.BasePriceCents,
			ImageURL:        product.ImageURL,
			TemperatureType: product.TemperatureType,
		})
	}
	httpx.OK(w, map[string]any{
		"store_id":   menu.StoreID,
		"categories": categories,
		"products":   products,
	})
}

type publicSpecOptionDTO struct {
	ID              uint64 `json:"id"`
	Name            string `json:"name"`
	SpecLabel       string `json:"spec_label"`
	PriceDeltaCents int64  `json:"price_delta_cents"`
}

type publicSpecGroupDTO struct {
	ID         uint64                `json:"id"`
	Code       string                `json:"code"`
	Name       string                `json:"name"`
	SelectType string                `json:"select_type"`
	Required   bool                  `json:"required"`
	Options    []publicSpecOptionDTO `json:"options"`
}

type publicProductDetailDTO struct {
	ID              uint64               `json:"id"`
	MerchantID      uint64               `json:"merchant_id"`
	StoreID         uint64               `json:"store_id"`
	MerchantName    string               `json:"merchant_name"`
	StoreName       string               `json:"store_name"`
	CategoryID      uint64               `json:"category_id"`
	CategoryName    string               `json:"category_name"`
	Name            string               `json:"name"`
	FlavorNote      string               `json:"flavor_note"`
	BasePriceCents  int64                `json:"base_price_cents"`
	ImageURL        string               `json:"image_url"`
	TemperatureType string               `json:"temperature_type"`
	Status          string               `json:"status"`
	SpecGroups      []publicSpecGroupDTO `json:"spec_groups"`
}

// PublicProduct 返回顾客端商品详情（含按冷热属性过滤后的规格组与选项）。
func (h *Handler) PublicProduct(w http.ResponseWriter, r *http.Request) {
	productID, err := pathID(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	product, err := h.svc.GetPublicProduct(r.Context(), productID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	groups := make([]publicSpecGroupDTO, 0, len(product.SpecGroups))
	for _, group := range product.SpecGroups {
		options := make([]publicSpecOptionDTO, 0, len(group.Options))
		for _, option := range group.Options {
			options = append(options, publicSpecOptionDTO{
				ID:              option.ID,
				Name:            option.Name,
				SpecLabel:       option.SpecLabel,
				PriceDeltaCents: option.PriceDeltaCents,
			})
		}
		groups = append(groups, publicSpecGroupDTO{
			ID:         group.ID,
			Code:       group.Code,
			Name:       group.Name,
			SelectType: group.SelectType,
			Required:   group.Required,
			Options:    options,
		})
	}
	httpx.OK(w, publicProductDetailDTO{
		ID:              product.ID,
		MerchantID:      product.MerchantID,
		StoreID:         product.StoreID,
		MerchantName:    product.MerchantName,
		StoreName:       product.StoreName,
		CategoryID:      product.CategoryID,
		CategoryName:    product.CategoryName,
		Name:            product.Name,
		FlavorNote:      product.FlavorNote,
		BasePriceCents:  product.BasePriceCents,
		ImageURL:        product.ImageURL,
		TemperatureType: product.TemperatureType,
		Status:          product.Status,
		SpecGroups:      groups,
	})
}
