package campaign

import (
	"bytes"
	"context"
	"emailn/internal/commons/application"
	"emailn/internal/commons/domain"
	"emailn/internal/domain/campaign"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type CreateCampaignUseCaseSuite struct {
	suite.Suite
	ctx        context.Context
	repository *RepositoryMock
	logs       *bytes.Buffer
	useCase    *CreateCampaignUseCase
}

// Roda antes de cada teste: mock, logs e caso de uso novos, sem resíduos de testes anteriores
func (s *CreateCampaignUseCaseSuite) SetupTest() {
	s.ctx = context.Background()
	s.repository = new(RepositoryMock)
	s.logs = new(bytes.Buffer)
	logger := slog.New(slog.NewJSONHandler(s.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	useCase, err := NewCreateCampaignUseCase(s.repository, logger)
	s.Require().NoError(err)
	s.useCase = useCase
}

// Roda depois de cada teste: falha se alguma chamada esperada não aconteceu
func (s *CreateCampaignUseCaseSuite) TearDownTest() {
	s.repository.AssertExpectations(s.T())
}

func (s *CreateCampaignUseCaseSuite) validInput() Input {
	return Input{
		Name:     "Campaign A",
		Contacts: []string{"a@example.com", "b@example.com"},
		Content:  "Hello",
	}
}

// logEntries devolve as linhas de log JSON gravadas durante o teste
func (s *CreateCampaignUseCaseSuite) logEntries() []map[string]any {
	var entries []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(s.logs.String()), "\n") {
		if line == "" {
			continue
		}
		var entry map[string]any
		s.Require().NoError(json.Unmarshal([]byte(line), &entry))
		entries = append(entries, entry)
	}
	return entries
}

func (s *CreateCampaignUseCaseSuite) logMessages() []string {
	var messages []string
	for _, entry := range s.logEntries() {
		messages = append(messages, entry["msg"].(string))
	}
	return messages
}

func (s *CreateCampaignUseCaseSuite) TestShouldCreateNewValidCampaign() {
	input := s.validInput()
	var saved *campaign.Campaign
	s.repository.
		On("Save", s.ctx, mock.MatchedBy(func(c *campaign.Campaign) bool {
			return c.Name().Value() == input.Name &&
				len(c.Contacts()) == len(input.Contacts) &&
				c.Contacts()[0].Value() == input.Contacts[0] &&
				c.Contacts()[1].Value() == input.Contacts[1] &&
				c.Content().Value() == input.Content
		})).
		Run(func(args mock.Arguments) { saved = args.Get(1).(*campaign.Campaign) }).
		Return(nil).
		Once()

	output, err := s.useCase.Execute(s.ctx, input)

	s.Require().NoError(err)
	s.Require().NotNil(saved)
	s.NotEmpty(output.ID)
	s.Equal(saved.Id().Value(), output.ID)
}

func (s *CreateCampaignUseCaseSuite) TestShouldLogOnlyCampaignCreatedEvent() {
	// Os logs técnicos (início, fim, erros) são do decorator application.WithLogging;
	// o caso de uso registra apenas o evento de negócio, mesmo com o logger em debug.
	input := s.validInput()
	s.repository.On("Save", s.ctx, mock.Anything).Return(nil).Once()

	output, err := s.useCase.Execute(s.ctx, input)

	s.Require().NoError(err)
	s.Require().Equal([]string{"campaign created"}, s.logMessages())
	created := s.logEntries()[0]
	s.Equal("INFO", created["level"])
	s.Equal("CreateCampaign", created["use_case"])
	s.Equal(output.ID, created["campaign_id"])
	s.EqualValues(len(input.Contacts), created["contacts_count"])
}

func (s *CreateCampaignUseCaseSuite) TestShouldNotLogWhenCreationFails() {
	s.repository.On("Save", s.ctx, mock.Anything).Return(errors.New("database unavailable")).Once()

	_, err := s.useCase.Execute(s.ctx, s.validInput())

	s.Require().Error(err)
	s.Empty(s.logMessages())
}

func (s *CreateCampaignUseCaseSuite) TestInputLogValueHidesContactsAndContent() {
	input := s.validInput()
	input.Content = "secret campaign body"
	logger := slog.New(slog.NewJSONHandler(s.logs, nil))

	logger.Info("input", "input", input)

	s.Require().Len(s.logEntries(), 1)
	s.Equal(map[string]any{
		"name":           input.Name,
		"contacts_count": float64(len(input.Contacts)),
		"content_length": float64(len(input.Content)),
	}, s.logEntries()[0]["input"])
	for _, contact := range input.Contacts {
		s.NotContains(s.logs.String(), contact)
	}
	s.NotContains(s.logs.String(), input.Content)
}

func (s *CreateCampaignUseCaseSuite) TestShouldNotSaveWhenInputIsInvalid() {
	input := s.validInput()
	input.Name = "Ca"

	output, err := s.useCase.Execute(s.ctx, input)

	s.Require().EqualError(err, "creating campaign: campaign.name: name cannot be shorter than 3 characters")
	s.ErrorIs(err, domain.ErrValidation)
	s.NotErrorIs(err, application.ErrInfrastructure)
	s.Empty(output.ID)
	s.repository.AssertNotCalled(s.T(), "Save", mock.Anything, mock.Anything)
}

func (s *CreateCampaignUseCaseSuite) TestShouldReturnErrorWhenRepositoryFails() {
	repositoryErr := errors.New("database unavailable")
	s.repository.
		On("Save", s.ctx, mock.AnythingOfType("*campaign.Campaign")).
		Return(repositoryErr).
		Once()

	output, err := s.useCase.Execute(s.ctx, s.validInput())

	s.Require().ErrorIs(err, repositoryErr)
	s.EqualError(err, "saving campaign: database unavailable")
	s.ErrorIs(err, application.ErrInfrastructure)
	s.NotErrorIs(err, domain.ErrDomain)
	s.Empty(output.ID)
}

func (s *CreateCampaignUseCaseSuite) TestNewCreateCampaignUseCaseRejectsNilRepository() {
	useCase, err := NewCreateCampaignUseCase(nil, slog.New(slog.DiscardHandler))

	s.Nil(useCase)
	s.EqualError(err, "repository is required")
}

func (s *CreateCampaignUseCaseSuite) TestNewCreateCampaignUseCaseRejectsNilLogger() {
	useCase, err := NewCreateCampaignUseCase(s.repository, nil)

	s.Nil(useCase)
	s.EqualError(err, "logger is required")
}

func TestCreateCampaignUseCaseSuite(t *testing.T) {
	suite.Run(t, new(CreateCampaignUseCaseSuite))
}
