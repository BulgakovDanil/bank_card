package api

import (
	"context"
	"log"
	"net/http"
	"text/template"

	"github.com/BulgakovDanil/bank_card/internal/db"
	"github.com/BulgakovDanil/bank_card/internal/models"
)

func Cards(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := RequestTimeout(r)
	defer cancel()

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	token := cookie.Value

	id, err := db.SearchUserID(ctx, token, database)
	if err != nil {
		log.Printf("error search id: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getCards(w, r, ctx, id)
	}
}

func getCards(w http.ResponseWriter, r *http.Request, ctx context.Context, id string) {

	user, err := db.SearchUser(ctx, id, database)
	if err != nil {
		log.Print(err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	cards, err := db.SearchCards(ctx, id, database)
	if err != nil {
		log.Print(err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	show := r.URL.Query().Get("show") == "1"

	data := struct {
		User  models.User
		Cards []models.UserCards
		Show  bool
	}{
		User:  user,
		Cards: cards,
		Show:  show,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tmpl, err := template.ParseFiles("../../web/cards.html")
	if err != nil {
		log.Printf("error loading form: %v", err)
		http.Error(w, "error loading form", http.StatusNotFound)
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Print(err)
	}

}
