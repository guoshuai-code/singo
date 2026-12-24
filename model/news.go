package model

import (
	"time"

	"gorm.io/gorm"
)

type News struct {
	gorm.DB
	ID        int       `json:"id" gorm:"primaryKey"`
	UserId    int       `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Status    int       `json:"status"`
}

func (News) TableName() string {
	return "news"
}

func (news *News) CreateNews() error {
	result := DB.Create(&news)
	return result.Error
}

func GetDetail(ID int) News {
	var news News
	DB.Where("id = ?", ID).First(&news)
	return news
}

func UpdateNew(news *News) error {

	Detail := DB.Where("id = ?", news.ID).First(&news)

	if Detail.Error != nil {
		return Detail.Error
	}

	result := DB.Save(&news)
	return result.Error
}

func DeleteNewsById(news *News) error {
	result := DB.Where("id= ?", news.ID).First(&news)
	if result.Error != nil {
		return result.Error
	}
	deleteInfo := DB.Where("id= ?", news.ID).Delete(&news)
	return deleteInfo.Error
}
