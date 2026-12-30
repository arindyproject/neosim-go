package tests

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"neosim_go/config"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/services"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"
	"neosim_go/internal/modules/farmasi/gudang/tests/mocks"

	userMocks "neosim_go/internal/modules/users/tests/mocks"
	rbacMocks "neosim_go/internal/modules/rbac/tests/mocks"

	gudangContracts "neosim_go/internal/modules/farmasi/gudang/contracts"
	rbacModels "neosim_go/internal/modules/rbac/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

func TestMain(m *testing.M) {
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")
	fmt.Println("\033[35m  FarmasiGudang Service Test Suite\033[0m")
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")

	code := m.Run()

	if code == 0 {
		fmt.Println("\n\033[32m✓  PASS\033[0m  neosim_go/internal/modules/farmasi/gudang")
	} else {
		fmt.Println("\n\033[31m✗  FAIL\033[0m  neosim_go/internal/modules/farmasi/gudang")
	}

	os.Exit(code)
}

// FarmasiGudangServiceTestSuite dipakai bersama oleh SELURUH item di dalam
// sub-module ini (lihat mis. tag_service_test.go) — karena hanya ada satu
// struct service/repository, satu suite ini sudah cukup untuk semuanya.
type FarmasiGudangServiceTestSuite struct {
	suite.Suite
	repo     *mocks.FarmasiGudangRepositoryMock
	rbacRepo *rbacMocks.MockRBACRepository
	authRepo *mocks.AuthRepositoryMock
	userRepo *userMocks.MockUserRepository
	svc      gudangContracts.Service
	cfg      *config.Config
}

func (s *FarmasiGudangServiceTestSuite) SetupTest() {
	s.repo     = new(mocks.FarmasiGudangRepositoryMock)
	s.rbacRepo = new(rbacMocks.MockRBACRepository)
	s.authRepo = new(mocks.AuthRepositoryMock)
	s.userRepo = new(userMocks.MockUserRepository)
	s.cfg = &config.Config{
		DefaultPageSize:    10,
		DefaultPageSizeMax: 10,
	}
	s.svc = services.NewFarmasiGudangService(s.repo, s.rbacRepo, s.authRepo, s.userRepo, s.cfg)

	// Stub default agar buildCreator/buildAuditMaps tidak panic saat memanggil userRepo.
	// Boleh dipanggil 0 kali atau lebih (.Maybe()) tergantung skenario test.
	s.userRepo.On("GetByID", mock.Anything).Return(nil, nil).Maybe()
	s.userRepo.On("GetByIDs", mock.Anything).Return(nil, nil).Maybe()
}

func TestFarmasiGudangService(t *testing.T) {
	suite.Run(t, new(FarmasiGudangServiceTestSuite))
}

func superadminActor() he.AuthContext {
	return he.AuthContext{UserID: 1, IsSuperadmin: true}
}

func regularActor() he.AuthContext {
	return he.AuthContext{UserID: 2, IsSuperadmin: false}
}

func (s *FarmasiGudangServiceTestSuite) mockHasPermission(perm string, result bool) {
	s.rbacRepo.On("HasPermission", regularActor().UserID, perm, mock.Anything).Return(result, nil).Maybe()
}

