package db

import (
	"identity/internal/domain"
)

func (repo *Repository) CreateUser(user domain.User) (domain.User, error) {
	err := repo.client.Create(&user).Error
	return user, err
}

func (repo *Repository) GetByID(id int) (*domain.User, error) {
	var user domain.User
	err := repo.client.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo *Repository) GetUser(userID int) (domain.UserResp, error) {
	var user domain.UserResp
	if err := repo.client.Model(&domain.User{}).Where("id = ?", userID).First(&user).Error; err != nil {
		return domain.UserResp{}, err
	}
	return user, nil
}

func (repo *Repository) ListUsers(offset, limit int) ([]domain.UserResp, int, error) {
	var users []domain.UserResp
	var total int64

	if err := repo.client.Model(&domain.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := repo.client.Model(&domain.User{}).Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, int(total), nil
}
