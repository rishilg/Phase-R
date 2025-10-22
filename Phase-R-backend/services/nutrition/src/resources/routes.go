package resource

import (
	"net/http"

	"github.com/Phase-R/Phase-R-backend/nutrition/service"
	"github.com/go-chassis/go-chassis/v2/server/restful"
)

type Resources struct {
	svc service.NutritionServiceInterface
}

func (r *Resources) InjectService(svc service.NutritionServiceInterface) {
	if r.svc != nil {
		return
	}
	r.svc = svc
}

func (r *Resources) URLPatterns() []restful.Route {
	return []restful.Route{
		{Method: http.MethodPost, Path: "/v1/nutrition/muscle/", ResourceFunc: r.GetWorkoutPlanHandler},
		// {Method: http.MethodPost, Path: "/v1/nutrition/weightloss/", ResourceFunc: r.GetWorkoutPlanHandler},
		// {Method: http.MethodPost, Path: "/v1/nutrition/stayfit/", ResourceFunc: r.GetWorkoutPlanHandler},
	}
}
