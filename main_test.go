package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

	tests := []struct {
		city  string // город для тестирования
		count int    // передаваемое значение count
		want  int    // ожидаемое количество кафе в ответе
	}{
		// Тесты для Москвы
		{city: "moscow", count: 0, want: 0},
		{city: "moscow", count: 1, want: 1},
		{city: "moscow", count: 2, want: 2},
		{city: "moscow", count: 100, want: len(cafeList["moscow"])}, // 5 кафе

		// Тесты для Тулы
		{city: "tula", count: 0, want: 0},
		{city: "tula", count: 1, want: 1},
		{city: "tula", count: 2, want: 2},
		{city: "tula", count: 100, want: len(cafeList["tula"])}, // 3 кафе
	}

	for _, tt := range tests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%s&count=%d", tt.city, tt.count), nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		var cafeCount int
		if body == "" {
			cafeCount = 0
		} else {
			cafeSlice := strings.Split(body, ",")
			cafeCount = len(cafeSlice)
		}

		assert.Equal(t, tt.want, cafeCount,
			"Для city='%s', count=%d ожидалось %d кафе, но получено %d",
			tt.city, tt.count, tt.want, cafeCount)
	}
}

// TestCafeSearch проверка работы параметра search.
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	// Тесты для параметра search (только для Москвы).
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		t.Run(
			fmt.Sprintf("search=%s", v.search),
			func(t *testing.T) {
				url := "/cafe?city=moscow&search=" + v.search

				response := httptest.NewRecorder()
				req := httptest.NewRequest("GET", url, nil)
				handler.ServeHTTP(response, req)

				require.Equal(t, http.StatusOK, response.Code)

				body := strings.TrimSpace(response.Body.String())
				var cafes []string
				if body != "" {
					cafes = strings.Split(body, ",")
				}

				assert.Equal(t, v.wantCount, len(cafes))

				for _, cafe := range cafes {
					assert.True(
						t,
						strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)),
						fmt.Sprintf("кафе %s не содержит подстроку %s", cafe, v.search),
					)
				}
			},
		)
	}
}
