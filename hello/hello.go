package hello

import "strings"

func SayHello(names []string) string {
	if len(names) == 0 {
		return "Hello,world!"
	} else {
		return "Hello," + strings.Join(names, ",")
	}
}
