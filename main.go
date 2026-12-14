package main

import (
	"fmt"
	"os"

	"facturation_admin/gestion"
)

func main() {
	admin, err := gestion.NouveauCompte("AdminBangui", "+23670000001", "AdminPass123", true)
	if err != nil {
		fmt.Println("Erreur création admin :", err)
		return
	}

	standard, err := gestion.NouveauCompte("ClientStandard", "+23670000002", "UserPass123", false)
	if err != nil {
		fmt.Println("Erreur création client :", err)
		return
	}

	comptes := []*gestion.Compte{admin, standard}

	facturation, err := gestion.NouveauServiceFacturation("FAC")
	if err != nil {
		fmt.Println("Erreur facturation :", err)
		return
	}

	for {
		fmt.Println("\n1. Créer un compte (ID auto) | 2. Émettre une facture | 3. Désactiver un compte | 4. Lire factures.json | 0. Quitter")
		fmt.Print("Choix : ")

		var choix int
		if _, err := fmt.Scanln(&choix); err != nil {
			fmt.Println("Entrée invalide")
			continue
		}

		switch choix {
		case 0:
			return
		case 1:
			var nom, tel, mdp string
			fmt.Print("Nom Tel MotDePasse : ")
			if _, err := fmt.Scanln(&nom, &tel, &mdp); err != nil {
				fmt.Println("Saisie invalide :", err)
				continue
			}
			c, err := gestion.NouveauCompte(nom, tel, mdp, false)
			if err != nil {
				fmt.Println("Erreur: ", err)
				continue
			}
			comptes = append(comptes, c)
			fmt.Printf("Compte créé avec ID auto : %s (%s)\n", c.ID, c.Telephone)
		case 2:
			var montant int64
			fmt.Print("Montant FCFA : ")
			if _, err := fmt.Scanln(&montant); err != nil {
				fmt.Println("Montant invalide :", err)
				continue
			}
			f, err := facturation.EmettreFacture(admin, montant)
			if err != nil {
				fmt.Println("Erreur :", err)
				continue
			}
			fmt.Printf("Émise : %s -> %s (%s)\n", f.Numero, f.MontantFormate, f.MontantEnLettres)
		case 3:
			var cibleID string
			fmt.Print("ID du compte à désactiver (ex. c-2) : ")
			if _, err := fmt.Scanln(&cibleID); err != nil {
				continue
			}
			cible := gestion.TrouverCompteParId(comptes, cibleID)
			if cible == nil {
				fmt.Println("Compte introuvable")
				continue
			}
			if err := cible.DesactiverCompte(admin); err != nil {
				fmt.Println("Erreur :", err)
			} else {
				fmt.Println("Compte désactivé :", cible.ID)
			}
		case 4:
			data, err := os.ReadFile("factures.json")
			if err != nil {
				fmt.Println("Erreur lecture :", err)
				continue
			}
			fmt.Println(string(data))
		default:
			fmt.Println("Option inconnue")
		}
	}
}