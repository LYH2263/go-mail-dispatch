package main

import (
	"fmt"

	"github.com/LYH2263/go-mail-dispatch/internal/dispatch"
	"github.com/LYH2263/go-mail-dispatch/internal/mail"
)

func main() {
	d := dispatch.New(&mail.Stub{Fail: true})
	fmt.Println(d.Send("a@b.c", "hi"))
}
