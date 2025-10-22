package service

import (
	"context"
	"fmt"
	"strings"

	constant "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/Phase-R/Phase-R-backend/nutrition/common"
	"github.com/Phase-R/Phase-R-backend/nutrition/repository"
	"github.com/google/generative-ai-go/genai"
)

type NutritionService struct {
	db  repository.Interface
	gpt *genai.Client
}

func NewNutritionService(db repository.Interface, gptClient *genai.Client) NutritionServiceInterface {
	return &NutritionService{db, gptClient}
}

func (s *NutritionService) NutritionServiceHelloWorld() constant.HTTPResponse {
	// httres := s.Rep.NutritionServiceHelloWorld()
	return constant.HTTPResponse{}
}

// processes the GetWorkoutPlan api request
func (s *NutritionService) GetWorkoutPlan(bodyStates *common.MuscleGainRequest) constant.HTTPResponse {
	res := constant.HTTPResponse{}
	if s.gpt == nil {
		res.ErrorCode = 500
		res.Msg = "gpt api client not found"
		res.Status = 500
		return res
	}

	if s.db == nil {
		res.ErrorCode = 500
		res.Msg = "gpt api client not found"
		res.Status = 500
		return res
	}

	heightMeters := bodyStates.HeightCm / 100.0
	bmi := bodyStates.WeightKg / (heightMeters * heightMeters)

	// systemPrompt := "You are a highly knowledgeable nutritionist AI, specializing in creating personalized muscle gain diet plans."
	userPrompt := fmt.Sprintf(`
    Generate a detailed diet plan for a %s individual who wants to gain muscle.
    Here are the user's details:
    - Current Weight: %.1f kg
    - Height: %.1f cm (BMI: %.1f)
    - Target Weight: %.1f kg
    - Dietary Preference: %s
    - Activity Level: %s (Consider this heavily for calorie and macro recommendations)

    Please provide a 7-day meal plan including Breakfast, Lunch, Dinner, and a Snacks per day.
    For each meal, suggest specific food items and approximate portion sizes to support muscle gain.
    Include macronutrient (protein, carbs, fats) targets or estimations for each day if possible, or for key meals.
    Also, include general tips for hydration and consistency.
    Focus on whole foods and high-protein sources suitable for muscle building.
    `, bodyStates.UserID, bodyStates.WeightKg, bodyStates.HeightCm, bmi, bodyStates.TargetWeightKg, bodyStates.VegNonVeg, bodyStates.ActivityLevel)

	// Add more specific instructions based on dietary preference
	if strings.ToLower(bodyStates.VegNonVeg) == "vegetarian" {
		//after like we can add food sources
		userPrompt += "Ensure the plan is strictly vegetarian, focusing on plant-based protein sources like lentils, beans, tofu, paneer, and dairy."
	} else {
		//after such as we can add the food items passed in request
		userPrompt += "Include lean protein sources such as chicken, fish, eggs, and dairy, alongside other non-vegetarian options."
	}

	// messages := []openai.ChatCompletionMessage{
	// 	{
	// 		Role:    openai.ChatMessageRoleSystem, // The system role sets the AI's persona
	// 		Content: systemPrompt,
	// 	},
	// 	{
	// 		Role:    openai.ChatMessageRoleUser, // The user role carries the main request/question
	// 		Content: userPrompt,
	// 	},
	// }

	ctx := context.Background()

	model := s.gpt.GenerativeModel("gemini-1.5-flash")
	model.SafetySettings = []*genai.SafetySetting{
		{
			Category:  genai.HarmCategoryHateSpeech,
			Threshold: genai.HarmBlockNone, // Adjust as needed
		},
		{
			Category:  genai.HarmCategoryHarassment,
			Threshold: genai.HarmBlockNone,
		},
		{
			Category:  genai.HarmCategorySexuallyExplicit,
			Threshold: genai.HarmBlockNone,
		},
		{
			Category:  genai.HarmCategoryDangerousContent,
			Threshold: genai.HarmBlockNone,
		},
	}
	model.GenerationConfig = genai.GenerationConfig{
		CandidateCount:  ptr(int32(1)),
		Temperature:     ptr(float32(0.8)),
		MaxOutputTokens: ptr(int32(1500)),
		TopP:            ptr(float32(1.0)),
	}
	// model.SetSafetySettings([]*genai.SafetySetting{
	// 	{
	// 		Category:  genai.HarmCategoryHateSpeech,
	// 		Threshold: genai.HarmBlockNone, // Adjust as needed
	// 	},
	// 	{
	// 		Category:  genai.HarmCategoryHarassment,
	// 		Threshold: genai.HarmBlockNone,
	// 	},
	// 	// ... add other categories if you want to explicitly block less
	// })
	// model.SetGenerationConfig(&genai.GenerationConfig{
	// 	CandidateCount:  ptr(int32(1)),     // Request 1 candidate response
	// 	Temperature:     ptr(float32(0.8)), // Controls creativity (0.0-1.0)
	// 	MaxOutputTokens: ptr(int32(1500)),  // Max length of the response
	// 	TopP:            ptr(float32(1.0)),
	// })

	resp, err := model.GenerateContent(ctx, genai.Text(userPrompt))

	if err != nil {
		return res
	}

	if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
		return res
	}

	var generatedPlan string
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(genai.Text); ok {
			generatedPlan += string(text)
		}
	}
	if generatedPlan == "" {
		return res
	}

	return res
}

func ptr[T any](v T) *T {
	return &v
}
