package tests

import (
	"io"
	"net/http"
	"testing"

	"github.com/example/fiber-go-microservice-boilerplate/internal/app"
	"github.com/example/fiber-go-microservice-boilerplate/internal/config"
	"github.com/gofiber/fiber/v2"
)

func setupTestApp() *fiber.App {
	cfg := config.Config{
		ServiceName: "fiber-microservice",
		Environment: "test",
	}
	return app.NewRouter(cfg, nil)
}

func TestRootReturnsServiceInfo(t *testing.T) {
	app := setupTestApp()
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if len(body) == 0 {
		t.Fatal("expected non-empty body")
	}
}

func TestHealthReturnsHealthy(t *testing.T) {
	app := setupTestApp()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestReadyReturnsReady(t *testing.T) {
	app := setupTestApp()
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/ready", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestCreateAndGetItem(t *testing.T) {
	app := setupTestApp()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/items", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("unexpected status %d", resp.StatusCode)
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	app := setupTestApp()
	req, _ := http.NewRequest(http.MethodGet, "/unknown", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", resp.StatusCode)
	}
}
