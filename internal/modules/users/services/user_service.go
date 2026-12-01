package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"neosim_go/config"
	authModels "neosim_go/internal/modules/auth/models"
	menuDto "neosim_go/internal/modules/menu/menu/dto"
	rbacDto "neosim_go/internal/modules/rbac/dto"
	"neosim_go/internal/modules/users/dto"
	"neosim_go/internal/modules/users/models"

	appErrors "neosim_go/internal/shared/errors"

	"golang.org/x/crypto/bcrypt"

	he "neosim_go/internal/shared/httputil"
)

// ─── CRUD ──────────────────────────────────────────────────────────────────────

// CreateUser --------------------------------------------------------------------
func (s *service) CreateUser(ctx context.Context, req *dto.CreateUserRequest, actor he.AuthContext) (*dto.UserSimpleResponse, error) {
	can, err := s.canCreateUser(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat user baru.", nil)
	}

	if existing, _ := s.repo.GetByUsername(ctx, req.Username); existing != nil {
		return nil, appErrors.BadRequest("username sudah digunakan")
	}
	if existing, _ := s.repo.GetByEmail(ctx, req.Email); existing != nil {
		return nil, appErrors.BadRequest("email sudah digunakan")
	}

	hashed, err := s.hashPassword(req.Password)
	if err != nil {
		return nil, appErrors.Internal("gagal memproses password")
	}

	defaultSettingsList := models.DefaultSettings()
	settingsBytes, err := json.Marshal(defaultSettingsList)
	if err != nil {
		return nil, appErrors.Internal("gagal memproses setting bawaan")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	isStaff := false
	if req.IsStaff != nil {
		isStaff = *req.IsStaff
	}
	isSuperadmin := false
	if req.IsSuperadmin != nil {
		isSuperadmin = *req.IsSuperadmin
	}

	user := &models.User{
		Username:     req.Username,
		Email:        req.Email,
		Name:         req.Name,
		Password:     hashed,
		IsActive:     isActive,
		IsStaff:      isStaff,
		IsSuperadmin: isSuperadmin,
		Settings:     models.JSONB(settingsBytes),
		CreatedBy:    &actor.UserID,
		UpdatedBy:    &actor.UserID,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal membuat user")
	}

	roles, _ := s.buildUserRBAC(ctx, user.ID)

	return dto.ToUserSimpleResponse(dto.UserSimpleResponseParams{
		User:  user,
		Roles: roles,
	}), nil
} // CreateUser ------------------------------------------------------------------

// GetUserByID -------------------------------------------------------------------
func (s *service) GetUserByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canReadUser(ctx, actor, id)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	// Ambil RBAC data
	roles, permissions := s.buildUserRBAC(ctx, user.ID)

	// Ambil creator
	creator := s.buildCreator(ctx, user.CreatedBy)

	// Ambil login histories jika user memiliki akses untuk melihatnya
	// Jika tidak memiliki akses, histories akan tetap kosong
	// jiks user superadmin atau staff, maka bisa melihat histories login user lain
	canViewHistories, _ := s.canReadUserHistoryLogin(ctx, actor, user.ID)
	histories := []authModels.LoginHistory{}
	if canViewHistories {
		h, err := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)
		if err == nil {
			histories = h
		}
	}
	menus := []*menuDto.MenuTreeSimpelResponse{}
	canReadUserFull, _ := s.canReadUserFull(ctx, actor, user.ID)

	if canReadUserFull {
		// 4. ✅ Menu tree untuk user yang di-fetch
		menus, err = s.BuildMenuTreeForUser(ctx, user, roles, permissions)
		if err != nil {
			// Menu gagal di-fetch bukan alasan menggagalkan seluruh request
			// — log kalau perlu, set ke empty
			menus = []*menuDto.MenuTreeSimpelResponse{}
		}
	}

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
		Menus:       menus, // ← TAMBAHAN
	}, can), nil
} // GetUserByID -----------------------------------------------------------------

