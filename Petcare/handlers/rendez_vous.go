package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"petcare/services"
)

type RendezVous struct {
	ID               int64
	Motif            string
	DateRendezVous   string
	Heure            string
	Veterinaire      string
	Notes            string
}

type DonneesRendezVous struct {
	AnimalID   int64
	NomAnimal  string
	RendezVous []RendezVous
	Erreur     string
}

func RendezVousPage(w http.ResponseWriter, r *http.Request) {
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

	donnees := DonneesRendezVous{
		AnimalID: animalID,
	}

	err = services.DB.QueryRow(`
		SELECT nom FROM animaux
		WHERE id = ? AND utilisateur_id = ?
	`, animalID, utilisateurID).Scan(&donnees.NomAnimal)

	if err != nil {
		http.Error(w, "Animal introuvable.", http.StatusNotFound)
		return
	}

	if r.Method == http.MethodPost {
		motif := strings.TrimSpace(r.FormValue("motif"))
		date := strings.TrimSpace(r.FormValue("date_rendez_vous"))
		heure := strings.TrimSpace(r.FormValue("heure"))
		veterinaire := strings.TrimSpace(r.FormValue("veterinaire"))
		notes := strings.TrimSpace(r.FormValue("notes"))

		_, errDate := time.Parse("2006-01-02", date)

		if motif == "" || errDate != nil {
			donnees.Erreur = "Veuillez renseigner un motif et une date valides."
		} else {
			if heure != "" {
				if _, err := time.Parse("15:04", heure); err != nil {
					donnees.Erreur = "Veuillez renseigner une heure valide."
				}
			}

			if donnees.Erreur == "" {
				_, err := services.DB.Exec(`
					INSERT INTO rendez_vous
					(animal_id, motif, date_rendez_vous, heure, veterinaire, notes)
					VALUES (?, ?, ?, ?, ?, ?)
				`, animalID, motif, date, heure, veterinaire, notes)

				if err != nil {
					http.Error(w, "Impossible d'enregistrer le rendez-vous.", http.StatusInternalServerError)
					return
				}

				http.Redirect(w, r, r.URL.RequestURI(), http.StatusSeeOther)
				return
			}
		}
	} else if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée.", http.StatusMethodNotAllowed)
		return
	}

	lignes, err := services.DB.Query(`
		SELECT
			id,
			motif,
			date_rendez_vous,
			COALESCE(heure, ''),
			COALESCE(veterinaire, ''),
			COALESCE(notes, '')
		FROM rendez_vous
		WHERE animal_id = ?
		ORDER BY date_rendez_vous DESC, heure DESC
	`, animalID)

	if err != nil {
		http.Error(w, "Impossible de charger les rendez-vous.", http.StatusInternalServerError)
		return
	}
	defer lignes.Close()

	for lignes.Next() {
		var rendezVous RendezVous

		err := lignes.Scan(
			&rendezVous.ID,
			&rendezVous.Motif,
			&rendezVous.DateRendezVous,
			&rendezVous.Heure,
			&rendezVous.Veterinaire,
			&rendezVous.Notes,
		)

		if err != nil {
			http.Error(w, "Erreur lors de la lecture des rendez-vous.", http.StatusInternalServerError)
			return
		}

		donnees.RendezVous = append(donnees.RendezVous, rendezVous)
	}

	if err := lignes.Err(); err != nil {
		http.Error(w, "Erreur lors de la lecture des rendez-vous.", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/rendez_vous.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page.", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, donnees); err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
		return
	}
}