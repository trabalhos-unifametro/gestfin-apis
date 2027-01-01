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
	if !strings.EqualFold(utils.FirstEnv("true", "AUTO_SEED"), "false") {
		models.RunSeed()
	}

	app := routes.Routes()
	port := utils.FirstEnv("8080", "PORT", "PORT_APIS")
	log.Fatal(app.Listen(fmt.Sprintf(":%s", port)))
}
