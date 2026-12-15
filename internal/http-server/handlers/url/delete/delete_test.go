package delete_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"module_3/internal/http-server/handlers/url/delete"
	"module_3/internal/http-server/handlers/url/delete/mocks"
	"module_3/internal/lib/logger/handlers/slogdiscard"
	"module_3/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestDelete_Success(t *testing.T) {
	deleteMock := mocks.NewDeleteURL(t)
	deleteMock.On("Delete", mock.Anything, "test_alias").
		Return(int64(1), nil).
		Once()

	r := chi.NewRouter()
	r.Delete("/url/{alias}", delete.New(slogdiscard.NewDiscardLogger(), deleteMock))

	req := httptest.NewRequest(http.MethodDelete, "/url/test_alias", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var resp delete.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "OK", resp.Status)
	require.Equal(t, int64(1), resp.CountDeleted)
}

func TestDelete_NotFound(t *testing.T) {
	deleteMock := mocks.NewDeleteURL(t)
	deleteMock.On("Delete", mock.Anything, "unknown_alias").
		Return(int64(0), storage.ErrURLNotFound).
		Once()

	r := chi.NewRouter()
	r.Delete("/url/{alias}", delete.New(slogdiscard.NewDiscardLogger(), deleteMock))

	req := httptest.NewRequest(http.MethodDelete, "/url/unknown_alias", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusNotFound, rr.Code)

	var resp delete.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Equal(t, "url not found", resp.Error)
}

func TestDelete_InternalError(t *testing.T) {
	deleteMock := mocks.NewDeleteURL(t)
	deleteMock.On("Delete", mock.Anything, "test_alias").
		Return(int64(0), errors.New("db error")).
		Once()

	r := chi.NewRouter()
	r.Delete("/url/{alias}", delete.New(slogdiscard.NewDiscardLogger(), deleteMock))

	req := httptest.NewRequest(http.MethodDelete, "/url/test_alias", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp delete.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Equal(t, "failed to delete url", resp.Error)
}
