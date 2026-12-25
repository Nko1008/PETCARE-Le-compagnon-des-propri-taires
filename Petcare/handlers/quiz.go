package handlers

import (
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"petcare/models"
	"petcare/services"
)

type ResultatQuiz struct {
	Animal       models.Animal
	Score        int
	Type         string
	Explications []string
}

type DonneesQuiz struct {
	Animal        string
	Logement      string
	Jardin        string
	Rythme        string
	Temps         string
	Absence       string
	Affection     string
	Famille       string
	AutresAnimaux string
	Ambiance      string
	Entretien     string
	Poils         string
	Taille        string
	Experience    string
	Priorite      string

	Etape               int
	Progression         int
	QuestionTitre       string
	ChampActuel         string
	QuestionDescription string
	NumeroQuestion      string
	Options             []OptionQuiz
	ChampsCaches        []ChampQuiz

	Resultats []ResultatQuiz
	Envoye    bool
	Erreur    string
}

type OptionQuiz struct {
	Value    string
	Label    string
	Selected bool
}

type ChampQuiz struct {
	Name  string
	Value string
}

var questionsQuiz = []struct {
	Champ       string
	Titre       string
	Description string
	Options     []OptionQuiz
}{
	{
		Champ:       "animal",
		Titre:       "Quel animal souhaitez-vous accueillir ?",
		Description: "Commençons par choisir le compagnon que vous aimeriez accueillir.",
		Options: []OptionQuiz{
			{Value: "chien", Label: "Un chien"},
			{Value: "chat", Label: "Un chat"},
		},
	},
	{
		Champ:       "logement",
		Titre:       "Dans quel type de logement vivez-vous ?",
		Description: "Votre environnement est un premier élément à prendre en compte.",
		Options: []OptionQuiz{
			{Value: "appartement", Label: "Un appartement"},
			{Value: "maison", Label: "Une maison"},
		},
	},
	{
		Champ:       "jardin",
		Titre:       "Disposez-vous d'un jardin ?",
		Description: "Un jardin peut offrir un espace complémentaire, selon les besoins de l'animal.",
		Options: []OptionQuiz{
			{Value: "oui", Label: "Oui, j'ai un jardin"},
			{Value: "non", Label: "Non, je n'en ai pas"},
		},
	},
	{
		Champ:       "rythme",
		Titre:       "Comment décririez-vous votre rythme de vie ?",
		Description: "Pensez à votre quotidien habituel et à vos activités.",
		Options: []OptionQuiz{
			{Value: "calme", Label: "Plutôt calme, j'aime rester chez moi"},
			{Value: "actif", Label: "Actif, j'aime bouger et faire des activités"},
		},
	},
	{
		Champ:       "temps",
		Titre:       "Combien de temps pouvez-vous consacrer à votre animal chaque jour ?",
		Description: "Cela comprend les moments de jeu, les sorties, les soins et l'attention quotidienne.",
		Options: []OptionQuiz{
			{Value: "moins", Label: "Moins de 30 minutes"},
			{Value: "moyen", Label: "Entre 30 minutes et 1 heure"},
			{Value: "plus", Label: "Plus d'une heure"},
		},
	},
	{
		Champ:       "absence",
		Titre:       "Combien de temps votre animal sera-t-il généralement seul ?",
		Description: "Essayez d'estimer la durée habituelle de vos absences.",
		Options: []OptionQuiz{
			{Value: "courte", Label: "Moins de 2 heures"},
			{Value: "moyenne", Label: "Entre 2 et 5 heures"},
			{Value: "longue", Label: "Plus de 5 heures"},
		},
	},
	{
		Champ:       "affection",
		Titre:       "Quel type de relation recherchez-vous ?",
		Description: "Chaque animal a sa propre façon de communiquer et de créer du lien.",
		Options: []OptionQuiz{
			{Value: "affectueux", Label: "Un animal affectueux et proche de moi"},
			{Value: "independant", Label: "Un animal indépendant qui apprécie son espace"},
		},
	},
	{
		Champ:       "ambiance",
		Titre:       "Préférez-vous un animal calme ou joueur ?",
		Description: "Choisissez l'ambiance qui correspond le mieux à votre quotidien.",
		Options: []OptionQuiz{
			{Value: "calme", Label: "Calme et tranquille"},
			{Value: "joueur", Label: "Joueur et dynamique"},
		},
	},
	{
		Champ:       "priorite",
		Titre:       "Quelle est votre principale attente ?",
		Description: "Qu'aimeriez-vous partager en priorité avec votre futur compagnon ?",
		Options: []OptionQuiz{
			{Value: "compagnie", Label: "Un compagnon pour partager mon quotidien"},
			{Value: "sportif", Label: "Un compagnon pour mes activités et sorties"},
			{Value: "independant", Label: "Un compagnon plutôt indépendant"},
		},
	},
	{
		Champ:       "famille",
		Titre:       "Votre futur compagnon vivra-t-il avec des enfants ?",
		Description: "La cohabitation dépend aussi du tempérament et de l'histoire de chaque animal.",
		Options: []OptionQuiz{
			{Value: "oui", Label: "Oui"},
			{Value: "non", Label: "Non"},
		},
	},
	{
		Champ:       "autres_animaux",
		Titre:       "Possédez-vous déjà d'autres animaux ?",
		Description: "Cette information aide à réfléchir à la future cohabitation.",
		Options: []OptionQuiz{
			{Value: "oui", Label: "Oui"},
			{Value: "non", Label: "Non"},
		},
	},
	{
		Champ:       "entretien",
		Titre:       "Quel niveau d'entretien êtes-vous prêt à assurer ?",
		Description: "Certaines races demandent davantage de brossage et de soins réguliers.",
		Options: []OptionQuiz{
			{Value: "simple", Label: "Un entretien simple au quotidien"},
			{Value: "peu_importe", Label: "Je peux consacrer du temps à son entretien"},
		},
	},
	{
		Champ:       "poils",
		Titre:       "La perte de poils est-elle un critère important ?",
		Description: "Les races peuvent avoir des niveaux de perte de poils différents.",
		Options: []OptionQuiz{
			{Value: "faible", Label: "Oui, je préfère une race qui perd peu ses poils"},
			{Value: "peu_importe", Label: "Non, cela ne me dérange pas"},
		},
	},
	{
		Champ:       "taille",
		Titre:       "Quelle taille préférez-vous ?",
		Description: "Choisissez le gabarit qui vous attire le plus.",
		Options: []OptionQuiz{
			{Value: "petit", Label: "Petit"},
			{Value: "moyen", Label: "Moyen"},
			{Value: "grand", Label: "Grand"},
		},
	},
	{
		Champ:       "experience",
		Titre:       "Avez-vous déjà eu un animal auparavant ?",
		Description: "Votre expérience peut vous aider à anticiper les besoins d'un nouvel animal.",
		Options: []OptionQuiz{
			{Value: "debutant", Label: "Non, ce sera une première expérience"},
			{Value: "experimente", Label: "Oui, j'ai déjà vécu avec un animal"},
		},
	},
}

