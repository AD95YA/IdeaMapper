package db

import "idea_app/models"

func CreateMetaData(m *models.MetaData) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.CreateMetaData(m)
}

// CreateNote is an alias for CreateMetaData for backward compatibility.
func CreateNote(m *models.MetaData) error {
	return CreateMetaData(m)
}

func GetMetaDataForParent(parentID string, parentType string) ([]*models.MetaData, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetMetaDataForParent(parentID, parentType)
}

func GetMetaDataByID(id string) (*models.MetaData, error) {
	p, err := getProvider()
	if err != nil {
		return nil, err
	}
	return p.GetMetaDataByID(id)
}

// GetNoteByID is an alias for GetMetaDataByID for backward compatibility.
func GetNoteByID(id string) (*models.MetaData, error) {
	return GetMetaDataByID(id)
}

func UpdateMetaData(m *models.MetaData) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.UpdateMetaData(m)
}

func DeleteMetaData(id string) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.DeleteMetaData(id)
}

// DeleteNote is an alias for DeleteMetaData for backward compatibility.
func DeleteNote(id string) error {
	return DeleteMetaData(id)
}

func AddAttachment(metadataID, path string, isPhoto bool, attachID string) error {
	p, err := getProvider()
	if err != nil {
		return err
	}
	return p.AddAttachment(metadataID, path, isPhoto, attachID)
}
