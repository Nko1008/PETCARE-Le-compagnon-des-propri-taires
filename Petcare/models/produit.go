package models

type Produit struct {
	ID                    int      `json:"__id"`
	Nom                   string   `json:"recette"`
	Marque                string   `json:"marque"`
	Animal                string   `json:"animal"`
	Type                  string   `json:"type"`
	Age                   string   `json:"age"`
	TailleChien           string   `json:"taille_chien"`
	Sterilise             *bool    `json:"sterilise"`
	SansCereales          *bool    `json:"sans_cereales"`
	PremierIngredient     string   `json:"premier_ingredient"`
	Proteines             *float64 `json:"proteines_pct"`
	MatieresGrasses       *float64 `json:"matieres_grasses_pct"`
	Fibres                *float64 `json:"fibres_pct"`
	Cendres               *float64 `json:"cendres_pct"`
	Humidite              *float64 `json:"humidite_pct"`
	Energie               *float64 `json:"energie_kcal_kg"`
	ProteinesMatiereSeche *float64 `json:"proteines_matiere_seche_pct"`
	DateVerification      string   `json:"verifie_le"`
}
