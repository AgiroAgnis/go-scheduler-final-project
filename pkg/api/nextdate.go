package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Ошибки
var (
	ErrEmptyRepeat    = errors.New("empty repeat rule")
	ErrInvalidDate    = errors.New("invalid date format")
	ErrInvalidRule    = errors.New("invalid repeat rule format")
	ErrDaysOutOfRange = errors.New("days interval out of range (1-400)")
	ErrInvalidWeekday = errors.New("invalid weekday (1-7)")
	ErrInvalidDay     = errors.New("invalid day of month (1-31, -1, -2)")
	ErrInvalidMonth   = errors.New("invalid month (1-12)")
)

// Функция afterNow сравнивает две даты без учёта времени (только дата)
func afterNow(date, now time.Time) bool {
	return date.Year() > now.Year() ||
		(date.Year() == now.Year() && date.YearDay() > now.YearDay())
}

// Функция NextDate вычисляет следующую дату выполнения задачи
// now: текущее время (от которого ищем следующую дату)
// dstart: исходная дата в формате "20060102" (от которой начинается отсчёт)
// repeat: правило повторения ("d 7", "y", "w 1,3", "m 1,15")
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// Валидация repeat
	if repeat == "" {
		return "", ErrEmptyRepeat
	}

	// Парсим исходную дату
	startDate, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidDate, err)
	}

	parts := strings.SplitN(repeat, " ", 2)
	ruleType := parts[0]

	switch ruleType {
	case "d":
		return nextByDays(now, startDate, parts)
	case "y":
		return nextByYear(now, startDate)
	case "w":
		return nextByWeekdays(now, startDate, parts)
	case "m":
		return nextByMonthdays(now, startDate, parts)
	default:
		return "", fmt.Errorf("%w: unknown rule '%s'", ErrInvalidRule, ruleType)
	}
}

// Функция nextByDays обрабатывает правило "d <число>"
func nextByDays(now, startDate time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("%w: 'd' requires number of days", ErrInvalidRule)
	}

	interval, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return "", fmt.Errorf("%w: invalid number '%s'", ErrInvalidRule, parts[1])
	}

	if interval < 1 || interval > MaxDaysInterval {
		return "", ErrDaysOutOfRange
	}

	// Итеративно добавляем дни, пока не превысим now
	date := startDate
	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

// Функция nextByYear обрабатывает правило "y" (ежегодно)
func nextByYear(now, startDate time.Time) (string, error) {
	date := startDate
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}

// Функция nextByWeekdays обрабатывает правило "w <дни>" ("w 1,3,5")
func nextByWeekdays(now, startDate time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("%w: 'w' requires weekdays list", ErrInvalidRule)
	}

	// Парсим дни недели в мапу (для быстрого поиска)
	validDays := make(map[int]bool)
	for _, d := range strings.Split(parts[1], ",") {
		day, err := strconv.Atoi(strings.TrimSpace(d))
		if err != nil || day < 1 || day > 7 {
			return "", fmt.Errorf("%w: %s", ErrInvalidWeekday, d)
		}
		validDays[day] = true
	}

	// Начинаем с дня после now, ищем ближайший подходящий день недели
	date := now.AddDate(0, 0, 1) // начинаем с завтрашнего дня
	// Но не раньше startDate
	if date.Before(startDate) {
		date = startDate
	}

	// Ограничиваем поиск 366 днями (если правило не выполнится)
	for i := 0; i < 366; i++ {
		wd := int(date.Weekday())
		if wd == 0 {
			wd = 7
		}
		if validDays[wd] {
			return date.Format(DateFormat), nil
		}
		date = date.AddDate(0, 0, 1)
	}

	return "", fmt.Errorf("%w: could not find next weekday within a year", ErrInvalidRule)
}

// Функция nextByMonthdays обрабатывает правило "m <дни> [месяцы]" ("m 1,15", "m 3 1,6")
func nextByMonthdays(now, startDate time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("%w: 'm' requires days list", ErrInvalidRule)
	}

	subParts := strings.Fields(parts[1])
	if len(subParts) == 0 {
		return "", fmt.Errorf("%w: empty days list", ErrInvalidRule)
	}

	// Парс дней месяца
	validDays, err := parseDayList(subParts[0])
	if err != nil {
		return "", err
	}

	// Парс месяцев
	validMonths := make(map[int]bool)
	if len(subParts) > 1 {
		for _, m := range strings.Split(subParts[1], ",") {
			month, err := strconv.Atoi(strings.TrimSpace(m))
			if err != nil || month < 1 || month > 12 {
				return "", fmt.Errorf("%w: %s", ErrInvalidMonth, m)
			}
			validMonths[month] = true
		}
	}

	// Поиск с дня после now
	date := now.AddDate(0, 0, 1)
	if date.Before(startDate) {
		date = startDate
	}

	// Ищем в пределах 2 лет (учитываем високосный год и сложные правила)
	deadline := now.AddDate(2, 0, 0)

	for date.Before(deadline) {
		day := date.Day()
		month := int(date.Month())

		// Проверка дня
		dayMatch := isValidDay(day, date, validDays)
		if !dayMatch {
			date = date.AddDate(0, 0, 1)
			continue
		}

		// Если указаны месяцы - проверка и их
		monthMatch := len(validMonths) == 0 || validMonths[month]
		if monthMatch {
			return date.Format(DateFormat), nil
		}

		date = date.AddDate(0, 0, 1)
	}

	return "", fmt.Errorf("%w: could not find next matching date", ErrInvalidRule)
}

// Функция parseDayList парсит список дней месяца, включая -1 (последний) и -2 (предпоследний)
func parseDayList(s string) (map[int]bool, error) {
	result := make(map[int]bool)
	for _, d := range strings.Split(s, ",") {
		day, err := strconv.Atoi(strings.TrimSpace(d))
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrInvalidDay, d)
		}

		// "Обычные дни" (1-31)
		if day > 0 && day <= 31 {
			result[day] = true
			continue
		}

		// Специальные значения (-1 последний, -2 предпоследний)
		if day == -1 || day == -2 {
			result[day] = true
			continue
		}

		return nil, fmt.Errorf("%w: %d", ErrInvalidDay, day)
	}

	return result, nil
}

// Функция isValidDay проверяет, соответствует ли день правила с учётом спец. значений -1, -2
func isValidDay(day int, date time.Time, validDays map[int]bool) bool {
	// Совпадение
	if validDays[day] {
		return true
	}

	// Проверка -1 (последний день месяца)
	if validDays[-1] {
		lastDay := daysInMonth(date.Year(), date.Month())
		if day == lastDay {
			return true
		}
	}

	// Проверка -2 (предпоследний день месяца)
	if validDays[-2] {
		lastDay := daysInMonth(date.Year(), date.Month())
		if day == lastDay-1 {
			return true
		}
	}

	return false
}

// Функция daysInMonth возвращает количество дней в месяце
func daysInMonth(year int, month time.Month) int {
	// Первый день следующего месяца минус 1 день = последний день текущего
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// HTTP обработчик для GET
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получение параметров
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	// Если now не указан, берем текущую дату
	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, fmt.Sprintf("Invalid 'now' parameter: %v", err), http.StatusBadRequest)
			return
		}
	}

	// Вычисляем следующую дату
	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Возвращаем результат
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(next))
}
