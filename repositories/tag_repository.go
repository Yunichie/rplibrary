package repositories

import (
	"rplibrary/config"
	"rplibrary/models"
)

func CreateTag(tag *models.Tag) error {
	return config.DB.Create(tag).Error
}

func FindAllTags() ([]models.Tag, error) {
	var tags []models.Tag
	err := config.DB.Find(&tags).Error
	return tags, err
}

func FindTagByID(id string) (*models.Tag, error) {
	var tag models.Tag
	err := config.DB.Where("id = ?", id).First(&tag).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func FindTagsByIDs(ids []string) ([]models.Tag, error) {
	var tags []models.Tag
	err := config.DB.Where("id IN ?", ids).Find(&tags).Error
	return tags, err
}

func UpdateTag(tag *models.Tag) error {
	return config.DB.Save(tag).Error
}

func DeleteTag(id string) error {
	return config.DB.Where("id = ?", id).Delete(&models.Tag{}).Error
}