func nombreQuiz(texte string) float64 {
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

	valeur, err := strconv.ParseFloat(nombre.String(), 64)
	if err != nil {
		return 0
	}

	return valeur
}

func contientMot(texte string, mots []string) bool {
	texte = strings.ToLower(texte)

	for _, mot := range mots {
		if strings.Contains(texte, mot) {
			return true
		}
	}

	return false
}

func valeurReponseQuiz(d DonneesQuiz, champ string) string {
	switch champ {
	case "animal":
		return d.Animal
	case "logement":
		return d.Logement
	case "jardin":
		return d.Jardin
	case "rythme":
		return d.Rythme
	case "temps":
		return d.Temps
	case "absence":
		return d.Absence
	case "affection":
		return d.Affection
	case "famille":
		return d.Famille
	case "autres_animaux":
		return d.AutresAnimaux
	case "ambiance":
		return d.Ambiance
	case "entretien":
		return d.Entretien
	case "poils":
		return d.Poils
	case "taille":
		return d.Taille
	case "experience":
		return d.Experience
	case "priorite":
		return d.Priorite
	default:
		return ""
	}
}

func definirReponseQuiz(d *DonneesQuiz, champ, valeur string) {
	switch champ {
	case "animal":
		d.Animal = valeur
	case "logement":
		d.Logement = valeur
	case "jardin":
		d.Jardin = valeur
	case "rythme":
		d.Rythme = valeur
	case "temps":
		d.Temps = valeur
	case "absence":
		d.Absence = valeur
	case "affection":
		d.Affection = valeur
	case "famille":
		d.Famille = valeur
	case "autres_animaux":
		d.AutresAnimaux = valeur
	case "ambiance":
		d.Ambiance = valeur
	case "entretien":
		d.Entretien = valeur
	case "poils":
		d.Poils = valeur
	case "taille":
		d.Taille = valeur
	case "experience":
		d.Experience = valeur
	case "priorite":
		d.Priorite = valeur
	}
}

