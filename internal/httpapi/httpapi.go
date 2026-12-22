// Package httpapi описывает HTTP-интерфейс бэкенда.
// Описание OpenAPI строится по тем же объявлениям, что и обработчики.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// Check проверяет доступность одной зависимости.
type Check func(context.Context) error

// Deps — то, что нужно обработчикам.
type Deps struct {
	Log    *slog.Logger
	Checks map[string]Check // имя зависимости → проверка для /readyz
}

// New собирает обработчик со всеми маршрутами.
func New(deps Deps) http.Handler {
	mux := http.NewServeMux()
	register(mux, deps)
	return withLogging(deps.Log, withRecovery(deps.Log, mux))
}

// OpenAPI возвращает описание интерфейса в формате OpenAPI 3.1 (YAML).
func OpenAPI() ([]byte, error) {
	return register(http.NewServeMux(), Deps{}).OpenAPI().YAML()
}

func register(mux *http.ServeMux, deps Deps) huma.API {
	cfg := huma.DefaultConfig("AlgoDuel Backend", "0.1.0")
	// Без этого huma добавляет поле $schema в каждый ответ.
	cfg.CreateHooks = nil
	a := humago.New(mux, cfg)
	registerHealth(a, deps)
	return a
}
