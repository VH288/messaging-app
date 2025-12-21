package bootstrap

import (
	"io"
	"log"
	"os"

	"github.com/VH288/messaging-app/app/ws"
	"github.com/VH288/messaging-app/pkg/database"
	"github.com/VH288/messaging-app/pkg/env"
	"github.com/VH288/messaging-app/pkg/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/monitor"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"
	"go.elastic.co/apm"
)

func NewApplication() *fiber.App {
	// defer database.CloseMongoDB()
	env.SetupEnvFile()

	SetUpLogfile()

	database.SetupDatabase()
	database.SetUpMongoDB()

	apm.DefaultTracer.Service.Name = "messaging-app"

	engine := html.New("./views", ".html")
	app := fiber.New(fiber.Config{Views: engine})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Get("/dashboard", monitor.New())

	go ws.ServeWSMessaging(app)
	router.InstallRouter(app)

	return app
}

func SetUpLogfile() {
	logFile, err := os.OpenFile("./logs/messaging-app.log", os.O_CREATE|os.O_APPEND|os.O_RDWR, 0o666)
	if err != nil {
		log.Fatal(err)
	}
	mw := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(mw)
}
