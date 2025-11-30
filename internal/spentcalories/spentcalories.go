package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

var (
	ErrInvalidData      = errors.New("Некорректные данные")
	ErrInvalidSteps     = errors.New("Шаги должны быть положительным числом")
	ErrStepsParse       = errors.New("Ошибка парсинга шагов")
	ErrDurationParse    = errors.New("Ошибка парсинга продолжительности")
	ErrInvalidWeight    = errors.New("Вес должен быть положительным числом")
	ErrInvalidHeight    = errors.New("Рост должен быть положительным числом")
	ErrInvalidDuration  = errors.New("Продолжительность должна быть положительной")
	ErrUnknownTraining  = errors.New("неизвестный тип тренировки")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// Разделить строку на слайс строк.
	partsData := strings.Split(data, ",")
	
	// Проверить, чтобы длина слайса была равна 3, так как в строке данных у нас количество шагов, вид активности и продолжительность.
	if len(partsData) != 3 {
		return 0, "", 0, ErrInvalidData
	}
	
	// Получаем первый элемент слайса (шаги)
	stepsPart := strings.TrimSpace(partsData[0])
	
	// Преобразуем  первый элемент слайса (количество шагов) в тип int.
	steps, err := strconv.Atoi(stepsPart)
	if err != nil {
		return 0, "", 0, ErrStepsParse
	}
	
	// Проверяем валидность шагов
	if steps <= 0 {
		return 0, "", 0, ErrInvalidSteps
	}
	
	// Получаем второй элемент слайса (активность)
	activePart:= strings.TrimSpace(partsData[1])
	
	// Получаем третий элемент слайса (продолжительность)
	durationPart := strings.TrimSpace(partsData[2])
	
	// Преобразуем третий элемент слайса в time.Duration. 
	duration, err := time.ParseDuration(durationPart)
	if err != nil {
		return  0, "", 0, ErrDurationParse
	}

	// Проверяем что продолжительность положительная
	if duration <= 0 {
		return 0, "", 0, ErrInvalidDuration
	}
	return steps, activePart, duration, nil
}

func distance(steps int, height float64) float64 {
	// рассчет длины шага.
	stepLenght := height * stepLengthCoefficient
	return (float64(steps) * stepLenght) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// проверяем параметр
	if duration <= 0 {
		return 0
	}
	
	distance := distance(steps,height)
	// возвращаем среднюю скорость
	return distance /  duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
		steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64
	var dist float64
	var speed float64

	switch activityType {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	default:
		return "", ErrUnknownTraining
	}

	dist = distance(steps, height)
	speed = meanSpeed(steps, height, duration)

	// Add trailing newline to match expected test output
	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activityType, duration.Hours(), dist, speed, calories)

	return info, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем параметры
	if steps <= 0 {
		return 0, ErrInvalidSteps
	}
	if weight <= 0 {
		return 0, ErrInvalidWeight
	}
	if height <= 0 {
		return 0, ErrInvalidHeight
	}
	if duration <= 0 {
		return 0, ErrInvalidDuration
	}
	// Рассчет средней скорости и продолжительности
	speed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	// Рассчет калорий
	calories := (weight * speed * durationMinutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	
	calories, err := RunningSpentCalories(steps,weight,height,duration)
	if err != nil {
		return  0, err
	}

	calories *= walkingCaloriesCoefficient
	
	return calories, nil
}