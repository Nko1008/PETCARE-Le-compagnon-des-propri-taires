package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"petcare/services"
)

type DonneesAnimal struct {
	Nom           string
	Espece        string
	Race          string
	DateNaissance string
	Erreur        string
}

func AjouterAnimal(w http.ResponseWriter, r *http.Request) {
	utilisateurID, connecte := UtilisateurConnecte(r)

	if !connecte {
		http.Redirect(w, r, "/mon-animal", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		AfficherFormulaireAnimal(w, DonneesAnimal{})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée.", http.StatusMethodNotAllowed)
		return
	}

	nom := strings.TrimSpace(r.FormValue("nom"))
	espece := strings.TrimSpace(r.FormValue("espece"))
	race := strings.TrimSpace(r.FormValue("race"))
	dateNaissance := strings.TrimSpace(r.FormValue("date_naissance"))

	if nom == "" || (espece != "Chien" && espece != "Chat") {
		AfficherFormulaireAnimal(w, DonneesAnimal{
			Nom:           nom,
			Espece:        espece,
			Race:          race,
			DateNaissance: dateNaissance,
			Erreur:        "Veuillez renseigner un nom et choisir une espèce valide.",
		})
		return
	}

	_, err := services.DB.Exec(`
		INSERT INTO animaux (utilisateur_id, nom, espece, race, date_naissance)
		VALUES (?, ?, ?, ?, ?)
	`, utilisateurID, nom, espece, race, dateNaissance)

	if err != nil {
		http.Error(w, "Impossible d'enregistrer cet animal.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/mon-animal", http.StatusSeeOther)
}

func AfficherFormulaireAnimal(w http.ResponseWriter, donnees DonneesAnimal) {
	tmpl, err := template.ParseFiles("templates/ajouter_animal.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement du formulaire : "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, donnees)
	if err != nil {
		http.Error(w, "Erreur lors de l'affichage du formulaire.", http.StatusInternalServerError)
		return
	}
}
