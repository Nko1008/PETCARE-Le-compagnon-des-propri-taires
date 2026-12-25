package handlers

import (
	"html/template"
	"net/http"
	"strconv"

	"petcare/services"
)

type DonneesDetailAnimal struct {
	Animal AnimalPersonnel
}

func DetailAnimal(w http.ResponseWriter, r *http.Request) {
	utilisateurID, connecte := UtilisateurConnecte(r)

	if !connecte {
		http.Redirect(w, r, "/mon-animal", http.StatusSeeOther)
		return
	}

	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Animal introuvable.", http.StatusNotFound)
		return
	}

	var animal AnimalPersonnel

	err = services.DB.QueryRow(`
		SELECT
    id,
    nom,
    espece,
    COALESCE(race, ''),
    COALESCE(date_naissance, ''),
    COALESCE(photo, '')
FROM animaux
WHERE id = ? AND utilisateur_id = ?
	`, id, utilisateurID).Scan(
		&animal.ID,
		&animal.Nom,
		&animal.Espece,
		&animal.Race,
		&animal.DateNaissance,
		&animal.Photo,
	)

	if err != nil {
		http.Error(w, "Animal introuvable.", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/detail_animal.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la fiche.", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, DonneesDetailAnimal{
		Animal: animal,
	})

	if err != nil {
		http.Error(w, "Erreur lors de l'affichage de la fiche.", http.StatusInternalServerError)
		return
	}
}