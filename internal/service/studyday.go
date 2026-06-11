package service

import "time"

const DateLayout = "2006-01-02"

type StudyDay struct {
	loc          *time.Location
	rolloverHour int
}

func NewStudyDay(loc *time.Location, rolloverHour int) StudyDay {
	return StudyDay{loc: loc, rolloverHour: rolloverHour}
}

func (s StudyDay) Now() time.Time {
	return s.DateOf(time.Now())
}

func (s StudyDay) DateOf(t time.Time) time.Time {
	local := t.In(s.loc)
	if local.Hour() < s.rolloverHour {
		local = local.AddDate(0, 0, -1)
	}
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, s.loc)
}

func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}

func ParseDate(s string) (time.Time, error) {
	return time.Parse(DateLayout, s)
}
