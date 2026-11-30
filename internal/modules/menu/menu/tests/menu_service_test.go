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
	"neosim_go/internal/modules/menu/menu/dto"
	"neosim_go/internal/modules/menu/menu/models"
	"neosim_go/internal/modules/menu/menu/services"
	"neosim_go/internal/modules/menu/menu/tests/factories"
	"neosim_go/internal/modules/menu/menu/tests/mocks"

	rbacMocks "neosim_go/internal/modules/rbac/tests/mocks"
	userMocks "neosim_go/internal/modules/users/tests/mocks"

	menuContracts "neosim_go/internal/modules/menu/menu/contracts"
	rbacModels "neosim_go/internal/modules/rbac/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

func TestMain(m *testing.M) {
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")
	fmt.Println("\033[35m  Menu Service Test Suite\033[0m")
	fmt.Println("\033[34m" + strings.Repeat("─", 55) + "\033[0m")

	code := m.Run()

	if code == 0 {
		fmt.Println("\n\033[32m✓  PASS\033[0m  neosim_go/internal/modules/menu/menu")
	} else {
		fmt.Println("\n\033[31m✗  FAIL\033[0m  neosim_go/internal/modules/menu/menu")
	}

	os.Exit(code)
}

type MenuServiceTestSuite struct {
	suite.Suite
	repo     *mocks.MenuRepositoryMock
	rbacRepo *rbacMocks.MockRBACRepository
	authRepo *mocks.AuthRepositoryMock
	userRepo *userMocks.MockUserRepository
	svc      menuContracts.Service
	cfg      *config.Config
}

func (s *MenuServiceTestSuite) SetupTest() {
	s.repo = new(mocks.MenuRepositoryMock)
	s.rbacRepo = new(rbacMocks.MockRBACRepository)
	s.authRepo = new(mocks.AuthRepositoryMock)
	s.userRepo = new(userMocks.MockUserRepository)
	s.cfg = &config.Config{
		DefaultPageSize:    10,
		DefaultPageSizeMax: 10,
	}
	s.svc = services.NewMenuService(s.repo, s.rbacRepo, s.authRepo, s.userRepo, s.cfg)

	s.userRepo.On("GetByID", mock.Anything).Return(nil, nil).Maybe()
	s.userRepo.On("GetByIDs", mock.Anything).Return(nil, nil).Maybe()

	// Stub default RBAC lookup (validasi roles/permissions di Create/Update)
	s.rbacRepo.On("GetRolesByNames", mock.Anything, mock.Anything).
		Return(nil, nil).Maybe()
	s.rbacRepo.On("GetPermissionsByNames", mock.Anything, mock.Anything).
		Return(nil, nil).Maybe()

	// Stub default HasChildren (dipanggil di DeleteMenu)
	//s.repo.On("HasChildren", mock.Anything, mock.Anything).
	//	Return(false, nil).Maybe()

}

func TestMenuService(t *testing.T) {
	suite.Run(t, new(MenuServiceTestSuite))
}

func superadminActor() he.AuthContext {
	return he.AuthContext{UserID: 1, IsSuperadmin: true}
}

func regularActor() he.AuthContext {
	return he.AuthContext{UserID: 2, IsSuperadmin: false}
}

func (s *MenuServiceTestSuite) mockHasPermission(perm string, result bool) {
	s.rbacRepo.On("HasPermission", regularActor().UserID, perm, mock.Anything).Return(result, nil).Maybe()
}

func (s *MenuServiceTestSuite) mockNoPermissions() {
	s.rbacRepo.On("HasPermission", regularActor().UserID, mock.Anything, mock.Anything).Return(false, nil)
}

// ── Create ────────────────────────────────────────────────────────────────────

