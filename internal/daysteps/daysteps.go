package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var (
	ErrInvalidData     = errors.New("Некорректные данные")
	ErrInvalidSteps    = errors.New("Шаги должны быть положительным числом")
	ErrStepsParse      = errors.New("Ошибка парсинга шагов")
	ErrDurationParse   = errors.New("Ошибка парсинга продолжительности")
	ErrInvalidDuration = errors.New("Продолжительность должна быть положительной")
)

func parsePackage(data string) (int, time.Duration, error) {
	// Разделить строку на слайс строк.
	partsData := strings.Split(data, ",")

	// Проверить, чтобы длина слайса была равна 2, так как в строке данных у нас количество шагов и продолжительность.
	if len(partsData) != 2 {
		return 0, 0, ErrInvalidData
	}

	// Получаем первый элемент слайса
	originalStepsPart := partsData[0]
	stepsPart := strings.TrimSpace(originalStepsPart)

	// Проверяем на наличие пробелов в исходной строке
	if strings.ContainsAny(originalStepsPart, " \t\n\r") {
		return 0, 0, ErrStepsParse
	}

	// Убираем плюс если есть
	stepsPart = strings.TrimPrefix(stepsPart, "+")

	// Преобразуем первый элемент слайса (количество шагов) в тип int.
	steps, err := strconv.Atoi(stepsPart)
	if err != nil {
		return 0, 0, ErrStepsParse
	}

	// Проверяем валидность шагов
	if steps <= 0 {
		return 0, 0, ErrInvalidSteps
	}

	// Получаем второй элемент слайса
	originalDurationPart := partsData[1]
	durationPart := strings.TrimSpace(originalDurationPart)

	// Проверяем на наличие пробелов в исходной строке продолжительности
	if strings.ContainsAny(originalDurationPart, " \t\n\r") {
		return 0, 0, ErrDurationParse
	}

	// Преобразуем второй элемент слайса в time.Duration.
	duration, err := time.ParseDuration(durationPart)
	if err != nil {
		return 0, 0, ErrDurationParse
	}

	// Проверяем что продолжительность положительная
	if duration <= 0 {
		return 0, 0, ErrInvalidDuration
	}

	// Возвращаем успешный результат
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// Получить данные о количестве шагов и продолжительности прогулки с помощью функции parsePackage().
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println("Ошибка:", err)
		return ""
	}

	// Проверка колва шагов
	if steps <= 0 {
		log.Println("Ошибка:", ErrInvalidSteps)
		return ""
	}

	// Вычислить дистанцию в метрах.
	distanceMeters := float64(steps) * stepLength

	// Перевести дистанцию в километры
	distanceKm := distanceMeters / mInKm

	// Считаем потраченные калории
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println("Ошибка расчета калорий:", err)
		return ""
	}

	// Формируем и возвращаем строку результата с завершающим \n
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, calories)

	return result
}