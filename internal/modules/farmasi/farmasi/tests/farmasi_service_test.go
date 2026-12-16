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
	"neosim_go/internal/modules/farmasi/farmasi/dto"
	"neosim_go/internal/modules/farmasi/farmasi/models"
	"neosim_go/internal/modules/farmasi/farmasi/services"
	"neosim_go/internal/modules/farmasi/farmasi/tests/factories"
	"neosim_go/internal/modules/farmasi/farmasi/tests/mocks"

	userMocks "neosim_go/internal/modules/users/tests/mocks"
	rbacMocks "neosim_go/internal/modules/rbac/tests/mocks"

	farmasiContracts "neosim_go/internal/modules/farmasi/farmasi/contracts"
	rbacModels "neosim_go/internal/modules/rbac/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

func TestMain(m *testing.M) {
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")
	fmt.Println("\033[35m  Farmasi Service Test Suite\033[0m")
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")

	code := m.Run()

	if code == 0 {
		fmt.Println("\n\033[32m✓  PASS\033[0m  neosim_go/internal/modules/farmasi/farmasi")
	} else {
		fmt.Println("\n\033[31m✗  FAIL\033[0m  neosim_go/internal/modules/farmasi/farmasi")
	}

	os.Exit(code)
}

// FarmasiServiceTestSuite dipakai bersama oleh SELURUH item di dalam
// sub-module ini (lihat mis. tag_service_test.go) — karena hanya ada satu
// struct service/repository, satu suite ini sudah cukup untuk semuanya.
type FarmasiServiceTestSuite struct {
	suite.Suite
	repo     *mocks.FarmasiRepositoryMock
	rbacRepo *rbacMocks.MockRBACRepository
	authRepo *mocks.AuthRepositoryMock
	userRepo *userMocks.MockUserRepository
	svc      farmasiContracts.Service
	cfg      *config.Config
}

func (s *FarmasiServiceTestSuite) SetupTest() {
	s.repo     = new(mocks.FarmasiRepositoryMock)
	s.rbacRepo = new(rbacMocks.MockRBACRepository)
	s.authRepo = new(mocks.AuthRepositoryMock)
	s.userRepo = new(userMocks.MockUserRepository)
	s.cfg = &config.Config{
		DefaultPageSize:    10,
		DefaultPageSizeMax: 10,
	}
	s.svc = services.NewFarmasiService(s.repo, s.rbacRepo, s.authRepo, s.userRepo, s.cfg)

	// Stub default agar buildCreator/buildAuditMaps tidak panic saat memanggil userRepo.
	// Boleh dipanggil 0 kali atau lebih (.Maybe()) tergantung skenario test.
	s.userRepo.On("GetByID", mock.Anything).Return(nil, nil).Maybe()
	s.userRepo.On("GetByIDs", mock.Anything).Return(nil, nil).Maybe()
}

func TestFarmasiService(t *testing.T) {
	suite.Run(t, new(FarmasiServiceTestSuite))
}

func superadminActor() he.AuthContext {
	return he.AuthContext{UserID: 1, IsSuperadmin: true}
}

func regularActor() he.AuthContext {
	return he.AuthContext{UserID: 2, IsSuperadmin: false}
}

func (s *FarmasiServiceTestSuite) mockHasPermission(perm string, result bool) {
	s.rbacRepo.On("HasPermission", regularActor().UserID, perm, mock.Anything).Return(result, nil).Maybe()
}

func (s *FarmasiServiceTestSuite) mockNoPermissions() {
	s.rbacRepo.On("HasPermission", regularActor().UserID, mock.Anything, mock.Anything).Return(false, nil)
}

