package hooks

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Dashboard(r *web.Request) *web.Response {
	return inertia.Render("HookLab", inertia.Props{}).WithHeader("Cache-Control", "no-store").WithHeader("X-Frame-Options", "DENY")
}

func Admin(next func(*web.Request) *web.Response) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		if !localAdmin(r.Request) {
			return problem(http.StatusForbidden, "Local dashboard access only")
		}
		return next(r).WithHeader("Cache-Control", "no-store")
	}
}

func Index(r *web.Request) *web.Response {
	rows, err := model.Query[models.HookEndpoint]().Latest("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []models.HookEndpoint{}
	}
	return web.JSON(rows)
}

func Store(r *web.Request) *web.Response {
	raw, err := readPayload(r.Body)
	if err != nil {
		return problem(400, "Invalid endpoint input")
	}
	var input struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &input) != nil {
		return problem(422, "Provide a JSON name")
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsRune(name, 0) {
		return problem(422, "Name must contain 1–80 characters")
	}
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return web.Fail(err)
	}
	endpoint := models.HookEndpoint{Name: name, Token: hex.EncodeToString(token[:])}
	if err := model.Create(r, &endpoint); err != nil {
		return web.Fail(err)
	}
	return web.Created(endpoint)
}

var errInvalidID = errors.New("invalid endpoint ID")

func endpointByID(r *web.Request) (models.HookEndpoint, error) {
	id, err := strconv.ParseInt(r.PathValue("endpoint"), 10, 64)
	if err != nil || id <= 0 {
		return models.HookEndpoint{}, errInvalidID
	}
	return model.Query[models.HookEndpoint]().WhereEq("id", id).First(r)
}

func Destroy(r *web.Request) *web.Response {
	endpoint, err := endpointByID(r)
	if err != nil {
		return lookupFailure(err)
	}
	if err := model.Delete(r, &endpoint); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

type requestSummary struct {
	ID        int64  `json:"id"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	BodySize  int    `json:"body_size"`
	CreatedAt string `json:"created_at"`
}

func History(r *web.Request) *web.Response {
	endpoint, err := endpointByID(r)
	if err != nil {
		return lookupFailure(err)
	}
	rows, err := model.Query[models.HookRequest]().WhereEq("hook_endpoint_id", endpoint.ID).Latest("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	out := make([]requestSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, requestSummary{row.ID, row.Method, row.Path, row.BodySize, row.CreatedAt.Format("2006-01-02T15:04:05Z07:00")})
	}
	return web.JSON(out)
}

func Show(r *web.Request) *web.Response {
	endpoint, err := endpointByID(r)
	if err != nil {
		return lookupFailure(err)
	}
	id, err := strconv.ParseInt(r.PathValue("request"), 10, 64)
	if err != nil || id <= 0 {
		return problem(404, "Request not found")
	}
	row, err := model.Query[models.HookRequest]().WhereEq("hook_endpoint_id", endpoint.ID).WhereEq("id", id).First(r)
	if err != nil {
		return lookupFailure(err)
	}
	return web.JSON(row)
}

func Capture(r *web.Request) *web.Response {
	token := r.PathValue("token")
	if len(token) != 32 {
		return problem(404, "Endpoint not found")
	}
	if _, err := hex.DecodeString(token); err != nil {
		return problem(404, "Endpoint not found")
	}
	endpoint, err := model.Query[models.HookEndpoint]().WhereEq("token", token).First(r)
	if err != nil {
		return lookupFailure(err)
	}
	raw, err := readPayload(r.Body)
	if errors.Is(err, errTooLarge) {
		return problem(413, "Payload exceeds 64 KiB")
	}
	if err != nil {
		return problem(400, "Could not read request body")
	}
	body, encoding := encodeBody(raw)
	headers, query := redact(r.Header), redact(r.URL.Query())
	if len(headers) > maxBody || len(query) > maxBody {
		return problem(413, "Request metadata exceeds 64 KiB")
	}
	row := models.HookRequest{HookEndpointID: endpoint.ID, Method: r.Method, Path: r.URL.Path, Headers: headers, QueryData: query, Body: body, BodyEncoding: encoding, BodySize: len(raw)}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"received": true, "request_id": row.ID}).WithHeader("Cache-Control", "no-store")
}

func problem(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status).WithHeader("Cache-Control", "no-store")
}

func lookupFailure(err error) *web.Response {
	var missing *db.NotFoundError
	if errors.Is(err, errInvalidID) || errors.As(err, &missing) {
		return problem(404, "Not found")
	}
	return web.Fail(err)
}
