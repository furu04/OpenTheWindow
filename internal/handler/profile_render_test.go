package handler

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/furu04/openthewindow/internal/model"
	"github.com/furu04/openthewindow/internal/service"
)

func TestRenderTimelineTemporary(t *testing.T) {
	tmpl, err := LoadTemplates()
	if err != nil {
		t.Fatalf("LoadTemplates: %v", err)
	}

	dash := &service.Dashboard{
		DisplayName: "テスト王子",
		Categories:  []model.Category{{ID: 1, Name: "Go", Color: "#5b5bd6"}},
		GeneratedAt: time.Now(),
		Timeline: []service.DayDetail{
			{Date: "2026-06-10", Label: "06/10", Minutes: 125,
				ByCategory: []service.CategoryMinutes{{CategoryName: "Go", CategoryColor: "#5b5bd6", Minutes: 125}},
				Note:       "本日は順調。<script>を含む入力もエスケープ検証", HasNote: true},
			{Date: "2026-06-09", Label: "06/09", Minutes: 0, IsZero: true},
		},
	}

	data := map[string]any{
		"Meta":      PageMeta{Title: "t", CanonicalURL: "http://x/"},
		"Dashboard": dash,
		"StatsData": buildChartData(dash),
		"ShareText": "share",
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "profile", data); err != nil {
		t.Fatalf("execute profile: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"この30日のタイムライン", "timeline-row is-zero", "0分", "timeline-note"} {
		if !strings.Contains(out, want) {
			t.Errorf("profile output missing %q", want)
		}
	}
	if strings.Contains(out, "<script>を含む") {
		t.Errorf("note body was not HTML-escaped (XSS risk)")
	}

	adminData := map[string]any{
		"Meta":      PageMeta{Title: "t"},
		"CSRFField": "",
		"Notes": []model.DailyNote{
			{StudyDate: "2026-06-10", Body: "公開メモ", IsPublic: true},
			{StudyDate: "2026-06-09", Body: "非公開メモ", IsPublic: false},
		},
		"Today": "2026-06-11",
	}
	buf.Reset()
	if err := tmpl.ExecuteTemplate(&buf, "admin_notes", adminData); err != nil {
		t.Fatalf("execute admin_notes: %v", err)
	}
}
