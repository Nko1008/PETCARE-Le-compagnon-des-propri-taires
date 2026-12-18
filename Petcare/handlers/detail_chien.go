
package handlers

import (
	"html/template"
	"net/http"

	"petcare/models"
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

	var chienTrouve *models.Animal

	for i := range chiens {
		if chiens[i].ID == id {
			chienTrouve = &chiens[i]
			break
		}
	}

	if chienTrouve == nil {
		http.NotFound(w, r)
		return
	}

	details, err := services.RecupererDetailsRace(chienTrouve.Name)

	if err == nil {
		chienTrouve.Informations = details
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
