package db

import "idea_app/models"

func CreateIdea(idea *models.Idea) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.CreateIdea(idea)
}

func GetAllIdeas() ([]*models.Idea, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetAllIdeas()
}

func GetIdeaByID(id string) (*models.Idea, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetIdeaByID(id)
}

func UpdateIdea(idea *models.Idea) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.UpdateIdea(idea)
}

func DeleteIdea(id string) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.DeleteIdea(id)
}
