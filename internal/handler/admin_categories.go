package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"

	"github.com/furu04/openthewindow/internal/auth"
	"github.com/furu04/openthewindow/internal/model"
)

var categoryColorPresets = []string{
	"#5b5bd6",
	"#e5484d",
	"#f76b15",
	"#ffb224",
	"#46a758",
	"#12a594",
	"#0090ff",
	"#8e4ec6",
	"#d6409f",
	"#8d8d8d",
}

func (h *AdminHandler) CategoriesList(c *gin.Context) {
	ctx := c.Request.Context()

	categories, err := h.categoryRepo.List(ctx, true)
	if err != nil {
		h.logger.Error("list categories", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	h.render(c, "admin_categories", gin.H{
		"Meta":         PageMeta{Title: "カテゴリ - OpenTheWindow Admin"},
		"CSRFField":    csrf.TemplateField(c.Request),
		"Flashes":      auth.PopFlashes(h.sessionStore, c.Request, c.Writer),
		"Categories":   categories,
		"PresetColors": categoryColorPresets,
	})
}

func (h *AdminHandler) CategoryCreate(c *gin.Context) {
	ctx := c.Request.Context()

	name, err := validateCategoryName(c.PostForm("name"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/categories")
		return
	}

	color, err := validateColor(c.PostForm("color"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/categories")
		return
	}

	cat := &model.Category{Name: name, Color: color}
	if err := h.categoryRepo.Create(ctx, cat); err != nil {
		h.logger.Error("create category", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "カテゴリを追加しました。", "/admin/categories")
}

func (h *AdminHandler) CategoryUpdate(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	name, err := validateCategoryName(c.PostForm("name"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/categories")
		return
	}

	color, err := validateColor(c.PostForm("color"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/categories")
		return
	}

	cat := &model.Category{ID: id, Name: name, Color: color}
	if err := h.categoryRepo.Update(ctx, cat); err != nil {
		h.logger.Error("update category", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "カテゴリを更新しました。", "/admin/categories")
}

func (h *AdminHandler) CategoryArchive(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	if err := h.categoryRepo.Archive(ctx, id); err != nil {
		h.logger.Error("archive category", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "カテゴリをアーカイブしました。", "/admin/categories")
}

func (h *AdminHandler) CategoryRestore(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	if err := h.categoryRepo.Restore(ctx, id); err != nil {
		h.logger.Error("restore category", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "カテゴリを復元しました。", "/admin/categories")
}
