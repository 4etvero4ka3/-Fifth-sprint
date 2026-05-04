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
	for _, i := range dataset {
		if err := dp.Parse(i); err != nil {
			log.Printf("Ошибка парсинга:%v", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка в информации:%v", err)
			continue
		}
		fmt.Println(info)
	}

}
