package update

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	resp "module_3/internal/lib/api/response"
	"module_3/internal/lib/logger/sl"
	urlservice "module_3/internal/service/url"
	"module_3/internal/storage"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type Request struct {
	Alias  string `json:"alias"`
	NewURL string `json:"url"`
}

type Response struct {
	resp.Response
	CountUpdated int64 `json:"countUpdated"`
}

//go:generate go run github.com/vektra/mockery/v2@latest --name=URLUpdater
type URLUpdater interface {
	Update(ctx context.Context, alias string, newURL string) error
}

func New(log *slog.Logger, urlUpdater URLUpdater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const fn = "handlers.url.update.New"

		log := log.With(
			slog.String("fn", fn),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request
		if err := render.DecodeJSON(r.Body, &req); err != nil {
			log.Error("failed to decode request body", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, resp.Error("failed to decode request body"))
			return
		}

		log.Info("request body decoded", slog.Any("request", req))

		err := urlUpdater.Update(r.Context(), req.Alias, req.NewURL)
		if err != nil {
			var valErr *urlservice.ValidationError
			if errors.As(err, &valErr) {
				log.Error("invalid request", sl.Err(err))

				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, resp.ValidationError(valErr.Errs))
				return
			}

			if errors.Is(err, storage.ErrURLNotFound) {
				log.Info("url not found", slog.String("alias", req.Alias))

				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, resp.Error("url not found"))
				return
			}

			log.Error("failed to update url", slog.String("alias", req.Alias), sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, resp.Error("failed to update url"))
			return
		}

		log.Info("url updated", slog.String("alias", req.Alias))

		render.Status(r, http.StatusOK)
		render.JSON(w, r, Response{
			Response:     resp.OK(),
			CountUpdated: 1,
		})
	}
}
