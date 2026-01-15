package repository

import (
	"draftkit/internal/domain"
	"gorm.io/gorm"
)

type PostRepository interface {
	Create(post *domain.Post) error
	Update(post *domain.Post) error
	FindByID(id uint) (*domain.Post, error)
	FindBySlug(slug string) (*domain.Post, error)
	FindAllPublished() ([]domain.Post, error)
	Delete(id uint) error
}

type postRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(post *domain.Post) error {
	return r.db.Create(post).Error
}

func (r *postRepository) Update(post *domain.Post) error {
	return r.db.Save(post).Error
}

func (r *postRepository) FindByID(id uint) (*domain.Post, error) {
	var post domain.Post
	if err := r.db.First(&post, id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *postRepository) FindBySlug(slug string) (*domain.Post, error) {
	var post domain.Post
	// Requirement: Only published posts are visible publicly (via slug)
	if err := r.db.Where("slug = ? AND published = ?", slug, true).First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *postRepository) FindAllPublished() ([]domain.Post, error) {
	var posts []domain.Post
	// Requirement: Only published posts are visible publicly (list)
	if err := r.db.Where("published = ?", true).Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *postRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Post{}, id).Error
}
