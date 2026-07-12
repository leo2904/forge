package inference

import (
	"context"
	"fmt"

	"github.com/leo2904/forge/domain"
)

type DummyService struct{}

func NewDummyService() *DummyService {
	return &DummyService{}
}

func (s *DummyService) Generate(_ context.Context, operation domain.Operation, profile domain.Profile) (string, error) {
	return fmt.Sprintf("dummy[%s]: %s", profile.Name, operation.Input), nil
}