func (s *MenuServiceTestSuite) Test_CreateMenu_Superadmin_Success() {
	req := &dto.CreateMenuRequest{Name: "Test Menu"}
	actor := superadminActor()

	s.repo.On("CreateMenu", mock.AnythingOfType("*models.Menu")).Return(nil)

	result, err := s.svc.CreateMenu(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
	s.repo.AssertExpectations(s.T())
}

func (s *MenuServiceTestSuite) Test_CreateMenu_WithPermission_Success() {
	req := &dto.CreateMenuRequest{Name: "Test Menu"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(true, nil)
	s.repo.On("CreateMenu", mock.AnythingOfType("*models.Menu")).Return(nil)

	result, err := s.svc.CreateMenu(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.repo.AssertExpectations(s.T())
}

func (s *MenuServiceTestSuite) Test_CreateMenu_WithManagePermission_Success() {
	req := &dto.CreateMenuRequest{Name: "Test"}
	actor := regularActor()

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyCreate).Return(false, nil)
	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyManage).Return(true, nil)
	s.repo.On("CreateMenu", mock.AnythingOfType("*models.Menu")).Return(nil)

	result, err := s.svc.CreateMenu(context.Background(), req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *MenuServiceTestSuite) Test_CreateMenu_Forbidden() {
	req := &dto.CreateMenuRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateMenu(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *MenuServiceTestSuite) Test_CreateMenu_RepoError() {
	req := &dto.CreateMenuRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateMenu", mock.AnythingOfType("*models.Menu")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateMenu(context.Background(), req, actor)

	s.Nil(result)
	s.Error(err)
}

// ── GetByID ───────────────────────────────────────────────────────────────────

func (s *MenuServiceTestSuite) Test_GetMenuByID_Superadmin_Success() {
	actor := superadminActor()
	item := factories.NewMenuFactory().Make()
	item.ID = 1

	s.repo.On("GetMenuByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMenuByID(context.Background(), 1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
	s.Equal(item.Name, result.Name)
}

func (s *MenuServiceTestSuite) Test_GetMenuByID_WithPermission_Success() {
	actor := regularActor()
	item := factories.NewMenuFactory().Make()
	item.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("GetMenuByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMenuByID(context.Background(), 1, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *MenuServiceTestSuite) Test_GetMenuByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetMenuByID(context.Background(), 1, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *MenuServiceTestSuite) Test_GetMenuByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMenuByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetMenuByID(context.Background(), 999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *MenuServiceTestSuite) Test_GetMenuByID_RepoError() {
	actor := superadminActor()

	s.repo.On("GetMenuByID", int64(1)).Return(nil, fmt.Errorf("db error"))

	result, err := s.svc.GetMenuByID(context.Background(), 1, actor)

	s.Nil(result)
	s.Error(err)
}

// ── List ──────────────────────────────────────────────────────────────────────

func (s *MenuServiceTestSuite) Test_ListMenu_Superadmin_Success() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}
	items := []models.Menu{
		*factories.NewMenuFactory().Make(),
		*factories.NewMenuFactory().Make(),
	}

	s.repo.On("ListMenu", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListMenu(context.Background(), 1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *MenuServiceTestSuite) Test_ListMenu_WithPermission_Success() {
	actor := regularActor()
	filter := &dto.FilterMenuRequest{}
	items := []models.Menu{*factories.NewMenuFactory().Make()}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("ListMenu", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListMenu(context.Background(), 1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

func (s *MenuServiceTestSuite) Test_ListMenu_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMenuRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListMenu(context.Background(), 1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *MenuServiceTestSuite) Test_ListMenu_DefaultPagination() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	s.repo.On("ListMenu", 1, 10, filter).Return([]models.Menu{}, int64(0), nil)

	result, total, err := s.svc.ListMenu(context.Background(), 0, 0, filter, actor)

	s.NoError(err)
	s.Equal(int64(0), total)
	s.Empty(result)
}

func (s *MenuServiceTestSuite) Test_ListMenu_PageSizeCapped() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	s.repo.On("ListMenu", 1, 10, filter).Return([]models.Menu{}, int64(0), nil)

	_, _, err := s.svc.ListMenu(context.Background(), 1, 999, filter, actor)

	s.NoError(err)
	s.repo.AssertCalled(s.T(), "ListMenu", 1, 10, filter)
}

func (s *MenuServiceTestSuite) Test_ListMenu_WithNameFilter() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{Name: "test"}
	items := []models.Menu{*factories.NewMenuFactory().Make()}

	s.repo.On("ListMenu", 1, 10, filter).Return(items, int64(1), nil)

	result, total, err := s.svc.ListMenu(context.Background(), 1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(1), total)
	s.Len(result, 1)
}

// ── Update ────────────────────────────────────────────────────────────────────

func (s *MenuServiceTestSuite) Test_UpdateMenu_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateMenuRequest{Name: &newName}

	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMenu", mock.AnythingOfType("*models.Menu")).Return(nil)

	result, err := s.svc.UpdateMenu(context.Background(), 1, req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(newName, result.Name)
}

func (s *MenuServiceTestSuite) Test_UpdateMenu_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1
	newName := "Updated"
	req := &dto.UpdateMenuRequest{Name: &newName}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyUpdate).Return(true, nil)
	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMenu", mock.AnythingOfType("*models.Menu")).Return(nil)

	result, err := s.svc.UpdateMenu(context.Background(), 1, req, actor)

	s.NoError(err)
	s.NotNil(result)
}

func (s *MenuServiceTestSuite) Test_UpdateMenu_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateMenuRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateMenu(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *MenuServiceTestSuite) Test_UpdateMenu_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateMenuRequest{}

	s.repo.On("GetMenuByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateMenu(context.Background(), 999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *MenuServiceTestSuite) Test_UpdateMenu_PartialFields() {
	actor := superadminActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1
	originalName := existing.Name
	newLink := "/dashboard"
	req := &dto.UpdateMenuRequest{Link: &newLink}

	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMenu", mock.MatchedBy(func(m *models.Menu) bool {
		return m.Name == originalName && m.Link != nil && *m.Link == newLink
	})).Return(nil)

	result, err := s.svc.UpdateMenu(context.Background(), 1, req, actor)

	s.NoError(err)
	s.Equal(originalName, result.Name)
	s.NotNil(result.Link)
	s.Equal(newLink, *result.Link)
}

