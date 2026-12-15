package url

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"module_3/internal/lib/random"
	"module_3/internal/storage"

	"github.com/go-playground/validator/v10"
)

// Кастомная ошибка валидации, чтобы хендлер мог вернуть 400 Bad Request
type ValidationError struct {
	Errs validator.ValidationErrors
}

func (e *ValidationError) Error() string {
	return e.Errs.Error()
}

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
	validate    *validator.Validate
}

func New(log *slog.Logger, storage URLStorage, aliasLength int) *Service {
	if aliasLength <= 0 {
		aliasLength = 6
	}

	return &Service{
		log:         log,
		storage:     storage,
		aliasLength: aliasLength,
		validate:    validator.New(),
	}
}

func (s *Service) Save(ctx context.Context, urlToSave string, alias string) (int64, string, error) {
	const op = "service.url.Save"

	// 1. Валидация входных данных
	input := struct {
		URL   string `validate:"required,url"`
		Alias string `validate:"omitempty,alphanum"` // можно убрать alphanum, если разрешены символы вроде "_" и "-"
	}{
		URL:   urlToSave,
		Alias: alias,
	}

	if err := s.validate.Struct(input); err != nil {
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			return 0, "", &ValidationError{Errs: valErrs}
		}
		return 0, "", fmt.Errorf("%s: validation failed: %w", op, err)
	}

	// 2. Если alias передан пользователем — сохраняем его (при дубликате вернётся storage.ErrURLExists -> 409)
	if alias != "" {
		id, err := s.storage.SaveURL(ctx, urlToSave, alias)
		if err != nil {
			return 0, "", fmt.Errorf("%s: %w", op, err)
		}
		return id, alias, nil
	}

	// 3. Если alias пустой — генерируем случайный (до 5 попыток на случай коллизии)
	const maxAttempts = 5
	for i := 0; i < maxAttempts; i++ {
		generatedAlias := random.NewRandomString(s.aliasLength)
		id, err := s.storage.SaveURL(ctx, urlToSave, generatedAlias)
		if err == nil {
			return id, generatedAlias, nil
		}
		if !errors.Is(err, storage.ErrURLExists) {
			return 0, "", fmt.Errorf("%s: %w", op, err)
		}
	}

	return 0, "", fmt.Errorf("%s: failed to generate unique alias after %d attempts", op, maxAttempts)
}

func (s *Service) Get(ctx context.Context, alias string) (string, error) {
	const op = "service.url.Get"

	if alias == "" {
		return "", fmt.Errorf("%s: empty alias", op)
	}

	resURL, err := s.storage.GetURL(ctx, alias)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return resURL, nil
}

func (s *Service) Delete(ctx context.Context, alias string) (int64, error) {
	const op = "service.url.Delete"

	if alias == "" {
		return 0, fmt.Errorf("%s: empty alias", op)
	}

	count, err := s.storage.DeleteURL(ctx, alias)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (s *Service) Update(ctx context.Context, alias string, newURL string) error {
	const op = "service.url.Update"

	input := struct {
		Alias  string `validate:"required"`
		NewURL string `validate:"required,url"`
	}{
		Alias:  alias,
		NewURL: newURL,
	}

	if err := s.validate.Struct(input); err != nil {
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			return &ValidationError{Errs: valErrs}
		}
		return fmt.Errorf("%s: validation failed: %w", op, err)
	}

	if err := s.storage.UpdateURL(ctx, alias, newURL); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
