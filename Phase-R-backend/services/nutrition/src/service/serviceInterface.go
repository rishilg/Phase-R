package service

import (
	constant "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/Phase-R/Phase-R-backend/nutrition/common"
)

type NutritionServiceInterface interface {
	NutritionServiceHelloWorld() constant.HTTPResponse
	GetWorkoutPlan(*common.MuscleGainRequest) constant.HTTPResponse
}
