package main

import "fmt"

const thai = "Thai"
const spanish = "Spanish"

const englishHelloPrefix = "Hello, "
const thaiHelloPrefix = "สวัสดี, "
const spanishHelloPrefix = "Hola, "

func Hello(name string, language string) string {
	if name == "" {
		name = "World"
	}

	if language == thai {
		return thaiHelloPrefix + name
	}

	if language == spanish {
		return spanishHelloPrefix + name
	}

	return englishHelloPrefix + name
}

func main() {
	fmt.Println(Hello("world", ""))
}
