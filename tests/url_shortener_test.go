package tests

import (
	"bytes"
	"encoding/json"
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

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

const (
	defaultHost = "localhost:8082"
)

var loadEnvOnce sync.Once

func loadEnv() {
	loadEnvOnce.Do(func() {
		_ = godotenv.Load("../.env")
	})
}

func getHost() string {
	loadEnv()

	if h := os.Getenv("TEST_HOST"); h != "" {
		return h
	}

	return defaultHost
}

func getAuth() (string, string) {
	loadEnv()

	authUser := os.Getenv("AUTH_USER")
	authPassword := os.Getenv("AUTH_PASSWORD")

	if authUser == "" || authPassword == "" {
		panic("AUTH_USER and AUTH_PASSWORD must be set in environment or .env file")
	}

	return authUser, authPassword
}

func baseURL(p string) string {
	u := url.URL{
		Scheme: "http",
		Host:   getHost(),
		Path:   p,
	}
	return u.String()
}

func doRequest(t *testing.T, method, urlPath string, body []byte, user, pass string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(method, baseURL(urlPath), bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func TestURLShortener_SaveSuccess(t *testing.T) {
	user, pass := getAuth()
	alias := random.NewRandomString(10)

	payload, err := json.Marshal(save.Request{
		URL:   "https://example.com" + alias,
		Alias: alias,
	})
	require.NoError(t, err)

	resp := doRequest(t, http.MethodPost, "/url", payload, user, pass)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var saveResp save.Response
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&saveResp))
	require.Equal(t, alias, saveResp.Alias)

	// Чистим за собой
	delResp := doRequest(t, http.MethodDelete, "/"+path.Join("url", alias), nil, user, pass)
	defer delResp.Body.Close()
	require.Equal(t, http.StatusOK, delResp.StatusCode)
}

func TestURLShortener_Unauthorized(t *testing.T) {
	payload, err := json.Marshal(save.Request{
		URL:   "https://example.com",
		Alias: random.NewRandomString(8),
	})
	require.NoError(t, err)

	// Без кредов -> 401
	resp := doRequest(t, http.MethodPost, "/url", payload, "", "")
	defer resp.Body.Close()
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// С неверными кредами -> 401
	delResp := doRequest(t, http.MethodDelete, "/url/some_alias", nil, "wrong_user", "wrong_pass")
	defer delResp.Body.Close()
	require.Equal(t, http.StatusUnauthorized, delResp.StatusCode)
}

func TestURLShortener_BadRequest(t *testing.T) {
	user, pass := getAuth()

	// Реально битый JSON -> 400
	brokenJSON := []byte(`{"url": "https://google.com", "alias": `)
	resp := doRequest(t, http.MethodPost, "/url", brokenJSON, user, pass)
	defer resp.Body.Close()
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestURLShortener_ValidationError(t *testing.T) {
	user, pass := getAuth()

	payload, err := json.Marshal(save.Request{
		URL:   "invalid_url",
		Alias: random.NewRandomString(8),
	})
	require.NoError(t, err)

	// Невалидный URL -> 400
	resp := doRequest(t, http.MethodPost, "/url", payload, user, pass)
	defer resp.Body.Close()
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestURLShortener_Conflict(t *testing.T) {
	user, pass := getAuth()
	alias := random.NewRandomString(10)

	payload, err := json.Marshal(save.Request{
		URL:   "https://example.com" + alias,
		Alias: alias,
	})
	require.NoError(t, err)

	resp1 := doRequest(t, http.MethodPost, "/url", payload, user, pass)
	defer resp1.Body.Close()
	require.Equal(t, http.StatusCreated, resp1.StatusCode)

	// Повторная попытка с тем же alias -> 409 Conflict
	resp2 := doRequest(t, http.MethodPost, "/url", payload, user, pass)
	defer resp2.Body.Close()
	require.Equal(t, http.StatusConflict, resp2.StatusCode)

	// Чистим за собой
	delResp := doRequest(t, http.MethodDelete, "/"+path.Join("url", alias), nil, user, pass)
	defer delResp.Body.Close()
	require.Equal(t, http.StatusOK, delResp.StatusCode)
}

func TestURLShortener_FullCRUDCycle(t *testing.T) {
	user, pass := getAuth()

	alias := random.NewRandomString(10)
	initialURL := "https://example.com" + alias
	updatedURL := "https://google.com" + alias

	// 1. Save -> 201 Created
	savePayload, err := json.Marshal(save.Request{
		URL:   initialURL,
		Alias: alias,
	})
	require.NoError(t, err)

	saveRespHTTP := doRequest(t, http.MethodPost, "/url", savePayload, user, pass)
	defer saveRespHTTP.Body.Close()
	require.Equal(t, http.StatusCreated, saveRespHTTP.StatusCode)

	var saveResp save.Response
	require.NoError(t, json.NewDecoder(saveRespHTTP.Body).Decode(&saveResp))
	require.Equal(t, alias, saveResp.Alias)

	// 2. Redirect -> 302 Found на initialURL
	redirectedTo, err := api.GetRedirect(baseURL("/" + alias))
	require.NoError(t, err)
	require.Equal(t, initialURL, redirectedTo)

	// 3. Update -> 200 OK
	updatePayload, err := json.Marshal(update.Request{
		Alias:  alias,
		NewURL: updatedURL,
	})
	require.NoError(t, err)

	updateRespHTTP := doRequest(t, http.MethodPut, "/url", updatePayload, user, pass)
	defer updateRespHTTP.Body.Close()
	require.Equal(t, http.StatusOK, updateRespHTTP.StatusCode)

	var updateResp update.Response
	require.NoError(t, json.NewDecoder(updateRespHTTP.Body).Decode(&updateResp))
	require.Equal(t, int64(1), updateResp.CountUpdated)

	// 4. Redirect после обновления -> 302 Found на updatedURL
	redirectedToAfterUpdate, err := api.GetRedirect(baseURL("/" + alias))
	require.NoError(t, err)
	require.Equal(t, updatedURL, redirectedToAfterUpdate)

	// 5. Delete -> 200 OK
	delRespHTTP := doRequest(t, http.MethodDelete, "/"+path.Join("url", alias), nil, user, pass)
	defer delRespHTTP.Body.Close()
	require.Equal(t, http.StatusOK, delRespHTTP.StatusCode)

	// 6. Повторный Redirect или Delete -> 404 Not Found
	getNotFoundResp, err := http.Get(baseURL("/" + alias))
	require.NoError(t, err)
	defer getNotFoundResp.Body.Close()
	require.Equal(t, http.StatusNotFound, getNotFoundResp.StatusCode)

	delNotFoundResp := doRequest(t, http.MethodDelete, "/"+path.Join("url", alias), nil, user, pass)
	defer delNotFoundResp.Body.Close()
	require.Equal(t, http.StatusNotFound, delNotFoundResp.StatusCode)
}
