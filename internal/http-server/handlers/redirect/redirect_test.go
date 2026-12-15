package redirect_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"module_3/internal/http-server/handlers/redirect"
	"module_3/internal/http-server/handlers/redirect/mocks"
	"module_3/internal/lib/api"
	"module_3/internal/lib/logger/handlers/slogdiscard"
	"module_3/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRedirect_Success(t *testing.T) {
	urlGetterMock := mocks.NewURLGetter(t)
	urlGetterMock.On("Get", mock.Anything, "test_alias").
		Return("https://google.com", nil).
		Once()

	r := chi.NewRouter()
	r.Get("/{alias}", redirect.New(slogdiscard.NewDiscardLogger(), urlGetterMock))

	ts := httptest.NewServer(r)
	defer ts.Close()

	redirectedToURL, err := api.GetRedirect(ts.URL + "/test_alias")
	require.NoError(t, err)
	require.Equal(t, "https://google.com", redirectedToURL)
}

func TestRedirect_NotFound(t *testing.T) {
	urlGetterMock := mocks.NewURLGetter(t)
	urlGetterMock.On("Get", mock.Anything, "unknown_alias").
		Return("", storage.ErrURLNotFound).
		Once()

	r := chi.NewRouter()
	r.Get("/{alias}", redirect.New(slogdiscard.NewDiscardLogger(), urlGetterMock))

	req := httptest.NewRequest(http.MethodGet, "/unknown_alias", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusNotFound, rr.Code)
}

func TestRedirect_InternalError(t *testing.T) {
	urlGetterMock := mocks.NewURLGetter(t)
	urlGetterMock.On("Get", mock.Anything, "test_alias").
		Return("", errors.New("db error")).
		Once()

	r := chi.NewRouter()
	r.Get("/{alias}", redirect.New(slogdiscard.NewDiscardLogger(), urlGetterMock))

	req := httptest.NewRequest(http.MethodGet, "/test_alias", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusInternalServerError, rr.Code)
}
