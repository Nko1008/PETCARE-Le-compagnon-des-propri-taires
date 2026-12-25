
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

func contientSelection(selection []string, valeur string) bool {
	if len(selection) == 0 {
		return true
	}

	for _, element := range selection {
		if strings.EqualFold(element, valeur) {
			return true
		}
	}

	return false
}

func estSelectionne(selection []string, valeur string) bool {
	for _, element := range selection {
		if strings.EqualFold(element, valeur) {
			return true
		}
	}

	return false
}

func premierNombre(texte string) float64 {
	var nombre strings.Builder
	debut := false

	for _, caractere := range texte {
		if (caractere >= '0' && caractere <= '9') || caractere == '.' {
			nombre.WriteRune(caractere)
			debut = true
		} else if debut {
			break
		}
	}

	if nombre.Len() == 0 {
		return 0
	}

	resultat, err := strconv.ParseFloat(nombre.String(), 64)
	if err != nil {
		return 0
	}

	return resultat
}

func categorieTaille(hauteur string) string {
	valeur := premierNombre(hauteur)

	if valeur == 0 {
		return ""
	}

	if valeur < 35 {
		return "petite"
	}

	if valeur <= 60 {
		return "moyenne"
	}

	return "grande"
}

func categorieEsperance(duree string) string {
	valeur := premierNombre(duree)

	if valeur == 0 {
		return ""
	}

	if valeur < 10 {
		return "courte"
	}

	if valeur <= 13 {
		return "moyenne"
	}

	return "longue"
}

func lienPage(r *http.Request, page int) string {
	parametres := url.Values{}

	for cle, valeurs := range r.URL.Query() {
		if cle != "page" {
			for _, valeur := range valeurs {
				parametres.Add(cle, valeur)
			}
		}
	}

	parametres.Set("page", strconv.Itoa(page))

	return "/chiens?" + parametres.Encode()
}

func Chiens(w http.ResponseWriter, r *http.Request) {
	chiens, err := services.RecupererChiens()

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
	groupes := r.URL.Query()["groupe"]

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	parPage, err := strconv.Atoi(r.URL.Query().Get("parPage"))
	if err != nil || (parPage != 12 && parPage != 24 && parPage != 48) {
		parPage = 12
	}

	var chiensFiltres []models.Animal

	for _, chien := range chiens {
		nom := strings.ToLower(chien.Name)
		temperament := strings.ToLower(chien.Temperament)

		rechercheOK := recherche == "" ||
			strings.Contains(nom, rechercheMinuscule) ||
			strings.Contains(temperament, rechercheMinuscule)

		tailleOK := contientSelection(tailles, categorieTaille(chien.Height.Metric))
		esperanceOK := contientSelection(esperances, categorieEsperance(chien.LifeSpan))
		groupeOK := contientSelection(groupes, chien.BreedGroup)

		if rechercheOK && tailleOK && esperanceOK && groupeOK {
			chiensFiltres = append(chiensFiltres, chien)
		}
	}

	total := len(chiensFiltres)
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

	chiensAffiches := chiensFiltres[debut:fin]

	type LienPagination struct {
		Numero int
		URL    string
		Actif  bool
	}

	var pagination []LienPagination

	for i := 1; i <= nombrePages; i++ {
		pagination = append(pagination, LienPagination{
			Numero: i,
			URL:    lienPage(r, i),
			Actif:  i == page,
		})
	}

	tmpl, err := template.New("chiens.html").Funcs(template.FuncMap{
		"contient": estSelectionne,
		"estFavori": func(id string) bool {
			return EstFavori(favoris, "chien", id)
		},
	}).ParseFiles("templates/chiens.html")

	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page : "+err.Error(), http.StatusInternalServerError)
		return
	}

	donnees := struct {
		Chiens       []models.Animal
		Recherche    string
		Tailles      []string
		Esperances   []string
		Groupes      []string
		Page         int
		ParPage      int
		Total        int
		NombrePages  int
		Pagination   []LienPagination
		PrecedentURL string
		SuivantURL   string
	}{
		Chiens:      chiensAffiches,
		Recherche:   recherche,
		Tailles:     tailles,
		Esperances:  esperances,
		Groupes:     groupes,
		Page:        page,
		ParPage:     parPage,
		Total:       total,
		NombrePages: nombrePages,
		Pagination:  pagination,
	}

	if page > 1 {
		donnees.PrecedentURL = lienPage(r, page-1)
	}

	if page < nombrePages {
		donnees.SuivantURL = lienPage(r, page+1)
	}

	var contenu strings.Builder

	err = tmpl.Execute(&contenu, donnees)

	if err != nil {
		http.Error(w, "Erreur template : "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(contenu.String()))
}
