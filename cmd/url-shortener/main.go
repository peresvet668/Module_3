package main

import (
	"context"
	"log/slog"

	"module_3/internal/config"
	"module_3/internal/lib/logger/handlers/slogpretty"
	"module_3/internal/lib/logger/sl"
	"module_3/internal/storage/postgres"
	"os"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	// Get environment
	cfg := config.MustLoad()

	// Settings logger
	log := setupLogger(cfg.Env)
	log.Info(
		"starting url-shortener",
		slog.String("env", cfg.Env),
		slog.String("version", "123"),
	)
	log.Debug("debug messages are enabled")
	//log.Error("error messages are enabled")
	ctx := context.Background()

	storage, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}
	defer storage.Close()

	id, err := storage.SaveURL(ctx, "https://example.com", "exmpl1")
	if err != nil {
		log.Error("failed to save test url", sl.Err(err))
	} else {
		log.Info("test url saved", slog.Int64("id", id))
	}
}

// //init router
// router := chi.NewRouter()

// //мидлвари
// router.Use(middleware.RequestID) // Хороший middleware для логирования
// router.Use(middleware.Logger)    // Логирует все входящие запросы
// router.Use(mwLogger.New(log))
// router.Use(middleware.Recoverer) // Перехватывает паники и возвращает 500
// router.Use(middleware.URLFormat) // Для красивых URL при подключении к обработчикам

// // Handlers with Auth
// router.Route("/url", func(r chi.Router) {
// 	r.Use(middleware.BasicAuth("url-shortener", map[string]string{
// 		cfg.HTTPServer.User: cfg.HTTPServer.Password,
// 	}))

// 	r.Post("/", save.New(log, storage))
// 	r.Delete("/{alias}", delete.New(log, storage))

// })

// // Handlers without Auth
// router.Get("/{alias}", redirect.New(log, storage))

// log.Info("starting sever", slog.String("address", cfg.Address))

// //start server
// srv := &http.Server{
// 	Addr:         cfg.Address,
// 	Handler:      router,
// 	ReadTimeout:  cfg.HTTPServer.Timeout,
// 	WriteTimeout: cfg.HTTPServer.Timeout,
// 	IdleTimeout:  cfg.HTTPServer.IdleTimeout,
// }

// if err := srv.ListenAndServe(); err != nil {
// 	log.Error("failed to start server")
// }

// log.Error("server stopped")

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = setupPrettySlog()
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}
	return log
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}
