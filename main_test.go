package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// setupRouter initializes a minimal Gin engine for testing purposes
func setupRouter() *gin.Engine {
	// Set Gin to TestMode to disable unnecessary logging during tests
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	// Define the /status route specifically for testing its behavior
	r.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, lastStats)
	})

	return r
}

// TestStatusEndpoint verifies that the /status API returns correct metrics
func TestStatusEndpoint(t *testing.T) {
	router := setupRouter()

	// 1. Prepare mock data in the global lastStats map
	lastStats["cpu"] = 15.5
	lastStats["ram"] = 40.2

	// 2. Create a new HTTP recorder and a mock GET request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/status", nil)

	// 3. Perform the request using the router
	router.ServeHTTP(w, req)

	// 4. Assertions: check status code and response body
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]float64
	err := json.Unmarshal(w.Body.Bytes(), &response)

	// Verify that JSON parsing was successful and values match mock data
	assert.NoError(t, err)
	assert.Equal(t, 15.5, response["cpu"])
	assert.Equal(t, 40.2, response["ram"])
}

// TestIndexRoute checks if the main page loads correctly with a 200 OK status.
// Note: This test requires the "templates" directory to be present in the relative path.
func TestIndexRoute(t *testing.T) {
	r := gin.Default()

	// Load templates to simulate real application behavior
	r.LoadHTMLGlob("templates/*.html")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// Create a recorder and perform a mock request to the root path
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	r.ServeHTTP(w, req)

	// Assert that the page was rendered successfully
	assert.Equal(t, http.StatusOK, w.Code)
}
