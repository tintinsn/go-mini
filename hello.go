package main

import "fmt"

const englishHelloPrefix = "Hello, "
const thaiHelloPrefix = "สวัสดี, "
const spanishHelloPrefix = "Hola, "

func Hello(name string, language string) string {
	if name == "" {
		name = "World"
	}

	if language == "Thai" {
		return thaiHelloPrefix + name
	}

	if language == "Spanish" {
		return spanishHelloPrefix + name
	}

	return englishHelloPrefix + name
}

func main() {
	fmt.Println(Hello("world", ""))
}
