package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"petcare/services"
)

type Vaccination struct {
	ID                int64
	NomVaccin         string
	DateVaccination   string
	DateRappel        string
	Notes             string
}

type DonneesVaccinations struct {
	AnimalID    int64
	NomAnimal   string
	Vaccinations []Vaccination
	Erreur      string
}

func VaccinationsPage(w http.ResponseWriter, r *http.Request) {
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

	var donnees DonneesVaccinations
	donnees.AnimalID = animalID

	err = services.DB.QueryRow(`
		SELECT nom FROM animaux
		WHERE id = ? AND utilisateur_id = ?
	`, animalID, utilisateurID).Scan(&donnees.NomAnimal)

	if err != nil {
		http.Error(w, "Animal introuvable.", http.StatusNotFound)
		return
	}

	if r.Method == http.MethodPost {
		nomVaccin := strings.TrimSpace(r.FormValue("nom_vaccin"))
		dateVaccination := r.FormValue("date_vaccination")
		dateRappel := strings.TrimSpace(r.FormValue("date_rappel"))
		notes := strings.TrimSpace(r.FormValue("notes"))

		_, errDate := time.Parse("2006-01-02", dateVaccination)

		rappelValide := dateRappel == ""
		if dateRappel != "" {
			_, errDateRappel := time.Parse("2006-01-02", dateRappel)
			rappelValide = errDateRappel == nil
		}

		if nomVaccin == "" || errDate != nil || !rappelValide {
			donnees.Erreur = "Veuillez renseigner un vaccin et des dates valides."
		} else {
			_, err := services.DB.Exec(`
				INSERT INTO vaccinations
				(animal_id, nom_vaccin, date_vaccination, date_rappel, notes)
				VALUES (?, ?, ?, ?, ?)
			`, animalID, nomVaccin, dateVaccination, dateRappel, notes)

			if err != nil {
				http.Error(w, "Impossible d'enregistrer la vaccination.", http.StatusInternalServerError)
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
		SELECT id, nom_vaccin, date_vaccination,
		       COALESCE(date_rappel, ''), COALESCE(notes, '')
		FROM vaccinations
		WHERE animal_id = ?
		ORDER BY date_vaccination DESC, id DESC
	`, animalID)

	if err != nil {
		http.Error(w, "Impossible de charger les vaccinations.", http.StatusInternalServerError)
		return
	}
	defer lignes.Close()

	for lignes.Next() {
		var vaccination Vaccination

		err := lignes.Scan(
			&vaccination.ID,
			&vaccination.NomVaccin,
			&vaccination.DateVaccination,
			&vaccination.DateRappel,
			&vaccination.Notes,
		)

		if err != nil {
			http.Error(w, "Erreur lors de la lecture des vaccinations.", http.StatusInternalServerError)
			return
		}

		donnees.Vaccinations = append(donnees.Vaccinations, vaccination)
	}

	if err := lignes.Err(); err != nil {
		http.Error(w, "Erreur lors de la lecture des vaccinations.", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/vaccinations.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page.", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, donnees); err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
		return
	}
}
