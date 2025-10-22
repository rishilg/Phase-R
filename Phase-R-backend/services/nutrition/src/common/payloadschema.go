package common

// GenerateMuscleGainPlanRequest defines the structure for the new muscle gain API request.
type MuscleGainRequest struct {
	UserID         string  `json:"user_id"`
	WeightKg       float64 `json:"weight_kg"`
	HeightCm       float64 `json:"height_cm"`
	TargetWeightKg float64 `json:"target_weight_kg"`
	VegNonVeg      string  `json:"veg_nonveg"`     // "vegetarian" or "non-vegetarian"
	ActivityLevel  string  `json:"activity_level"` // "sedentary", "lightly active", "moderately active", "very active", "extra active"
}

// GenerateMuscleGainPlanResponse defines the structure for the JSON API response.
type MuscleGainResponse struct {
	UserID        string `json:"user_id"`
	Status        string `json:"status"`
	Message       string `json:"message,omitempty"` // Optional: for success messages
	GeneratedPlan string `json:"generated_plan"`    // The actual plan from ChatGPT
}
