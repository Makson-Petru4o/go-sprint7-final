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
	city := "moscow"

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(len(cafeList[city]), 100)},
	}

	for _, test := range requests {
		t.Run(fmt.Sprintf("count=%d", test.count), func(t *testing.T) {
			url := fmt.Sprintf(
				"/cafe?city=%s&count=%d",
				city,
				test.count,
			)

			request := httptest.NewRequest(http.MethodGet, url, nil)
			response := httptest.NewRecorder()

			mainHandle(response, request)

			require.Equal(
				t,
				http.StatusOK,
				response.Code,
				"запрос должен быть успешно обработан",
			)

			answer := response.Body.String()

			var cafes []string
			if answer != "" {
				cafes = strings.Split(answer, ",")
			}

			assert.Equal(
				t,
				test.want,
				len(cafes),
				"неверное количество кафе для count=%d",
				test.count,
			)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "нога", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, test := range requests {
		t.Run(test.search, func(t *testing.T) {
			url := fmt.Sprintf(
				"/cafe?city=moscow&search=%s",
				test.search,
			)

			request := httptest.NewRequest(http.MethodGet, url, nil)
			response := httptest.NewRecorder()

			mainHandle(response, request)

			require.Equal(
				t,
				http.StatusOK,
				response.Code,
				"запрос должен быть успешно обработан",
			)

			answer := response.Body.String()

			var cafes []string
			if answer != "" {
				cafes = strings.Split(answer, ",")
			}

			assert.Equal(
				t,
				test.wantCount,
				len(cafes),
				"неверное количество кафе для search=%q",
				test.search,
			)

			searchLower := strings.ToLower(test.search)

			for _, cafe := range cafes {
				assert.True(
					t,
					strings.Contains(strings.ToLower(cafe), searchLower),
					"название кафе %q не содержит строку %q",
					cafe,
					test.search,
				)
			}
		})
	}
}
