
package handlers

import (
	"html/template"
	"net/http"
	"net/url"

	"petcare/services"
)

type AnimalFavori struct {
	Type      string
	ID        string
	Name      string
	ImageURL  string
	DetailURL string
	Origin    string
	Weight    string
	Height    string
	LifeSpan  string
}

func FavorisPage(w http.ResponseWriter, r *http.Request) {
	favoris, err := LireFavoris()
if err != nil {
	http.Error(w, "Impossible de lire les favoris.", http.StatusInternalServerError)
	return
}

	var animaux []AnimalFavori

	if len(favoris) > 0 {
		chiens, err := services.RecupererChiens()
		if err != nil {
			http.Error(w, "Impossible de récupérer les chiens.", http.StatusInternalServerError)
			return
		}

		chats, err := services.RecupererChats()
		if err != nil {
			http.Error(w, "Impossible de récupérer les chats.", http.StatusInternalServerError)
			return
		}

		for _, favori := range favoris {
			if favori.Type == "chien" {
				for _, chien := range chiens {
					if chien.ID == favori.ID {
						animaux = append(animaux, AnimalFavori{
							Type:      "chien",
							ID:        chien.ID,
							Name:      chien.Name,
							ImageURL:  chien.Image.URL,
							DetailURL: "/chien?id=" + url.QueryEscape(chien.ID),
							Origin:    chien.Origin,
							Weight:    chien.Weight.Metric,
							Height:    chien.Height.Metric,
							LifeSpan:  chien.LifeSpan,
						})
						break
					}
				}
			}

			if favori.Type == "chat" {
				for _, chat := range chats {
					if chat.ID == favori.ID {
						animaux = append(animaux, AnimalFavori{
							Type:      "chat",
							ID:        chat.ID,
							Name:      chat.Name,
							ImageURL:  chat.Image.URL,
							DetailURL: "/chat?id=" + url.QueryEscape(chat.ID),
							Origin:    chat.Origin,
							Weight:    chat.Weight.Metric,
							Height:    chat.Height.Metric,
							LifeSpan:  chat.LifeSpan,
						})
						break
					}
				}
			}
		}
	}

	tmpl, err := template.ParseFiles("templates/favoris.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page.", http.StatusInternalServerError)
		return
	}

	donnees := struct {
		Animaux []AnimalFavori
		Total   int
	}{
		Animaux: animaux,
		Total:   len(animaux),
	}

	err = tmpl.Execute(w, donnees)
	if err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page.", http.StatusInternalServerError)
	}
}
