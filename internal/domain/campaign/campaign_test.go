package campaign

import (
	"emailn/internal/commons/domain"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
)

type CampaignSuite struct {
	suite.Suite
}

func (s *CampaignSuite) TestNewCampaignIsValid() {
	before := time.Now()
	campaign, err := NewCampaign("Campaign A", []string{"a@example.com", "b@example.com"}, "Hello")
	after := time.Now()

	s.Require().NoError(err)
	s.Require().NotNil(campaign)
	_, uuidErr := uuid.Parse(campaign.id.Value())
	s.NoError(uuidErr)
	s.Equal("Campaign A", campaign.name.Value())
	s.Require().Len(campaign.contacts, 2)
	s.Equal("a@example.com", campaign.contacts[0].Value())
	s.Equal("b@example.com", campaign.contacts[1].Value())
	s.Equal("Hello", campaign.content.Value())
	s.False(campaign.createdAt.Before(before))
	s.False(campaign.createdAt.After(after))
	s.Equal(time.UTC, campaign.createdAt.Location())
	s.Equal(campaign.createdAt, campaign.updatedAt)
}

func (s *CampaignSuite) TestNewCampaignRejectsInvalidValues() {
	tests := []struct {
		name         string
		campaignName string
		contacts     []string
		content      string
		error        string
	}{
		{"name", "Ca", nil, "Hello", "campaign.name: name cannot be shorter than 3 characters"},
		{"contact", "Campaign A", []string{"a@example.com", "invalid"}, "Hello", "campaign.contacts[1]: contact must be a valid email address"},
		{"nil contacts", "Campaign A", nil, "Hello", "campaign.contacts: at least one contact is required"},
		{"empty contacts", "Campaign A", []string{}, "Hello", "campaign.contacts: at least one contact is required"},
		{"duplicate contact", "Campaign A", []string{"a@example.com", "b@example.com", "a@example.com"}, "Hello", "campaign.contacts[2]: duplicate contact"},
		{"duplicate contact ignoring case", "Campaign A", []string{"a@example.com", "A@Example.com"}, "Hello", "campaign.contacts[1]: duplicate contact"},
		{"content", "Campaign A", []string{"a@example.com"}, "", "campaign.content: email content is required"},
	}
	for _, test := range tests {
		s.Run(test.name, func() {
			campaign, err := NewCampaign(test.campaignName, test.contacts, test.content)
			s.Nil(campaign)
			s.Require().EqualError(err, test.error)
			s.ErrorIs(err, domain.ErrValidation)
		})
	}
}

func (s *CampaignSuite) TestRestoreCampaignIsValid() {
	id := uuid.NewString()
	createdAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	campaign, err := RestoreCampaign(id, "Campaign A", []string{"a@example.com"}, "Hello", createdAt, updatedAt)

	s.Require().NoError(err)
	s.Require().NotNil(campaign)
	s.Equal(id, campaign.id.Value())
	s.Equal("Campaign A", campaign.name.Value())
	s.Require().Len(campaign.contacts, 1)
	s.Equal("a@example.com", campaign.contacts[0].Value())
	s.Equal("Hello", campaign.content.Value())
	s.Equal(createdAt, campaign.createdAt)
	s.Equal(updatedAt, campaign.updatedAt)
}

func (s *CampaignSuite) TestRestoreCampaignAcceptsUpdatedAtEqualToCreatedAt() {
	createdAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	campaign, err := RestoreCampaign(uuid.NewString(), "Campaign A", []string{"a@example.com"}, "Hello", createdAt, createdAt)

	s.Require().NoError(err)
	s.NotNil(campaign)
}

func (s *CampaignSuite) TestRestoreCampaignConvertsDatesToUTC() {
	loc := time.FixedZone("BRT", -3*60*60)
	createdAt := time.Date(2024, 1, 1, 9, 0, 0, 0, loc)

	campaign, err := RestoreCampaign(uuid.NewString(), "Campaign A", []string{"a@example.com"}, "Hello", createdAt, createdAt)

	s.Require().NoError(err)
	s.Equal(time.UTC, campaign.createdAt.Location())
	s.Equal(time.UTC, campaign.updatedAt.Location())
	s.True(campaign.createdAt.Equal(createdAt))
}

func (s *CampaignSuite) TestRestoreCampaignRejectsInvalidValues() {
	createdAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	validID := uuid.NewString()
	validContacts := []string{"a@example.com"}
	tests := []struct {
		name         string
		id           string
		campaignName string
		contacts     []string
		content      string
		updatedAt    time.Time
		error        string
	}{
		{"empty id", "", "Campaign A", validContacts, "Hello", createdAt, "campaign.id: id is required"},
		{"name", validID, "Ca", validContacts, "Hello", createdAt, "campaign.name: name cannot be shorter than 3 characters"},
		{"contact", validID, "Campaign A", []string{"a@example.com", "invalid"}, "Hello", createdAt, "campaign.contacts[1]: contact must be a valid email address"},
		{"nil contacts", validID, "Campaign A", nil, "Hello", createdAt, "campaign.contacts: at least one contact is required"},
		{"empty contacts", validID, "Campaign A", []string{}, "Hello", createdAt, "campaign.contacts: at least one contact is required"},
		{"duplicate contact ignoring case", validID, "Campaign A", []string{"a@example.com", "A@Example.com"}, "Hello", createdAt, "campaign.contacts[1]: duplicate contact"},
		{"content", validID, "Campaign A", validContacts, "", createdAt, "campaign.content: email content is required"},
		{"updatedAt before createdAt", validID, "Campaign A", validContacts, "Hello", createdAt.Add(-time.Second), "campaign.updatedAt: cannot be before createdAt"},
	}
	for _, test := range tests {
		s.Run(test.name, func() {
			campaign, err := RestoreCampaign(test.id, test.campaignName, test.contacts, test.content, createdAt, test.updatedAt)
			s.Nil(campaign)
			s.Require().EqualError(err, test.error)
			s.ErrorIs(err, domain.ErrValidation)
		})
	}
}

func TestCampaignSuite(t *testing.T) {
	suite.Run(t, new(CampaignSuite))
}
