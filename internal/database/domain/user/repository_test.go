package user

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucasdillmann/nginx-ignition/internal/database/core/database"
	"github.com/lucasdillmann/nginx-ignition/internal/database/core/testutils"
)

func Test_Repository(t *testing.T) {
	testutils.RunWithMockedDatabases(t, runRepositoryTests)
}

func Test_Repository_TryCreateInitialUser(t *testing.T) {
	t.Run("successfully creates the first user", func(t *testing.T) {
		testutils.RunWithMockedDatabases(t, func(t *testing.T, db *database.Database) {
			repo := New(db)
			cmd := newUser()

			created, err := repo.TryCreateInitialUser(t.Context(), cmd)
			require.NoError(t, err)
			assert.True(t, created)

			count, err := repo.Count(t.Context())
			require.NoError(t, err)
			assert.Equal(t, 1, count)

			saved, err := repo.FindByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, cmd.Username, saved.Username)
		})
	})

	t.Run("returns false when onboarding already completed", func(t *testing.T) {
		testutils.RunWithMockedDatabases(t, func(t *testing.T, db *database.Database) {
			repo := New(db)
			existing := newUser()
			created, err := repo.TryCreateInitialUser(t.Context(), existing)
			require.NoError(t, err)
			require.True(t, created)

			another := newUser()
			another.ID = uuid.New()
			another.Username = uuid.New().String()

			created, err = repo.TryCreateInitialUser(t.Context(), another)
			require.NoError(t, err)
			assert.False(t, created)

			count, err := repo.Count(t.Context())
			require.NoError(t, err)
			assert.Equal(t, 1, count)
		})
	})

	t.Run("allows only one winner under concurrent creation", func(t *testing.T) {
		testutils.RunWithMockedDatabases(t, func(t *testing.T, db *database.Database) {
			repo := New(db)
			const goroutines = 10
			var successCount int32
			var failureCount int32
			var busyCount int32
			waitGroup := sync.WaitGroup{}
			waitGroup.Add(goroutines)

			for range goroutines {
				go func() {
					defer waitGroup.Done()

					candidate := newUser()
					candidate.ID = uuid.New()
					candidate.Username = uuid.New().String()

					created, err := repo.TryCreateInitialUser(t.Context(), candidate)
					if err != nil {
						if strings.Contains(err.Error(), "SQLITE_BUSY") {
							atomic.AddInt32(&busyCount, 1)
						} else {
							t.Errorf("TryCreateInitialUser returned error: %v", err)
						}
						return
					}

					if created {
						atomic.AddInt32(&successCount, 1)
					} else {
						atomic.AddInt32(&failureCount, 1)
					}
				}()
			}

			waitGroup.Wait()

			assert.Zero(
				t,
				busyCount,
				"every attempt should wait for the write lock instead of failing with SQLITE_BUSY",
			)
			assert.Equal(t, int32(1), successCount)
			assert.Equal(t, int32(goroutines-1), failureCount)

			count, err := repo.Count(t.Context())
			require.NoError(t, err)
			assert.Equal(t, 1, count)
		})
	})
}

