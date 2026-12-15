
package handlers

import (
	"html/template"
	"net/http"

	"petcare/services"
)

func DetailChien(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		http.Redirect(w, r, "/chiens", http.StatusSeeOther)
		return
	}

	chiens, err := services.RecupererChiens()
	if err != nil {
		http.Error(w, "Impossible de récupérer les chiens.", http.StatusInternalServerError)
		return
	}

	var chienTrouve interface{}

	for _, chien := range chiens {
		if chien.ID == id {
			chienTrouve = chien
			break
		}
	}

	if chienTrouve == nil {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/detail.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page.", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, chienTrouve)
	if err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
	}
}