func (s *FarmasiGudangServiceTestSuite) mockNoPermissions() {
	s.rbacRepo.On("HasPermission", regularActor().UserID, mock.Anything, mock.Anything).Return(false, nil)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateGudang_Superadmin_Success() {
	req := &dto.CreateFarmasiGudangRequest{Name: "Test FarmasiGudang"}
	actor := superadminActor()

	s.repo.On("CreateGudang", mock.AnythingOfType("*models.FarmasiGudang")).Return(nil)

	result, err := s.svc.CreateGudang(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateGudang_WithPermission_Success() {
	req := &dto.CreateFarmasiGudangRequest{Name: "Test FarmasiGudang"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(true, nil)
	s.repo.On("CreateGudang", mock.AnythingOfType("*models.FarmasiGudang")).Return(nil)

	result, err := s.svc.CreateGudang(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateGudang_WithManagePermission_Success() {
	req := &dto.CreateFarmasiGudangRequest{Name: "Test"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(false, nil)
	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyManage).Return(true, nil)
	s.repo.On("CreateGudang", mock.AnythingOfType("*models.FarmasiGudang")).Return(nil)

	result, err := s.svc.CreateGudang(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateGudang_Forbidden() {
	req := &dto.CreateFarmasiGudangRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateGudang(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateGudang_RepoError() {
	req := &dto.CreateFarmasiGudangRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateGudang", mock.AnythingOfType("*models.FarmasiGudang")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateGudang(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetGudangByID_Superadmin_Success() {
	actor := superadminActor()
	item := factories.NewFarmasiGudangFactory().Make()
	item.ID = 1

	s.repo.On("GetGudangByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetGudangByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetGudangByID_WithPermission_Success() {
	actor := regularActor()
	item := factories.NewFarmasiGudangFactory().Make()
	item.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("GetGudangByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetGudangByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetGudangByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetGudangByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetGudangByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetGudangByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetGudangByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetGudangByID_RepoError() {
	actor := superadminActor()

	s.repo.On("GetGudangByID", int64(1)).Return(nil, fmt.Errorf("db error"))

	result, err := s.svc.GetGudangByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListGudang_Superadmin_Success() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiGudangRequest{}
	items := []models.FarmasiGudang{
		*factories.NewFarmasiGudangFactory().Make(),
		*factories.NewFarmasiGudangFactory().Make(),
	}

	s.repo.On("ListGudang", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListGudang(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListGudang_WithPermission_Success() {
	actor := regularActor()
	filter := &dto.FilterFarmasiGudangRequest{}
	items := []models.FarmasiGudang{*factories.NewFarmasiGudangFactory().Make()}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("ListGudang", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListGudang(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListGudang_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterFarmasiGudangRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListGudang(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListGudang_DefaultPagination() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiGudangRequest{}

	s.repo.On("ListGudang", 1, 10, filter).Return([]models.FarmasiGudang{}, int64(0), nil)

	result, total, err := s.svc.ListGudang(context.Background(),0, 0, filter, actor)

	s.NoError(err)
	s.Equal(int64(0), total)
	s.Empty(result)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListGudang_PageSizeCapped() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiGudangRequest{}

	s.repo.On("ListGudang", 1, 10, filter).Return([]models.FarmasiGudang{}, int64(0), nil)

	_, _, err := s.svc.ListGudang(context.Background(),1, 999, filter, actor)

	s.NoError(err)
	s.repo.AssertCalled(s.T(), "ListGudang", 1, 10, filter)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListGudang_WithNameFilter() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiGudangRequest{Name: "test"}
	items := []models.FarmasiGudang{*factories.NewFarmasiGudangFactory().Make()}

	s.repo.On("ListGudang", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListGudang(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateGudang_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewFarmasiGudangFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateFarmasiGudangRequest{Name: &newName}

	s.repo.On("GetGudangByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateGudang", mock.AnythingOfType("*models.FarmasiGudang")).Return(nil)

	result, err := s.svc.UpdateGudang(context.Background(),1, req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateGudang_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewFarmasiGudangFactory().Make()
	existing.ID = 1
	newName := "Updated"
	req := &dto.UpdateFarmasiGudangRequest{Name: &newName}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyUpdate).Return(true, nil)
	s.repo.On("GetGudangByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateGudang", mock.AnythingOfType("*models.FarmasiGudang")).Return(nil)

	result, err := s.svc.UpdateGudang(context.Background(),1, req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateGudang_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateFarmasiGudangRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateGudang(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateGudang_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateFarmasiGudangRequest{}

	s.repo.On("GetGudangByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateGudang(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateGudang_PartialFields() {
	actor := superadminActor()
	existing := factories.NewFarmasiGudangFactory().Make()
	existing.ID = 1
	originalName := existing.Name
	newDesc := "New description"
	req := &dto.UpdateFarmasiGudangRequest{Description: &newDesc}

	s.repo.On("GetGudangByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateGudang", mock.MatchedBy(func(m *models.FarmasiGudang) bool {
		return m.Name == originalName && *m.Description == newDesc
	})).Return(nil)

	result, err := s.svc.UpdateGudang(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(originalName, result.Name)
	s.Equal(newDesc, *result.Description)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateGudang_RepoError() {
	actor := superadminActor()
	existing := factories.NewFarmasiGudangFactory().Make()
	existing.ID = 1
	req := &dto.UpdateFarmasiGudangRequest{}

	s.repo.On("GetGudangByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateGudang", mock.AnythingOfType("*models.FarmasiGudang")).Return(fmt.Errorf("db error"))

	result, err := s.svc.UpdateGudang(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteGudang_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewFarmasiGudangFactory().Make()
	existing.ID = 1

	s.repo.On("GetGudangByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteGudang", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteGudang(context.Background(),1, actor)

	s.NoError(err)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteGudang_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewFarmasiGudangFactory().Make()
	existing.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyDelete).Return(true, nil)
	s.repo.On("GetGudangByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteGudang", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteGudang(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteGudang_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteGudang(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteGudang_NotFound() {
	actor := superadminActor()

	s.repo.On("GetGudangByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteGudang(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteGudang_RepoError() {
	actor := superadminActor()
	existing := factories.NewFarmasiGudangFactory().Make()
	existing.ID = 1

	s.repo.On("GetGudangByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteGudang", int64(1), actor.UserID).Return(fmt.Errorf("db error"))

	err := s.svc.DeleteGudang(context.Background(),1, actor)

	s.Error(err)
}
