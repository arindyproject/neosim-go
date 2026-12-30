package tests

import (
	"context"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/mock"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/modules/farmasi/gudang/tests/factories"

	appErrors "neosim_go/internal/shared/errors"
)

// Catatan: suite FarmasiGudangServiceTestSuite, TestMain, dan helper
// (superadminActor, regularActor, mockNoPermissions, dst) sudah didefinisikan
// di gudang_service_test.go. File ini HANYA menambah skenario test untuk
// Member, memakai s.svc / s.repo yang SAMA (satu service & repository
// untuk seluruh sub-module gudang).

func (s *FarmasiGudangServiceTestSuite) Test_CreateMember_Superadmin_Success() {
	req := &dto.CreateMemberRequest{Name: "Test Member"}
	actor := superadminActor()

	s.repo.On("CreateMember", mock.AnythingOfType("*models.Member")).Return(nil)

	result, err := s.svc.CreateMember(context.Background(),req, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(req.Name, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMember_Forbidden() {
	req := &dto.CreateMemberRequest{Name: "Test"}
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.CreateMember(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_CreateMember_RepoError() {
	req := &dto.CreateMemberRequest{Name: "Test"}
	actor := superadminActor()

	s.repo.On("CreateMember", mock.AnythingOfType("*models.Member")).Return(fmt.Errorf("db error"))

	result, err := s.svc.CreateMember(context.Background(),req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMemberByID_Success() {
	actor := superadminActor()
	item := factories.NewMemberFactory().Make()
	item.ID = 1

	s.repo.On("GetMemberByID", int64(1)).Return(item, nil)

	result, err := s.svc.GetMemberByID(context.Background(),1, actor)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(item.ID, result.ID)
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMemberByID_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMemberByID", int64(999)).Return(nil, nil)

	result, err := s.svc.GetMemberByID(context.Background(),999, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_GetMemberByID_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	result, err := s.svc.GetMemberByID(context.Background(),1, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMember_Success() {
	actor := superadminActor()
	filter := &dto.FilterMemberRequest{}
	items := []models.Member{
		*factories.NewMemberFactory().Make(),
		*factories.NewMemberFactory().Make(),
	}

	s.repo.On("ListMember", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListMember(context.Background(),1, 10, filter, actor)

	s.NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiGudangServiceTestSuite) Test_ListMember_Forbidden() {
	actor := regularActor()
	filter := &dto.FilterMemberRequest{}
	s.mockNoPermissions()

	result, total, err := s.svc.ListMember(context.Background(),1, 10, filter, actor)

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMember_Success() {
	actor := superadminActor()
	existing := factories.NewMemberFactory().Make()
	existing.ID = 1
	newName := "Updated Name"
	req := &dto.UpdateMemberRequest{Name: &newName}

	s.repo.On("GetMemberByID", int64(1)).Return(existing, nil)
	s.repo.On("UpdateMember", mock.AnythingOfType("*models.Member")).Return(nil)

	result, err := s.svc.UpdateMember(context.Background(),1, req, actor)

	s.NoError(err)
	s.Equal(newName, result.Name)
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMember_NotFound() {
	actor := superadminActor()
	req := &dto.UpdateMemberRequest{}

	s.repo.On("GetMemberByID", int64(999)).Return(nil, nil)

	result, err := s.svc.UpdateMember(context.Background(),999, req, actor)

	s.Nil(result)
	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_UpdateMember_Forbidden() {
	actor := regularActor()
	req := &dto.UpdateMemberRequest{}
	s.mockNoPermissions()

	result, err := s.svc.UpdateMember(context.Background(),1, req, actor)

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMember_Success() {
	actor := superadminActor()
	existing := factories.NewMemberFactory().Make()
	existing.ID = 1

	s.repo.On("GetMemberByID", int64(1)).Return(existing, nil)
	s.repo.On("DeleteMember", int64(1), actor.UserID).Return(nil)

	err := s.svc.DeleteMember(context.Background(),1, actor)

	s.NoError(err)
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMember_NotFound() {
	actor := superadminActor()

	s.repo.On("GetMemberByID", int64(999)).Return(nil, nil)

	err := s.svc.DeleteMember(context.Background(),999, actor)

	s.Error(err)
	s.Contains(err.Error(), "tidak ditemukan")
}

func (s *FarmasiGudangServiceTestSuite) Test_DeleteMember_Forbidden() {
	actor := regularActor()
	s.mockNoPermissions()

	err := s.svc.DeleteMember(context.Background(),1, actor)

	s.Error(err)
	var appErr *appErrors.AppError
	s.ErrorAs(err, &appErr)
	s.Equal(http.StatusForbidden, appErr.Code)
}
