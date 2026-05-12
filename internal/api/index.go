package api

import (
	"log"
	"net/http"
	"text/template"
)

// Index - функиця обрабатывает запросы к корневой странице
func Index(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		//Отдаем HTML с формой корневой страници
		get(w, "../../web/index.html")

	default:
		//Возвращаем 405 для неподдерживаемых методов
		http.Error(w, "method not alowed", http.StatusMethodNotAllowed)
		return
	}
}

// get - вспомогательная функция для отображения HTML‑шаблона
func get(w http.ResponseWriter, path string) {

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tmpl, err := template.ParseFiles(path)
	if err != nil {
		log.Printf("error loading form: %v", err)
		http.Error(w, "error loading form", http.StatusNotFound)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Print(err)
	}
}
