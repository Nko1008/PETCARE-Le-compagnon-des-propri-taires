
package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type Favori struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

const fichierFavoris = "data/favoris.json"

var mutexFavoris sync.Mutex

func lireFavorisFichier() ([]Favori, error) {
	donnees, err := os.ReadFile(fichierFavoris)

	if os.IsNotExist(err) {
		return []Favori{}, nil
	}

	if err != nil {
		return nil, err
	}

	var favoris []Favori

	err = json.Unmarshal(donnees, &favoris)
	if err != nil {
		return nil, err
	}

	return favoris, nil
}

func enregistrerFavorisFichier(favoris []Favori) error {
	err := os.MkdirAll(filepath.Dir(fichierFavoris), 0755)
	if err != nil {
		return err
	}

	donnees, err := json.MarshalIndent(favoris, "", "    ")
	if err != nil {
		return err
	}

	fichierTemporaire := fichierFavoris + ".tmp"

	err = os.WriteFile(fichierTemporaire, donnees, 0644)
	if err != nil {
		return err
	}

	err = os.Rename(fichierTemporaire, fichierFavoris)
	if err != nil {
		os.Remove(fichierTemporaire)
		return err
	}

	return nil
}

func LireFavoris() ([]Favori, error) {
	mutexFavoris.Lock()
	defer mutexFavoris.Unlock()

	return lireFavorisFichier()
}

func EstFavori(favoris []Favori, typeAnimal string, id string) bool {
	for _, favori := range favoris {
		if favori.Type == typeAnimal && favori.ID == id {
			return true
		}
	}

	return false
}

func ModifierFavori(favoris []Favori, typeAnimal string, id string) []Favori {
	for i, favori := range favoris {
		if favori.Type == typeAnimal && favori.ID == id {
			return append(favoris[:i], favoris[i+1:]...)
		}
	}

	return append(favoris, Favori{
		Type: typeAnimal,
		ID:   id,
	})
}

func GererFavori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	typeAnimal := r.FormValue("type")
	id := r.FormValue("id")
	retour := r.FormValue("retour")

	if (typeAnimal != "chien" && typeAnimal != "chat") || id == "" {
		http.Error(w, "Favori invalide", http.StatusBadRequest)
		return
	}

	if retour != "/chiens" && retour != "/chats" &&
		retour != "/chien?id="+id && retour != "/chat?id="+id &&
		retour != "/favoris" {
		retour = "/"
	}

	mutexFavoris.Lock()

	favoris, err := lireFavorisFichier()
	if err == nil {
		favoris = ModifierFavori(favoris, typeAnimal, id)
		err = enregistrerFavorisFichier(favoris)
	}

	mutexFavoris.Unlock()

	if err != nil {
		http.Error(w, "Impossible d'enregistrer le favori", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, retour, http.StatusSeeOther)
}
