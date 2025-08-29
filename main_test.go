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

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

// Проверяем работу сервера при разных значениях count
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	// тестовая таблица
	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое значение count
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	// формируем запросы по тестовой таблице requests
	for _, countTest := range requests {
		url := "/cafe?city=moscow&count=" + strconv.Itoa(countTest.count)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req) // отправляем запрос

		require.Equal(t, http.StatusOK, response.Code) // проверяем ответ

		respBody := strings.TrimSpace(response.Body.String()) // удаляем пробелы в ответе

		if respBody == "" { // обработка пустого ответа
			assert.Equal(t, 0, countTest.want)
			continue
		}

		quantCafe := strings.Split(respBody, ",") // разбиваем строку на слайс

		assert.Len(t, quantCafe, countTest.want) // сравниваем длину слайса с ожидаемой
	}
}

// Проверяем результат поиска кафе по search
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	// тестовая таблица
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, searchTest := range requests {
		url := "/cafe?city=moscow&search=" + searchTest.search
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req) // отправляем запрос

		require.Equal(t, http.StatusOK, response.Code) // проверяем ответ

		respBody := strings.TrimSpace(response.Body.String()) // удаляем пробелы в ответе

		if respBody == "" { // обработка пустого ответа
			assert.Equal(t, 0, searchTest.wantCount)
			continue
		}

		quantCafe := strings.Split(respBody, ",") // разбиваем строку на слайс

		assert.Len(t, quantCafe, searchTest.wantCount) // сравниваем длину слайса с ожидаемой

		// проверяем ответы на содержание переданного search
		searchLow := strings.ToLower(searchTest.search)
		for _, cafes := range quantCafe {
			assert.Contains(t, strings.ToLower(cafes), searchLow)
		}
	}
}
