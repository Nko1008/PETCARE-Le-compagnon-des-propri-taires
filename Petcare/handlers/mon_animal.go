package handlers

import (
	"html/template"
	"net/http"

	"petcare/services"
)

type AnimalPersonnel struct {
	ID            int64
	Nom           string
	Espece        string
	Race          string
	DateNaissance string
	Photo         string
}

type DonneesMonAnimal struct {
	Connecte bool
	Email    string
	Animaux  []AnimalPersonnel
}

func MonAnimal(w http.ResponseWriter, r *http.Request) {
	donnees := DonneesMonAnimal{}

	utilisateurID, connecte := UtilisateurConnecte(r)
	donnees.Connecte = connecte

	if connecte {
		err := services.DB.QueryRow(
			"SELECT email FROM utilisateurs WHERE id = ?",
			utilisateurID,
		).Scan(&donnees.Email)

		if err != nil {
			http.Error(w, "Impossible de charger votre compte.", http.StatusInternalServerError)
			return
		}

		lignes, err := services.DB.Query(`
		SELECT
    id,
    nom,
    espece,
    COALESCE(race, ''),
    COALESCE(date_naissance, ''),
    COALESCE(photo, '')
FROM animaux
WHERE utilisateur_id = ?
ORDER BY date_creation DESC
		`, utilisateurID)

		if err != nil {
			http.Error(w, "Impossible de charger vos animaux.", http.StatusInternalServerError)
			return
		}
		defer lignes.Close()

		for lignes.Next() {
			var animal AnimalPersonnel

			err := lignes.Scan(
				&animal.ID,
				&animal.Nom,
				&animal.Espece,
				&animal.Race,
				&animal.DateNaissance,
				&animal.Photo,
			)

			if err != nil {
				http.Error(w, "Erreur lors de la lecture de vos animaux.", http.StatusInternalServerError)
				return
			}

			donnees.Animaux = append(donnees.Animaux, animal)
		}

		if err := lignes.Err(); err != nil {
			http.Error(w, "Erreur lors de la lecture de vos animaux.", http.StatusInternalServerError)
			return
		}
	}

	tmpl, err := template.ParseFiles("templates/mon_animal.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, donnees)
	if err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
		return
	}
}