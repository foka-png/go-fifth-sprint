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

var (
	ErrSplit             = errors.New("ошибка разбиения строки")
	ErrConvertation      = errors.New("ошибка конвертации")
	ErrStepsIncorrect    = errors.New("ошибка некорректное число шагов")
	ErrParsDuration      = errors.New("ошибка парсинга времени")
	ErrDurationIncorrect = errors.New("ошибка некорректная продолжительность")
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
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
	ds.Steps = steps

	//Вторая часть
	dur, err := time.ParseDuration(parts[1])
	if err != nil {
		return ErrParsDuration
	}
	if dur <= 0 {
		return ErrDurationIncorrect
	}
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories), nil
}
