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
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/services"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"
	"neosim_go/internal/modules/farmasi/obat/tests/mocks"

	userMocks "neosim_go/internal/modules/users/tests/mocks"
	rbacMocks "neosim_go/internal/modules/rbac/tests/mocks"

	obatContracts "neosim_go/internal/modules/farmasi/obat/contracts"
	rbacModels "neosim_go/internal/modules/rbac/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

func TestMain(m *testing.M) {
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")
	fmt.Println("\033[35m  FarmasiObat Service Test Suite\033[0m")
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")

	code := m.Run()

	if code == 0 {
		fmt.Println("\n\033[32m✓  PASS\033[0m  neosim_go/internal/modules/farmasi/obat")
	} else {
		fmt.Println("\n\033[31m✗  FAIL\033[0m  neosim_go/internal/modules/farmasi/obat")
	}

	os.Exit(code)
}

// FarmasiObatServiceTestSuite dipakai bersama oleh SELURUH item di dalam
// sub-module ini (lihat mis. tag_service_test.go) — karena hanya ada satu
// struct service/repository, satu suite ini sudah cukup untuk semuanya.
type FarmasiObatServiceTestSuite struct {
	suite.Suite
	repo     *mocks.FarmasiObatRepositoryMock
	rbacRepo *rbacMocks.MockRBACRepository
	authRepo *mocks.AuthRepositoryMock
	userRepo *userMocks.MockUserRepository
	svc      obatContracts.Service
	cfg      *config.Config
}

func (s *FarmasiObatServiceTestSuite) SetupTest() {
	s.repo     = new(mocks.FarmasiObatRepositoryMock)
	s.rbacRepo = new(rbacMocks.MockRBACRepository)
	s.authRepo = new(mocks.AuthRepositoryMock)
	s.userRepo = new(userMocks.MockUserRepository)
	s.cfg = &config.Config{
		DefaultPageSize:    10,
		DefaultPageSizeMax: 10,
	}
	s.svc = services.NewFarmasiObatService(s.repo, s.rbacRepo, s.authRepo, s.userRepo, s.cfg)

	// Stub default agar buildCreator/buildAuditMaps tidak panic saat memanggil userRepo.
	// Boleh dipanggil 0 kali atau lebih (.Maybe()) tergantung skenario test.
	s.userRepo.On("GetByID", mock.Anything).Return(nil, nil).Maybe()
	s.userRepo.On("GetByIDs", mock.Anything).Return(nil, nil).Maybe()
}

func TestFarmasiObatService(t *testing.T) {
	suite.Run(t, new(FarmasiObatServiceTestSuite))
}

func superadminActor() he.AuthContext {
	return he.AuthContext{UserID: 1, IsSuperadmin: true}
}

func regularActor() he.AuthContext {
	return he.AuthContext{UserID: 2, IsSuperadmin: false}
}

func (s *FarmasiObatServiceTestSuite) mockHasPermission(perm string, result bool) {
	s.rbacRepo.On("HasPermission", regularActor().UserID, perm, mock.Anything).Return(result, nil).Maybe()
}

