package service

import (
	"draftkit/internal/domain"
	"draftkit/internal/repository"

	"github.com/gosimple/slug"
)

type PostService interface {
	CreateDraft(post *domain.Post) error
	UpdateDraft(id uint, post *domain.Post) (*domain.Post, error)
	GetPublishedBySlug(slug string) (*domain.Post, error)
	ListPublished() ([]domain.Post, error)
	Publish(id uint) error
	Delete(id uint) error
}

type postService struct {
	repo repository.PostRepository
}

func NewPostService(repo repository.PostRepository) PostService {
	return &postService{repo: repo}
}

func (s *postService) CreateDraft(post *domain.Post) error {
	post.Slug = slug.Make(post.Title)
	post.Published = false
	return s.repo.Create(post)
}

func (s *postService) UpdateDraft(id uint, updatedPost *domain.Post) (*domain.Post, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	existing.Title = updatedPost.Title
	existing.Content = updatedPost.Content
	// Regenerate slug as title might have changed
	existing.Slug = slug.Make(existing.Title)
	
	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *postService) GetPublishedBySlug(slug string) (*domain.Post, error) {
	return s.repo.FindBySlug(slug)
}

func (s *postService) ListPublished() ([]domain.Post, error) {
	return s.repo.FindAllPublished()
}

func (s *postService) Publish(id uint) error {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	post.Published = true
	return s.repo.Update(post)
}

func (s *postService) Delete(id uint) error {
	return s.repo.Delete(id)
}