func reponsesQuizValides(d DonneesQuiz) bool {
	for _, question := range questionsQuiz {
		reponse := valeurReponseQuiz(d, question.Champ)
		valide := false

		for _, option := range question.Options {
			if reponse == option.Value {
				valide = true
				break
			}
		}

		if !valide {
			return false
		}
	}

	return true
}

func preparerEtapeQuiz(d *DonneesQuiz) {
	if d.Etape < 1 {
		d.Etape = 1
	}

	if d.Etape > len(questionsQuiz) {
		d.Etape = len(questionsQuiz)
	}

	question := questionsQuiz[d.Etape-1]

	d.ChampActuel = question.Champ
	d.QuestionTitre = question.Titre
	d.QuestionDescription = question.Description
	d.NumeroQuestion = strconv.Itoa(d.Etape)
	d.Progression = d.Etape * 100 / len(questionsQuiz)

	reponseActuelle := valeurReponseQuiz(*d, question.Champ)

	d.Options = make([]OptionQuiz, 0, len(question.Options))

	for _, option := range question.Options {
		option.Selected = option.Value == reponseActuelle
		d.Options = append(d.Options, option)
	}

	d.ChampsCaches = make([]ChampQuiz, 0, len(questionsQuiz)-1)

	for _, champ := range questionsQuiz {
		if champ.Champ == question.Champ {
			continue
		}

		d.ChampsCaches = append(d.ChampsCaches, ChampQuiz{
			Name:  champ.Champ,
			Value: valeurReponseQuiz(*d, champ.Champ),
		})
	}
}