func (s *MenuServiceTestSuite) Test_UpdateMenu_RepoError() {
	actor := superadminActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1
	req := &dto.UpdateMenuRequest{}

	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMenu", mock.AnythingOfType("*models.Menu")).Return(fmt.Errorf("db error"))

	result, err := s.svc.UpdateMenu(context.Background(), 1, req, actor)

	s.Nil(result)
	s.Error(err)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func (s *MenuServiceTestSuite) Test_DeleteMenu_Superadmin_Success() {
	actor := superadminActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1

	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("HasChildren", mock.Anything, int64(1)).Return(false, nil)
	s.repo.On("DeleteMenu", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMenu(context.Background(), 1, actor)

	s.NoError(err)
	s.repo.AssertExpectations(s.T())
}

func (s *MenuServiceTestSuite) Test_DeleteMenu_WithPermission_Success() {
	actor := regularActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyDelete).Return(true, nil)
	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("HasChildren", mock.Anything, int64(1)).Return(false, nil)
	s.repo.On("DeleteMenu", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMenu(context.Background(), 1, actor)

	s.NoError(err)
}

func (s *MenuServiceTestSuite) Test_DeleteMenu_HasChildren_Conflict() {
	actor := superadminActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1

	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("HasChildren", mock.Anything, int64(1)).Return(true, nil)

	// TIDAK ada stub DeleteMenu — kalau dipanggil, test gagal (sesuai harapan)

	err := s.svc.DeleteMenu(context.Background(), 1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusConflict, appErr.Code)
	s.Contains(appErr.Message, "sub-menu")
	s.repo.AssertNotCalled(s.T(), "DeleteMenu", mock.Anything, mock.Anything, mock.Anything)
}

func (s *MenuServiceTestSuite) Test_DeleteMenu_RepoError() {
	actor := superadminActor()
	existing := factories.NewMenuFactory().Make()
	existing.ID = 1

	s.repo.On("GetMenuByID", int64(1)).Return(existing, nil)
	s.repo.On("HasChildren", mock.Anything, int64(1)).Return(false, nil)
	s.repo.On("DeleteMenu", int64(1), actor.UserID).Return(fmt.Errorf("db error"))

	err := s.svc.DeleteMenu(context.Background(), 1, actor)

	s.Error(err)
}

// ── ListSelect ────────────────────────────────────────────────────────────────

func (s *MenuServiceTestSuite) Test_ListMenuSelect_Superadmin_Success() {
	actor := superadminActor()
	search := ""
	items := []models.Menu{
		*factories.NewMenuFactory().Make(),
		*factories.NewMenuFactory().Make(),
	}

	s.repo.On("ListSelectMenu", search).Return(items, nil)

	result, err := s.svc.ListMenuSelect(context.Background(), search, actor)

	s.NoError(err)
	s.Len(result, 2)
	s.repo.AssertExpectations(s.T())
}

func (s *MenuServiceTestSuite) Test_ListMenuSelect_WithPermission_Success() {
	actor := regularActor()
	search := "dashboard"
	items := []models.Menu{*factories.NewMenuFactory().Make()}

	s.rbacRepo.On("HasPermission", actor.UserID, rbacModels.PermAnyRead).Return(true, nil)
	s.repo.On("ListSelectMenu", search).Return(items, nil)

	result, err := s.svc.ListMenuSelect(context.Background(), search, actor)

	s.NoError(err)
	s.Len(result, 1)
}

func (s *MenuServiceTestSuite) Test_ListMenuSelect_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.ListMenuSelect(context.Background(), "", actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *MenuServiceTestSuite) Test_ListMenuSelect_Empty_NotFound() {
	actor := superadminActor()

	s.repo.On("ListSelectMenu", "").Return([]models.Menu{}, nil)

	result, err := s.svc.ListMenuSelect(context.Background(), "", actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusNotFound, appErr.Code)
	s.Contains(appErr.Message, "tidak ditemukan")
}

func (s *MenuServiceTestSuite) Test_ListMenuSelect_RepoError() {
	actor := superadminActor()
	search := "x"

	s.repo.On("ListSelectMenu", search).Return(nil, fmt.Errorf("db error"))

	result, err := s.svc.ListMenuSelect(context.Background(), search, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *MenuServiceTestSuite) Test_ListMenuSelect_WithSearch() {
	actor := superadminActor()
	search := "admin"
	items := []models.Menu{*factories.NewMenuFactory().Make()}

	s.repo.On("ListSelectMenu", search).Return(items, nil)

	result, err := s.svc.ListMenuSelect(context.Background(), search, actor)

	s.NoError(err)
	s.Len(result, 1)
	s.repo.AssertCalled(s.T(), "ListSelectMenu", search)
}

// ── ListTree ──────────────────────────────────────────────────────────────────

func (s *MenuServiceTestSuite) Test_ListMenuTree_Superadmin_Success() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	// Bangun data: root (ID=1) dengan 2 child (ID=2, ID=3)
	root := factories.NewMenuFactory().Make()
	root.ID = 1
	root.ParentID = nil
	root.Order = 1

	child1 := factories.NewMenuFactory().Make()
	child1.ID = 2
	child1.ParentID = &root.ID
	child1.Order = 2

	child2 := factories.NewMenuFactory().Make()
	child2.ID = 3
	child2.ParentID = &root.ID
	child2.Order = 1

	items := []models.Menu{*child2, *root, *child1} // urutan sengaja diacak

	s.repo.On("ListMenu", 1, 10000, mock.AnythingOfType("*dto.FilterMenuRequest")).
		Return(items, int64(3), nil)

	result, err := s.svc.ListMenuTree(context.Background(), filter, actor)

	s.NoError(err)
	s.Len(result, 1) // 1 root
	s.Equal(int64(1), result[0].ID)
	s.Len(result[0].Children, 2) // 2 child
	// child2 (Order=1) harus lebih dulu dari child1 (Order=2)
	s.Equal(int64(3), result[0].Children[0].ID)
	s.Equal(int64(2), result[0].Children[1].ID)
}

func (s *MenuServiceTestSuite) Test_ListMenuTree_DeepNested() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	// Root(1) → A(2) → B(3)
	root := factories.NewMenuFactory().Make()
	root.ID = 1
	root.ParentID = nil
	root.Order = 1

	a := factories.NewMenuFactory().Make()
	a.ID = 2
	a.ParentID = &root.ID
	a.Order = 1

	b := factories.NewMenuFactory().Make()
	b.ID = 3
	b.ParentID = &a.ID
	b.Order = 1

	s.repo.On("ListMenu", 1, 10000, mock.AnythingOfType("*dto.FilterMenuRequest")).
		Return([]models.Menu{*root, *a, *b}, int64(3), nil)

	result, err := s.svc.ListMenuTree(context.Background(), filter, actor)

	s.NoError(err)
	s.Len(result, 1)
	s.Equal(int64(1), result[0].ID)
	s.Len(result[0].Children, 1)
	s.Equal(int64(2), result[0].Children[0].ID)
	s.Len(result[0].Children[0].Children, 1)
	s.Equal(int64(3), result[0].Children[0].Children[0].ID)
}

func (s *MenuServiceTestSuite) Test_ListMenuTree_MultipleRoots() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	r1 := factories.NewMenuFactory().Make()
	r1.ID = 1
	r1.ParentID = nil
	r1.Order = 2

	r2 := factories.NewMenuFactory().Make()
	r2.ID = 2
	r2.ParentID = nil
	r2.Order = 1

	s.repo.On("ListMenu", 1, 10000, mock.AnythingOfType("*dto.FilterMenuRequest")).
		Return([]models.Menu{*r1, *r2}, int64(2), nil)

	result, err := s.svc.ListMenuTree(context.Background(), filter, actor)

	s.NoError(err)
	s.Len(result, 2)
	// r2 (Order=1) lebih dulu dari r1 (Order=2)
	s.Equal(int64(2), result[0].ID)
	s.Equal(int64(1), result[1].ID)
}

