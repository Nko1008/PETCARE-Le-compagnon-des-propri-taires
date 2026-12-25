package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"petcare/services"
)

type MesurePoids struct {
	Poids       float64
	DateMesure  string
}

type DonneesPoids struct {
	AnimalID int64
	Nom      string
	Mesures  []MesurePoids
	Erreur   string
}

func SuiviPoids(w http.ResponseWriter, r *http.Request) {
	utilisateurID, connecte := UtilisateurConnecte(r)

	if !connecte {
		http.Redirect(w, r, "/mon-animal", http.StatusSeeOther)
		return
	}

	animalID, err := strconv.ParseInt(r.URL.Query().Get("animal_id"), 10, 64)
	if err != nil || animalID <= 0 {
		http.Error(w, "Animal introuvable.", http.StatusNotFound)
		return
	}

	var donnees DonneesPoids
	donnees.AnimalID = animalID

	err = services.DB.QueryRow(`
		SELECT nom FROM animaux
		WHERE id = ? AND utilisateur_id = ?
	`, animalID, utilisateurID).Scan(&donnees.Nom)

	if err != nil {
		http.Error(w, "Animal introuvable.", http.StatusNotFound)
		return
	}

	if r.Method == http.MethodPost {
		poids, err := strconv.ParseFloat(r.FormValue("poids"), 64)
		dateMesure := r.FormValue("date_mesure")

		dateValide := false
		if dateMesure != "" {
			_, errDate := time.Parse("2006-01-02", dateMesure)
			dateValide = errDate == nil
		}

		if err != nil || poids <= 0 || poids > 1000 || !dateValide {
			donnees.Erreur = "Veuillez saisir un poids valide et une date correcte."
		} else {
			_, err = services.DB.Exec(`
				INSERT INTO poids (animal_id, poids, date_mesure)
				VALUES (?, ?, ?)
			`, animalID, poids, dateMesure)

			if err != nil {
				http.Error(w, "Impossible d'enregistrer cette mesure.", http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, r.URL.RequestURI(), http.StatusSeeOther)
			return
		}
	} else if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée.", http.StatusMethodNotAllowed)
		return
	}

	lignes, err := services.DB.Query(`
		SELECT poids, date_mesure
		FROM poids
		WHERE animal_id = ?
		ORDER BY date_mesure DESC, id DESC
	`, animalID)

	if err != nil {
		http.Error(w, "Impossible de charger les mesures.", http.StatusInternalServerError)
		return
	}
	defer lignes.Close()

	for lignes.Next() {
		var mesure MesurePoids
		if err := lignes.Scan(&mesure.Poids, &mesure.DateMesure); err != nil {
			http.Error(w, "Erreur lors de la lecture des mesures.", http.StatusInternalServerError)
			return
		}
		donnees.Mesures = append(donnees.Mesures, mesure)
	}

	if err := lignes.Err(); err != nil {
		http.Error(w, "Erreur lors de la lecture des mesures.", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/poids.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page.", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, donnees); err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
		return
	}
}
