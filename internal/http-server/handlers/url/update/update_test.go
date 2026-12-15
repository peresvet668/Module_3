package update_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"module_3/internal/http-server/handlers/url/update"
	"module_3/internal/http-server/handlers/url/update/mocks"
	"module_3/internal/lib/logger/handlers/slogdiscard"
	urlservice "module_3/internal/service/url"
	"module_3/internal/storage"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUpdate_Success(t *testing.T) {
	updateMock := mocks.NewURLUpdater(t)
	updateMock.On("Update", mock.Anything, "test_alias", "https://example.com").
		Return(nil).
		Once()

	handler := update.New(slogdiscard.NewDiscardLogger(), updateMock)

	body := `{"alias": "test_alias", "url": "https://example.com"}`
	req := httptest.NewRequest(http.MethodPut, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var resp update.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "OK", resp.Status)
	require.Equal(t, int64(1), resp.CountUpdated)
}

func TestUpdate_BadRequest(t *testing.T) {
	updateMock := mocks.NewURLUpdater(t)
	handler := update.New(slogdiscard.NewDiscardLogger(), updateMock)

	// Реально битый JSON
	brokenJSON := `{"alias": "test_alias", "url": `
	req := httptest.NewRequest(http.MethodPut, "/url", bytes.NewBufferString(brokenJSON))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)

	var resp update.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.NotEmpty(t, resp.Error)
}

func TestUpdate_ValidationError(t *testing.T) {
	updateMock := mocks.NewURLUpdater(t)

	v := validator.New()
	err := v.Struct(struct {
		URL string `validate:"required,url"`
	}{URL: "invalid_url"})
	valErrs := err.(validator.ValidationErrors)

	updateMock.On("Update", mock.Anything, "test_alias", "invalid_url").
		Return(&urlservice.ValidationError{Errs: valErrs}).
		Once()

	handler := update.New(slogdiscard.NewDiscardLogger(), updateMock)

	body := `{"alias": "test_alias", "url": "invalid_url"}`
	req := httptest.NewRequest(http.MethodPut, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)

	var resp update.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Contains(t, resp.Error, "field URL is not a valid URL")
}

func TestUpdate_NotFound(t *testing.T) {
	updateMock := mocks.NewURLUpdater(t)
	updateMock.On("Update", mock.Anything, "unknown_alias", "https://example.com").
		Return(storage.ErrURLNotFound).
		Once()

	handler := update.New(slogdiscard.NewDiscardLogger(), updateMock)

	body := `{"alias": "unknown_alias", "url": "https://example.com"}`
	req := httptest.NewRequest(http.MethodPut, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusNotFound, rr.Code)

	var resp update.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Equal(t, "url not found", resp.Error)
}

func TestUpdate_InternalError(t *testing.T) {
	updateMock := mocks.NewURLUpdater(t)
	updateMock.On("Update", mock.Anything, "test_alias", "https://example.com").
		Return(errors.New("db error")).
		Once()

	handler := update.New(slogdiscard.NewDiscardLogger(), updateMock)

	body := `{"alias": "test_alias", "url": "https://example.com"}`
	req := httptest.NewRequest(http.MethodPut, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp update.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Equal(t, "failed to update url", resp.Error)
}