func runRepositoryTests(t *testing.T, db *database.Database) {
	repo := New(db)

	t.Run("Save", func(t *testing.T) {
		t.Run("successfully saves a new user", func(t *testing.T) {
			cmd := newUser()

			err := repo.Save(t.Context(), cmd)
			require.NoError(t, err)

			saved, err := repo.FindByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, cmd.Name, saved.Name)
			assert.Equal(t, cmd.Username, saved.Username)
			assert.Equal(t, cmd.PasswordHash, saved.PasswordHash)
			assert.Equal(t, cmd.PasswordSalt, saved.PasswordSalt)
			assert.Equal(t, cmd.Permissions, saved.Permissions)
			assert.Equal(t, cmd.Enabled, saved.Enabled)
			assert.Equal(t, cmd.TOTP, saved.TOTP)
		})

		t.Run("successfully updates an existing user", func(t *testing.T) {
			id := uuid.New()
			cmd := newUser()
			cmd.ID = id
			require.NoError(t, repo.Save(t.Context(), cmd))

			cmd.Name = "Updated User"
			cmd.Enabled = false
			err := repo.Save(t.Context(), cmd)
			require.NoError(t, err)

			saved, err := repo.FindByID(t.Context(), id)
			require.NoError(t, err)
			assert.Equal(t, "Updated User", saved.Name)
			assert.False(t, saved.Enabled)
		})

		t.Run("does not overwrite login lockout state on ordinary updates", func(t *testing.T) {
			cmd := newUser()
			require.NoError(t, repo.Save(t.Context(), cmd))

			_, err := repo.RecordLoginFailure(t.Context(), cmd.ID, 1, time.Now().Add(time.Hour))
			require.NoError(t, err)

			require.NoError(t, repo.Save(t.Context(), cmd))

			saved, err := repo.FindByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			assert.Equal(t, 1, saved.LoginLockout.FailedAttempts)
			require.NotNil(t, saved.LoginLockout.LockedUntil)
		})
	})

	t.Run("FindByUsername", func(t *testing.T) {
		t.Run("returns user by exact username", func(t *testing.T) {
			cmd := newUser()
			require.NoError(t, repo.Save(t.Context(), cmd))

			saved, err := repo.FindByUsername(t.Context(), cmd.Username)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, cmd.ID, saved.ID)
		})

		t.Run("returns nil if not found", func(t *testing.T) {
			saved, err := repo.FindByUsername(t.Context(), "nonexistent")
			require.NoError(t, err)
			assert.Nil(t, saved)
		})
	})

	t.Run("FindPage", func(t *testing.T) {
		t.Run("returns a page of users filtered by name or username", func(t *testing.T) {
			prefix := uuid.New().String()
			names := []string{
				prefix + "Alpha",
				prefix + "Beta",
				prefix + "Gamma",
			}

			for _, name := range names {
				cmd := newUser()
				cmd.ID = uuid.New()
				cmd.Name = name
				cmd.Username = uuid.New().String()
				require.NoError(t, repo.Save(t.Context(), cmd))
			}

			byUsername := newUser()
			byUsername.ID = uuid.New()
			byUsername.Name = "Hidden Name"
			byUsername.Username = prefix + "User"
			require.NoError(t, repo.Save(t.Context(), byUsername))

			other := newUser()
			other.ID = uuid.New()
			other.Name = "Other" + uuid.New().String()
			other.Username = "Other" + uuid.New().String()
			require.NoError(t, repo.Save(t.Context(), other))

			page, err := repo.FindPage(t.Context(), 10, 0, new(prefix))
			require.NoError(t, err)

			assert.GreaterOrEqual(t, page.TotalItems, 4)

			for _, item := range page.Contents {
				found := false
				if strings.Contains(item.Name, prefix) || strings.Contains(item.Username, prefix) {
					found = true
				}
				assert.True(
					t,
					found,
					"Item %s (user: %s) should match %s",
					item.Name,
					item.Username,
					prefix,
				)
			}
		})
	})

	t.Run("IsEnabledByID", func(t *testing.T) {
		t.Run("returns true when enabled", func(t *testing.T) {
			cmd := newUser()
			cmd.Enabled = true
			require.NoError(t, repo.Save(t.Context(), cmd))

			enabled, err := repo.IsEnabledByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			assert.True(t, enabled)
		})

		t.Run("returns false when disabled", func(t *testing.T) {
			cmd := newUser()
			cmd.Enabled = false
			require.NoError(t, repo.Save(t.Context(), cmd))

			enabled, err := repo.IsEnabledByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			assert.False(t, enabled)
		})

		t.Run("returns false when not exists", func(t *testing.T) {
			enabled, err := repo.IsEnabledByID(t.Context(), uuid.New())
			require.NoError(t, err)
			assert.False(t, enabled)
		})
	})

	t.Run("Count", func(t *testing.T) {
		t.Run("returns total user count", func(t *testing.T) {
			initial, err := repo.Count(t.Context())
			require.NoError(t, err)

			cmd := newUser()
			require.NoError(t, repo.Save(t.Context(), cmd))

			cmd2 := newUser()
			cmd2.ID = uuid.New()
			cmd2.Username = uuid.New().String()
			require.NoError(t, repo.Save(t.Context(), cmd2))

			current, err := repo.Count(t.Context())
			require.NoError(t, err)
			assert.Equal(t, initial+2, current)
		})
	})

	t.Run("DeleteByID", func(t *testing.T) {
		t.Run("removes the user", func(t *testing.T) {
			cmd := newUser()
			require.NoError(t, repo.Save(t.Context(), cmd))

			err := repo.DeleteByID(t.Context(), cmd.ID)
			require.NoError(t, err)

			saved, err := repo.FindByID(t.Context(), cmd.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})

		t.Run("also removes the user tokens", func(t *testing.T) {
			cmd := newUser()
			require.NoError(t, repo.Save(t.Context(), cmd))
			token := newAPIToken(cmd)
			require.NoError(t, repo.CreateToken(t.Context(), token))

			require.NoError(t, repo.DeleteByID(t.Context(), cmd.ID))

			saved, err := repo.FindTokenByID(t.Context(), cmd.ID, token.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})

		t.Run("also removes the user sessions", func(t *testing.T) {
			cmd := newUser()
			require.NoError(t, repo.Save(t.Context(), cmd))
			session := newSession(cmd)
			require.NoError(t, repo.SaveSession(t.Context(), session))

			require.NoError(t, repo.DeleteByID(t.Context(), cmd.ID))

			saved, err := repo.FindSession(t.Context(), session.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})
	})

	t.Run("CreateToken", func(t *testing.T) {
		t.Run("persists the token attributes", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			token := newAPIToken(usr)

			err := repo.CreateToken(t.Context(), token)
			require.NoError(t, err)

			saved, err := repo.FindTokenByID(t.Context(), usr.ID, token.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, token.ID, saved.ID)
			assert.Equal(t, usr.ID, saved.UserID)
			assert.Equal(t, token.Name, saved.Name)
			require.NotNil(t, saved.Expiration)
			assert.True(t, saved.CreatedAt.Equal(token.CreatedAt))
		})

		t.Run("supports tokens without expiration", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			token := newAPIToken(usr)
			token.Expiration = nil

			require.NoError(t, repo.CreateToken(t.Context(), token))

			saved, err := repo.FindTokenByID(t.Context(), usr.ID, token.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Nil(t, saved.Expiration)
		})

		t.Run("rejects duplicated names for the same user", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			token := newAPIToken(usr)
			require.NoError(t, repo.CreateToken(t.Context(), token))

			duplicated := newAPIToken(usr)
			duplicated.Name = token.Name

			err := repo.CreateToken(t.Context(), duplicated)
			assert.Error(t, err)
		})

		t.Run("allows the same name for different users", func(t *testing.T) {
			firstUser := newUser()
			require.NoError(t, repo.Save(t.Context(), firstUser))
			secondUser := newUser()
			require.NoError(t, repo.Save(t.Context(), secondUser))

			token := newAPIToken(firstUser)
			require.NoError(t, repo.CreateToken(t.Context(), token))

			another := newAPIToken(secondUser)
			another.Name = token.Name

			require.NoError(t, repo.CreateToken(t.Context(), another))
		})
	})

	t.Run("FindTokensByUserID", func(t *testing.T) {
		t.Run("returns only the tokens owned by the user, ordered by name", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			other := newUser()
			require.NoError(t, repo.Save(t.Context(), other))
			require.NoError(t, repo.CreateToken(t.Context(), newAPIToken(other)))

			second := newAPIToken(usr)
			second.Name = "zeta-token"
			require.NoError(t, repo.CreateToken(t.Context(), second))

			first := newAPIToken(usr)
			first.Name = "alpha-token"
			require.NoError(t, repo.CreateToken(t.Context(), first))

			page, err := repo.FindTokensByUserID(t.Context(), usr.ID, 0, 10, nil)
			require.NoError(t, err)
			assert.Equal(t, 2, page.TotalItems)
			require.Len(t, page.Contents, 2)
			assert.Equal(t, first.ID, page.Contents[0].ID)
			assert.Equal(t, second.ID, page.Contents[1].ID)
		})

		t.Run(
			"returns a single page when there are more tokens than the page size",
			func(t *testing.T) {
				usr := newUser()
				require.NoError(t, repo.Save(t.Context(), usr))

				for _, name := range []string{"a-token", "b-token", "c-token"} {
					token := newAPIToken(usr)
					token.Name = name
					require.NoError(t, repo.CreateToken(t.Context(), token))
				}

				page, err := repo.FindTokensByUserID(t.Context(), usr.ID, 0, 2, nil)
				require.NoError(t, err)
				assert.Equal(t, 3, page.TotalItems)
				assert.Equal(t, 2, page.PageSize)
				assert.Equal(t, 0, page.PageNumber)
				require.Len(t, page.Contents, 2)
				assert.Equal(t, "a-token", page.Contents[0].Name)

				next, err := repo.FindTokensByUserID(t.Context(), usr.ID, 1, 2, nil)
				require.NoError(t, err)
				assert.Equal(t, 3, next.TotalItems)
				require.Len(t, next.Contents, 1)
				assert.Equal(t, "c-token", next.Contents[0].Name)
			},
		)

		t.Run("filters by search terms", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			matching := newAPIToken(usr)
			matching.Name = "production-automation"
			require.NoError(t, repo.CreateToken(t.Context(), matching))

			other := newAPIToken(usr)
			other.Name = "staging-automation"
			require.NoError(t, repo.CreateToken(t.Context(), other))

			searchTerms := "PRODUCTION"
			page, err := repo.FindTokensByUserID(t.Context(), usr.ID, 0, 10, &searchTerms)
			require.NoError(t, err)
			assert.Equal(t, 1, page.TotalItems)
			require.Len(t, page.Contents, 1)
			assert.Equal(t, matching.ID, page.Contents[0].ID)
		})

		t.Run("returns an empty page when the user has no tokens", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			page, err := repo.FindTokensByUserID(t.Context(), usr.ID, 0, 10, nil)
			require.NoError(t, err)
			assert.Equal(t, 0, page.TotalItems)
			assert.Empty(t, page.Contents)
		})
	})

	t.Run("ExistsTokenByName", func(t *testing.T) {
		t.Run("returns true for an existing name", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			token := newAPIToken(usr)
			token.Name = "automation"
			require.NoError(t, repo.CreateToken(t.Context(), token))

			exists, err := repo.ExistsTokenByName(t.Context(), usr.ID, "AUTOMATION")
			require.NoError(t, err)
			assert.True(t, exists)
		})

		t.Run("returns false for an unknown name", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			require.NoError(t, repo.CreateToken(t.Context(), newAPIToken(usr)))

			exists, err := repo.ExistsTokenByName(t.Context(), usr.ID, "unknown")
			require.NoError(t, err)
			assert.False(t, exists)
		})

		t.Run("returns false for a name owned by another user", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			other := newUser()
			require.NoError(t, repo.Save(t.Context(), other))

			token := newAPIToken(other)
			token.Name = "automation"
			require.NoError(t, repo.CreateToken(t.Context(), token))

			exists, err := repo.ExistsTokenByName(t.Context(), usr.ID, "automation")
			require.NoError(t, err)
			assert.False(t, exists)
		})
	})

	t.Run("FindTokenByID", func(t *testing.T) {
		t.Run("returns nil when the token belongs to another user", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			other := newUser()
			require.NoError(t, repo.Save(t.Context(), other))
			token := newAPIToken(other)
			require.NoError(t, repo.CreateToken(t.Context(), token))

			saved, err := repo.FindTokenByID(t.Context(), usr.ID, token.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})

		t.Run("returns nil when not found", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			saved, err := repo.FindTokenByID(t.Context(), usr.ID, uuid.New())
			require.NoError(t, err)
			assert.Nil(t, saved)
		})
	})

	t.Run("DeleteTokenByID", func(t *testing.T) {
		t.Run("removes the token", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			token := newAPIToken(usr)
			require.NoError(t, repo.CreateToken(t.Context(), token))

			err := repo.DeleteTokenByID(t.Context(), usr.ID, token.ID)
			require.NoError(t, err)

			saved, err := repo.FindTokenByID(t.Context(), usr.ID, token.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})

		t.Run("keeps tokens owned by other users", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			other := newUser()
			require.NoError(t, repo.Save(t.Context(), other))
			token := newAPIToken(other)
			require.NoError(t, repo.CreateToken(t.Context(), token))

			require.NoError(t, repo.DeleteTokenByID(t.Context(), usr.ID, token.ID))

			saved, err := repo.FindTokenByID(t.Context(), other.ID, token.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
		})
	})

	t.Run("TryUpdateLastUsedTOTPCode", func(t *testing.T) {
		t.Run("successfully updates on first code", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			ok, err := repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "123456")
			require.NoError(t, err)
			assert.True(t, ok)

			saved, _ := repo.FindByID(t.Context(), usr.ID)
			assert.Equal(t, []string{"123456"}, saved.TOTP.LastUsedCodes)
		})

		t.Run("keeps codes recorded after an earlier read", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			staleState, err := repo.FindByID(t.Context(), usr.ID)
			require.NoError(t, err)

			ok, err := repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "654321")
			require.NoError(t, err)
			assert.True(t, ok)

			staleState.Name = "Updated User"
			require.NoError(t, repo.Save(t.Context(), staleState))

			saved, err := repo.FindByID(t.Context(), usr.ID)
			require.NoError(t, err)
			assert.Equal(t, "Updated User", saved.Name)
			assert.Equal(t, []string{"654321"}, saved.TOTP.LastUsedCodes)

			ok, err = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "654321")
			require.NoError(t, err)
			assert.False(t, ok)
		})

		t.Run("fails on exact replay", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			ok, err := repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "111111")
			require.NoError(t, err)
			assert.True(t, ok)

			ok, err = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "111111")
			require.NoError(t, err)
			assert.False(t, ok)
		})

		t.Run("successfully prepends new unique codes", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			_, _ = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "100001")
			_, _ = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "100002")

			saved, _ := repo.FindByID(t.Context(), usr.ID)
			assert.Equal(t, []string{"100002", "100001"}, saved.TOTP.LastUsedCodes)
		})

		t.Run("fails on replay of older code in history", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			_, _ = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "200001")
			_, _ = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "200002")
			_, _ = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "200003")

			ok, err := repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, "200001")
			require.NoError(t, err)
			assert.False(t, ok)
		})

		t.Run("maintains only the last few codes based on limit", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			codes := []string{"300001", "300002", "300003", "300004", "300005"}
			for _, code := range codes {
				_, _ = repo.TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, code)
			}

			saved, err := repo.FindByID(t.Context(), usr.ID)
			require.NoError(t, err)
			assert.Equal(t, 3, len(saved.TOTP.LastUsedCodes))
			assert.Equal(t, "300005", saved.TOTP.LastUsedCodes[0])
			assert.Equal(t, "300004", saved.TOTP.LastUsedCodes[1])
			assert.Equal(t, "300003", saved.TOTP.LastUsedCodes[2])
		})
	})

	t.Run("SaveSession", func(t *testing.T) {
		t.Run("persists the session attributes", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			session := newSession(usr)

			require.NoError(t, repo.SaveSession(t.Context(), session))

			saved, err := repo.FindSession(t.Context(), session.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, session.ID, saved.ID)
			assert.Equal(t, session.IterationID, saved.IterationID)
			assert.Equal(t, usr.ID, saved.UserID)
			assert.True(t, saved.CreatedAt.Equal(session.CreatedAt))
			assert.True(t, saved.ExpiresAt.Equal(session.ExpiresAt))
		})
	})

	t.Run("FindSession", func(t *testing.T) {
		t.Run("returns nil when not found", func(t *testing.T) {
			saved, err := repo.FindSession(t.Context(), uuid.New())

			require.NoError(t, err)
			assert.Nil(t, saved)
		})
	})

	t.Run("DeleteSession", func(t *testing.T) {
		t.Run("removes the session", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			session := newSession(usr)
			require.NoError(t, repo.SaveSession(t.Context(), session))

			require.NoError(t, repo.DeleteSession(t.Context(), session.ID))

			saved, err := repo.FindSession(t.Context(), session.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})

		t.Run("keeps sessions owned by other users", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			kept := newSession(usr)
			removed := newSession(usr)
			require.NoError(t, repo.SaveSession(t.Context(), kept))
			require.NoError(t, repo.SaveSession(t.Context(), removed))

			require.NoError(t, repo.DeleteSession(t.Context(), removed.ID))

			saved, err := repo.FindSession(t.Context(), kept.ID)
			require.NoError(t, err)
			assert.NotNil(t, saved)
		})
	})

	t.Run("SaveAndDeleteSessions", func(t *testing.T) {
		t.Run("saves the user and removes all of its sessions", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			first := newSession(usr)
			second := newSession(usr)
			require.NoError(t, repo.SaveSession(t.Context(), first))
			require.NoError(t, repo.SaveSession(t.Context(), second))

			usr.Name = "Updated Name"
			require.NoError(t, repo.SaveAndDeleteSessions(t.Context(), usr, nil))

			saved, err := repo.FindByID(t.Context(), usr.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, "Updated Name", saved.Name)

			for _, id := range []uuid.UUID{first.ID, second.ID} {
				session, err := repo.FindSession(t.Context(), id)
				require.NoError(t, err)
				assert.Nil(t, session)
			}
		})

		t.Run("keeps the excepted session and those of other users", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			otherUser := newUser()
			require.NoError(t, repo.Save(t.Context(), otherUser))
			current := newSession(usr)
			other := newSession(usr)
			otherUsersSession := newSession(otherUser)
			require.NoError(t, repo.SaveSession(t.Context(), current))
			require.NoError(t, repo.SaveSession(t.Context(), other))
			require.NoError(t, repo.SaveSession(t.Context(), otherUsersSession))

			require.NoError(t, repo.SaveAndDeleteSessions(t.Context(), usr, &current.ID))

			saved, err := repo.FindSession(t.Context(), current.ID)
			require.NoError(t, err)
			assert.NotNil(t, saved)

			saved, err = repo.FindSession(t.Context(), other.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)

			saved, err = repo.FindSession(t.Context(), otherUsersSession.ID)
			require.NoError(t, err)
			assert.NotNil(t, saved)
		})
	})

	t.Run("RotateSession", func(t *testing.T) {
		t.Run("updates the session with a new iteration", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			session := newSession(usr)
			require.NoError(t, repo.SaveSession(t.Context(), session))

			updated := newSession(usr)
			updated.ID = session.ID
			updated.ExpiresAt = session.ExpiresAt.Add(time.Hour)

			require.NoError(t, repo.RotateSession(t.Context(), updated, session.IterationID))

			saved, err := repo.FindSession(t.Context(), session.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, updated.IterationID, saved.IterationID)
			assert.True(t, saved.ExpiresAt.Equal(updated.ExpiresAt))
			assert.True(t, saved.CreatedAt.Equal(session.CreatedAt))
		})

		t.Run("returns an error when the session no longer exists", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			updated := newSession(usr)

			err := repo.RotateSession(t.Context(), updated, uuid.New())
			require.Error(t, err)

			saved, err := repo.FindSession(t.Context(), updated.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)
		})

		t.Run("returns an error when the session belongs to another user", func(t *testing.T) {
			owner := newUser()
			require.NoError(t, repo.Save(t.Context(), owner))
			otherUser := newUser()
			require.NoError(t, repo.Save(t.Context(), otherUser))

			session := newSession(owner)
			require.NoError(t, repo.SaveSession(t.Context(), session))

			updated := newSession(otherUser)
			updated.ID = session.ID

			err := repo.RotateSession(t.Context(), updated, session.IterationID)
			require.Error(t, err)

			saved, err := repo.FindSession(t.Context(), session.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, session.IterationID, saved.IterationID)
		})

		t.Run("returns an error when the iteration is stale", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			session := newSession(usr)
			require.NoError(t, repo.SaveSession(t.Context(), session))

			updated := newSession(usr)
			updated.ID = session.ID

			err := repo.RotateSession(t.Context(), updated, uuid.New())
			require.Error(t, err)

			saved, err := repo.FindSession(t.Context(), session.ID)
			require.NoError(t, err)
			require.NotNil(t, saved)
			assert.Equal(t, session.IterationID, saved.IterationID)
		})
	})

	t.Run("DeleteExpiredSessions", func(t *testing.T) {
		t.Run("removes only the expired sessions", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))
			expired := newSession(usr)
			expired.ExpiresAt = time.Now().Add(time.Hour * -1)
			active := newSession(usr)
			require.NoError(t, repo.SaveSession(t.Context(), expired))
			require.NoError(t, repo.SaveSession(t.Context(), active))

			require.NoError(t, repo.DeleteExpiredSessions(t.Context()))

			saved, err := repo.FindSession(t.Context(), expired.ID)
			require.NoError(t, err)
			assert.Nil(t, saved)

			saved, err = repo.FindSession(t.Context(), active.ID)
			require.NoError(t, err)
			assert.NotNil(t, saved)
		})
	})

	t.Run("RecordLoginFailure", func(t *testing.T) {
		t.Run("increments failures and locks when reaching the maximum", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			lockout, err := repo.RecordLoginFailure(
				t.Context(),
				usr.ID,
				1,
				time.Now().Add(time.Minute),
			)
			require.NoError(t, err)
			require.NotNil(t, lockout)

			assert.Equal(t, 1, lockout.FailedAttempts)
			require.NotNil(t, lockout.LockedUntil)

			saved, err := repo.FindByID(t.Context(), usr.ID)
			require.NoError(t, err)
			assert.Equal(t, 1, saved.LoginLockout.FailedAttempts)
			require.NotNil(t, saved.LoginLockout.LockedUntil)
		})

		t.Run("increments failures without locking below the maximum", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			lockout, err := repo.RecordLoginFailure(
				t.Context(),
				usr.ID,
				5,
				time.Now().Add(time.Minute),
			)
			require.NoError(t, err)
			require.NotNil(t, lockout)

			assert.Equal(t, 1, lockout.FailedAttempts)
			assert.Nil(t, lockout.LockedUntil)
		})

		t.Run("returns nil when the user does not exist", func(t *testing.T) {
			lockout, err := repo.RecordLoginFailure(t.Context(), uuid.New(), 5, time.Now())
			require.NoError(t, err)
			assert.Nil(t, lockout)
		})
	})

	t.Run("ResetLoginLockout", func(t *testing.T) {
		t.Run("clears the failures and the lock", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			_, err := repo.RecordLoginFailure(t.Context(), usr.ID, 1, time.Now().Add(time.Minute))
			require.NoError(t, err)

			username, err := repo.ResetLoginLockout(t.Context(), usr.ID)
			require.NoError(t, err)
			require.NotNil(t, username)
			assert.Equal(t, usr.Username, *username)

			saved, err := repo.FindByID(t.Context(), usr.ID)
			require.NoError(t, err)
			assert.Equal(t, 0, saved.LoginLockout.FailedAttempts)
			assert.Nil(t, saved.LoginLockout.LockedUntil)
		})

		t.Run("returns the login when the user is already unlocked", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			username, err := repo.ResetLoginLockout(t.Context(), usr.ID)
			require.NoError(t, err)
			require.NotNil(t, username)
			assert.Equal(t, usr.Username, *username)
		})

		t.Run("returns nil when the user does not exist", func(t *testing.T) {
			username, err := repo.ResetLoginLockout(t.Context(), uuid.New())
			require.NoError(t, err)
			assert.Nil(t, username)
		})
	})

	t.Run("ClearExpiredLockout", func(t *testing.T) {
		t.Run(
			"clears the expired lock only when the stored expiry still matches",
			func(t *testing.T) {
				usr := newUser()
				require.NoError(t, repo.Save(t.Context(), usr))

				expired := time.Now().Add(-time.Minute).UTC()
				_, err := repo.RecordLoginFailure(t.Context(), usr.ID, 1, expired)
				require.NoError(t, err)

				cleared, err := repo.ClearExpiredLockout(t.Context(), usr.ID, expired)
				require.NoError(t, err)
				assert.True(t, cleared)

				saved, err := repo.FindByID(t.Context(), usr.ID)
				require.NoError(t, err)
				assert.Equal(t, 0, saved.LoginLockout.FailedAttempts)
				assert.Nil(t, saved.LoginLockout.LockedUntil)
			},
		)

		t.Run("does not clear when a new lock has been recorded concurrently", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			expired := time.Now().Add(-time.Minute).UTC()
			_, err := repo.RecordLoginFailure(t.Context(), usr.ID, 1, expired)
			require.NoError(t, err)

			future := time.Now().Add(time.Hour).UTC()
			_, err = repo.RecordLoginFailure(t.Context(), usr.ID, 1, future)
			require.NoError(t, err)

			cleared, err := repo.ClearExpiredLockout(t.Context(), usr.ID, expired)
			require.NoError(t, err)
			assert.False(t, cleared)

			saved, err := repo.FindByID(t.Context(), usr.ID)
			require.NoError(t, err)
			require.NotNil(t, saved.LoginLockout.LockedUntil)
			assert.True(t, saved.LoginLockout.LockedUntil.After(time.Now()))
		})

		t.Run("does not clear when the lock was already cleared", func(t *testing.T) {
			usr := newUser()
			require.NoError(t, repo.Save(t.Context(), usr))

			expired := time.Now().Add(-time.Minute).UTC()
			_, err := repo.RecordLoginFailure(t.Context(), usr.ID, 1, expired)
			require.NoError(t, err)
			_, err = repo.ResetLoginLockout(t.Context(), usr.ID)
			require.NoError(t, err)
			cleared, err := repo.ClearExpiredLockout(t.Context(), usr.ID, expired)
			require.NoError(t, err)
			assert.False(t, cleared)
		})
	})
}