func (s *FarmasiServiceTestSuite) Test_CreateFarmasi_Superadmin_Success() {
	req := &dto.CreateFarmasiRequest{Name: "Test Farmasi"}
	actor := superadminActor()

	s.repo.On("CreateFarmasi", mock.AnythingOfType("*models.Farmasi")).Return(nil)

	result, err := s.svc.CreateFarmasi(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiServiceTestSuite) Test_CreateFarmasi_WithPermission_Success() {
	req := &dto.CreateFarmasiRequest{Name: "Test Farmasi"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(true, nil)
	s.repo.On("CreateFarmasi", mock.AnythingOfType("*models.Farmasi")).Return(nil)

	result, err := s.svc.CreateFarmasi(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiServiceTestSuite) Test_CreateFarmasi_WithManagePermission_Success() {
	req := &dto.CreateFarmasiRequest{Name: "Test"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(false, nil)
	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyManage).Return(true, nil)
	s.repo.On("CreateFarmasi", mock.AnythingOfType("*models.Farmasi")).Return(nil)

	result, err := s.svc.CreateFarmasi(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiServiceTestSuite) Test_CreateFarmasi_Forbidden() {
	req := &dto.CreateFarmasiRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateFarmasi(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiServiceTestSuite) Test_CreateFarmasi_RepoError() {
	req := &dto.CreateFarmasiRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateFarmasi", mock.AnythingOfType("*models.Farmasi")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateFarmasi(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiServiceTestSuite) Test_GetFarmasiByID_Superadmin_Success() {
	actor := superadminActor()
	item := factories.NewFarmasiFactory().Make()
	item.ID = 1

	s.repo.On("GetFarmasiByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetFarmasiByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Name, result.Name)
}

func (s *FarmasiServiceTestSuite) Test_GetFarmasiByID_WithPermission_Success() {
	actor := regularActor()
	item := factories.NewFarmasiFactory().Make()
	item.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("GetFarmasiByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetFarmasiByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiServiceTestSuite) Test_GetFarmasiByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetFarmasiByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiServiceTestSuite) Test_GetFarmasiByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetFarmasiByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetFarmasiByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiServiceTestSuite) Test_GetFarmasiByID_RepoError() {
	actor := superadminActor()

	s.repo.On("GetFarmasiByID", int64(1)).Return(nil, fmt.Errorf("db error"))

	result, err := s.svc.GetFarmasiByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiServiceTestSuite) Test_ListFarmasi_Superadmin_Success() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiRequest{}
	items := []models.Farmasi{
		*factories.NewFarmasiFactory().Make(),
		*factories.NewFarmasiFactory().Make(),
	}

	s.repo.On("ListFarmasi", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListFarmasi(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiServiceTestSuite) Test_ListFarmasi_WithPermission_Success() {
	actor := regularActor()
	filter := &dto.FilterFarmasiRequest{}
	items := []models.Farmasi{*factories.NewFarmasiFactory().Make()}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("ListFarmasi", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListFarmasi(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *FarmasiServiceTestSuite) Test_ListFarmasi_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterFarmasiRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListFarmasi(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiServiceTestSuite) Test_ListFarmasi_DefaultPagination() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiRequest{}

	s.repo.On("ListFarmasi", 1, 10, filter).Return([]models.Farmasi{}, int64(0), nil)

	result, total, err := s.svc.ListFarmasi(context.Background(),0, 0, filter, actor)

	s.NoError(err)
	s.Equal(int64(0), total)
	s.Empty(result)
}

func (s *FarmasiServiceTestSuite) Test_ListFarmasi_PageSizeCapped() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiRequest{}

	s.repo.On("ListFarmasi", 1, 10, filter).Return([]models.Farmasi{}, int64(0), nil)

	_, _, err := s.svc.ListFarmasi(context.Background(),1, 999, filter, actor)

	s.NoError(err)
	s.repo.AssertCalled(s.T(), "ListFarmasi", 1, 10, filter)
}

func (s *FarmasiServiceTestSuite) Test_ListFarmasi_WithNameFilter() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiRequest{Name: "test"}
	items := []models.Farmasi{*factories.NewFarmasiFactory().Make()}

	s.repo.On("ListFarmasi", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListFarmasi(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *FarmasiServiceTestSuite) Test_UpdateFarmasi_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewFarmasiFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateFarmasiRequest{Name: &newName}

	s.repo.On("GetFarmasiByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateFarmasi", mock.AnythingOfType("*models.Farmasi")).Return(nil)

	result, err := s.svc.UpdateFarmasi(context.Background(),1, req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(newName, result.Name)
}

func (s *FarmasiServiceTestSuite) Test_UpdateFarmasi_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewFarmasiFactory().Make()
	existing.ID = 1
	newName := "Updated"
	req := &dto.UpdateFarmasiRequest{Name: &newName}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyUpdate).Return(true, nil)
	s.repo.On("GetFarmasiByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateFarmasi", mock.AnythingOfType("*models.Farmasi")).Return(nil)

	result, err := s.svc.UpdateFarmasi(context.Background(),1, req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiServiceTestSuite) Test_UpdateFarmasi_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateFarmasiRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateFarmasi(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiServiceTestSuite) Test_UpdateFarmasi_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateFarmasiRequest{}

	s.repo.On("GetFarmasiByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateFarmasi(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiServiceTestSuite) Test_UpdateFarmasi_PartialFields() {
	actor := superadminActor()
	existing := factories.NewFarmasiFactory().Make()
	existing.ID = 1
	originalName := existing.Name
	newDesc := "New description"
	req := &dto.UpdateFarmasiRequest{Description: &newDesc}

	s.repo.On("GetFarmasiByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateFarmasi", mock.MatchedBy(func(m *models.Farmasi) bool {
		return m.Name == originalName && *m.Description == newDesc
	})).Return(nil)

	result, err := s.svc.UpdateFarmasi(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(originalName, result.Name)
	s.Equal(newDesc, *result.Description)
}

func (s *FarmasiServiceTestSuite) Test_UpdateFarmasi_RepoError() {
	actor := superadminActor()
	existing := factories.NewFarmasiFactory().Make()
	existing.ID = 1
	req := &dto.UpdateFarmasiRequest{}

	s.repo.On("GetFarmasiByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateFarmasi", mock.AnythingOfType("*models.Farmasi")).Return(fmt.Errorf("db error"))

	result, err := s.svc.UpdateFarmasi(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiServiceTestSuite) Test_DeleteFarmasi_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewFarmasiFactory().Make()
	existing.ID = 1

	s.repo.On("GetFarmasiByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteFarmasi", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteFarmasi(context.Background(),1, actor)

	s.NoError(err)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiServiceTestSuite) Test_DeleteFarmasi_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewFarmasiFactory().Make()
	existing.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyDelete).Return(true, nil)
	s.repo.On("GetFarmasiByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteFarmasi", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteFarmasi(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiServiceTestSuite) Test_DeleteFarmasi_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteFarmasi(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiServiceTestSuite) Test_DeleteFarmasi_NotFound() {
	actor := superadminActor()

	s.repo.On("GetFarmasiByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteFarmasi(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiServiceTestSuite) Test_DeleteFarmasi_RepoError() {
	actor := superadminActor()
	existing := factories.NewFarmasiFactory().Make()
	existing.ID = 1

	s.repo.On("GetFarmasiByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteFarmasi", int64(1), actor.UserID).Return(fmt.Errorf("db error"))

	err := s.svc.DeleteFarmasi(context.Background(),1, actor)

	s.Error(err)
}