// GetUserByUsername -------------------------------------------------------------
func (s *service) GetUserByUsername(ctx context.Context, username string, actor he.AuthContext) (*dto.UserResponse, error) {

	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	can, err := s.canReadUser(ctx, actor, user.ID)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)

	// Ambil login histories jika user memiliki akses untuk melihatnya
	// Jika tidak memiliki akses, histories akan tetap kosong
	// jiks user superadmin atau staff, maka bisa melihat histories login user lain
	canViewHistories, _ := s.canReadUserHistoryLogin(ctx, actor, user.ID)
	histories := []authModels.LoginHistory{}
	if canViewHistories {
		h, err := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)
		if err == nil {
			histories = h
		}
	}

	menus := []*menuDto.MenuTreeSimpelResponse{}
	canReadUserFull, _ := s.canReadUserFull(ctx, actor, user.ID)

	if canReadUserFull {
		// 4. ✅ Menu tree untuk user yang di-fetch
		menus, err = s.BuildMenuTreeForUser(ctx, user, roles, permissions)
		if err != nil {
			// Menu gagal di-fetch bukan alasan menggagalkan seluruh request
			// — log kalau perlu, set ke empty
			menus = []*menuDto.MenuTreeSimpelResponse{}
		}
	}

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
		Menus:       menus,
	}, can), nil
} // GetUserByUsername -----------------------------------------------------------

// GetUserByEmail ----------------------------------------------------------------
func (s *service) GetUserByEmail(ctx context.Context, email string, actor he.AuthContext) (*dto.UserResponse, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	can, err := s.canReadUser(ctx, actor, user.ID)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	menus := []*menuDto.MenuTreeSimpelResponse{}
	canReadUserFull, _ := s.canReadUserFull(ctx, actor, user.ID)

	if canReadUserFull {
		// 4. ✅ Menu tree untuk user yang di-fetch
		menus, err = s.BuildMenuTreeForUser(ctx, user, roles, permissions)
		if err != nil {
			// Menu gagal di-fetch bukan alasan menggagalkan seluruh request
			// — log kalau perlu, set ke empty
			menus = []*menuDto.MenuTreeSimpelResponse{}
		}
	}

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
		Menus:       menus,
	}, can), nil
} // GetUserByEmail --------------------------------------------------------------

