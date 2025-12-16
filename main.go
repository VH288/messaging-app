package main

import (
	"fmt"
	"log"

	"github.com/VH288/messaging-app/bootstrap"
	"github.com/VH288/messaging-app/pkg/env"
)

func main() {
	app := bootstrap.NewApplication()
	log.Fatal(app.Listen(fmt.Sprintf("%s:%s", env.GetEnv("APP_HOST", "localhost"), env.GetEnv("APP_PORT", "4000"))))
}
