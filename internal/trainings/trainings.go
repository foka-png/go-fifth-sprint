package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var (
	ErrSplit             = errors.New("ошибка разбиения строки")
	ErrConvertation      = errors.New("ошибка конвертации")
	ErrStepsIncorrect    = errors.New("ошибка некорректное число шагов")
	ErrParsDuration      = errors.New("ошибка парсинга времени")
	ErrDurationIncorrect = errors.New("ошибка некорректная продолжительность")
	ErrUnknownTraining   = errors.New("неизвестный тип тренировки")
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return ErrSplit
	}
	//Первая часть
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return ErrConvertation
	}
	if steps <= 0 {
		return ErrStepsIncorrect
	}
	t.Steps = steps

	//Вторая часть
	t.TrainingType = parts[1]

	//Третья часть
	dur, err := time.ParseDuration(parts[2])
	if err != nil {
		return ErrParsDuration
	}
	if dur <= 0 {
		return ErrDurationIncorrect
	}
	t.Duration = dur
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), dist, speed, calories), nil
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), dist, speed, calories), nil
	default:
		return "", ErrUnknownTraining
	}
}
