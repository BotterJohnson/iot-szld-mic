package platformfiles

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// UploadPrivateFile 上传并核验私有文件。
func UploadPrivateFile(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PrivateFileUpload) (types.PrivateFileInfo, error) {
	var out types.PrivateFileInfo
	id, err := request.ParseID(req.CategoryId)
	if err != nil || strings.TrimSpace(req.Name) == "" || strings.ContainsAny(req.Name, "/\\") || len(req.Sha256) != 64 {
		return out, status.ErrBadRequest
	}
	data, err := base64.StdEncoding.Strict().DecodeString(req.ContentBase64)
	if err != nil || len(data) == 0 || len(data) > 2<<20 || !strings.EqualFold(req.Sha256, fmt.Sprintf("%x", sha256.Sum256(data))) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.UploadPrivateFile(ctx, &platform.PrivateFileUpload{ActorId: actor, CategoryId: &id, Name: req.Name, Content: data, Sha256: req.Sha256})
	if err != nil {
		return out, err
	}
	if v.GetStatus() != "ready" || v.Id <= 0 || v.Size != int64(len(data)) || v.CategoryId != id || !strings.EqualFold(v.Sha256, req.Sha256) {
		return out, status.ErrUnavailable
	}
	info, err := metadata(v, actor, false, "")
	if err != nil {
		return out, err
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{"file_id", "category_id", "status"}})
	return info, nil
}
