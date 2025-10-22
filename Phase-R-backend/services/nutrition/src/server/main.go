package main

import (
	"context"
	"log"
	"os"

	"github.com/Phase-R/Phase-R-backend/common/database"
	"github.com/Phase-R/Phase-R-backend/common/migrate"
	"github.com/Phase-R/Phase-R-backend/nutrition/repository"
	resource "github.com/Phase-R/Phase-R-backend/nutrition/resources"
	"github.com/Phase-R/Phase-R-backend/nutrition/service"
	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/go-chassis/v2"
	"github.com/go-chassis/openlog"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func main() {
	handler := resource.Resources{}
	chassis.RegisterSchema("rest", &handler)
	if err := chassis.Init(); err != nil {
		openlog.Fatal("Init failed." + err.Error())
		return
	}

	servicsName := archaius.GetString("servicecomb.service.name", "nutrition")

	if err := archaius.AddFile("./conf/database.yaml"); err != nil {
		openlog.Error("add props configurations failed." + err.Error())
		return
	}

	if archaius.GetBool("database.mariadb.migrate", false) {
		migrateCmd := archaius.GetString("database.mariadb.migration_action", "")
		if err := database.Migrate(servicsName, migrateCmd); err != nil {
			openlog.Fatal("Error occured while db migration" + err.Error())
			return
		}

		if migrateCmd == migrate.MigrateDown || migrateCmd == migrate.MigrateRedo {
			return
		}

	}

	if err := database.Connect(); err != nil {
		openlog.Fatal("Error occured while connecting to database" + err.Error())
		return
	}

	geminiAPIKey := archaius.GetString("servicecomb.openai.api_key", "")
	geminiClient, err := genai.NewClient(context.Background(), option.WithAPIKey(geminiAPIKey))
	if geminiAPIKey == "" {
		// Option B: Fallback to environment variable if not in YAML
		geminiAPIKey = os.Getenv("GOOGLE_API_KEY")
	}

	if geminiAPIKey == "" {
		log.Fatal("Google AI API key not found. Please set GOOGLE_API_KEY environment variable or configure in chassis.yaml at 'chassis.nutrition_service.google_ai.api_key'.")
	}

	// Use context.Background() for client initialization, request context will be used for API calls
	if err != nil {
		log.Fatalf("Failed to create Google AI client: %v", err)
	}
	defer geminiClient.Close() // Important: Close the client when done to release resources
	// --- End Google AI Client Initialization ---

	repo := repository.NewRepository(database.GetDatabase().Instance, database.GetDatabase().Name)
	nutritionService := service.NewNutritionService(repo, geminiClient)

	handler.InjectService(nutritionService)

	chassis.Run()
}
