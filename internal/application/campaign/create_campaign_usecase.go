package campaign

import (
	"context"
	"emailn/internal/commons/application"
	"emailn/internal/domain/campaign"
	"errors"
	"fmt"
)

type Input struct {
	Name     string
	Contacts []string
	Content  string
}

type Output struct {
	ID string
}

type CreateCampaignUseCase struct {
	repository campaign.Repository
}

func NewCreateCampaignUseCase(repository campaign.Repository) (*CreateCampaignUseCase, error) {
	if repository == nil {
		return nil, errors.New("repository is required")
	}
	return &CreateCampaignUseCase{repository: repository}, nil
}

func (c *CreateCampaignUseCase) Execute(ctx context.Context, input Input) (Output, error) {
	newCampaign, err := campaign.NewCampaign(input.Name, input.Contacts, input.Content)
	if err != nil {
		return Output{}, fmt.Errorf("creating campaign: %w", err)
	}
	if err := c.repository.Save(ctx, newCampaign); err != nil {
		return Output{}, fmt.Errorf("saving campaign: %w", application.NewInfrastructureError(err))
	}
	return Output{ID: newCampaign.Id().Value()}, nil
}
