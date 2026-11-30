package campaign

import (
	"context"
	"emailn/internal/domain/campaign"

	"github.com/stretchr/testify/mock"
)

var _ campaign.Repository = (*RepositoryMock)(nil)

type RepositoryMock struct {
	mock.Mock
}

func (m *RepositoryMock) Save(ctx context.Context, c *campaign.Campaign) error {
	return m.Called(ctx, c).Error(0)
}
