package service

import (
	"fmt"
	"log"

	"vehicle-telematics-api/internal/models"
	"vehicle-telematics-api/internal/repository"

	"github.com/go-playground/validator/v10"
)

// GPSService defines the interface for GPS business logic
type GPSService interface {
	ProcessGPSPing(req *models.GPSPingRequest) (int64, error)
	ProcessGPSPingBatch(reqs []*models.GPSPingRequest) ([]int64, error)
}

// gpsService implements GPSService
type gpsService struct {
	repo     repository.GPSRepository
	validate *validator.Validate
}

// NewGPSService creates a new GPS service instance
func NewGPSService(repo repository.GPSRepository) GPSService {
	return &gpsService{
		repo:     repo,
		validate: validator.New(),
	}
}

// ProcessGPSPing validates and stores a GPS ping
func (s *gpsService) ProcessGPSPing(req *models.GPSPingRequest) (int64, error) {
	// Validate the request
	if err := s.validate.Struct(req); err != nil {
		log.Printf("Validation failed: %v", err)
		return 0, fmt.Errorf("validation failed: %w", err)
	}

	// Convert to database model
	ping := req.ToGPSPing()

	// Store in database
	id, err := s.repo.InsertGPSPing(ping)
	if err != nil {
		log.Printf("Failed to store GPS ping: %v", err)
		return 0, fmt.Errorf("failed to store GPS ping: %w", err)
	}

	log.Printf("Successfully stored GPS ping with ID: %d", id)
	return id, nil
}

// ProcessGPSPingBatch validates and stores multiple GPS pings
func (s *gpsService) ProcessGPSPingBatch(reqs []*models.GPSPingRequest) ([]int64, error) {
	if len(reqs) == 0 {
		return nil, fmt.Errorf("batch cannot be empty")
	}

	ids := make([]int64, 0, len(reqs))

	for i, req := range reqs {
		// Validate each request
		if err := s.validate.Struct(req); err != nil {
			log.Printf("Validation failed for ping %d: %v", i, err)
			return nil, fmt.Errorf("validation failed for ping %d: %w", i, err)
		}

		// Convert to database model
		ping := req.ToGPSPing()

		// Store in database
		id, err := s.repo.InsertGPSPing(ping)
		if err != nil {
			log.Printf("Failed to store GPS ping %d: %v", i, err)
			return nil, fmt.Errorf("failed to store GPS ping %d: %w", i, err)
		}

		ids = append(ids, id)
	}

	log.Printf("Successfully stored %d GPS pings", len(ids))
	return ids, nil
}
