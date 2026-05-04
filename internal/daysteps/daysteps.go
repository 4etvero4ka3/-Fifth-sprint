package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("неверный формат: должно быть две части, разделённые запятой")
	}

	// Обработка количества шагов
	stepsStr := parts[0]
	// Проверка на пробелы в начале или конце
	if strings.HasPrefix(stepsStr, " ") || strings.HasSuffix(stepsStr, " ") {
		return errors.New("лишние пробелы в начале или конце шага недопустимы")
	}
	// Проверка на знак плюса или минуса
	if strings.HasPrefix(stepsStr, "+") || strings.HasPrefix(stepsStr, "-") {
		// допустимо, но после этого разбираем число
	}
	stepsStr = strings.TrimSpace(stepsStr)
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("недопустимое значение шага: %w", err)
	}
	if steps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}
	ds.Steps = steps

	// Обработка продолжительности
	durationStr := parts[1]
	// Проверка на пробелы
	if strings.HasPrefix(durationStr, " ") || strings.HasSuffix(durationStr, " ") {
		return errors.New("лишние пробелы в начале или конце продолжительности недопустимы")
	}
	durationStr = strings.TrimSpace(durationStr)
	dur, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("недопустимое значение продолжительности: %w", err)
	}
	if dur <= 0 {
		return errors.New("продолжительность должна быть больше 0")
	}
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	heightMeters := ds.Height
	weightKg := ds.Weight
	if heightMeters <= 0 {
		return "", errors.New("рост должен быть задан и больше 0")
	}
	if weightKg <= 0 {
		return "", errors.New("вес должен быть положительным")
	}
	if ds.Duration <= 0 {
		return "", errors.New("продолжительность должна быть положительной")
	}

	distanceKm := spentenergy.Distance(ds.Steps, heightMeters)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, weightKg, heightMeters, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка при вычислении калорий: %w", err)
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distanceKm, calories,
	)

	return result, nil
}
