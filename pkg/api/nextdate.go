package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	if repeat == "" {
		return "", fmt.Errorf("правило повторения не указано")
	}

	now, err = time.Parse(dateFormat, now.Format(dateFormat))
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)

	switch parts[0] {
	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("неверный формат правила")
		}

		for {
			date = date.AddDate(1, 0, 0)

			if date.After(now) {
				break
			}
		}

	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("неверный формат правила")
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("неверное количество дней")
		}

		if days < 1 || days > 400 {
			return "", fmt.Errorf("интервал должен быть от 1 до 400 дней")
		}

		for {
			date = date.AddDate(0, 0, days)

			if date.After(now) {
				break
			}
		}

	default:
		return "", fmt.Errorf("неподдерживаемый формат правила")
	}

	return date.Format(dateFormat), nil
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowString := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowString == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, nowString)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(nextDate))
}
