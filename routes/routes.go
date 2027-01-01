package routes

import (
	"gestfin-apis/controllers"
	"gestfin-apis/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func Routes() *fiber.App {
	allowedOrigins := utils.FirstEnv(
		"https://gestfin.rafaelleonan.com.br,http://localhost:8080,http://localhost:3000",
		"CORS_ALLOWED_ORIGINS",
	)

	crs := cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: false,
	})
	app := fiber.New(fiber.Config{
		BodyLimit: 10 * 1024 * 1024, // Limite de 10Mb para envio de arquivos
	})
	app.Use(crs)

	healthHandler := func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "ok",
			"service": "gestfin-apis",
		})
	}
	app.Get("/health", healthHandler)

	api := app.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			v1.Get("/health", healthHandler)

			// AUTHENTICATION ROUTES ==============================================================
			v1.Post("/auth/signup", controllers.SignUp)
			v1.Post("/auth/signin", controllers.SignIn)
			v1.Post("/auth/generate_code", controllers.GenerateCodeRecoverPassword)
			v1.Post("/auth/confirm_code", controllers.ConfirmCode)
			v1.Put("/auth/recover_password", controllers.RecoverPassword)

			// USER ROUTES =============================================================================
			v1.Put("/user/update", controllers.UpdateDataUser)
			v1.Put("/user/change_password", controllers.ChangePassword)
			v1.Get("/user/my_data", controllers.GetUserDataByToken)
			v1.Put("/user/update_by_column", controllers.UpdateUserByColumn)
			v1.Put("/user/salary", controllers.SaveSalary)

			// EXPENSES ROUTES =========================================================================
			v1.Get("/expenses", controllers.ListExpenses)
			v1.Post("/expenses", controllers.CreateExpense)
			v1.Put("/expenses/:id", controllers.UpdateExpense)
			v1.Delete("/expenses/:id", controllers.DeleteExpense)

			// GOALS ROUTES ============================================================================
			v1.Get("/goals", controllers.ListGoals)
			v1.Post("/goals", controllers.CreateGoal)
			v1.Put("/goals/:id", controllers.UpdateGoal)
			v1.Delete("/goals/:id", controllers.DeleteGoal)
		}
	}

	return app
}