func analyserRace(animal models.Animal, d DonneesQuiz) (int, []string) {
	score := 0
	var explications []string

	taille := nombreQuiz(animal.Height.Metric)
	energie := animal.EnergyLevel
	entretien := animal.GroomingScore
	pertePoils := animal.SheddingScore
	temperament := strings.ToLower(animal.Temperament)

	qualitesSociables := []string{
		"friendly", "gentle", "affectionate", "playful",
		"patient", "social", "docile", "sociable",
		"doux", "affectueux", "joueur", "amical",
	}

	qualitesCalmes := []string{
		"calm", "quiet", "placid", "laid-back",
		"tranquil", "calme", "tranquille", "paisible",
	}

	qualitesIndependantes := []string{
		"independent", "reserved", "indépendant",
		"independante", "réservé",
	}

	if d.Logement == "appartement" {
		if d.Animal == "chat" {
			score += 2
			explications = append(explications,
				"Le chat peut vivre en appartement si son environnement est suffisamment enrichi.")
		} else if taille > 0 && taille < 45 {
			score += 3
			explications = append(explications,
				"Son gabarit peut faciliter la vie en appartement, avec des sorties et des activités adaptées.")
		} else if taille >= 45 && taille <= 60 {
			score++
			explications = append(explications,
				"Son gabarit peut convenir à un appartement suffisamment spacieux.")
		} else if taille > 60 {
			score--
			explications = append(explications,
				"Son grand gabarit demande de bien réfléchir à l'espace disponible.")
		}
	} else {
		score++
		explications = append(explications,
			"Une maison peut offrir davantage de possibilités d'aménagement.")
	}

	if d.Jardin == "oui" {
		if d.Animal == "chien" {
			score++
			explications = append(explications,
				"Un jardin peut être un espace complémentaire pour ses activités, sans remplacer les promenades.")
		} else {
			explications = append(explications,
				"Un jardin ne dispense pas de sécuriser l'environnement d'un chat.")
		}
	} else {
		explications = append(explications,
			"L'absence de jardin n'empêche pas d'accueillir un animal, à condition de répondre à ses besoins.")
	}

	if d.Rythme == "actif" {
		if energie >= 4 {
			score += 3
			explications = append(explications,
				"Son niveau d'énergie élevé correspond davantage à votre rythme actif.")
		} else if energie == 3 {
			score++
			explications = append(explications,
				"Son niveau d'énergie intermédiaire peut convenir à un quotidien avec des activités régulières.")
		} else if energie > 0 {
			score--
			explications = append(explications,
				"Son niveau d'énergie semble plus faible que ce que vous recherchez.")
		}
	} else {
		if energie > 0 && energie <= 2 {
			score += 3
			explications = append(explications,
				"Son niveau d'énergie plutôt faible correspond à votre préférence pour un quotidien calme.")
		} else if energie == 3 {
			score++
			explications = append(explications,
				"Son niveau d'énergie intermédiaire peut convenir à un quotidien équilibré.")
		} else if energie >= 4 {
			score--
			explications = append(explications,
				"Son niveau d'énergie élevé peut nécessiter davantage d'activités.")
		}
	}

	if d.Temps == "plus" && energie >= 3 {
		score += 2
		explications = append(explications,
			"Vous disposez de temps pour proposer des activités régulières à un animal dynamique.")
	}

	if d.Temps == "moins" && energie >= 4 {
		score--
		explications = append(explications,
			"Cette race peut demander une disponibilité importante pour répondre à son besoin d'activité.")
	}

	if d.Absence == "longue" {
		explications = append(explications,
			"Vous avez indiqué être souvent absent. Il faudra vérifier les besoins de présence de chaque animal et prévoir une solution de garde si nécessaire.")
	} else if d.Absence == "courte" {
		explications = append(explications,
			"Vos absences sont plutôt courtes. Il reste important de prévoir une présence et des occupations adaptées.")
	}

	if d.Affection == "affectueux" {
		if contientMot(temperament, []string{"affectionate", "loving", "cuddly", "affectueux", "câlin"}) {
			score += 2
			explications = append(explications,
				"Les traits de tempérament renseignés évoquent un animal affectueux.")
		}
	} else if d.Affection == "independant" {
		if contientMot(temperament, qualitesIndependantes) {
			score += 2
			explications = append(explications,
				"Les traits de tempérament renseignés évoquent un animal plutôt indépendant.")
		}
	}

	if d.Famille == "oui" {
		if contientMot(temperament, qualitesSociables) {
			score += 2
			explications = append(explications,
				"Son tempérament comporte des traits associés à la sociabilité ou à la douceur.")
		} else {
			explications = append(explications,
				"Les informations disponibles ne permettent pas de confirmer une affinité particulière avec les enfants.")
		}
	}

	if d.AutresAnimaux == "oui" {
		if contientMot(temperament, []string{"friendly", "social", "sociable", "gentle", "amical"}) {
			score++
			explications = append(explications,
				"Les traits de sociabilité indiqués peuvent être intéressants dans un foyer avec d'autres animaux. Les présentations devront rester progressives.")
		} else {
			explications = append(explications,
				"La cohabitation avec d'autres animaux devra être évaluée individuellement.")
		}
	}

	if d.Ambiance == "calme" {
		if contientMot(temperament, qualitesCalmes) {
			score += 2
			explications = append(explications,
				"Son tempérament comporte des traits associés au calme.")
		}
	} else if d.Ambiance == "joueur" {
		if contientMot(temperament, []string{"playful", "active", "energetic", "joueur", "joueuse", "actif"}) {
			score += 2
			explications = append(explications,
				"Son tempérament comporte des traits associés au jeu et à l'activité.")
		}
	}

	if d.Entretien == "simple" {
		if entretien > 0 && entretien <= 2 {
			score += 3
			explications = append(explications,
				"Son besoin d'entretien est relativement faible selon les données disponibles.")
		} else if entretien == 3 {
			score++
			explications = append(explications,
				"Son besoin d'entretien est intermédiaire.")
		} else if entretien > 3 {
			score--
			explications = append(explications,
				"Son entretien peut demander davantage de temps.")
		}
	} else if entretien > 0 {
		score++
		explications = append(explications,
			"Vous êtes prêt à consacrer du temps à son entretien.")
	}

	if d.Poils == "faible" {
		if pertePoils > 0 && pertePoils <= 2 {
			score += 2
			explications = append(explications,
				"Les données indiquent une perte de poils plutôt faible.")
		} else if pertePoils >= 4 {
			score--
			explications = append(explications,
				"Cette race est indiquée comme ayant une perte de poils importante.")
		}
	}

	if d.Taille == "petit" {
		if taille > 0 && taille < 35 {
			score += 2
			explications = append(explications,
				"Son gabarit correspond à votre préférence pour un petit animal.")
		} else if taille >= 55 {
			score--
		}
	} else if d.Taille == "moyen" {
		if taille >= 35 && taille < 55 {
			score += 2
			explications = append(explications,
				"Son gabarit correspond à votre préférence pour un animal de taille moyenne.")
		}
	} else if d.Taille == "grand" {
		if taille >= 55 {
			score += 2
			explications = append(explications,
				"Son gabarit correspond à votre préférence pour un grand animal.")
		}
	}

	if d.Experience == "debutant" {
		if contientMot(temperament, []string{"gentle", "friendly", "docile", "easygoing", "doux", "amical"}) {
			score++
			explications = append(explications,
				"Certains traits de tempérament renseignés peuvent être intéressants pour une première expérience.")
		}
	} else {
		explications = append(explications,
			"Votre expérience avec les animaux peut vous aider à répondre à des besoins spécifiques.")
	}

	if d.Priorite == "sportif" && energie >= 4 {
		score += 2
		explications = append(explications,
			"Son niveau d'énergie correspond à votre recherche d'un compagnon pour les activités.")
	} else if d.Priorite == "compagnie" && contientMot(temperament, qualitesSociables) {
		score += 2
		explications = append(explications,
			"Ses traits de tempérament correspondent à votre recherche d'un compagnon sociable.")
	} else if d.Priorite == "independant" && contientMot(temperament, qualitesIndependantes) {
		score += 2
		explications = append(explications,
			"Son tempérament correspond à votre préférence pour un animal indépendant.")
	}

	if animal.Temperament != "" {
		explications = append(explications,
			"Tempérament indiqué par la fiche de race : "+animal.Temperament+".")
	}

	if len(explications) == 0 {
		explications = append(explications,
			"Les informations disponibles sur cette race sont limitées. Prenez le temps de consulter sa fiche détaillée.")
	}

	return score, explications
}

