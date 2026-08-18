package whattime

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Обратите внимание: саму функцию TimeNow() объявлять не нужно, 
// тестирующая система предоставит её автоматически. 
// Мы предполагаем, что она возвращает объект типа time.Time.

// currentDayOfTheWeek возвращает текущий день недели на русском языке
func currentDayOfTheWeek() string {
	now := time.Now()
	switch now.Weekday() {
	case time.Monday:
		return "Понедельник"
	case time.Tuesday:
		return "Вторник"
	case time.Wednesday:
		return "Среда"
	case time.Thursday:
		return "Четверг"
	case time.Friday:
		return "Пятница"
	case time.Saturday:
		return "Суббота"
	case time.Sunday:
		return "Воскресенье"
	default:
		return ""
	}
}

// dayOrNight определяет, День сейчас или Ночь (с 10:00 до 22:59 включительно — День)
func dayOrNight() string {
	hour := time.Now().Hour()
	if hour >= 10 && hour <= 22 {
		return "День"
	}
	return "Ночь"
}

// nextFriday вычисляет, сколько дней осталось до ближайшей пятницы
func nextFriday() int {
	currentWeekday := time.Now().Weekday() // воскресенье = 0, понедельник = 1, ... пятница = 5, суббота = 6

	// Целевой день — Пятница (5)
	target := int(time.Friday)
	current := int(currentWeekday)

	if current == target {
		return 0
	}

	// Если пятница уже прошла на этой неделе (суббота), считаем до пятницы следующей недели
	if current > target {
		return (7 - current) + target
	}

	// Если пятница еще впереди на этой неделе
	return target - current
}

// CheckCurrentDayOfTheWeek сверяет догадку Арсения с реальным днем без учета регистра
func CheckCurrentDayOfTheWeek(answer string) bool {
	realDay := currentDayOfTheWeek()
	// Приводим оба дня к нижнему регистру для независимости от ввода
	return strings.ToLower(strings.TrimSpace(answer)) == strings.ToLower(realDay)
}

// CheckNowDayOrNight проверяет догадку о времени суток с валидацией длины строки
func CheckNowDayOrNight(answer string) (bool, error) {
	trimmedAnswer := strings.TrimSpace(answer)
	
	// Важно: по условию используем utf8.RuneCountInString для подсчета символов, а не байт
	if utf8.RuneCountInString(trimmedAnswer) != 4 {
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}

	realStatus := dayOrNight()
	return strings.ToLower(trimmedAnswer) == strings.ToLower(realStatus), nil
}