func (s *FarmasiObatServiceTestSuite) mockNoPermissions() {
	s.rbacRepo.On("HasPermission", regularActor().UserID, mock.Anything, mock.Anything).Return(false, nil)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_Superadmin_Success() {
	req := &dto.CreateFarmasiObatRequest{Name: "Test FarmasiObat"}
	actor := superadminActor()

	s.repo.On("CreateObat", mock.AnythingOfType("*models.FarmasiObat")).Return(nil)

	result, err := s.svc.CreateObat(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_WithPermission_Success() {
	req := &dto.CreateFarmasiObatRequest{Name: "Test FarmasiObat"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(true, nil)
	s.repo.On("CreateObat", mock.AnythingOfType("*models.FarmasiObat")).Return(nil)

	result, err := s.svc.CreateObat(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_WithManagePermission_Success() {
	req := &dto.CreateFarmasiObatRequest{Name: "Test"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(false, nil)
	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyManage).Return(true, nil)
	s.repo.On("CreateObat", mock.AnythingOfType("*models.FarmasiObat")).Return(nil)

	result, err := s.svc.CreateObat(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_Forbidden() {
	req := &dto.CreateFarmasiObatRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateObat(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_RepoError() {
	req := &dto.CreateFarmasiObatRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateObat", mock.AnythingOfType("*models.FarmasiObat")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateObat(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_Superadmin_Success() {
	actor := superadminActor()
	item := factories.NewFarmasiObatFactory().Make()
	item.ID = 1

	s.repo.On("GetObatByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetObatByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Name, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_WithPermission_Success() {
	actor := regularActor()
	item := factories.NewFarmasiObatFactory().Make()
	item.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("GetObatByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetObatByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetObatByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetObatByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_RepoError() {
	actor := superadminActor()

	s.repo.On("GetObatByID", int64(1)).Return(nil, fmt.Errorf("db error"))

	result, err := s.svc.GetObatByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_Superadmin_Success() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiObatRequest{}
	items := []models.FarmasiObat{
		*factories.NewFarmasiObatFactory().Make(),
		*factories.NewFarmasiObatFactory().Make(),
	}

	s.repo.On("ListObat", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObat(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_WithPermission_Success() {
	actor := regularActor()
	filter := &dto.FilterFarmasiObatRequest{}
	items := []models.FarmasiObat{*factories.NewFarmasiObatFactory().Make()}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("ListObat", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListObat(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterFarmasiObatRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListObat(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_DefaultPagination() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiObatRequest{}

	s.repo.On("ListObat", 1, 10, filter).Return([]models.FarmasiObat{}, int64(0), nil)

	result, total, err := s.svc.ListObat(context.Background(),0, 0, filter, actor)

	s.NoError(err)
	s.Equal(int64(0), total)
	s.Empty(result)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_PageSizeCapped() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiObatRequest{}

	s.repo.On("ListObat", 1, 10, filter).Return([]models.FarmasiObat{}, int64(0), nil)

	_, _, err := s.svc.ListObat(context.Background(),1, 999, filter, actor)

	s.NoError(err)
	s.repo.AssertCalled(s.T(), "ListObat", 1, 10, filter)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_WithNameFilter() {
	actor := superadminActor()
	filter := &dto.FilterFarmasiObatRequest{Name: "test"}
	items := []models.FarmasiObat{*factories.NewFarmasiObatFactory().Make()}

	s.repo.On("ListObat", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListObat(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewFarmasiObatFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateFarmasiObatRequest{Name: &newName}

	s.repo.On("GetObatByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateObat", mock.AnythingOfType("*models.FarmasiObat")).Return(nil)

	result, err := s.svc.UpdateObat(context.Background(),1, req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(newName, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewFarmasiObatFactory().Make()
	existing.ID = 1
	newName := "Updated"
	req := &dto.UpdateFarmasiObatRequest{Name: &newName}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyUpdate).Return(true, nil)
	s.repo.On("GetObatByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateObat", mock.AnythingOfType("*models.FarmasiObat")).Return(nil)

	result, err := s.svc.UpdateObat(context.Background(),1, req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateFarmasiObatRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateObat(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateFarmasiObatRequest{}

	s.repo.On("GetObatByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateObat(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_PartialFields() {
	actor := superadminActor()
	existing := factories.NewFarmasiObatFactory().Make()
	existing.ID = 1
	originalName := existing.Name
	newDesc := "New description"
	req := &dto.UpdateFarmasiObatRequest{Description: &newDesc}

	s.repo.On("GetObatByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateObat", mock.MatchedBy(func(m *models.FarmasiObat) bool {
		return m.Name == originalName && *m.Description == newDesc
	})).Return(nil)

	result, err := s.svc.UpdateObat(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(originalName, result.Name)
	s.Equal(newDesc, *result.Description)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_RepoError() {
	actor := superadminActor()
	existing := factories.NewFarmasiObatFactory().Make()
	existing.ID = 1
	req := &dto.UpdateFarmasiObatRequest{}

	s.repo.On("GetObatByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateObat", mock.AnythingOfType("*models.FarmasiObat")).Return(fmt.Errorf("db error"))

	result, err := s.svc.UpdateObat(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewFarmasiObatFactory().Make()
	existing.ID = 1

	s.repo.On("GetObatByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObat", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteObat(context.Background(),1, actor)

	s.NoError(err)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewFarmasiObatFactory().Make()
	existing.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyDelete).Return(true, nil)
	s.repo.On("GetObatByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObat", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteObat(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteObat(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_NotFound() {
	actor := superadminActor()

	s.repo.On("GetObatByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteObat(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_RepoError() {
	actor := superadminActor()
	existing := factories.NewFarmasiObatFactory().Make()
	existing.ID = 1

	s.repo.On("GetObatByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteObat", int64(1), actor.UserID).Return(fmt.Errorf("db error"))

	err := s.svc.DeleteObat(context.Background(),1, actor)

	s.Error(err)
}
