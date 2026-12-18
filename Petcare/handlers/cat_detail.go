
package handlers

import (
	"html/template"
	"net/http"

	"petcare/models"
	"petcare/services"
)

func DetailChat(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {
		http.Redirect(w, r, "/chats", http.StatusSeeOther)
		return
	}

	chats, err := services.RecupererChats()

	if err != nil {
		http.Error(w, "Impossible de récupérer les chats.", http.StatusInternalServerError)
		return
	}

	var chatTrouve *models.Animal

	for i := range chats {
		if chats[i].ID == id {
			chatTrouve = &chats[i]
			break
		}
	}

	if chatTrouve == nil {
		http.NotFound(w, r)
		return
	}

	details, err := services.RecupererDetailsChat(chatTrouve.Name)

	if err == nil {
		chatTrouve.Informations = details
	}

	tmpl, err := template.ParseFiles("templates/detail_chat.html")

	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page.", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, chatTrouve)

	if err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
	}
}
