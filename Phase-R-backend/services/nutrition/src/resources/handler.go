package resource

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Phase-R/Phase-R-backend/nutrition/common"
	"github.com/go-chassis/go-chassis/v2/server/restful"
	"github.com/go-chassis/openlog"
)

// GenerateMuscleGainPlanRequest defines the structure for the new muscle gain API request.
type GenerateMuscleGainPlanRequest struct {
	UserID         string  `json:"user_id"`
	WeightKg       float64 `json:"weight_kg"`
	HeightCm       float64 `json:"height_cm"`
	TargetWeightKg float64 `json:"target_weight_kg"`
	VegNonVeg      string  `json:"veg_nonveg"`     // "vegetarian" or "non-vegetarian"
	ActivityLevel  string  `json:"activity_level"` // "sedentary", "lightly active", "moderately active", "very active", "extra active"
}

// GenerateMuscleGainPlanResponse defines the structure for the JSON API response.
type GenerateMuscleGainPlanResponse struct {
	UserID        string `json:"user_id"`
	Status        string `json:"status"`
	Message       string `json:"message,omitempty"` // Optional: for success messages
	GeneratedPlan string `json:"generated_plan"`    // The actual plan from ChatGPT
}

type Week struct {
	Monday   Day
	Tuesday  Day
	Wed      Day
	Thursday Day
	Friday   Day
	Sun      Day
}

type Day struct {
	Breakfast string
	Lunch     string
	Dinner    string
	Snacks    string
}

// Allowed values for validation
var (
	allowedVegNonVeg      = map[string]bool{"vegetarian": true, "non-vegetarian": true}
	allowedActivityLevels = map[string]bool{
		"sedentary":         true, // Little or no exercise
		"lightly active":    true, // Light exercise/sports 1-3 days/week
		"moderately active": true, // Moderate exercise/sports 3-5 days/week
		"very active":       true, // Hard exercise/sports 6-7 days/week
		"extra active":      true, // Very hard exercise/physical job
	}
)

func (r *Resources) GetWorkoutPlanHandler(ctx *restful.Context) {
	var reqBody common.MuscleGainRequest
	err := json.NewDecoder(ctx.ReadRequest().Body).Decode(&reqBody)
	if err != nil {
		openlog.Error("[Nutrition Service][API] Error decoding muscle gain plan request.", openlog.WithErr(err))
		// httputil.RestWriteError(ctx.ResponseWriter, http.StatusBadRequest, "Invalid request body")
		// httputil.ErrInvalidReq.Error()
		return
	}

	// // 2. Request Validation
	if reqBody.UserID == "" {
		// httputil.RestWriteError(ctx.ResponseWriter, http.StatusBadRequest, "User ID is required.")
		return
	}
	if reqBody.WeightKg <= 0 || reqBody.HeightCm <= 0 || reqBody.TargetWeightKg <= 0 || reqBody.TargetWeightKg < reqBody.WeightKg {
		// httputil.RestWriteError(ctx.ResponseWriter, http.StatusBadRequest, "Weight, height, and target weight must be positive values.")
		return
	}
	if !allowedVegNonVeg[strings.ToLower(reqBody.VegNonVeg)] {
		// httputil.RestWriteError(ctx.ResponseWriter, http.StatusBadRequest, "Invalid 'veg_nonveg' value. Must be 'vegetarian' or 'non-vegetarian'.")
		return
	}
	if !allowedActivityLevels[strings.ToLower(reqBody.ActivityLevel)] {
		// httputil.RestWriteError(ctx.ResponseWriter, http.StatusBadRequest, "Invalid 'activity_level' value. Refer to documentation for allowed values.")
		// ctx.Resp.WriteError()
		return
	}

	// response := r.GetNutritionService().GetWorkoutPlan()
	r.svc.GetWorkoutPlan(&reqBody)
	response := GenerateMuscleGainPlanResponse{
		UserID:        reqBody.UserID,
		Status:        "success",
		Message:       "Muscle gain plan generated and stored successfully.",
		GeneratedPlan: "test plan", // Embed the long plan string here
	}

	jsonResponse, err := json.Marshal(response)
	if err != nil {
		openlog.Error("[Nutrition Service][API] Error marshalling successful response", openlog.WithErr(err))
		ctx.Resp.InternalServerError() //writeError(ctx, http.StatusInternalServerError, "Failed to marshal JSON response.", "Internal server error.")
		return
	}
	// if res.Msg != "" {
	// Set the Content-Type header to application/json
	ctx.Resp.ResponseWriter.Header().Set("Content-Type", "application/json")
	// Write the HTTP status code
	ctx.Resp.ResponseWriter.WriteHeader(http.StatusCreated)
	// Write the JSON response body
	ctx.Resp.ResponseWriter.Write(jsonResponse)
	// --- END NEW JSON RESPONSE PART ---
	// return
	// }
}
