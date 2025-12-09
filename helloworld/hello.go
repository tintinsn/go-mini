package helloworld

import (
	"fmt"
)

const thai = "Thai"
const spanish = "Spanish"

const englishHelloPrefix = "Hello, "
const thaiHelloPrefix = "สวัสดี, "
const spanishHelloPrefix = "Hola, "

func Hello(name string, language string) string {
	if name == "" {
		name = "World"
	}

	return greetingPrefix(language) + name
}

func greetingPrefix(language string) (prefix string) {

	switch language {
	case thai:
		prefix = thaiHelloPrefix
	case spanish:
		prefix = spanishHelloPrefix
	default:
		prefix = englishHelloPrefix
	}
	return
}

func main() {
	fmt.Println(Hello("world", ""))
}
