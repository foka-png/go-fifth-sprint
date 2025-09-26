package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		if err := dp.Parse(v); err != nil {
			log.Printf("ошибка парсинга: (%s) %v\n\n", v, err)
			continue
		}
		var (
			info string
			err  error
		)
		if info, err = dp.ActionInfo(); err != nil {
			log.Printf("ошибка ActionInfo: %v\n\n", err)
			continue
		}
		fmt.Printf("%s\n", info)
	}

}
