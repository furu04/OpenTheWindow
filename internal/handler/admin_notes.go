package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"

	"github.com/furu04/openthewindow/internal/auth"
	"github.com/furu04/openthewindow/internal/model"
	"github.com/furu04/openthewindow/internal/service"
)

const dailyNotesWindow = 30

func (h *AdminHandler) DailyNotesList(c *gin.Context) {
	ctx := c.Request.Context()

	settings, err := h.settingsRepo.Get(ctx)
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	studyDay := service.NewStudyDay(h.loc, settings.RolloverHour)
	today := studyDay.Now()
	from := service.FormatDate(today.AddDate(0, 0, -(dailyNotesWindow - 1)))

	notes, err := h.dailyNoteRepo.ListByDateRange(ctx, from, service.FormatDate(today))
	if err != nil {
		h.logger.Error("list daily notes", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	h.render(c, "admin_notes", gin.H{
		"Meta":      PageMeta{Title: "日次メモ - OpenTheWindow Admin"},
		"CSRFField": csrf.TemplateField(c.Request),
		"Flashes":   auth.PopFlashes(h.sessionStore, c.Request, c.Writer),
		"Notes":     notes,
		"Today":     service.FormatDate(today),
	})
}

func (h *AdminHandler) DailyNoteSave(c *gin.Context) {
	ctx := c.Request.Context()

	studyDate, err := parseStudyDate(c.PostForm("study_date"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/notes")
		return
	}

	body, err := validateDailyNoteBody(c.PostForm("body"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/notes")
		return
	}

	isPublic := c.PostForm("is_public") != ""

	if body == "" && !isPublic {
		if err := h.dailyNoteRepo.Delete(ctx, studyDate); err != nil {
			h.logger.Error("delete empty daily note", "error", err)
			c.Status(http.StatusInternalServerError)
			return
		}
		h.dashboard.Invalidate()
		h.flashAndRedirect(c, "日次メモを削除しました。", "/admin/notes")
		return
	}

	note := &model.DailyNote{StudyDate: studyDate, Body: body, IsPublic: isPublic}
	if err := h.dailyNoteRepo.Upsert(ctx, note); err != nil {
		h.logger.Error("upsert daily note", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "日次メモを保存しました。", "/admin/notes")
}

func (h *AdminHandler) DailyNoteDelete(c *gin.Context) {
	ctx := c.Request.Context()

	studyDate, err := parseStudyDate(c.Param("date"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	if err := h.dailyNoteRepo.Delete(ctx, studyDate); err != nil {
		h.logger.Error("delete daily note", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "日次メモを削除しました。", "/admin/notes")
}
