package handler

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/furu04/openthewindow/internal/service"
)

var colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
var adminUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9._@-]{1,64}$`)

func parseCategoryID(s string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("カテゴリを選択してください。")
	}
	return id, nil
}

func parseStudyDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	t, err := service.ParseDate(s)
	if err != nil {
		return "", errors.New("学習日の形式が正しくありません。")
	}
	return service.FormatDate(t), nil
}

func parseDurationSeconds(hoursStr, minutesStr string) (int, error) {
	hours, err := strconv.Atoi(strings.TrimSpace(hoursStr))
	if err != nil || hours < 0 || hours > 23 {
		return 0, errors.New("時間は 0〜23 の範囲で入力してください。")
	}
	minutes, err := strconv.Atoi(strings.TrimSpace(minutesStr))
	if err != nil || minutes < 0 || minutes > 59 {
		return 0, errors.New("分は 0〜59 の範囲で入力してください。")
	}
	total := (hours*60 + minutes) * 60
	if total <= 0 {
		return 0, errors.New("学習時間は 1 分以上を入力してください。")
	}
	return total, nil
}

func validateNote(s string) string {
	const maxLen = 500
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		s = string([]rune(s)[:maxLen])
	}
	return s
}

func validateDailyNoteBody(s string) (string, error) {
	const maxLen = 1000
	s = strings.TrimSpace(s)
	if len([]rune(s)) > maxLen {
		return "", errors.New("日次メモは 1000 文字以内で入力してください。")
	}
	return s, nil
}

func validateCategoryName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("カテゴリ名を入力してください。")
	}
	if len([]rune(s)) > 50 {
		return "", errors.New("カテゴリ名は 50 文字以内で入力してください。")
	}
	return s, nil
}

func validateColor(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !colorPattern.MatchString(s) {
		return "", errors.New("カラーコードは #RRGGBB 形式で入力してください。")
	}
	return s, nil
}

func validateDisplayName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len([]rune(s)) > 100 {
		return "", errors.New("表示名は 100 文字以内で入力してください。")
	}
	return s, nil
}

func parseTargetMinutes(s string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v < 0 || v > 1440 {
		return 0, errors.New("目標時間は 0〜1440 分の範囲で入力してください。")
	}
	return v, nil
}

func parseRolloverHour(s string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v < 0 || v > 23 {
		return 0, errors.New("日付境界の時刻は 0〜23 の範囲で入力してください。")
	}
	return v, nil
}

func parseStartDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	t, err := service.ParseDate(s)
	if err != nil {
		return "", errors.New("使用開始日の形式が正しくありません。")
	}
	return service.FormatDate(t), nil
}

func parseAllowedOrigins(s string) (string, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' })

	out := make([]string, 0, len(fields))
	hasWildcard := false
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if f == "*" {
			hasWildcard = true
			out = append(out, "*")
			continue
		}
		u, err := url.Parse(f)
		if err != nil || u.Scheme == "" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return "", errors.New("許可オリジンは scheme://host[:port] 形式で入力してください（例: https://example.com）。")
		}
		out = append(out, u.Scheme+"://"+u.Host)
	}

	if hasWildcard && len(out) > 1 {
		return "", errors.New("`*`（全許可）と個別オリジンは併記できません。どちらか一方を指定してください。")
	}
	return strings.Join(out, ","), nil
}

func validateAdminUsername(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !adminUsernamePattern.MatchString(s) {
		return "", errors.New("ユーザー名は英数字と . _ @ - のみ、64文字以内で入力してください。")
	}
	return s, nil
}

func validateAdminPassword(password, confirm string) error {
	if len(password) < 8 {
		return errors.New("パスワードは8文字以上で入力してください。")
	}
	if password != confirm {
		return errors.New("パスワード（確認）が一致しません。")
	}
	return nil
}

func parseShameHour(s string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v < 0 || v > 23 {
		return 0, errors.New("サボり判定の時刻は 0〜23 の範囲で入力してください。")
	}
	return v, nil
}
