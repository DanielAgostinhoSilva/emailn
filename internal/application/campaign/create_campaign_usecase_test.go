package campaign

import (
	"context"
	"emailn/internal/commons/application"
	"emailn/internal/commons/domain"
	"emailn/internal/domain/campaign"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type CreateCampaignUseCaseSuite struct {
	suite.Suite
	ctx        context.Context
	repository *RepositoryMock
	useCase    *CreateCampaignUseCase
}

// Roda antes de cada teste: mock e caso de uso novos, sem expectativas de testes anteriores
func (s *CreateCampaignUseCaseSuite) SetupTest() {
	s.ctx = context.Background()
	s.repository = new(RepositoryMock)
	useCase, err := NewCreateCampaignUseCase(s.repository)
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
	useCase, err := NewCreateCampaignUseCase(nil)

	s.Nil(useCase)
	s.EqualError(err, "repository is required")
}

func TestCreateCampaignUseCaseSuite(t *testing.T) {
	suite.Run(t, new(CreateCampaignUseCaseSuite))
}
