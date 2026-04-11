package main

import (
	"fmt"
	"io"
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

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	server := httptest.NewServer(handler)
	defer server.Close()

	totalMoscowCafes := len(cafeList["moscow"])

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(totalMoscowCafes, 100)},
	}

	for _, req := range requests {
		t.Run(strconv.Itoa(req.count), func(t *testing.T) {
			url := fmt.Sprintf("%s/cafe?count=%d&city=moscow", server.URL, req.count)
			resp, err := http.Get(url)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			r, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			trimmed := strings.TrimSpace(string(r))
			var cafes []string
			if trimmed == "" {
				cafes = []string{}
			} else {
				cafes = strings.Split(trimmed, ",")
			}

			assert.Len(t, cafes, req.want)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	server := httptest.NewServer(handler)
	defer server.Close()

	requests := []struct {
		search string
		want   int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, req := range requests {
		t.Run(req.search, func(t *testing.T) {
			url := fmt.Sprintf("%s/cafe?city=moscow&search=%s", server.URL, req.search)

			resp, err := http.Get(url)
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)

			re, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			trimmed := strings.TrimSpace(string(re))
			var cafes []string
			if trimmed == "" {
				cafes = []string{}
			} else {
				cafes = strings.Split(trimmed, ",")
			}

			searchLower := strings.ToLower(req.search)
			for _, cafe := range cafes {
				cafeLower := strings.ToLower(cafe)
				assert.True(t, strings.Contains(cafeLower, searchLower))
			}
		})
	}
}
