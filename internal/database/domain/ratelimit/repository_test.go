package ratelimit

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
	"github.com/lucasdillmann/nginx-ignition/internal/database/core/database"
	"github.com/lucasdillmann/nginx-ignition/internal/database/core/testutils"
)

func Test_Repository(t *testing.T) {
	testutils.RunWithMockedDatabases(t, runRepositoryTests)
}

func runRepositoryTests(t *testing.T, db *database.Database) {
	repo := New(db)

	t.Run("Save", func(t *testing.T) {
		t.Run("successfully saves a new rate limit", func(t *testing.T) {
			cmd := newRateLimit()

			err := repo.Save(t.Context(), cmd)
			require.NoError(t, err)

			saved, err := repo.FindByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, cmd.Name, saved.Name)
			assert.Equal(t, cmd.RateLimit, saved.RateLimit)
			assert.Equal(t, cmd.ZoneSizeMB, saved.ZoneSizeMB)
			assert.Equal(t, cmd.RejectionStatusCode, saved.RejectionStatusCode)
		})

		t.Run("successfully updates an existing rate limit", func(t *testing.T) {
			id := uuid.New()
			cmd := newRateLimit()
			cmd.ID = id
			cmd.Name = "Initial Name"
			require.NoError(t, repo.Save(t.Context(), cmd))

			cmd.Name = "Updated Name"
			cmd.Burst = 5
			err := repo.Save(t.Context(), cmd)
			require.NoError(t, err)

			saved, err := repo.FindByID(t.Context(), id)
			require.NoError(t, err)
			assert.Equal(t, "Updated Name", saved.Name)
			assert.Equal(t, 5, saved.Burst)
		})
	})

	t.Run("FindByID", func(t *testing.T) {
		t.Run("returns nil when not exists", func(t *testing.T) {
			saved, err := repo.FindByID(t.Context(), uuid.New())
			require.NoError(t, err)
			assert.Nil(t, saved)
		})
	})

	t.Run("FindPage", func(t *testing.T) {
		t.Run("returns a page filtered by name", func(t *testing.T) {
			prefix := uuid.New().String()
			require.NoError(t, repo.Save(t.Context(), withName(newRateLimit(), prefix+"-one")))
			require.NoError(t, repo.Save(t.Context(), withName(newRateLimit(), prefix+"-two")))

			page, err := repo.FindPage(t.Context(), 0, 10, &prefix, nil)
			require.NoError(t, err)
			assert.GreaterOrEqual(t, page.TotalItems, 2)
		})
	})

	t.Run("InUseByID", func(t *testing.T) {
		t.Run("returns false when not referenced", func(t *testing.T) {
			cmd := newRateLimit()
			require.NoError(t, repo.Save(t.Context(), cmd))

			inUse, err := repo.InUseByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			assert.False(t, inUse)
		})
	})

	t.Run("DeleteByID", func(t *testing.T) {
		t.Run("removes the rate limit", func(t *testing.T) {
			cmd := newRateLimit()
			require.NoError(t, repo.Save(t.Context(), cmd))
			require.NoError(t, repo.DeleteByID(t.Context(), cmd.ID))

			saved, err := repo.FindByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})
	})
}

func withName(rateLimit *ratelimit.RateLimit, name string) *ratelimit.RateLimit {
	rateLimit.Name = name
	return rateLimit
}
