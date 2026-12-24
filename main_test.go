package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: min(len(cafeList["moscow"]), 0)},
		{count: 1, want: min(len(cafeList["moscow"]), 1)},
		{count: 2, want: min(len(cafeList["moscow"]), 2)},
		{count: 100, want: min(len(cafeList["moscow"]), 100)},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		count := strconv.Itoa(v.count)
		target := "/cafe?count=" + count + "&city=moscow"
		req := httptest.NewRequest("GET", target, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		var cafes []string
		if body != "" {
			cafes = strings.Split(body, ",")
		}
		assert.Len(t, cafes, v.want)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		target := "/cafe?city=moscow&search=" + v.search
		req := httptest.NewRequest("GET", target, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		var cafes []string
		if body != "" {
			cafes = strings.Split(body, ",")
		}
		assert.Len(t, cafes, v.wantCount)

		search := strings.ToLower(v.search)
		for _, name := range cafes {
			name = strings.ToLower(name)
			assert.True(t, strings.Contains(name, search))
		}
	}
}
