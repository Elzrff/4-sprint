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
	ErrData        = errors.New("неверный формат данных")
	ErrConvData    = errors.New("ошибка преобразования данных")
	ErrPositiveNum = errors.New("число должно быть больше нуля")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	sliceData := strings.Split(data, ",")
	if len(sliceData) != 3 {
		return 0, "", 0, fmt.Errorf("%w: ожидается {шаги,активность,время}", ErrData)
	}
	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("%w: неправильно введено количество шагов", ErrConvData)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов - %w", ErrPositiveNum)
	}
	duration, err := time.ParseDuration(sliceData[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("%w: неправильно введено время", ErrConvData)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("время - %w", ErrPositiveNum)
	}
	typeActivity := sliceData[1]
	if typeActivity == "" {
		return 0, "", 0, errors.New("вид активности не может быть пустым")
	}
	return steps, typeActivity, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	step := height * stepLengthCoefficient
	lenDistance := float64(steps) * step
	distanceKm := lenDistance / mInKm
	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration.Hours() <= 0 {
		return 0
	}
	lenDistance := distance(steps, height)
	speed := lenDistance / duration.Hours()
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, typeActivity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var calories float64
	switch typeActivity {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		errTrain := fmt.Errorf("неизвестный тип тренировки")
		log.Println(errTrain)
		return "", errTrain
	}
	if err != nil {
		log.Println("Ошибка расчета калорий:", err)
		return "", err
	}
	routeDistance := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		typeActivity,
		duration.Hours(),
		routeDistance,
		speed,
		calories,
	)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов - %w", ErrPositiveNum)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("все - %w", ErrPositiveNum)
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост - %w", ErrPositiveNum)
	}
	if duration.Hours() <= 0 {
		return 0, fmt.Errorf("время - %w", ErrPositiveNum)
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов - %w", ErrPositiveNum)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("все - %w", ErrPositiveNum)
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост - %w", ErrPositiveNum)
	}
	if duration.Hours() <= 0 {
		return 0, fmt.Errorf("время - %w", ErrPositiveNum)
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	walkingCalories := calories * walkingCaloriesCoefficient
	return walkingCalories, nil
}
