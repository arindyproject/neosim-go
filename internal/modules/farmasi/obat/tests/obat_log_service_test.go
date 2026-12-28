package tests

import (
	"context"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/mock"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/modules/farmasi/obat/tests/factories"
	appErrors "neosim_go/internal/shared/errors"
)

// Suite, actor, dan mockNoPermissions ada di obat_service_test.go.

func (s *FarmasiObatServiceTestSuite) assertAppErrorCode(err error, code int) {
	var appErr *appErrors.AppError
	s.Require().ErrorAs(err, &appErr)
	s.Equal(code, appErr.Code)
}

// ── GetObatLogByID (daftar log per obat) ──────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_GetObatLogByID_Success() {
	item := factories.NewObatLogFactory().With("obat_id", int64(3)).Make()

	// ID dari argumen harus menimpa ObatID yang ada di filter
	s.repo.On("ListObatLog", 1, 10, mock.MatchedBy(func(f *dto.FilterObatLogRequest) bool {
		return f.ObatID == 3 && f.SortOrder == "desc"
	})).Return([]models.ObatLog{*item}, int64(1), nil)

	filter := &dto.FilterObatLogRequest{ObatID: 99}
	result, total, err := s.svc.GetObatLogByID(context.Background(), 3, 1, 10, filter, superadminActor())

	s.Require().NoError(err)
	s.Require().Len(result, 1)
	s.Equal(int64(1), total)
	s.Equal(int64(3), result[0].ObatID)
	s.JSONEq(string(item.Changes), string(result[0].Changes))
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatLogByID_NilFilter() {
	s.repo.On("ListObatLog", 1, 10, mock.MatchedBy(func(f *dto.FilterObatLogRequest) bool {
		return f != nil && f.ObatID == 3
	})).Return([]models.ObatLog{}, int64(0), nil)

	result, total, err := s.svc.GetObatLogByID(context.Background(), 3, 0, 10, nil, superadminActor())

	s.Require().NoError(err)
	s.Empty(result)
	s.Equal(int64(0), total)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatLogByID_RepoError() {
	s.repo.On("ListObatLog", 1, 10, mock.Anything).Return(nil, int64(0), fmt.Errorf("db error"))

	result, total, err := s.svc.GetObatLogByID(context.Background(), 3, 1, 10, nil, superadminActor())

	s.Nil(result)
	s.Equal(int64(0), total)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_GetObatLogByID_Forbidden() {
	s.mockNoPermissions()

	result, total, err := s.svc.GetObatLogByID(context.Background(), 3, 1, 10, nil, regularActor())

	s.Nil(result)
	s.Equal(int64(0), total)
	s.assertAppErrorCode(err, http.StatusForbidden)
}

// ── ListObatLog ───────────────────────────────────────────────────────

func (s *FarmasiObatServiceTestSuite) Test_ListObatLog_Success() {
	filter := &dto.FilterObatLogRequest{}
	items := []models.ObatLog{
		*factories.NewObatLogFactory().Make(),
		*factories.NewObatLogFactory().Make(),
	}
	s.repo.On("ListObatLog", 1, 10, filter).Return(items, int64(2), nil)

	result, total, err := s.svc.ListObatLog(context.Background(), 1, 10, filter, superadminActor())

	s.Require().NoError(err)
	s.Equal(int64(2), total)
	s.Len(result, 2)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatLog_NormalizesFilter() {
	filter := &dto.FilterObatLogRequest{Aksi: " update ", Field: "NAME"}
	s.repo.On("ListObatLog", 1, 10, mock.MatchedBy(func(f *dto.FilterObatLogRequest) bool {
		return f.Aksi == "UPDATE" && f.Field == "name" && f.SortOrder == "desc"
	})).Return([]models.ObatLog{}, int64(0), nil)

	result, total, err := s.svc.ListObatLog(context.Background(), 0, 10, filter, superadminActor())

	s.Require().NoError(err)
	s.Empty(result)
	s.Equal(int64(0), total)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatLog_RepoError() {
	filter := &dto.FilterObatLogRequest{}
	s.repo.On("ListObatLog", 1, 10, filter).Return(nil, int64(0), fmt.Errorf("db error"))

	result, _, err := s.svc.ListObatLog(context.Background(), 1, 10, filter, superadminActor())

	s.Nil(result)
	s.Error(err)
}

func (s *FarmasiObatServiceTestSuite) Test_ListObatLog_Forbidden() {
	s.mockNoPermissions()

	result, total, err := s.svc.ListObatLog(context.Background(), 1, 10, &dto.FilterObatLogRequest{}, regularActor())

	s.Nil(result)
	s.Equal(int64(0), total)
	s.assertAppErrorCode(err, http.StatusForbidden)
}
