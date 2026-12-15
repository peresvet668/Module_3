package save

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
	URL   string `json:"url"`
	Alias string `json:"alias,omitempty"`
}

type Response struct {
	resp.Response
	Alias string `json:"alias,omitempty"`
}

//go:generate go run github.com/vektra/mockery/v2@latest --name=URLSaver
type URLSaver interface {
	Save(ctx context.Context, urlToSave string, alias string) (int64, string, error)
}

func New(log *slog.Logger, urlSaver URLSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.url.save.New"

		log := log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request

		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			log.Error("failed to decode request body", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, resp.Error("failed to decode request"))
			return
		}

		log.Info("request body decoded", slog.Any("request", req))

		id, alias, err := urlSaver.Save(r.Context(), req.URL, req.Alias)
		if err != nil {
			var valErr *urlservice.ValidationError
			if errors.As(err, &valErr) {
				log.Error("invalid request", sl.Err(err))

				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, resp.ValidationError(valErr.Errs))
				return
			}

			if errors.Is(err, storage.ErrURLExists) {
				log.Info("alias already exists", slog.String("alias", req.Alias))

				render.Status(r, http.StatusConflict)
				render.JSON(w, r, resp.Error("url already exists"))
				return
			}

			log.Error("failed to add url", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, resp.Error("failed to add url"))
			return
		}

		log.Info("url added", slog.Int64("id", id), slog.String("alias", alias))

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, Response{
			Response: resp.OK(),
			Alias:    alias,
		})
	}
}