// ListUsers ---------------------------------------------------------------------
func (s *service) ListUsers(ctx context.Context, page, pageSize int, filter *dto.UserFilter) ([]dto.UserSimpleResponse, int64, error) {
	// Normalisasi paginasi
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Normalisasi filter & sorting (filter bisa nil kalau dipanggil dari tempat lain)
	if filter == nil {
		filter = &dto.UserFilter{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "asc"
	}
	// Validasi sort_by dilakukan di repository (whitelist);
	// nilai tidak valid otomatis jatuh ke default created_at DESC.

	users, total, err := s.repo.List(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	// Jika data kosong, kembalikan error spesifik (ditangkap handler jadi 404)
	if len(users) == 0 {
		return nil, 0, errors.New("user tidak ditemukan")
	}

	// 1. Kumpulkan semua User ID untuk batching query
	userIDs := make([]int64, len(users))
	for i, u := range users {
		userIDs[i] = u.ID
	}

	// 2. Ambil roles secara batch (1x query tambahan, bukan N kali)
	userRolesMap := s.buildUsersRBAC(ctx, userIDs)

	return dto.ToUserListResponse(users, userRolesMap), total, nil
} // ListUsers -------------------------------------------------------------------

// UpdateUser --------------------------------------------------------------------
func (s *service) UpdateUser(ctx context.Context, id int64, req *dto.UpdateUserRequest, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canUpdateUser(ctx, actor, id)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		if existing, _ := s.repo.GetByEmail(ctx, *req.Email); existing != nil && existing.ID != id {
			return nil, appErrors.BadRequest("email sudah digunakan")
		}
		user.Email = *req.Email
	}

	if req.Username != nil {
		if existing, _ := s.repo.GetByUsername(ctx, *req.Username); existing != nil && existing.ID != id {
			return nil, appErrors.BadRequest("username sudah digunakan")
		}
		user.Username = *req.Username
	}

	user.UpdatedBy = &actor.UserID
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal mengupdate user")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
} // UpdateUser ------------------------------------------------------------------

// DeleteUser --------------------------------------------------------------------
func (s *service) DeleteUser(ctx context.Context, id int64, reason string, actor he.AuthContext) error {
	can, err := s.canDeleteUser(ctx, actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak bisa menghapus user.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return appErrors.NotFound("user tidak ditemukan")
	}
	if user.ID == actor.UserID {
		return appErrors.BadRequest("tidak bisa menghapus akun sendiri")
	}

	// Teruskan ID, ID Penghapus (Actor), dan Alasan ke repository
	return s.repo.Delete(ctx, id, actor.UserID, reason)
} // DeleteUser ------------------------------------------------------------------

// ListDeletedUsers --------------------------------------------------------------
func (s *service) ListDeletedUsers(ctx context.Context, page, pageSize int, filter *dto.UserDeletedFilter, actor he.AuthContext) ([]dto.UserDeletedResponse, int64, error) {
	can, err := s.canDeleteUser(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak bisa menghapus user.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Panggil repo khusus deleted list
	users, total, err := s.repo.DeletedList(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	// Antisipasi Error 500 jika data kosong
	if len(users) == 0 {
		return nil, 0, errors.New("data sampah user kosong")
	}

	// 1. Kumpulkan semua User ID untuk batching query
	userIDs := make([]int64, len(users))
	for i, u := range users {
		userIDs[i] = u.ID
	}

	// 2. Ambil data roles secara batch (Hanya 1x query tambahan, bukan N kali)
	userRolesMap := s.buildUsersRBAC(ctx, userIDs)

	// 3. Ambil data creator dan deleter secara batch untuk semua user yang dihapus
	creatorsMap := make(map[int64]*models.UserCreator)
	deletersMap := make(map[int64]*models.UserCreator)
	for _, u := range users {
		creatorsMap[u.ID] = s.buildCreator(ctx, u.CreatedBy)
		deletersMap[u.ID] = s.buildCreator(ctx, u.DeletedBy)
	}

	// 4. Convert ke response DTO dengan data lengkap (roles, creator, deleter)

	// Mengonversi data models.User ke DTO response ringkas
	return dto.ToUserDeletedListResponse(users, userRolesMap, creatorsMap, deletersMap), total, nil
} // ListDeletedUsers ------------------------------------------------------------

// ─── Settings ──────────────────────────────────────────────────────────────────
func (s *service) GetSettings(ctx context.Context, id int64, actor he.AuthContext) ([]models.UserSetting, error) {
	can, err := s.canUpdateUser(ctx, actor, id)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}
	return s.repo.GetSettings(ctx, id)
}

func (s *service) UpdateSettings(ctx context.Context, id int64, req *dto.UpdateSettingsRequest, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canUpdateUser(ctx, actor, id)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	// 1. Ambil settings yang sudah tersimpan
	current, err := user.GetSettings()
	if err != nil {
		return nil, appErrors.Internal("gagal membaca settings user")
	}

	// 2. Index posisi tiap key di settings saat ini
	indexByKey := make(map[string]int, len(current))
	for i, st := range current {
		indexByKey[st.Key] = i
	}

	// 3. Validasi dulu semua input (all-or-nothing)
	var unknownKeys, invalidType []string
	for _, in := range req.Settings {
		idx, ok := indexByKey[in.Key]
		if !ok {
			unknownKeys = append(unknownKeys, in.Key)
			continue
		}
		if !isValueMatchType(current[idx].Type, in.Value) {
			invalidType = append(invalidType,
				fmt.Sprintf("%s (harus bertipe %s)", in.Key, current[idx].Type))
		}
	}
	if len(unknownKeys) > 0 {
		return nil, appErrors.BadRequest(
			"setting tidak ditemukan: " + strings.Join(unknownKeys, ", "))
	}
	if len(invalidType) > 0 {
		return nil, appErrors.BadRequest(
			"tipe value tidak sesuai: " + strings.Join(invalidType, ", "))
	}

	// 4. Merge: hanya Value yang diubah, Type/Description/key lain tetap
	for _, in := range req.Settings {
		current[indexByKey[in.Key]].Value = in.Value
	}

	if err := user.SetSettings(current); err != nil {
		return nil, appErrors.Internal("gagal memproses settings user")
	}

	user.UpdatedBy = &actor.UserID
	user.UpdatedAt = time.Now()

	// 5. Satu kali simpan
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal mengupdate settings user")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
}

// isValueMatchType memastikan value dari JSON sesuai tipe yang didefinisikan setting.
func isValueMatchType(settingType string, value interface{}) bool {
	switch settingType {
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "string":
		_, ok := value.(string)
		return ok
	case "number", "integer", "float":
		_, ok := value.(float64) // angka JSON di-decode jadi float64
		return ok
	default:
		return true // tipe lain (json/array/dll) tidak divalidasi
	}
} // ─── Settings ────────────────────────────────────────────────────────────────

// ─── Password ──────────────────────────────────────────────────────────────────
func (s *service) ChangePassword(ctx context.Context, id int64, req *dto.ChangePasswordRequest, actor he.AuthContext) (*dto.UserResponse, error) {
	if !actor.IsSuperadmin && actor.UserID != id {
		return nil, appErrors.Wrap(http.StatusForbidden, "Akses ditolak. Hanya bisa mengubah password sendiri.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}
	if !s.verifyPassword(req.OldPassword, user.Password) {
		return nil, appErrors.BadRequest("password lama tidak sesuai")
	}

	hashed, err := s.hashPassword(req.NewPassword)
	if err != nil {
		return nil, appErrors.Internal("gagal memproses password")
	}

	now := time.Now()
	user.Password = hashed
	user.PasswordChangedAt = &now
	user.UpdatedBy = &actor.UserID
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal mengupdate password")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
} // ─── Password ────────────────────────────────────────────────────────────────

// ─── Reset Password ────────────────────────────────────────────────────────────
func (s *service) ResetPassword(ctx context.Context, id int64, actor he.AuthContext) error {
	cfg := config.LoadConfig()

	can, err := s.canDeleteUser(ctx, actor) // Cek akses superadmin
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak bisa mereset password.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return appErrors.NotFound("user tidak ditemukan")
	}

	hashed, err := s.hashPassword(cfg.DefaultPassword)
	if err != nil {
		return appErrors.Internal("gagal memproses password")
	}

	user.Password = hashed
	user.PasswordChangedAt = func() *time.Time { t := time.Now(); return &t }()

	return s.repo.Update(ctx, user)
}

// ─── Upload Foto ───────────────────────────────────────────────────────────────
func (s *service) UploadPhoto(ctx context.Context, id int64, filename string, reader io.Reader, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canUpdateUser(ctx, actor, id)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	//lakukan update foto di sini, misal:
	//-----------------------------------------------------------------------------
	// ─── UPDATE FOTO DI SINI ───────────────────────────────────────────────────

	// 1. Simpan URL foto lama untuk dihapus nanti jika upload sukses
	var oldPhoto, oldThumbnail string
	if user.Photo != nil {
		oldPhoto = *user.Photo
	}
	if user.PhotoThumbnail != nil {
		oldThumbnail = *user.PhotoThumbnail
	}

	// 2. Konversi io.Reader ke multipart.File (aman untuk di-assert)
	multipartFile, ok := reader.(multipart.File)
	if !ok {
		multipartFile = nopCloser{reader}
	}

	// 3. Buat FileHeader buatan (Gunakan header.Size asli jika dikirim dari handler)
	fileHeader := &multipart.FileHeader{
		Filename: filename,
		Size:     0,
	}

	// 4. Jalankan upload foto original + thumbnail otomatis
	origURL, thumbURL, err := s.storageService.UploadImageWithThumbnail(multipartFile, fileHeader, "users")
	if err != nil {
		return nil, appErrors.BadRequest(fmt.Sprintf("gagal mengunggah foto: %v", err))
	}

	// 5. Pasang URL baru ke struct user
	user.Photo = &origURL
	user.PhotoThumbnail = &thumbURL

	// NYALAKAN NIL SAFETY CHECK UNTUK ACTOR
	// Menghindari panic jika context actor dikirim kosong/nil dari handler
	if actor != (he.AuthContext{}) {
		userID := actor.UserID // Menggunakan getter jika interface, atau cek nil pointer jika struct
		user.UpdatedBy = &userID
	}
	user.UpdatedAt = time.Now()

	// ─── END UPDATE FOTO ───────────────────────────────────────────────────────

	// 6. Simpan Perubahan ke Database
	if err := s.repo.Update(ctx, user); err != nil {
		// ROLLBACK FISIK: Hapus file baru di storage jika DB gagal menyimpan data
		_ = s.storageService.DeleteImageMultiple(origURL, thumbURL)
		return nil, appErrors.Internal("gagal mengupdate foto user")
	}

	// 7. HAPUS FOTO LAMA DARI STORAGE (Asynchronous / Background Process)
	go func(urls ...string) {
		if len(urls) > 0 {
			_ = s.storageService.DeleteImageMultiple(urls...)
		}
	}(oldPhoto, oldThumbnail)
	//-----------------------------------------------------------------------------

	// CATATAN: BLOK KODE DI BAWAH INI YANG SEBELUMNYA DUPLIKAT SUDAH DIHAPUS
	// (s.repo.Update(user) yang kedua dibuang)

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
}

// ─── Delete Photo ──────────────────────────────────────────────────────────────
func (s *service) DeletePhoto(ctx context.Context, id int64, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canUpdateUser(ctx, actor, id)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	// Simpan URL foto lama untuk dihapus nanti jika update sukses
	var oldPhoto, oldThumbnail string
	if user.Photo != nil {
		oldPhoto = *user.Photo
	}
	if user.PhotoThumbnail != nil {
		oldThumbnail = *user.PhotoThumbnail
	}

	user.Photo = nil
	user.PhotoThumbnail = nil

	if actor != (he.AuthContext{}) {
		userID := actor.UserID
		user.UpdatedBy = &userID
	}
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal menghapus foto user")
	}

	// Hapus file dari storage secara asynchronous
	go func(urls ...string) {
		if len(urls) > 0 {
			_ = s.storageService.DeleteImageMultiple(urls...)
		}
	}(oldPhoto, oldThumbnail)

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
}

// SetActiveStatus ---------------------------------------------------------------
func (s *service) SetActiveStatus(ctx context.Context, id int64, isActive bool, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canSetStatusUser(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}
	if user.ID == actor.UserID && !isActive {
		return nil, appErrors.BadRequest("tidak bisa menonaktifkan akun sendiri")
	}

	user.IsActive = isActive
	user.UpdatedBy = &actor.UserID
	user.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal mengupdate status aktif user")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
} // SetActiveStatus -------------------------------------------------------------

// SetStaffStatus ----------------------------------------------------------------
func (s *service) SetStaffStatus(ctx context.Context, id int64, isStaff bool, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canSetStatusUser(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	user.IsStaff = isStaff
	user.UpdatedBy = &actor.UserID
	user.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal mengupdate status staff user")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
} // SetStaffStatus --------------------------------------------------------------

// SetVerifiedStatus -------------------------------------------------------------
func (s *service) SetVerifiedStatus(ctx context.Context, id int64, isVerified bool, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canSetStatusUser(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}

	user.IsVerified = isVerified
	user.UpdatedBy = &actor.UserID
	user.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal mengupdate status verifikasi user")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
} // SetVerifiedStatus -----------------------------------------------------------

// SetSuperadminStatus -----------------------------------------------------------
func (s *service) SetSuperadminStatus(ctx context.Context, id int64, isSuperadmin bool, actor he.AuthContext) (*dto.UserResponse, error) {
	can, err := s.canSetStatusUser(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda Tidak bisa mengubah data ini.", nil)
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, appErrors.NotFound("user tidak ditemukan")
	}
	if user.ID == actor.UserID && !isSuperadmin {
		return nil, appErrors.BadRequest("tidak bisa mencabut superadmin dari akun sendiri")
	}

	user.IsSuperadmin = isSuperadmin
	user.UpdatedBy = &actor.UserID
	user.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, appErrors.Internal("gagal mengupdate status superadmin user")
	}

	roles, permissions := s.buildUserRBAC(ctx, user.ID)
	creator := s.buildCreator(ctx, user.CreatedBy)
	histories, _ := s.authRepo.GetUserLoginHistories(ctx, user.ID, 10)

	return dto.ToUserResponse(dto.UserResponseParams{
		User:        user,
		Roles:       roles,
		Permissions: permissions,
		Histories:   histories,
		Creator:     creator,
	}, true), nil
} // SetSuperadminStatus ---------------------------------------------------------

// ─── GetMyMenuTree ─────────────────────────────────────────────────────────────
// BuildMenuTreeForUser membangun menu tree untuk user tertentu (bukan actor).
// - Jika user adalah superadmin → bypass filter, tampilkan semua menu
// - Selain itu → filter berdasarkan roles & permissions yang dimiliki user tersebut
func (s *service) BuildMenuTreeForUser(
	ctx context.Context,
	user *models.User,
	roles []rbacDto.RoleSimpleResponse,
	permissions []rbacDto.PermissionResponse,
) ([]*menuDto.MenuTreeSimpelResponse, error) {
	// 1. Ambil semua menu (flat)
	items, err := s.menuRepo.ListMenuAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	// 2. Superadmin → bypass
	if user.IsSuperadmin {
		return menuDto.ToMenuTreeSimpelResponse(items), nil
	}

	// 3. Kumpulkan nama role & permission user
	roleNames := make([]string, 0, len(roles))
	for _, r := range roles {
		roleNames = append(roleNames, r.Name)
	}
	permNames := make([]string, 0, len(permissions))
	for _, p := range permissions {
		permNames = append(permNames, p.Name)
	}

	// 4. Filter & build tree
	filtered := menuDto.FilterMenuTreeByRBAC(items, roleNames, permNames)
	return menuDto.ToMenuTreeSimpelResponse(filtered), nil
}

// ─── Private Helpers ───────────────────────────────────────────────────────────
func (s *service) UpdateLastLogin(ctx context.Context, id int64) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return errors.New("user tidak ditemukan")
	}
	now := time.Now()
	user.LastLoginAt = &now
	return s.repo.Update(ctx, user)
}

func (s *service) verifyPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *service) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// Helper struct ditaruh di luar fungsi (di bawah/atas file) jika reader bukan multipart.File
type nopCloser struct {
	io.Reader
}

// Read implements [multipart.File].
// Subtle: this method shadows the method (Reader).Read of nopCloser.Reader.
func (nopCloser) Read(p []byte) (n int, err error) {
	panic("unimplemented")
}

// Seek implements [multipart.File].
func (n nopCloser) Seek(offset int64, whence int) (int64, error) {
	panic("unimplemented")
}

func (nopCloser) Close() error                                  { return nil }
func (nopCloser) ReadAt(p []byte, off int64) (n int, err error) { return 0, io.EOF }
