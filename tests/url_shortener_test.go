package tests

import (
	"net/http"
	"net/url"
	"os"
	"path"
	"sync"
	"testing"

	"module_3/internal/http-server/handlers/url/save"
	"module_3/internal/http-server/handlers/url/update"
	"module_3/internal/lib/api"
	"module_3/internal/lib/random"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/gavv/httpexpect/v2"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

const (
	host = "localhost:8082"
)

var loadEnvOnce sync.Once

func getAuth() (string, string) {
	loadEnvOnce.Do(func() {
		// В Docker переменные уже есть в окружении; локально подгружаем из ../.env
		_ = godotenv.Load("../.env")
	})

	authUser := os.Getenv("AUTH_USER")
	authPassword := os.Getenv("AUTH_PASSWORD")

	if authUser == "" || authPassword == "" {
		panic("AUTH_USER and AUTH_PASSWORD must be set in environment or .env file")
	}

	return authUser, authPassword
}

func newExpect(t *testing.T) *httpexpect.Expect {
	u := url.URL{
		Scheme: "http",
		Host:   host,
	}
	return httpexpect.Default(t, u.String())
}

func TestURLShortener_HappyPath(t *testing.T) {
	e := newExpect(t)
	user, pass := getAuth()

	alias := random.NewRandomString(10)

	e.POST("/url").
		WithJSON(save.Request{
			URL:   gofakeit.URL(),
			Alias: alias,
		}).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusCreated).
		JSON().Object().
		ContainsKey("alias")

	// Чистим за собой
	e.DELETE("/"+path.Join("url", alias)).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusOK)
}

func TestURLShortener_Unauthorized(t *testing.T) {
	e := newExpect(t)

	// Без кредов -> 401
	e.POST("/url").
		WithJSON(save.Request{
			URL:   gofakeit.URL(),
			Alias: random.NewRandomString(8),
		}).
		Expect().
		Status(http.StatusUnauthorized)

	// С неверными кредами -> 401
	e.DELETE("/url/some_alias").
		WithBasicAuth("wrong_user", "wrong_pass").
		Expect().
		Status(http.StatusUnauthorized)
}

func TestURLShortener_BadRequestAndConflict(t *testing.T) {
	e := newExpect(t)
	user, pass := getAuth()

	// 1. Битый JSON -> 400
	e.POST("/url").
		WithHeader("Content-Type", "application/json").
		WithBytes([]byte(`{"url": "https://google.com", "alias": `)).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusBadRequest)

	// 2. Невалидный URL -> 400
	e.POST("/url").
		WithJSON(save.Request{
			URL:   "invalid_url",
			Alias: random.NewRandomString(8),
		}).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusBadRequest)

	// 3. Дубликат alias -> 409 Conflict
	alias := random.NewRandomString(10)
	e.POST("/url").
		WithJSON(save.Request{
			URL:   gofakeit.URL(),
			Alias: alias,
		}).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusCreated)

	e.POST("/url").
		WithJSON(save.Request{
			URL:   gofakeit.URL(),
			Alias: alias,
		}).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusConflict)

	// Чистим за собой
	e.DELETE("/"+path.Join("url", alias)).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusOK)
}

func TestURLShortener_FullCRUDCycle(t *testing.T) {
	e := newExpect(t)
	user, pass := getAuth()

	initialURL := gofakeit.URL()
	updatedURL := gofakeit.URL()
	alias := random.NewRandomString(10)

	// 1. Save -> 201 Created
	resp := e.POST("/url").
		WithJSON(save.Request{
			URL:   initialURL,
			Alias: alias,
		}).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusCreated).
		JSON().Object()

	resp.Value("alias").String().IsEqual(alias)

	// 2. Redirect -> 302 Found на initialURL
	testRedirect(t, alias, initialURL)

	// 3. Update -> 200 OK
	e.PUT("/url").
		WithJSON(update.Request{
			Alias:  alias,
			NewURL: updatedURL,
		}).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusOK).
		JSON().Object().
		Value("countUpdated").Number().IsEqual(1)

	// 4. Redirect после обновления -> 302 Found на updatedURL
	testRedirect(t, alias, updatedURL)

	// 5. Delete -> 200 OK
	e.DELETE("/"+path.Join("url", alias)).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusOK).
		JSON().Object().
		Value("countDeleted").Number().IsEqual(1)

	// 6. Повторный Redirect или Delete -> 404 Not Found
	e.GET("/" + alias).
		Expect().
		Status(http.StatusNotFound)

	e.DELETE("/"+path.Join("url", alias)).
		WithBasicAuth(user, pass).
		Expect().
		Status(http.StatusNotFound)
}

func testRedirect(t *testing.T, alias string, urlToRedirect string) {
	u := url.URL{
		Scheme: "http",
		Host:   host,
		Path:   alias,
	}

	redirectedToURL, err := api.GetRedirect(u.String())
	require.NoError(t, err)
	require.Equal(t, urlToRedirect, redirectedToURL)
}
