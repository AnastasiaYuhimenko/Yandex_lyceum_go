package main

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var now = TimeNow()

func currentDayOfTheWeek() string {

	day := now.Weekday()

	daysRu := map[time.Weekday]string{
		time.Monday:    "Понедельник",
		time.Tuesday:   "Вторник",
		time.Wednesday: "Среда",
		time.Thursday:  "Четверг",
		time.Friday:    "Пятница",
		time.Saturday:  "Суббота",
		time.Sunday:    "Воскресенье",
	}
	return daysRu[day]
}

func dayOrNight() string {
	hour := now.Hour()

	if hour >= 10 && hour <= 22 {
		return "День"
	}
	return "Ночь"
}

func nextFriday() int {
	dayNum := int(now.Weekday())

	return (5 - dayNum + 7) % 7
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	daysRu := map[time.Weekday]string{
		time.Monday:    "понедельник",
		time.Tuesday:   "вторник",
		time.Wednesday: "среда",
		time.Thursday:  "четверг",
		time.Friday:    "пятница",
		time.Saturday:  "суббота",
		time.Sunday:    "воскресенье",
	}

	weekday := daysRu[now.Weekday()]

	return strings.ToLower(answer) == strings.ToLower(weekday)
}

func CheckNowDayOrNight(answer string) (bool, error) {
	if utf8.RuneCountInString(answer) != 4 {
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}
	if strings.ToLower(dayOrNight()) != strings.ToLower(answer) {
		return false, nil
	}
	return true, nil
}
