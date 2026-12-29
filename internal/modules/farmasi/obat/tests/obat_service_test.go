package tests

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"neosim_go/config"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/services"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"
	"neosim_go/internal/modules/farmasi/obat/tests/mocks"

	rbacMocks "neosim_go/internal/modules/rbac/tests/mocks"
	userMocks "neosim_go/internal/modules/users/tests/mocks"

	obatContracts "neosim_go/internal/modules/farmasi/obat/contracts"
	"neosim_go/internal/shared/cache"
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
	s.repo = new(mocks.FarmasiObatRepositoryMock)
	s.rbacRepo = new(rbacMocks.MockRBACRepository)
	s.authRepo = new(mocks.AuthRepositoryMock)
	s.userRepo = new(userMocks.MockUserRepository)
	s.cfg = &config.Config{
		DefaultPageSize:    10,
		DefaultPageSizeMax: 10,
	}
	cacheManager := cache.NewManager(nil, false, 0)
	s.svc = services.NewFarmasiObatService(s.repo, s.rbacRepo, s.authRepo, s.userRepo, s.cfg, cacheManager)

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

func (s *FarmasiObatServiceTestSuite) mockNoPermissions() {
	s.rbacRepo.On("HasPermission", regularActor().UserID, mock.Anything, mock.Anything).Return(false, nil)
}

// stubRefsOK: setiap referensi (1 ID) dianggap ada
func (s *FarmasiObatServiceTestSuite) stubRefsOK() {
	s.repo.On("CountObatRef", mock.Anything, mock.Anything, mock.Anything).Return(int64(1), nil)
}

func (s *FarmasiObatServiceTestSuite) stubNoDuplicate() {
	s.repo.On("FindObatDuplicates", mock.Anything, mock.Anything, mock.Anything).Return(nil, nil)
}

func (s *FarmasiObatServiceTestSuite) stubCreateOK() {
	s.stubRefsOK()
	s.stubNoDuplicate()
	s.repo.On("CreateObat", mock.Anything, mock.AnythingOfType("*models.FarmasiObat")).Return(nil)
	s.repo.On("GetObatByID", mock.Anything, mock.AnythingOfType("int64")).Return(nil, nil).Maybe()
}

func (s *FarmasiObatServiceTestSuite) assertAppError(err error, status int) {
	var appErr *appErrors.AppError
	s.Require().ErrorAs(err, &appErr)
	s.Equal(status, appErr.Code)
}

func (s *FarmasiObatServiceTestSuite) existingObat() *models.FarmasiObat {
	m := factories.NewFarmasiObatFactory().Make()
	m.ID = 1
	return m
}

func defaultCreateReq(name string) *dto.CreateFarmasiObatRequest {
	return &dto.CreateFarmasiObatRequest{
		Name:          name,
		SatuanBesarID: 1,
		SatuanKecilID: 1,
		JenisID:       1,
		GolonganID:    1,
	}
}