func calculerResultatsQuiz(d *DonneesQuiz) {
	var animaux []models.Animal
	var err error

	if d.Animal == "chien" {
		animaux, err = services.RecupererChiens()
	} else {
		animaux, err = services.RecupererChats()
	}

	if err != nil {
		d.Erreur = "Impossible de récupérer les races depuis l'API. Vérifiez votre connexion puis réessayez."
		d.Envoye = true
		return
	}

	d.Resultats = nil

	for _, animal := range animaux {
		score, explications := analyserRace(animal, *d)

		d.Resultats = append(d.Resultats, ResultatQuiz{
			Animal:       animal,
			Score:        score,
			Type:         d.Animal,
			Explications: explications,
		})
	}

	sort.SliceStable(d.Resultats, func(i, j int) bool {
		return d.Resultats[i].Score > d.Resultats[j].Score
	})

	if len(d.Resultats) > 3 {
		d.Resultats = d.Resultats[:3]
	}

	d.Envoye = true
}

func Quiz(w http.ResponseWriter, r *http.Request) {
	donnees := DonneesQuiz{
		Etape: 1,
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Impossible de lire les réponses.", http.StatusBadRequest)
			return
		}

		etape, err := strconv.Atoi(r.FormValue("etape"))

		if err != nil || etape < 1 || etape > len(questionsQuiz) {
			http.Error(w, "Étape du quiz invalide.", http.StatusBadRequest)
			return
		}

		donnees.Etape = etape

		for _, question := range questionsQuiz {
			definirReponseQuiz(
				&donnees,
				question.Champ,
				r.FormValue(question.Champ),
			)
		}

		action := r.FormValue("action")

		switch action {

		case "precedent":
			if donnees.Etape > 1 {
				donnees.Etape--
			}

		case "suivant":
			question := questionsQuiz[donnees.Etape-1]
			reponse := valeurReponseQuiz(donnees, question.Champ)

			reponseValide := false

			for _, option := range question.Options {
				if reponse == option.Value {
					reponseValide = true
					break
				}
			}

			if !reponseValide {
				donnees.Erreur = "Choisissez une réponse pour continuer."
			} else if donnees.Etape < len(questionsQuiz) {
				donnees.Etape++
			}

		case "terminer":
			if donnees.Etape != len(questionsQuiz) {
				http.Error(w, "Vous devez terminer les questions avant de voir les résultats.", http.StatusBadRequest)
				return
			}

			if !reponsesQuizValides(donnees) {
				donnees.Erreur = "Certaines réponses sont manquantes. Vérifiez le questionnaire."
			} else {
				calculerResultatsQuiz(&donnees)
			}

		default:
			http.Error(w, "Action du quiz invalide.", http.StatusBadRequest)
			return
		}

	} else if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée.", http.StatusMethodNotAllowed)
		return
	}

	if !donnees.Envoye {
		preparerEtapeQuiz(&donnees)
	}

	tmpl, err := template.ParseFiles("templates/quiz.html")

	if err != nil {
		http.Error(
			w,
			"Erreur lors du chargement du quiz : "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	if err := tmpl.Execute(w, donnees); err != nil {
		http.Error(
			w,
			"Erreur lors de l'affichage du quiz : "+err.Error(),
			http.StatusInternalServerError,
		)
	}
}
