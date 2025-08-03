package daysteps

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var (
	ErrData        = errors.New("некорректный данных")
	ErrConvData    = errors.New("ошибка преобразования данных")
	ErrPositiveNum = errors.New("число должно быть больше нуля")
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	sliceData := strings.Split(data, ",")
	if len(sliceData) != 2 {
		return 0, 0, fmt.Errorf("%w: ожидается {шаги,время}", ErrData)
	}
	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, 0, fmt.Errorf("%w: неправильно введено количество шагов", ErrConvData)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов - %w", ErrPositiveNum)
	}
	duration, err := time.ParseDuration(sliceData[1])
	if err != nil {
		return 0, 0, fmt.Errorf("%w: неправильно введено время", ErrConvData)
	}
	if duration.Hours() <= 0 {
		return 0, 0, fmt.Errorf("время - %w", ErrPositiveNum)
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	distance := float64(steps) * stepLength
	distanceKm := distance / float64(mInKm)
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distanceKm,
		calories,
	)
}
