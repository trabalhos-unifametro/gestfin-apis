package main

import (
	"fmt"
	"gestfin-apis/models"
	"gestfin-apis/routes"
	"gestfin-apis/utils"
	"log"
	"strings"
	"time"
)

func init() {
	utils.LoadENVs()
}

func main() {
	time.Local = time.UTC

	if !strings.EqualFold(utils.FirstEnv("true", "AUTO_MIGRATE"), "false") {
		models.RunMigrations()
	}

	app := routes.Routes()
	port := utils.FirstEnv("5005", "PORT", "PORT_APIS")
	log.Fatal(app.Listen(fmt.Sprintf(":%s", port)))
}