// ── Create ────────────────────────────────────────────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_Superadmin_Success() {
	req := defaultCreateReq("Test FarmasiObat")
	s.stubCreateOK()

	result, err := s.svc.CreateObat(context.Background(), req, superadminActor())

	s.Require().NoError(err)
	s.Require().NotNil(result)
	s.Equal(req.Name, result.Name)
	s.Equal(20.0, result.Margin)
	s.Nil(result.MarginKhusus)
	s.True(result.IsAktif)
	s.False(result.IsKronis)
	s.False(result.IsPRB)
	s.False(result.IsKemo)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_ExplicitValues() {
	req := defaultCreateReq("  Paracetamol    500 mg ")
	yes, no, zero := true, false, 0.0
	req.IsKronis, req.IsPRB, req.IsKemo = &yes, &yes, &yes
	req.IsAktif = &no
	req.Margin = &zero
	s.stubCreateOK()

	result, err := s.svc.CreateObat(context.Background(), req, superadminActor())

	s.Require().NoError(err)
	s.Equal("Paracetamol 500 mg", result.Name)
	s.True(result.IsKronis)
	s.True(result.IsPRB)
	s.True(result.IsKemo)
	s.False(result.IsAktif)
	s.Equal(0.0, result.Margin)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_WithPermission_Success() {
	actor := regularActor()
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:create").Return(true, nil)
	s.stubCreateOK()

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), actor)

	s.NoError(err)
	s.NotNil(result)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_WithManagePermission_Success() {
	actor := regularActor()
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:create").Return(true, nil)
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:manage").Return(true, nil)
	s.stubCreateOK()

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_Forbidden() {
	s.mockNoPermissions()

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), regularActor())

	s.Nil(result)
	s.assertAppError(err, http.StatusForbidden)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_BlankName() {
	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("   "), superadminActor())

	s.Nil(result)
	s.assertAppError(err, http.StatusUnprocessableEntity)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_RefNotFound() {
	s.repo.On("CountObatRef", mock.Anything, mock.Anything, mock.Anything).Return(int64(0), nil)

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), superadminActor())

	s.Nil(result)
	s.assertAppError(err, http.StatusUnprocessableEntity)
	s.repo.AssertNotCalled(s.T(), "CreateObat", mock.Anything, mock.Anything)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_Duplicate() {
	s.stubRefsOK()
	s.repo.On("FindObatDuplicates", mock.Anything, mock.Anything, int64(0)).
		Return([]dto.DuplicateMatch{{Field: "name", Value: "Test", Blocking: true, ID: 9, Name: "Test"}}, nil)

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), superadminActor())

	s.Nil(result)
	var dupErr *dto.DuplicateObatError
	s.Require().ErrorAs(err, &dupErr)
	s.Len(dupErr.Matches, 1)
	s.repo.AssertNotCalled(s.T(), "CreateObat", mock.Anything, mock.Anything)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_WarningOnly_Success() {
	s.stubRefsOK()
	s.repo.On("FindObatDuplicates", mock.Anything, mock.Anything, int64(0)).
		Return([]dto.DuplicateMatch{{Field: "kfa_code", Value: "A", Blocking: false, ID: 9}}, nil)
	s.repo.On("CreateObat", mock.Anything, mock.Anything).Return(nil)
	s.repo.On("GetObatByID", mock.Anything, mock.Anything).Return(nil, nil)

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), superadminActor())

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_UniqueViolation() {
	s.stubRefsOK()
	s.stubNoDuplicate()
	s.repo.On("CreateObat", mock.Anything, mock.Anything).Return(&pgconn.PgError{Code: "23505"})

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), superadminActor())

	s.Nil(result)
	var dupErr *dto.DuplicateObatError
	s.ErrorAs(err, &dupErr)
}

