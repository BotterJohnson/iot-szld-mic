// Package avataradmin 处理头像上传、临时读取链接及移除。
package avataradmin

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/avataradmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

// managedTarget 只接受路径编号和单个 client，避免自动解析表单把文件写入临时目录。
func managedTarget(r *http.Request) (int64, string, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	client := query.Get("client")
	if err != nil || len(query) != 1 || len(query["client"]) != 1 || client != "web" && client != "mini" {
		return 0, "", status.ErrBadRequest
	}
	id, err := request.ParseID(pathvar.Vars(r)["id"])
	if err != nil {
		return 0, "", err
	}
	if client == "mini" && !admin.Allows(r.Context(), "mini.manage") {
		return 0, "", status.ErrForbidden
	}
	return id, client, nil
}

// uploadFile 仅允许单个 file 文件。额外限制实际读取量，覆盖未声明长度的分块传输。
func uploadFile(r *http.Request) ([]byte, error) {
	// 总量上限适用于整个表单，单文件的大小另行校验。
	const maxBody = 6 << 20
	// 区分总量超限与表单本身无效，解析错误可能携带文件信息，禁止记录原文。
	reject := func(reason errtrace.Reason, err error) ([]byte, error) {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			errtrace.RecordFailure(r.Context(), errtrace.GatewayTooLarge, errtrace.Detail{MaxBytes: maxBody})
		} else {
			errtrace.RecordFailure(r.Context(), reason, errtrace.Detail{})
		}
		return nil, status.ErrBadRequest
	}
	media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "multipart/form-data" || params["boundary"] == "" || len(r.Header.Values("Content-Type")) != 1 || r.Body == nil {
		return reject(errtrace.GatewayAvatarMultipart, err)
	}
	r.Body = http.MaxBytesReader(nil, r.Body, maxBody)
	reader, err := r.MultipartReader()
	if err != nil {
		return reject(errtrace.GatewayAvatarMultipart, err)
	}
	part, err := reader.NextRawPart()
	if err != nil {
		return reject(errtrace.GatewayAvatarMalformed, err)
	}
	if part.FormName() != "file" || part.FileName() == "" || len(part.Header.Values("Content-Disposition")) != 1 || part.Header.Get("Content-Transfer-Encoding") != "" {
		return reject(errtrace.GatewayAvatarField, nil)
	}
	content, err := io.ReadAll(io.LimitReader(part, avataradmin.MaxFileSize+1))
	if err != nil {
		return reject(errtrace.GatewayAvatarMalformed, err)
	}
	if len(content) == 0 {
		return reject(errtrace.GatewayAvatarEmpty, nil)
	}
	if len(content) > avataradmin.MaxFileSize {
		// 只读到超限的首字节，不能把已读字节数误认为文件完整长度。
		errtrace.RecordFailure(r.Context(), errtrace.GatewayAvatarSize, errtrace.Detail{MaxBytes: avataradmin.MaxFileSize})
		return nil, status.ErrBadRequest
	}
	if _, err := reader.NextRawPart(); err != io.EOF {
		if err != nil {
			return reject(errtrace.GatewayAvatarMalformed, err)
		}
		return reject(errtrace.GatewayAvatarMultiple, nil)
	}
	// 结束分隔符后的附加数据也计入总请求体上限。
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		return reject(errtrace.GatewayAvatarMalformed, err)
	}
	return content, nil
}

// serveAvatar 按契约返回头像链接或移除结果，禁止浏览器和共享代理缓存。
func serveAvatar[T types.AvatarData | types.AvatarLinkData](ctx context.Context, w http.ResponseWriter, data T, err error) {
	if err != nil {
		httpx.ErrorCtx(ctx, w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.OkJsonCtx(ctx, w, status.Success(ctx, data))
}

// operation 仅记录可信操作者、授权动作及目标，区分后台和小程序账号。
func operation(r *http.Request, p *identity.Profile, action, client string, id int64) context.Context {
	resource := "avatar"
	if client == "mini" {
		resource = "mini_avatar"
	}
	return admin.WithOperation(r.Context(), p, action, resource, strconv.FormatInt(id, 10))
}

// finishChange 将身份服务确认的结果写入审计，不将临时链接和对象键交给审计服务。
func finishChange[T types.AvatarData | types.AvatarLinkData](ctx context.Context, w http.ResponseWriter, s *svc.ServiceContext, data T, err error) {
	admin.RecordOperation(ctx, s.Platform, err)
	serveAvatar(ctx, w, data, err)
}