func (s *MenuServiceTestSuite) Test_ListMenuTree_OrphanBecomesRoot() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	// Node dengan parent_id=999 tapi parent-nya tidak ada di hasil
	orphan := factories.NewMenuFactory().Make()
	orphan.ID = 1
	missingParent := int64(999)
	orphan.ParentID = &missingParent

	s.repo.On("ListMenu", 1, 10000, mock.AnythingOfType("*dto.FilterMenuRequest")).
		Return([]models.Menu{*orphan}, int64(1), nil)

	result, err := s.svc.ListMenuTree(context.Background(), filter, actor)

	s.NoError(err)
	s.Len(result, 1) // orphan dijadikan root
	s.Equal(int64(1), result[0].ID)
}

func (s *MenuServiceTestSuite) Test_ListMenuTree_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMenuRequest{}
	s.mockNoPermissions()

	result, err := s.svc.ListMenuTree(context.Background(), filter, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *MenuServiceTestSuite) Test_ListMenuTree_Empty() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	s.repo.On("ListMenu", 1, 10000, mock.AnythingOfType("*dto.FilterMenuRequest")).
		Return([]models.Menu{}, int64(0), nil)

	result, err := s.svc.ListMenuTree(context.Background(), filter, actor)

	s.NoError(err)
	s.Empty(result)
}

func (s *MenuServiceTestSuite) Test_ListMenuTree_RepoError() {
	actor := superadminActor()
	filter := &dto.FilterMenuRequest{}

	s.repo.On("ListMenu", 1, 10000, mock.AnythingOfType("*dto.FilterMenuRequest")).
		Return(nil, int64(0), fmt.Errorf("db error"))

	result, err := s.svc.ListMenuTree(context.Background(), filter, actor)

	s.Nil(result)
	s.Error(err)
}
