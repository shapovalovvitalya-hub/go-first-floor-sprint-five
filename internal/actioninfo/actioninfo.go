package actioninfo

import (
	"fmt"
	"log"
)	

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)	
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {

		err := dp.Parse(data)
		if err != nil {
			log.Println("Parsing error:", err) //Ошибка парсинга:
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("Calculation error:", err) //Ошибка расчета:
			continue
		}

		fmt.Println(info)
	}
}
