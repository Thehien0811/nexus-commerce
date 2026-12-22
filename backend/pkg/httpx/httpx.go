package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// ErrorBody is the standard error response envelope returned by HTTP APIs.
type ErrorBody struct {
	Success bool         `json:"success"`
	Error   APIError     `json:"error"`
	Meta    ResponseMeta `json:"meta"`
}

type APIError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type ResponseMeta struct {
	RequestID  string          `json:"requestId"`
	Pagination *PaginationMeta `json:"pagination,omitempty"`
}

type PaginationMeta struct {
	Page       int64 `json:"page"`
	PageSize   int64 `json:"pageSize"`
	TotalItems int64 `json:"totalItems"`
	TotalPages int64 `json:"totalPages"`
}

type SuccessBody struct {
	Success bool         `json:"success"`
	Data    any          `json:"data"`
	Meta    ResponseMeta `json:"meta"`
}

// Abort writes a JSON error response and stops the handler chain.
func Abort(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorBody{
		Success: false,
		Error:   APIError{Code: code, Message: message},
		Meta:    ResponseMeta{RequestID: c.GetString("request_id")},
	})
}

type responseCapture struct {
	gin.ResponseWriter
	status int
	body   bytes.Buffer
}

func (w *responseCapture) WriteHeader(status int) {
	if !w.Written() {
		w.status = status
	}
}

func (w *responseCapture) WriteHeaderNow() {
	if !w.Written() {
		w.status = http.StatusOK
	}
}

func (w *responseCapture) Write(data []byte) (int, error) {
	if !w.Written() {
		w.WriteHeaderNow()
	}
	return w.body.Write(data)
}

func (w *responseCapture) WriteString(data string) (int, error) {
	return w.Write([]byte(data))
}

func (w *responseCapture) Status() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func (w *responseCapture) Size() int { return w.body.Len() }

func (w *responseCapture) Written() bool { return w.status != 0 }

// APIEnvelope standardizes JSON success and error responses while keeping
// handlers focused on their domain payloads. Paginated legacy list payloads
// become data arrays with pagination metadata.
func APIEnvelope() gin.HandlerFunc {
	return func(c *gin.Context) {
		original := c.Writer
		capture := &responseCapture{ResponseWriter: original}
		c.Writer = capture
		c.Next()
		c.Writer = original

		status := capture.Status()
		body := capture.body.Bytes()
		if status == http.StatusNoContent || status == http.StatusNotModified || len(body) == 0 {
			original.WriteHeader(status)
			return
		}
		contentType := original.Header().Get("Content-Type")
		if contentType != "" && !strings.Contains(strings.ToLower(contentType), "application/json") {
			original.WriteHeader(status)
			_, _ = original.Write(body)
			return
		}

		var payload any
		if err := json.Unmarshal(body, &payload); err != nil {
			original.WriteHeader(status)
			_, _ = original.Write(body)
			return
		}
		if isEnvelope(payload) {
			original.WriteHeader(status)
			_, _ = original.Write(body)
			return
		}

		meta := ResponseMeta{RequestID: c.GetString("request_id")}
		var response any
		if status < http.StatusOK || status >= http.StatusMultipleChoices {
			response = standardError(payload, status, meta)
		} else {
			data := payload
			if object, ok := payload.(map[string]any); ok {
				if items, ok := object["items"].([]any); ok {
					data = items
					if page, pageOK := number(object["page"]); pageOK {
						if pageSize, sizeOK := number(object["pageSize"]); sizeOK {
							if total, totalOK := number(object["total"]); totalOK {
								totalPages := int64(0)
								if pageSize > 0 {
									totalPages = (total + pageSize - 1) / pageSize
								}
								meta.Pagination = &PaginationMeta{
									Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages,
								}
							}
						}
					}
				}
			}
			response = SuccessBody{Success: true, Data: data, Meta: meta}
		}

		encoded, err := json.Marshal(response)
		if err != nil {
			original.WriteHeader(status)
			_, _ = original.Write(body)
			return
		}
		original.Header().Set("Content-Type", "application/json; charset=utf-8")
		original.Header().Del("Content-Length")
		original.WriteHeader(status)
		_, _ = original.Write(encoded)
	}
}

func isEnvelope(value any) bool {
	object, ok := value.(map[string]any)
	if !ok {
		return false
	}
	_, hasSuccess := object["success"]
	_, hasMeta := object["meta"]
	_, hasData := object["data"]
	_, hasError := object["error"]
	return hasSuccess && hasMeta && (hasData || hasError)
}

func standardError(payload any, status int, meta ResponseMeta) ErrorBody {
	if object, ok := payload.(map[string]any); ok {
		if code, ok := object["error"].(string); ok {
			message, _ := object["message"].(string)
			details := map[string]any(nil)
			if fields, ok := object["fields"].(map[string]any); ok {
				details = fields
			}
			return ErrorBody{Success: false, Error: APIError{Code: code, Message: message, Details: details}, Meta: meta}
		}
	}
	return ErrorBody{Success: false, Error: APIError{Code: "http_" + strconv.Itoa(status), Message: http.StatusText(status)}, Meta: meta}
}

func number(value any) (int64, bool) {
	switch n := value.(type) {
	case float64:
		return int64(n), true
	case json.Number:
		parsed, err := n.Int64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

// NewServer builds the standard Gin engine used by every service for
// health probes, Prometheus metrics and request logging.
// ReadinessCheck reports whether a service can accept traffic.
type ReadinessCheck func(context.Context) error

func NewServer(service string, log *slog.Logger, checks ...ReadinessCheck) *gin.Engine {
	if log == nil {
		log = slog.Default()
	}
	if slog.Default() == nil && log != nil {
		slog.SetDefault(log)
	}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), RequestID(), AccessLog(log))
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": service})
	})
	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		for _, check := range checks {
			if err := check(ctx); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "service": service})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready", "service": service})
	})
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	return r
}

// Serve runs an HTTP handler until the process context is canceled, then
// allows in-flight requests up to ten seconds to finish.
func Serve(ctx context.Context, log *slog.Logger, name, addr string, handler http.Handler) error {
	if log == nil {
		log = slog.Default()
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(listener) }()
	if log != nil {
		log.Info("http_listening", "service", name, "addr", addr)
	}

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			_ = srv.Close()
			return err
		}
		err := <-serveErr
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// RequestID propagates or generates an X-Request-Id header.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-Id")
		if id == "" {
			id = uuid.NewString()
		}
		c.Header("X-Request-Id", id)
		c.Set("request_id", id)
		c.Next()
	}
}

// AccessLog emits one structured log line per request.
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if log == nil {
			return
		}
		log.Info("http_request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", c.GetString("request_id"),
		)
	}
}

// CORS allows the storefront to talk to the gateway from a dev origin.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(allowedOrigins))
	wildcard := false
	for _, o := range allowedOrigins {
		if o == "*" {
			wildcard = true
		}
		allowed[o] = true
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && (wildcard || allowed[origin]) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Cart-Id, X-Request-Id")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
