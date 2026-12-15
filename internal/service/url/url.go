package url

import (
	"context"
	"fmt"
	"log/slog"

	"module_3/internal/lib/random"
)

// URLStorage описывает контракт слоя хранилища (Postgres).
type URLStorage interface {
	SaveURL(ctx context.Context, urlToSave string, alias string) (int64, error)
	GetURL(ctx context.Context, alias string) (string, error)
	DeleteURL(ctx context.Context, alias string) (int64, error)
	UpdateURL(ctx context.Context, alias string, newURL string) error
}

type Service struct {
	log         *slog.Logger
	storage     URLStorage
	aliasLength int
}

func New(log *slog.Logger, storage URLStorage, aliasLength int) *Service {
	if aliasLength <= 0 {
		aliasLength = 6
	}

	return &Service{
		log:         log,
		storage:     storage,
		aliasLength: aliasLength,
	}
}

func (s *Service) Save(ctx context.Context, urlToSave string, alias string) (int64, string, error) {
	const op = "service.url.Save"

	if alias == "" {
		alias = random.NewRandomString(s.aliasLength)
	}

	id, err := s.storage.SaveURL(ctx, urlToSave, alias)
	if err != nil {
		return 0, "", fmt.Errorf("%s: %w", op, err)
	}

	return id, alias, nil
}

func (s *Service) Get(ctx context.Context, alias string) (string, error) {
	const op = "service.url.Get"

	resURL, err := s.storage.GetURL(ctx, alias)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return resURL, nil
}

func (s *Service) Delete(ctx context.Context, alias string) (int64, error) {
	const op = "service.url.Delete"

	count, err := s.storage.DeleteURL(ctx, alias)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (s *Service) Update(ctx context.Context, alias string, newURL string) error {
	const op = "service.url.Update"

	if err := s.storage.UpdateURL(ctx, alias, newURL); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
