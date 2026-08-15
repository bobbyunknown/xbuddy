package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insomnia/xbuddy/internal/entities"
	"github.com/xtls/xray-core/common/protocol"
)

// mockUserRepo implements repository.UserRepository for testing.
type mockUserRepo struct {
	users map[string]*entities.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*entities.User)}
}

func (m *mockUserRepo) Create(_ context.Context, user *entities.User) error {
	if _, exists := m.users[user.Email]; exists {
		return errors.New("duplicate email")
	}
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*entities.User, error) {
	u, ok := m.users[email]
	if !ok {
		return nil, errors.New("not found")
	}
	return u, nil
}

func (m *mockUserRepo) List(_ context.Context) ([]entities.User, error) {
	var out []entities.User
	for _, u := range m.users {
		out = append(out, *u)
	}
	return out, nil
}

func (m *mockUserRepo) Delete(_ context.Context, email string) error {
	delete(m.users, email)
	return nil
}

// mockInboundRepo implements repository.InboundRepository for testing.
type mockInboundRepo struct {
	inbounds map[string]*entities.InboundInfo
}

func newMockInboundRepo() *mockInboundRepo {
	return &mockInboundRepo{inbounds: map[string]*entities.InboundInfo{
		"vless-in": {Tag: "vless-in", Protocol: "vless"},
		"vmess-in": {Tag: "vmess-in", Protocol: "vmess"},
	}}
}

func (m *mockInboundRepo) CreateOrUpdate(_ context.Context, info *entities.InboundInfo) error {
	m.inbounds[info.Tag] = info
	return nil
}

func (m *mockInboundRepo) GetByTag(_ context.Context, tag string) (*entities.InboundInfo, error) {
	i, ok := m.inbounds[tag]
	if !ok {
		return nil, errors.New("not found")
	}
	return i, nil
}

func (m *mockInboundRepo) List(_ context.Context) ([]entities.InboundInfo, error) {
	var out []entities.InboundInfo
	for _, i := range m.inbounds {
		out = append(out, *i)
	}
	return out, nil
}

// mockHandlerClient implements grpc.HandlerServiceClient for testing.
type mockHandlerClient struct {
	addedUsers   []struct{ Tag, Email string }
	removedUsers []struct{ Tag, Email string }
	inbounds     []entities.InboundInfo
	shouldErr    error
}

func (m *mockHandlerClient) AlterInboundAddUser(_ context.Context, tag string, user *protocol.User) error {
	if m.shouldErr != nil {
		return m.shouldErr
	}
	m.addedUsers = append(m.addedUsers, struct{ Tag, Email string }{tag, user.Email})
	return nil
}

func (m *mockHandlerClient) AlterInboundRemoveUser(_ context.Context, tag, email string) error {
	if m.shouldErr != nil {
		return m.shouldErr
	}
	m.removedUsers = append(m.removedUsers, struct{ Tag, Email string }{tag, email})
	return nil
}

func (m *mockHandlerClient) ListInbounds(_ context.Context) ([]entities.InboundInfo, error) {
	return m.inbounds, nil
}

func (m *mockHandlerClient) GetInboundUsers(_ context.Context, _ string) ([]*protocol.User, error) {
	return nil, nil
}

func TestUserUseCase_AddUser_Success(t *testing.T) {
	ur := newMockUserRepo()
	ir := newMockInboundRepo()
	hc := &mockHandlerClient{}
	uc := NewUserUseCase(ur, ir, hc)
	ctx := context.Background()

	user, err := uc.AddUser(ctx, "alice@test.com", "vless-in", AddUserOpts{})
	require.NoError(t, err)

	assert.Equal(t, "alice@test.com", user.Email)
	assert.Equal(t, "vless-in", user.InboundTag)
	assert.Equal(t, "vless", user.Protocol)
	assert.NotEmpty(t, user.UUID)

	// Verify pushed to Xray
	require.Len(t, hc.addedUsers, 1)
	assert.Equal(t, "vless-in", hc.addedUsers[0].Tag)
	assert.Equal(t, "alice@test.com", hc.addedUsers[0].Email)

	// Verify saved to DB
	found, err := ur.GetByEmail(ctx, "alice@test.com")
	require.NoError(t, err)
	assert.Equal(t, user.UUID, found.UUID)
}

func TestUserUseCase_AddUser_DuplicateEmail(t *testing.T) {
	ur := newMockUserRepo()
	ir := newMockInboundRepo()
	hc := &mockHandlerClient{}
	uc := NewUserUseCase(ur, ir, hc)
	ctx := context.Background()

	_, err := uc.AddUser(ctx, "dup@test.com", "vless-in", AddUserOpts{})
	require.NoError(t, err)

	_, err = uc.AddUser(ctx, "dup@test.com", "vless-in", AddUserOpts{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate")
}

func TestUserUseCase_AddUser_XrayFails(t *testing.T) {
	ur := newMockUserRepo()
	ir := newMockInboundRepo()
	hc := &mockHandlerClient{shouldErr: errors.New("xray down")}
	uc := NewUserUseCase(ur, ir, hc)
	ctx := context.Background()

	_, err := uc.AddUser(ctx, "bob@test.com", "vless-in", AddUserOpts{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "xray down")

	// Should NOT be saved to DB when Xray fails
	_, err = ur.GetByEmail(ctx, "bob@test.com")
	assert.Error(t, err) // not found
}

func TestUserUseCase_RemoveUser(t *testing.T) {
	ur := newMockUserRepo()
	ir := newMockInboundRepo()
	hc := &mockHandlerClient{}
	uc := NewUserUseCase(ur, ir, hc)
	ctx := context.Background()

	_, err := uc.AddUser(ctx, "charlie@test.com", "vmess-in", AddUserOpts{})
	require.NoError(t, err)

	err = uc.RemoveUser(ctx, "charlie@test.com")
	require.NoError(t, err)

	// Verify removed from Xray
	require.Len(t, hc.removedUsers, 1)
	assert.Equal(t, "vmess-in", hc.removedUsers[0].Tag)

	// Verify removed from DB
	_, err = ur.GetByEmail(ctx, "charlie@test.com")
	assert.Error(t, err)
}

func TestUserUseCase_AddUser_CustomUUIDAndMeta(t *testing.T) {
	ur := newMockUserRepo()
	ir := newMockInboundRepo()
	hc := &mockHandlerClient{}
	uc := NewUserUseCase(ur, ir, hc)
	ctx := context.Background()

	custom := "11111111-2222-3333-4444-555555555555"
	exp := time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)
	user, err := uc.AddUser(ctx, "meta@test.com", "vless-in", AddUserOpts{
		UUID:       custom,
		Level:      1,
		Expiry:     &exp,
		QuotaBytes: 1024,
	})
	require.NoError(t, err)
	assert.Equal(t, custom, user.UUID)
	assert.Equal(t, uint32(1), user.Level)
	require.NotNil(t, user.Expiry)
	assert.Equal(t, exp, *user.Expiry)
	assert.Equal(t, int64(1024), user.QuotaBytes)
}

func TestBuildAccount_Trojan(t *testing.T) {
	tm, err := buildAccount("trojan", "secret-pass")
	require.NoError(t, err)
	require.NotNil(t, tm)
	assert.Contains(t, tm.Type, "trojan")
}
