package gestion

import (
	"errors"
	"fmt"

	"github.com/Demetrius-ch/go-fcfa/phone"
)

type Compte struct {
	ID string
	Nom string
	Telephone string
	motDePasse string
	actif bool 
	estAdmin bool
	
}
const minMotDePasse = 8
var dernierIDCompte int

func (c *Compte) VerifierMotDePasse(candidat string) bool {
	if c== nil || !c.actif {
		return false
	}
	return c.motDePasse == candidat
}

func (c *Compte) ChangerMotDePasse(ancien, nouveau string) error {
	if c== nil || !c.actif {
		return errors.New("compte inactif ou invalide")
	}
	if c.motDePasse != ancien {
		return errors.New("acnien mot de passe incorrect")
	}
	if len(nouveau) < minMotDePasse {
		return fmt.Errorf("le nouveau mot de passe doit contenir au moins %d caractères", minMotDePasse)
	}
	c.motDePasse = nouveau
	return nil
}

func (c *Compte) PromouvoirAdmin(par *Compte) error {
	if c == nil {
		return errors.New("compte cible invalide")
	}
	if par == nil || !par.actif || !par.estAdmin {
		return errors.New("action réservée à un administrateur actif")
	}
	c.estAdmin = true
	return  nil
}


func NouveauCompte(nom, tel, motDePasse string, estAdmin bool) (*Compte, error) {

	if  nom =="" || tel =="" || motDePasse ==""{
		return nil, errors.New("le champ id,nom, tel, mot de passe sont obligatoires")

	}
	if len(motDePasse) < minMotDePasse {
		return nil, errors.New("La longeur de mot doit être minimum 8")
	}
	n, err := phone.Parse(tel, "CF")
	if err != nil {
		return nil, err
	}
		dernierIDCompte++
		id := fmt.Sprintf("c-%d", dernierIDCompte)
		
	return &Compte{
		ID: id,
		Nom: nom,
		Telephone: n.E164,
		motDePasse: motDePasse,
		estAdmin: estAdmin,
		actif: true,
	}, nil

}
func (c *Compte) EstActif() bool {
	return c != nil && c.actif
}
func (c *Compte) EstAdmin() bool{
	return c != nil && c.estAdmin



}

func (c *Compte) DesactiverCompte (par *Compte) error {
	if c == nil {
		return errors.New("Compte cible invalide")
	}

	
	if par == nil || !par.actif || !par.estAdmin {
		return errors.New("action réservée à un administrateur actif")
	}
	c.actif = false
	return nil
}
func TrouverCompteParId(comptes []*Compte, id string) *Compte {
	for _, c := range comptes {
		if c != nil && c.ID == id {
			return c
		}
	}
	return nil
}