func (s *FarmasiObatServiceTestSuite) Test_CreateObat_RepoError() {
	s.stubRefsOK()
	s.stubNoDuplicate()
	s.repo.On("CreateObat", mock.Anything, mock.AnythingOfType("*models.FarmasiObat")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateObat(context.Background(), defaultCreateReq("Test"), superadminActor())

	s.Nil(result)
	s.Error(err)
}

// ── GetByID ───────────────────────────────────────────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_Superadmin_Success() {
	item := s.existingObat()
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(item, nil)

	result, err := s.svc.GetObatByID(context.Background(), 1, superadminActor())

	s.Require().NoError(err)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Name, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_WithPermission_Success() {
	actor := regularActor()
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:read").Return(false, nil)
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:manage").Return(true, nil)
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)

	result, err := s.svc.GetObatByID(context.Background(), 1, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_Forbidden() {
	s.mockNoPermissions()

	result, err := s.svc.GetObatByID(context.Background(), 1, regularActor())

	s.Nil(result)
	s.assertAppError(err, http.StatusForbidden)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_NotFound() {
	s.repo.On("GetObatByID", mock.Anything, int64(999)).Return(nil, nil)

	result, err := s.svc.GetObatByID(context.Background(), 999, superadminActor())

	s.Nil(result)
	s.ErrorContains(err, "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatByID_RepoError() {
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(nil, fmt.Errorf("db error"))

	result, err := s.svc.GetObatByID(context.Background(), 1, superadminActor())

	s.Nil(result)
	s.Error(err)
}

// ── List ──────────────────────────────────────────────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_ListObat_Superadmin_Success() {
	filter := &dto.FilterFarmasiObatRequest{}
	items := []models.FarmasiObat{
		*factories.NewFarmasiObatFactory().Make(),
		*factories.NewFarmasiObatFactory().Make(),
	}
	s.repo.On("ListObat", mock.Anything, 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObat(context.Background(), 1, 10, filter, superadminActor())

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_WithPermission_Success() {
	actor := regularActor()
	filter := &dto.FilterFarmasiObatRequest{}
	items := []models.FarmasiObat{*factories.NewFarmasiObatFactory().Make()}
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:read").Return(true, nil)
	s.repo.On("ListObat", mock.Anything, 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListObat(context.Background(), 1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_Forbidden() {
	s.mockNoPermissions()

	result, total, err := s.svc.ListObat(context.Background(), 1, 10, &dto.FilterFarmasiObatRequest{}, regularActor())

	s.Nil(result)
	s.Equal(int64(0), total)
	s.assertAppError(err, http.StatusForbidden)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_DefaultPagination() {
	filter := &dto.FilterFarmasiObatRequest{}
	s.repo.On("ListObat", mock.Anything, 1, 10, filter).Return([]models.FarmasiObat{}, int64(0), nil)

	result, total, err := s.svc.ListObat(context.Background(), 0, 0, filter, superadminActor())

	s.NoError(err)
	s.Equal(int64(0), total)
	s.Empty(result)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_PageSizeCapped() {
	filter := &dto.FilterFarmasiObatRequest{}
	s.repo.On("ListObat", mock.Anything, 1, 10, filter).Return([]models.FarmasiObat{}, int64(0), nil)

	_, _, err := s.svc.ListObat(context.Background(), 1, 999, filter, superadminActor())

	s.NoError(err)
	s.repo.AssertCalled(s.T(), "ListObat", mock.Anything, 1, 10, filter)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_InvalidSortOrder_Cleared() {
	filter := &dto.FilterFarmasiObatRequest{SortOrder: "ngawur"}
	s.repo.On("ListObat", mock.Anything, 1, 10, filter).Return([]models.FarmasiObat{}, int64(0), nil)

	_, _, err := s.svc.ListObat(context.Background(), 1, 10, filter, superadminActor())

	s.NoError(err)
	s.Empty(filter.SortOrder)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObat_WithNameFilter() {
	filter := &dto.FilterFarmasiObatRequest{Name: "test"}
	items := []models.FarmasiObat{*factories.NewFarmasiObatFactory().Make()}
	s.repo.On("ListObat", mock.Anything, 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListObat(context.Background(), 1, 10, filter, superadminActor())

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

// ── Update ────────────────────────────────────────────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_Superadmin_Success() {
	newName := "Updated Name"
	req := &dto.UpdateFarmasiObatRequest{Name: &newName}
	s.stubNoDuplicate()
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("UpdateObat", mock.Anything, mock.AnythingOfType("*models.FarmasiObat"), mock.Anything, mock.Anything).Return(nil)

	result, err := s.svc.UpdateObat(context.Background(), 1, req, superadminActor())

	s.Require().NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_WithPermission_Success() {
	actor := regularActor()
	newName := "Updated"
	req := &dto.UpdateFarmasiObatRequest{Name: &newName}
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:update").Return(true, nil)
	s.stubNoDuplicate()
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("UpdateObat", mock.Anything, mock.AnythingOfType("*models.FarmasiObat"), mock.Anything, mock.Anything).Return(nil)

	result, err := s.svc.UpdateObat(context.Background(), 1, req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_Forbidden() {
	s.mockNoPermissions()

	result, err := s.svc.UpdateObat(context.Background(), 1, &dto.UpdateFarmasiObatRequest{}, regularActor())

	s.Nil(result)
	s.assertAppError(err, http.StatusForbidden)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_NotFound() {
	s.repo.On("GetObatByID", mock.Anything, int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateObat(context.Background(), 999, &dto.UpdateFarmasiObatRequest{}, superadminActor())

	s.Nil(result)
	s.ErrorContains(err, "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_Duplicate() {
	newName := "Nama Milik Obat Lain"
	req := &dto.UpdateFarmasiObatRequest{Name: &newName}
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("FindObatDuplicates", mock.Anything, dto.DuplicateCriteria{Name: newName}, int64(1)).
		Return([]dto.DuplicateMatch{{Field: "name", Value: newName, Blocking: true, ID: 9}}, nil)

	result, err := s.svc.UpdateObat(context.Background(), 1, req, superadminActor())

	s.Nil(result)
	var dupErr *dto.DuplicateObatError
	s.ErrorAs(err, &dupErr)
	s.repo.AssertNotCalled(s.T(), "UpdateObat", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_Kategori_Deduplicated() {
	ids := []int64{3, 2, 2}
	req := &dto.UpdateFarmasiObatRequest{KategoriIDs: &ids}
	s.stubNoDuplicate()
	s.repo.On("CountObatRef", mock.Anything, mock.Anything, []int64{2, 3}).Return(int64(2), nil)
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("UpdateObat", mock.Anything, mock.Anything, mock.MatchedBy(func(k []models.ObatKategori) bool {
		return len(k) == 2 && k[0].ID == 2 && k[1].ID == 3
	}), mock.Anything).Return(nil)

	_, err := s.svc.UpdateObat(context.Background(), 1, req, superadminActor())

	s.NoError(err)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_PartialFields_And_ClearMarginKhusus() {
	existing := s.existingObat()
	mk := 15.0
	existing.MarginKhusus = &mk
	originalName := existing.Name
	newKet := "Keterangan baru"
	req := &dto.UpdateFarmasiObatRequest{
		Keterangan:        &newKet,
		ClearMarginKhusus: true,
	}
	s.stubNoDuplicate()
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(existing, nil)
	s.repo.On("UpdateObat", mock.Anything, mock.MatchedBy(func(m *models.FarmasiObat) bool {
		return m.Name == originalName &&
			m.Keterangan != nil && *m.Keterangan == newKet &&
			m.MarginKhusus == nil
	}), mock.Anything, mock.Anything).Return(nil)

	result, err := s.svc.UpdateObat(context.Background(), 1, req, superadminActor())

	s.Require().NoError(err)
	s.Equal(originalName, result.Name)
	s.Equal(newKet, *result.Keterangan)
	s.Nil(result.MarginKhusus)
}

func (s *FarmasiObatServiceTestSuite) Test_UpdateObat_RepoError() {
	s.stubNoDuplicate()
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("UpdateObat", mock.Anything, mock.AnythingOfType("*models.FarmasiObat"), mock.Anything, mock.Anything).Return(fmt.Errorf("db error"))

	result, err := s.svc.UpdateObat(context.Background(), 1, &dto.UpdateFarmasiObatRequest{}, superadminActor())

	s.Nil(result)
	s.Error(err)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_Superadmin_Success() {
	actor := superadminActor()
	alasan := "Kadaluarsa"
	req := &dto.DeleteFarmasiObatRequest{AlasanMenghapus: &alasan}
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("DeleteObat", mock.Anything, int64(1), actor.UserID, mock.MatchedBy(func(p *string) bool {
		return p != nil && *p == alasan
	})).Return(nil)

	err := s.svc.DeleteObat(context.Background(), 1, req, actor)

	s.NoError(err)
	s.repo.AssertExpectations(s.T())
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_WithPermission_Success() {
	actor := regularActor()
	s.rbacRepo.On("HasPermission", actor.UserID, "Farmasi Obat:delete").Return(true, nil)
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("DeleteObat", mock.Anything, int64(1), actor.UserID, (*string)(nil)).Return(nil)

	s.NoError(s.svc.DeleteObat(context.Background(), 1, nil, actor))
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_Forbidden() {
	s.mockNoPermissions()

	err := s.svc.DeleteObat(context.Background(), 1, nil, regularActor())

	s.assertAppError(err, http.StatusForbidden)
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_NotFound() {
	s.repo.On("GetObatByID", mock.Anything, int64(999)).Return(nil, nil)

	err := s.svc.DeleteObat(context.Background(), 999, nil, superadminActor())

	s.ErrorContains(err, "tidak ditemukan")
}

func (s *FarmasiObatServiceTestSuite) Test_DeleteObat_RepoError() {
	actor := superadminActor()
	s.repo.On("GetObatByID", mock.Anything, int64(1)).Return(s.existingObat(), nil)
	s.repo.On("DeleteObat", mock.Anything, int64(1), actor.UserID, (*string)(nil)).Return(fmt.Errorf("db error"))

	s.Error(s.svc.DeleteObat(context.Background(), 1, nil, actor))
}

// ── Check Duplicate ───────────────────────────────────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_CheckObatDuplicate_Normalized() {
	s.repo.On("FindObatDuplicates", mock.Anything, dto.DuplicateCriteria{Name: "Obat A", Code: "X1"}, int64(5)).
		Return([]dto.DuplicateMatch{{Field: "code", Blocking: true}}, nil)

	matches, err := s.svc.CheckObatDuplicate(context.Background(),
		dto.DuplicateCriteria{Name: "  Obat   A ", Code: " X1 "}, 5, superadminActor())

	s.NoError(err)
	s.Len(matches, 1)
}

func (s *FarmasiObatServiceTestSuite) Test_CheckObatDuplicate_Forbidden() {
	s.mockNoPermissions()

	matches, err := s.svc.CheckObatDuplicate(context.Background(), dto.DuplicateCriteria{}, 0, regularActor())

	s.Nil(matches)
	s.assertAppError(err, http.StatusForbidden)
}
