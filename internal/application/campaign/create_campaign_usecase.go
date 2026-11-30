package campaign

import (
	"context"
	"emailn/internal/commons/application"
	"emailn/internal/domain/campaign"
	"errors"
	"fmt"
	"log/slog"
)

var _ application.Executor[Input, Output] = (*CreateCampaignUseCase)(nil)

type Input struct {
	Name     string
	Contacts []string
	Content  string
}

// LogValue define como o Input aparece nos logs. Contatos (e-mails) são dados
// pessoais e o conteúdo pode ser grande: registramos apenas quantidades.
func (in Input) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("name", in.Name),
		slog.Int("contacts_count", len(in.Contacts)),
		slog.Int("content_length", len(in.Content)),
	)
}

type Output struct {
	ID string
}

type CreateCampaignUseCase struct {
	repository campaign.Repository
	logger     *slog.Logger
}

// NewCreateCampaignUseCase cria o caso de uso. Os logs técnicos (início, fim, erros)
// ficam no decorator application.WithLogging; aqui só o evento de negócio.
func NewCreateCampaignUseCase(repository campaign.Repository, logger *slog.Logger) (*CreateCampaignUseCase, error) {
	if repository == nil {
		return nil, errors.New("repository is required")
	}
	if logger == nil {
		return nil, errors.New("logger is required")
	}
	return &CreateCampaignUseCase{
		repository: repository,
		logger:     logger.With("use_case", "CreateCampaign"),
	}, nil
}

func (c *CreateCampaignUseCase) Execute(ctx context.Context, input Input) (Output, error) {
	newCampaign, err := campaign.NewCampaign(input.Name, input.Contacts, input.Content)
	if err != nil {
		return Output{}, fmt.Errorf("creating campaign: %w", err)
	}
	if err := c.repository.Save(ctx, newCampaign); err != nil {
		return Output{}, fmt.Errorf("saving campaign: %w", application.NewInfrastructureError(err))
	}
	c.logger.InfoContext(ctx, "campaign created",
		"campaign_id", newCampaign.Id().Value(),
		"contacts_count", len(newCampaign.Contacts()),
	)
	return Output{ID: newCampaign.Id().Value()}, nil
}
