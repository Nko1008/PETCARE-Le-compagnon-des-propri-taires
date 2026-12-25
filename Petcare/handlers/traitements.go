package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"petcare/services"
)

type Traitement struct {
	ID             int64
	NomTraitement  string
	DateDebut      string
	DateFin        string
	Notes          string
}

type DonneesTraitements struct {
	AnimalID   int64
	NomAnimal  string
	Traitements []Traitement
	Erreur     string
}

func TraitementsPage(w http.ResponseWriter, r *http.Request) {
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

	var donnees DonneesTraitements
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
		nom := strings.TrimSpace(r.FormValue("nom_traitement"))
		dateDebut := r.FormValue("date_debut")
		dateFin := strings.TrimSpace(r.FormValue("date_fin"))
		notes := strings.TrimSpace(r.FormValue("notes"))

		_, errDebut := time.Parse("2006-01-02", dateDebut)

		finValide := dateFin == ""
		if dateFin != "" {
			_, errFin := time.Parse("2006-01-02", dateFin)
			finValide = errFin == nil && dateFin >= dateDebut
		}

		if nom == "" || errDebut != nil || !finValide {
			donnees.Erreur = "Veuillez renseigner un traitement et des dates valides."
		} else {
			_, err := services.DB.Exec(`
				INSERT INTO traitements
				(animal_id, nom_traitement, date_debut, date_fin, notes)
				VALUES (?, ?, ?, ?, ?)
			`, animalID, nom, dateDebut, dateFin, notes)

			if err != nil {
				http.Error(w, "Impossible d'enregistrer le traitement.", http.StatusInternalServerError)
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
		SELECT id, nom_traitement, date_debut,
		       COALESCE(date_fin, ''), COALESCE(notes, '')
		FROM traitements
		WHERE animal_id = ?
		ORDER BY date_debut DESC, id DESC
	`, animalID)

	if err != nil {
		http.Error(w, "Impossible de charger les traitements.", http.StatusInternalServerError)
		return
	}
	defer lignes.Close()

	for lignes.Next() {
		var traitement Traitement

		err := lignes.Scan(
			&traitement.ID,
			&traitement.NomTraitement,
			&traitement.DateDebut,
			&traitement.DateFin,
			&traitement.Notes,
		)

		if err != nil {
			http.Error(w, "Erreur lors de la lecture des traitements.", http.StatusInternalServerError)
			return
		}

		donnees.Traitements = append(donnees.Traitements, traitement)
	}

	if err := lignes.Err(); err != nil {
		http.Error(w, "Erreur lors de la lecture des traitements.", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/traitements.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page.", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, donnees); err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
		return
	}
}