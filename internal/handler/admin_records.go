package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"

	"github.com/furu04/openthewindow/internal/auth"
	"github.com/furu04/openthewindow/internal/model"
	"github.com/furu04/openthewindow/internal/repository"
	"github.com/furu04/openthewindow/internal/service"
)

const recordsPageSize = 20

func (h *AdminHandler) RecordsList(c *gin.Context) {
	ctx := c.Request.Context()

	settings, err := h.settingsRepo.Get(ctx)
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	categories, err := h.categoryRepo.List(ctx, true)
	if err != nil {
		h.logger.Error("list categories", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	page := 1
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 1 {
		page = p
	}

	filter := repository.StudyRecordFilter{
		Limit:  recordsPageSize,
		Offset: (page - 1) * recordsPageSize,
	}

	var selectedCategory int64
	if cidStr := c.Query("category_id"); cidStr != "" {
		if cid, err := strconv.ParseInt(cidStr, 10, 64); err == nil && cid > 0 {
			selectedCategory = cid
			filter.CategoryID = &cid
		}
	}

	records, total, err := h.recordRepo.List(ctx, filter)
	if err != nil {
		h.logger.Error("list records", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	totalPages := (total + recordsPageSize - 1) / recordsPageSize
	if totalPages < 1 {
		totalPages = 1
	}

	activeCategories := make([]model.Category, 0, len(categories))
	for _, cat := range categories {
		if !cat.IsArchived() {
			activeCategories = append(activeCategories, cat)
		}
	}

	studyDay := service.NewStudyDay(h.loc, settings.RolloverHour)

	h.render(c, "admin_records", gin.H{
		"Meta":             PageMeta{Title: "記録 - OpenTheWindow Admin"},
		"CSRFField":        csrf.TemplateField(c.Request),
		"Flashes":          auth.PopFlashes(h.sessionStore, c.Request, c.Writer),
		"Records":          records,
		"Categories":       categories,
		"ActiveCategories": activeCategories,
		"Today":            service.FormatDate(studyDay.Now()),
		"Page":             page,
		"TotalPages":       totalPages,
		"SelectedCategory": selectedCategory,
	})
}

func (h *AdminHandler) RecordCreate(c *gin.Context) {
	ctx := c.Request.Context()

	categoryID, err := parseCategoryID(c.PostForm("category_id"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin")
		return
	}

	studyDate, err := parseStudyDate(c.PostForm("study_date"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin")
		return
	}

	duration, err := parseDurationSeconds(c.PostForm("hours"), c.PostForm("minutes"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin")
		return
	}

	cat, err := h.categoryRepo.Get(ctx, categoryID)
	if err != nil || cat.IsArchived() {
		h.flashAndRedirect(c, "選択したカテゴリは利用できません。", "/admin")
		return
	}

	rec := &model.StudyRecord{
		CategoryID:      categoryID,
		StudyDate:       studyDate,
		DurationSeconds: duration,
		Note:            validateNote(c.PostForm("note")),
	}
	if err := h.recordRepo.Create(ctx, rec); err != nil {
		h.logger.Error("create record", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "記録を追加しました。", "/admin")
}

func (h *AdminHandler) RecordEditForm(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	rec, err := h.recordRepo.Get(ctx, id)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	categories, err := h.categoryRepo.List(ctx, true)
	if err != nil {
		h.logger.Error("list categories", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	h.render(c, "admin_record_edit", gin.H{
		"Meta":       PageMeta{Title: "記録の編集 - OpenTheWindow Admin"},
		"CSRFField":  csrf.TemplateField(c.Request),
		"Flashes":    auth.PopFlashes(h.sessionStore, c.Request, c.Writer),
		"Record":     rec,
		"Categories": categories,
		"Hours":      rec.DurationSeconds / 3600,
		"Minutes":    (rec.DurationSeconds % 3600) / 60,
	})
}

func (h *AdminHandler) RecordUpdate(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	redirectPath := "/admin/records/" + c.Param("id") + "/edit"

	categoryID, err := parseCategoryID(c.PostForm("category_id"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), redirectPath)
		return
	}

	studyDate, err := parseStudyDate(c.PostForm("study_date"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), redirectPath)
		return
	}

	duration, err := parseDurationSeconds(c.PostForm("hours"), c.PostForm("minutes"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), redirectPath)
		return
	}

	if _, err := h.categoryRepo.Get(ctx, categoryID); err != nil {
		h.flashAndRedirect(c, "選択したカテゴリは利用できません。", redirectPath)
		return
	}

	rec := &model.StudyRecord{
		ID:              id,
		CategoryID:      categoryID,
		StudyDate:       studyDate,
		DurationSeconds: duration,
		Note:            validateNote(c.PostForm("note")),
	}
	if err := h.recordRepo.Update(ctx, rec); err != nil {
		h.logger.Error("update record", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "記録を更新しました。", "/admin")
}

func (h *AdminHandler) RecordDelete(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	if err := h.recordRepo.Delete(ctx, id); err != nil {
		h.logger.Error("delete record", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "記録を削除しました。", "/admin")
}
