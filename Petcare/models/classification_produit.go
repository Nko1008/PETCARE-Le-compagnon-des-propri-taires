package models

import (
	"strconv"
	"strings"
)

func (p Produit) Espece() string {
	switch strings.ToLower(strings.TrimSpace(p.Animal)) {
	case "chien":
		return "Chien"
	case "chat":
		return "Chat"
	default:
		return "Non renseigné"
	}
}

func (p Produit) TypeAliment() string {
	switch strings.ToLower(strings.TrimSpace(p.Type)) {
	case "croquettes":
		return "Croquettes"
	case "pâtée", "pâtées", "patee", "patees":
		return "Pâtée"
	case "repas frais", "frais":
		return "Repas frais"
	case "friandise", "friandises":
		return "Friandises"
	default:
		if strings.TrimSpace(p.Type) != "" {
			return p.Type
		}

		return "Non renseigné"
	}
}

func formaterPourcentage(valeur *float64) string {
	if valeur == nil {
		return "Non renseigné"
	}

	nombre := strconv.FormatFloat(*valeur, 'f', -1, 64)
	nombre = strings.ReplaceAll(nombre, ".", ",")

	return nombre + " %"
}

func (p Produit) ProteinesAffichees() string {
	return formaterPourcentage(p.Proteines)
}

func (p Produit) MatieresGrassesAffichees() string {
	return formaterPourcentage(p.MatieresGrasses)
}

func (p Produit) FibresAffichees() string {
	return formaterPourcentage(p.Fibres)
}

func (p Produit) CendresAffichees() string {
	return formaterPourcentage(p.Cendres)
}

func (p Produit) HumiditeAffichee() string {
	return formaterPourcentage(p.Humidite)
}
