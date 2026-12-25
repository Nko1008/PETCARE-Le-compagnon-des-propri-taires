
package handlers

import (
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"petcare/models"
	"petcare/services"
)

func lienPageChat(r *http.Request, page int) string {
	parametres := url.Values{}

	for cle, valeurs := range r.URL.Query() {
		if cle != "page" {
			for _, valeur := range valeurs {
				parametres.Add(cle, valeur)
			}
		}
	}

	parametres.Set("page", strconv.Itoa(page))

	return "/chats?" + parametres.Encode()
}

func Chats(w http.ResponseWriter, r *http.Request) {
	chats, err := services.RecupererChats()

	if err != nil {
		http.Error(w, "Erreur API : "+err.Error(), http.StatusInternalServerError)
		return
	}

favoris, err := LireFavoris()
if err != nil {
	http.Error(w, "Impossible de lire les favoris.", http.StatusInternalServerError)
	return
}

	recherche := strings.TrimSpace(r.URL.Query().Get("recherche"))
	rechercheMinuscule := strings.ToLower(recherche)

	tailles := r.URL.Query()["taille"]
	esperances := r.URL.Query()["esperance"]
	hypoallergeniques := r.URL.Query()["hypoallergenique"]

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	parPage, err := strconv.Atoi(r.URL.Query().Get("parPage"))
	if err != nil || (parPage != 12 && parPage != 24 && parPage != 48) {
		parPage = 12
	}

	var chatsFiltres []models.Animal

	for _, chat := range chats {
		nom := strings.ToLower(chat.Name)
		temperament := strings.ToLower(chat.Temperament)
		origine := strings.ToLower(chat.Origin)

		rechercheOK := recherche == "" ||
			strings.Contains(nom, rechercheMinuscule) ||
			strings.Contains(temperament, rechercheMinuscule) ||
			strings.Contains(origine, rechercheMinuscule)

		tailleOK := contientSelection(tailles, categorieTaille(chat.Height.Metric))
		esperanceOK := contientSelection(esperances, categorieEsperance(chat.LifeSpan))

		hypoallergeniqueOK := true

		if len(hypoallergeniques) > 0 {
			details := chat.Informations
			hypoallergeniqueOK = false

			if details != nil && details.Hypoallergenic {
				hypoallergeniqueOK = estSelectionne(hypoallergeniques, "oui")
			}
		}

		if rechercheOK && tailleOK && esperanceOK && hypoallergeniqueOK {
			chatsFiltres = append(chatsFiltres, chat)
		}
	}

	total := len(chatsFiltres)
	nombrePages := (total + parPage - 1) / parPage

	if nombrePages == 0 {
		nombrePages = 1
	}

	if page > nombrePages {
		page = nombrePages
	}

	debut := (page - 1) * parPage
	fin := debut + parPage

	if debut > total {
		debut = total
	}

	if fin > total {
		fin = total
	}

	chatsAffiches := chatsFiltres[debut:fin]

	type LienPaginationChat struct {
		Numero int
		URL    string
		Actif  bool
	}

	var pagination []LienPaginationChat

	for i := 1; i <= nombrePages; i++ {
		pagination = append(pagination, LienPaginationChat{
			Numero: i,
			URL:    lienPageChat(r, i),
			Actif:  i == page,
		})
	}

	tmpl, err := template.New("chats.html").Funcs(template.FuncMap{
		"contient": estSelectionne,
		"estFavori": func(id string) bool {
			return EstFavori(favoris, "chat", id)
		},
	}).ParseFiles("templates/chats.html")

	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page : "+err.Error(), http.StatusInternalServerError)
		return
	}

	donnees := struct {
		Chats             []models.Animal
		Recherche         string
		Tailles           []string
		Esperances        []string
		Hypoallergeniques []string
		Page              int
		ParPage           int
		Total             int
		NombrePages       int
		Pagination        []LienPaginationChat
		PrecedentURL      string
		SuivantURL        string
	}{
		Chats:             chatsAffiches,
		Recherche:         recherche,
		Tailles:           tailles,
		Esperances:        esperances,
		Hypoallergeniques: hypoallergeniques,
		Page:              page,
		ParPage:           parPage,
		Total:             total,
		NombrePages:       nombrePages,
		Pagination:        pagination,
	}

	if page > 1 {
		donnees.PrecedentURL = lienPageChat(r, page-1)
	}

	if page < nombrePages {
		donnees.SuivantURL = lienPageChat(r, page+1)
	}

	var contenu strings.Builder

	err = tmpl.Execute(&contenu, donnees)

	if err != nil {
		http.Error(w, "Erreur template : "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(contenu.String()))
}
