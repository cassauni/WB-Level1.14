package main

import (
	"fmt"
	"reflect"
)

func DetectType(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Println("Тип переменной int значение:", v)
	case string:
		fmt.Println("Тип переменной string значение:", v)
	case bool:
		fmt.Println("Тип переменной bool значение:", v)
	default:
		val := reflect.ValueOf(i)
		if val.Kind() == reflect.Chan {
			fmt.Println("Тип данных chan, тип данных внутри", val.Type().Elem())
		} else {
			fmt.Println("Неизвестный тип")
		}
	}
}

func main() {
	var (
		a int         = 10
		b string      = "hello"
		c bool        = true
		d chan int    = make(chan int)
		e chan string = make(chan string)
		f float64     = 3.14
	)

	DetectType(a)
	DetectType(b)
	DetectType(c)
	DetectType(d)
	DetectType(e)
	DetectType(f)
}
