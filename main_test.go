package main

import (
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

	requests := []struct{
		request string
		want int
	}{
		{"/cafe?count=0&city=moscow", 0},
		{"/cafe?count=1&city=moscow", 1},
		{"/cafe?count=2&city=tula", 2},
		{"/cafe?count=100&city=moscow", min(100, len(cafeList["moscow"]))},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil) 

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		respCafeList := strings.Split(response.Body.String(), ",")

		lenRespCafeList := len(respCafeList)
		if lenRespCafeList == 1 && respCafeList[0] == "" {
			lenRespCafeList = 0
		}

		assert.Equal(t, v.want, lenRespCafeList)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct{
		request string
		searchString string
		want int
	}{
		{"/cafe?search=фасоль&city=moscow", "фасоль", 0},
		{"/cafe?search=кофе&city=moscow", "кофе", 2},
		{"/cafe?search=вилка&city=moscow", "вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		respCafeList := strings.Split(response.Body.String(), ",")
		if (len(respCafeList) == 1 && respCafeList[0] == "") {
			if v.want == 0 {
				continue
			}
		}
		assert.Equal(t, v.want, len(respCafeList))
		for _, cafe := range respCafeList {
			assert.True(t, strings.Contains(strings.ToLower(cafe), v.searchString))
		}
	}
}