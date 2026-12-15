package save_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"module_3/internal/http-server/handlers/url/save"
	"module_3/internal/http-server/handlers/url/save/mocks"
	"module_3/internal/lib/logger/handlers/slogdiscard"
	urlservice "module_3/internal/service/url"
	"module_3/internal/storage"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSave_Success(t *testing.T) {
	urlSaverMock := mocks.NewURLSaver(t)
	urlSaverMock.On("Save", mock.Anything, "https://google.com", "test_alias").
		Return(int64(1), "test_alias", nil).
		Once()

	handler := save.New(slogdiscard.NewDiscardLogger(), urlSaverMock)

	body := `{"url": "https://google.com", "alias": "test_alias"}`
	req := httptest.NewRequest(http.MethodPost, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusCreated, rr.Code)

	var resp save.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "OK", resp.Status)
	require.Equal(t, "test_alias", resp.Alias)
	require.Empty(t, resp.Error)
}

func TestSave_BadRequest(t *testing.T) {
	urlSaverMock := mocks.NewURLSaver(t)
	handler := save.New(slogdiscard.NewDiscardLogger(), urlSaverMock)

	// Реально битый JSON (синтаксическая ошибка)
	brokenJSON := `{"url": "https://google.com", "alias": `
	req := httptest.NewRequest(http.MethodPost, "/url", bytes.NewBufferString(brokenJSON))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)

	var resp save.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.NotEmpty(t, resp.Error)
}

func TestSave_ValidationError(t *testing.T) {
	urlSaverMock := mocks.NewURLSaver(t)

	// Получаем реальную validator.ValidationErrors для имитации ответа сервиса
	v := validator.New()
	err := v.Struct(struct {
		URL string `validate:"required,url"`
	}{URL: "not-a-url"})
	valErrs := err.(validator.ValidationErrors)

	urlSaverMock.On("Save", mock.Anything, "not-a-url", "test_alias").
		Return(int64(0), "", &urlservice.ValidationError{Errs: valErrs}).
		Once()

	handler := save.New(slogdiscard.NewDiscardLogger(), urlSaverMock)

	body := `{"url": "not-a-url", "alias": "test_alias"}`
	req := httptest.NewRequest(http.MethodPost, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)

	var resp save.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Contains(t, resp.Error, "field URL is not a valid URL")
}

func TestSave_Conflict(t *testing.T) {
	urlSaverMock := mocks.NewURLSaver(t)
	urlSaverMock.On("Save", mock.Anything, "https://google.com", "taken_alias").
		Return(int64(0), "", storage.ErrURLExists).
		Once()

	handler := save.New(slogdiscard.NewDiscardLogger(), urlSaverMock)

	body := `{"url": "https://google.com", "alias": "taken_alias"}`
	req := httptest.NewRequest(http.MethodPost, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusConflict, rr.Code)

	var resp save.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Equal(t, "url already exists", resp.Error)
}

func TestSave_InternalError(t *testing.T) {
	urlSaverMock := mocks.NewURLSaver(t)
	urlSaverMock.On("Save", mock.Anything, "https://google.com", "test_alias").
		Return(int64(0), "", errors.New("db connection lost")).
		Once()

	handler := save.New(slogdiscard.NewDiscardLogger(), urlSaverMock)

	body := `{"url": "https://google.com", "alias": "test_alias"}`
	req := httptest.NewRequest(http.MethodPost, "/url", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusInternalServerError, rr.Code)

	var resp save.Response
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Equal(t, "Error", resp.Status)
	require.Equal(t, "failed to add url", resp.Error)
}
