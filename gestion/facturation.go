package gestion

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Demetrius-ch/go-fcfa/money"
)

const fichierSequence = "factures_sed.txt"
const fichierFacture = "factures.json"
type Facture struct {
	Numero string `json:"numero"`
	EmetteurID string `json:"emetteur_id"`
	EmmetteurNom string `json:"emetteur_nom"`
	Montant int64 `json:"montant"`
	MontantFormate string `json:"montant_formate"`
	MontantEnLettres string `json:"montant_en_lettres"`
	Statut string `json:"statut"`


}

type ServiceFacturation struct {
	prefixe string
	compteur int
	factures []Facture
}

func NouveauServiceFacturation(prefixe string) (*ServiceFacturation, error) {
	if strings.TrimSpace(prefixe) == "" {
		return nil, errors.New("Le préfixe de facture est obligatoire")
	}
	s := &ServiceFacturation{
		prefixe: strings.ToUpper(strings.TrimSpace(prefixe)),
	}
	if err := s.chargerEtat(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *ServiceFacturation) chargerEtat() error {
	dataSeq, err := os.ReadFile(fichierSequence)

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("lecture séquence : %w", err)
		}
	} else if contenu := strings.TrimSpace(string(dataSeq)) ; contenu != "" {
		val, convErr := strconv.Atoi(contenu)

		if convErr != nil {
			return fmt.Errorf("séquence corrompue : %w", convErr)
		}
		s.compteur = val
	}
	dataFactures, err := os.ReadFile(fichierFacture)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("lecture factures !: %w", err)
		}
		return nil
	}
	if len(strings.TrimSpace(string(dataFactures))) > 0{
		if err := json.Unmarshal(dataFactures, &s.factures); err != nil {
			return fmt.Errorf("décodage factures : %w",err)
		}
	}
	return nil
}

func (s *ServiceFacturation) sauvegarderEtat() error {
	
	seqBytes := []byte(strconv.Itoa(s.compteur))

	if err := os.WriteFile(fichierSequence, seqBytes, 0o600); err != nil {
		return fmt.Errorf("écriture séquence : %w", err)
	}

	

	data, err := json.MarshalIndent(s.factures, "", " ")
	if err != nil {
		return fmt.Errorf("encodage factures : %w",err)
	}

	if err := os.WriteFile(fichierFacture, data, 0o600); err != nil {
		return fmt.Errorf("écriture factures : %w", err)
	}
	return nil
}

func (s *ServiceFacturation) EmettreFacture(emetteur *Compte, montant int64) (*Facture, error) {
	if s == nil {
		return nil, errors.New("service de facturation non initialisé")
	}
	
	if emetteur == nil || !emetteur.actif || !emetteur.estAdmin {
		return nil, errors.New("seul administrateur actif peut émettre")
	}
	if montant <=0 {
		return nil, errors.New("le montant doit être supérieur à 0")
	}
	s.compteur++
	numero := fmt.Sprintf("%s-%04d",s.prefixe, s.compteur)

	facture := Facture{
		Numero: numero,
		EmetteurID: emetteur.ID,
		EmmetteurNom: emetteur.Nom,
		Montant: montant,
		MontantFormate: money.Format(montant),
		MontantEnLettres: money.ToWords(montant),
		Statut: "EMISE",
	}
	s.factures = append(s.factures, facture)

	if err := s.sauvegarderEtat(); err != nil {
		return nil, err
	}

	return &facture, nil

}

func (s *ServiceFacturation) AnnulerFacture(numero string, acteur *Compte) error {
	if s == nil {
		return errors.New("service de facturation non initialisé")
	}
	if acteur == nil || acteur.actif || !acteur.estAdmin {
		return errors.New("seul un administrateur peut annuler une facture")

	}
	for i:= range s.factures {
		if s.factures[i].Numero == numero {
			if s.factures[i].Statut == "ANNULEE" {
				return errors.New("la facture est déjà annulée.")
			}
			s.factures[i].Statut ="ANNULEE"
			return s.sauvegarderEtat()
		}
		
	}
	return errors.New("facture introuvable")
}

func (s *ServiceFacturation) Factures() []Facture {
	copie := make([]Facture, len(s.factures))
	copy(copie, s.factures)

	return copie
}