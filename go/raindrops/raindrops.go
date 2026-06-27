package raindrops

import "fmt"

func Convert(number int) string {
    var message = ""
	if number % 3 == 0 {
      message = "Pling"
    }
    if number % 5 == 0 {
        message = message + "Plang"
    }
    if number % 7 == 0 {
        message = message + "Plong"
    }
    if number % 3 != 0 && number % 5 != 0 && number % 7 != 0 {
        message = fmt.Sprintf("%d", number)
    }
    return message 
}
