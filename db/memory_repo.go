package db

import "idea_app/models"

func CreateMemory(m *models.Memory) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.CreateMemory(m)
}

func GetAllMemories() ([]*models.Memory, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetAllMemories()
}

func GetMemoryByID(id string) (*models.Memory, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetMemoryByID(id)
}

func UpdateMemory(m *models.Memory) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.UpdateMemory(m)
}

func DeleteMemory(id string) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.DeleteMemory(id)
}
