package db

import "idea_app/models"

func CreateInterLink(link *models.InterLink) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.CreateInterLink(link)
}

func GetInterLinksForSource(sourceID string) ([]*models.InterLink, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetInterLinksForSource(sourceID)
}

func GetAllInterLinks() ([]*models.InterLink, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetAllInterLinks()
}

func DeleteInterLink(id string) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.DeleteInterLink(id)
}
