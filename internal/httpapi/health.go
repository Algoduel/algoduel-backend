package httpapi

import (
	"context"
	"net/http"
	"reflect"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const checkTimeout = 2 * time.Second

// Health — ответ /healthz.
type Health struct {
	Status string `json:"status" enum:"ok" doc:"Процесс отвечает на запросы"`
}

// Readiness — ответ /readyz.
type Readiness struct {
	Status string            `json:"status" enum:"ok,unavailable" doc:"Общая готовность"`
	Checks map[string]string `json:"checks" doc:"Состояние каждой зависимости: ok или unavailable"`
}

type healthOutput struct {
	Body Health
}

type readyOutput struct {
	Status int
	Body   Readiness
}

func registerHealth(a huma.API, deps Deps) {
	huma.Register(a, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "Сервер запущен",
		Tags:        []string{"Служебные"},
	}, func(context.Context, *struct{}) (*healthOutput, error) {
		return &healthOutput{Body: Health{Status: "ok"}}, nil
	})

	huma.Register(a, huma.Operation{
		OperationID: "get-readiness",
		Method:      http.MethodGet,
		Path:        "/readyz",
		Summary:     "Сервер и его зависимости готовы к работе",
		Tags:        []string{"Служебные"},
		Responses: map[string]*huma.Response{
			"503": {
				Description: "Недоступна хотя бы одна зависимость",
				Content: map[string]*huma.MediaType{
					"application/json": {Schema: a.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[Readiness](), true, "")},
				},
			},
		},
	}, func(ctx context.Context, _ *struct{}) (*readyOutput, error) {
		return readiness(ctx, deps), nil
	})
}

// readiness опрашивает зависимости одновременно. Причина сбоя идёт только в лог:
// эндпоинт открыт, а в тексте ошибки могут быть внутренние адреса.
func readiness(ctx context.Context, deps Deps) *readyOutput {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	out := &readyOutput{
		Status: http.StatusOK,
		Body:   Readiness{Status: "ok", Checks: make(map[string]string, len(deps.Checks))},
	}

	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	for name, check := range deps.Checks {
		wg.Go(func() {
			err := check(ctx)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				deps.Log.WarnContext(ctx, "dependency unavailable", "dependency", name, "error", err)
				out.Status = http.StatusServiceUnavailable
				out.Body.Status = "unavailable"
				out.Body.Checks[name] = "unavailable"
				return
			}
			out.Body.Checks[name] = "ok"
		})
	}
	wg.Wait()
	return out
}
