
package handlers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"
)

type Favori struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

const nomCookieFavoris = "petcare_favoris"

func LireFavoris(r *http.Request) []Favori {
	cookie, err := r.Cookie(nomCookieFavoris)
	if err != nil {
		return []Favori{}
	}

	donnees, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return []Favori{}
	}

	var favoris []Favori

	err = json.Unmarshal(donnees, &favoris)
	if err != nil {
		return []Favori{}
	}

	return favoris
}

func EnregistrerFavoris(w http.ResponseWriter, favoris []Favori) error {
	donnees, err := json.Marshal(favoris)
	if err != nil {
		return err
	}

	valeur := base64.RawURLEncoding.EncodeToString(donnees)

	http.SetCookie(w, &http.Cookie{
		Name:     nomCookieFavoris,
		Value:    valeur,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 365,
		Expires:  time.Now().AddDate(1, 0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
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

	favoris := LireFavoris(r)
	favoris = ModifierFavori(favoris, typeAnimal, id)

	err := EnregistrerFavoris(w, favoris)
	if err != nil {
		http.Error(w, "Impossible d'enregistrer le favori", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, retour, http.StatusSeeOther)
}
