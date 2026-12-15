package shared

import "strings"

// Greet возвращает приветствие для имени.
func Greet(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "world"
	}
	return "hello, " + name
}

// Version — версия shared-пакета.
const Version = "1.0.0"
