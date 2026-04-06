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

func TestCafeWhetNotOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		messege string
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
		assert.Equal(t, v.messege, strings.TrimSpace(response.Body.String()))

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
		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {

	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(len(cafeList[city]), 100)},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		reqString := fmt.Sprintf("/cafe?count=%d&city=%s", v.count, city)
		req := httptest.NewRequest("GET", reqString, nil)
		handler.ServeHTTP(response, req)
		var cafes []string = make([]string, 0)
		if response.Body.String() != "" {
			cafes = strings.Split(strings.TrimSpace(response.Body.String()), ",")
		}
		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.want, len(cafes))

	}

}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		search    string
		wantCount int
	}{
		{"search=фасоль", 0},
		{"search=кофе", 2},
		{"search=вилка", 1},
	}
	city := "moscow"

	for _, v := range requests {
		response := httptest.NewRecorder()
		reqString := fmt.Sprintf("/cafe?city=%s&%s", city, v.search)
		req := httptest.NewRequest("GET", reqString, nil)
		handler.ServeHTTP(response, req)

		var cafes []string = make([]string, 0)
		if response.Body.String() != "" {
			cafes = strings.Split(strings.TrimSpace(response.Body.String()), ",")
		}

		searchedCafe := strings.Trim(v.search, "search=")
		for _, cafe := range cafes {
			assert.Contains(t, strings.ToLower(cafe), strings.ToLower(searchedCafe))
		}

		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, v.wantCount, len(cafes))
	}
}
