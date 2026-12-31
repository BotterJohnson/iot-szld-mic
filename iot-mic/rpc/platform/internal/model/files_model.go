package model

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// Files 将查询限定在当前私有桶和独立文件目录，专用分类不能在通用入口操作。
type Files struct {
	Tx     *sql.Tx
	Bucket string
}

// PrivateObject 只有平台在校验和读取时需要对象键，不进入外部契约。
type PrivateObject struct {
	Info    *pb.PrivateFileInfo
	Key     string
	Enabled bool
}

var (
	ErrFileDuplicate = errors.New("文件分类编码已占用")
	ErrFileState     = errors.New("文件或分类状态不允许此操作")
)

// Categories 在同一读快照内做筛选总数与稳定分页。分类编码剥离内部的隔离前缀再展示。
func (m Files) Categories(ctx context.Context, in *pb.FileCategoryFilter) (*pb.FileCategoryList, error) {
	const from = ` FROM platform.sys_file_category WHERE code LIKE 'private.%'
 AND ($1::boolean IS NULL OR enabled=$1)
 AND (strpos(lower(substr(code,9)),lower($2))>0 OR strpos(lower(name),lower($2))>0)`
	out := &pb.FileCategoryList{}
	if err := m.Tx.QueryRowContext(ctx, "SELECT count(*)"+from, in.Enabled, in.Keyword).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := m.Tx.QueryContext(ctx, "SELECT id,substr(code,9),name,coalesce(description,''),sort_order,enabled"+from+" ORDER BY sort_order,id LIMIT $3 OFFSET $4", in.Enabled, in.Keyword, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		v := &pb.FileCategoryInfo{}
		if err = rows.Scan(&v.Id, &v.Code, &v.Name, &v.Description, &v.SortOrder, &v.Enabled); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, v)
	}
	return out, rows.Err()
}

// CreateCategory 将管理端独立分类写到保留的 private. 命名空间，防止占用设备与头像分类。
func (m Files) CreateCategory(ctx context.Context, in *pb.NewFileCategory) (*pb.FileCategorySaved, error) {
	id := idgen.Platform()
	err := m.Tx.QueryRowContext(ctx, `INSERT INTO platform.sys_file_category(id,code,name,description,sort_order,enabled,created_by,updated_by)
 VALUES($1,$2,$3,nullif($4,''),$5,$6,$7,$7) ON CONFLICT(code) DO NOTHING RETURNING id`, id, "private."+in.Code, in.Name, in.Description, *in.SortOrder, *in.Enabled, in.ActorId).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrFileDuplicate
	}
	if err != nil {
		return nil, err
	}
	fields := []string{"code", "name", "sort_order", "enabled"}
	if in.Description != "" {
		fields = append(fields, "description")
	}
	return &pb.FileCategorySaved{Id: id, ChangedFields: fields}, nil
}

// EditCategory 锁定独立分类，禁止改动分类编码。无变化时保留原审计时间和修改人。
func (m Files) EditCategory(ctx context.Context, in *pb.EditFileCategory) (*pb.FileCategorySaved, error) {
	var old pb.FileCategoryInfo
	err := m.Tx.QueryRowContext(ctx, `SELECT name,coalesce(description,''),sort_order,enabled FROM platform.sys_file_category
 WHERE id=$1 AND code LIKE 'private.%' FOR UPDATE`, *in.Id).Scan(&old.Name, &old.Description, &old.SortOrder, &old.Enabled)
	if err != nil {
		return nil, err
	}
	out := &pb.FileCategorySaved{Id: *in.Id}
	if old.Name != in.Name {
		out.ChangedFields = append(out.ChangedFields, "name")
	}
	if old.Description != in.Description {
		out.ChangedFields = append(out.ChangedFields, "description")
	}
	if old.SortOrder != *in.SortOrder {
		out.ChangedFields = append(out.ChangedFields, "sort_order")
	}
	if old.Enabled != *in.Enabled {
		out.ChangedFields = append(out.ChangedFields, "enabled")
	}
	if len(out.ChangedFields) > 0 {
		_, err = m.Tx.ExecContext(ctx, `UPDATE platform.sys_file_category SET name=$2,description=nullif($3,''),sort_order=$4,enabled=$5,updated_by=$6,updated_at=statement_timestamp() WHERE id=$1`, *in.Id, in.Name, in.Description, *in.SortOrder, *in.Enabled, in.ActorId)
	}
	return out, err
}

// 分类、私有桶、独立目录与上传人范围需同时满足。仅有全局范围也不能访问故障图、固件或头像。
const fileScope = ` FROM platform.sys_file f JOIN platform.sys_file_category c ON c.id=f.category_id
 WHERE f.bucket=$1 AND ($2::boolean OR f.uploaded_by=$3)
 AND c.code LIKE 'private.%' AND f.object_key LIKE 'platform-files/private/%'`
const fileColumns = `f.id,f.category_id,f.original_name,f.size_bytes,f.mime_type,coalesce(f.sha256,''),f.status,f.uploaded_by,
 floor(extract(epoch FROM f.created_at))::bigint,floor(extract(epoch FROM f.verified_at))::bigint,
 floor(extract(epoch FROM f.deleted_at))::bigint,f.object_key,c.enabled`

// scanFile 对缺省的核验及删除时间保留空值，名称、摘要等字段仅在授权范围内可见。
func scanFile(row interface{ Scan(...any) error }) (*PrivateObject, error) {
	info := &pb.PrivateFileInfo{}
	obj := &PrivateObject{Info: info}
	err := row.Scan(&info.Id, &info.CategoryId, &info.Name, &info.Size, &info.Mime, &info.Sha256, &info.Status, &info.UploadedBy, &info.CreatedAt, &info.VerifiedAt, &info.DeletedAt, &obj.Key, &obj.Enabled)
	return obj, err
}

// List 按状态、分类、文件名筛选。删除后的记录仍供核查，不可下载。
func (m Files) List(ctx context.Context, in *pb.PrivateFileFilter) (*pb.PrivateFileList, error) {
	const from = fileScope + ` AND ($4::bigint IS NULL OR f.category_id=$4) AND ($5::text='' OR f.status=$5)
 AND strpos(lower(f.original_name),lower($6))>0`
	args := []any{m.Bucket, in.AllUploaders, in.ActorId, in.CategoryId, in.Status, in.Keyword}
	out := &pb.PrivateFileList{}
	if err := m.Tx.QueryRowContext(ctx, "SELECT count(*)"+from, args...).Scan(&out.Total); err != nil {
		return nil, err
	}
	args = append(args, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	rows, err := m.Tx.QueryContext(ctx, "SELECT "+fileColumns+from+" ORDER BY f.created_at DESC,f.id DESC LIMIT $7 OFFSET $8", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		obj, err := scanFile(rows)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, obj.Info)
	}
	return out, rows.Err()
}

// Object 使用与列表相同的可见范围，删除时单独锁住元数据行，防止覆盖核验和删除结果。
func (m Files) Object(ctx context.Context, in *pb.PrivateFileTarget, lock bool) (*PrivateObject, error) {
	query := "SELECT " + fileColumns + fileScope + " AND f.id=$4"
	if lock {
		query += " FOR UPDATE OF f"
	}
	return scanFile(m.Tx.QueryRowContext(ctx, query, m.Bucket, in.AllUploaders, in.ActorId, *in.Id))
}

// Register 在向内网存储提交对象前写入 pending，此时文件不能被领取。
func (m Files) Register(ctx context.Context, in *pb.PrivateFileUpload, id int64, key, mime string) error {
	result, err := m.Tx.ExecContext(ctx, `INSERT INTO platform.sys_file(id,category_id,bucket,object_key,original_name,size_bytes,mime_type,uploaded_by)
 SELECT $1,id,$2,$3,$4,$5,$6,$7 FROM platform.sys_file_category WHERE id=$8 AND code LIKE 'private.%' AND enabled FOR SHARE`, id, m.Bucket, key, in.Name, len(in.Content), mime, in.ActorId, *in.CategoryId)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return ErrFileState
	}
	return nil
}

// Verify 读回原文确认摘要后才发布。并发删除、分类停用或记录已经发布时禁止覆盖。
func (m Files) Verify(ctx context.Context, target *pb.PrivateFileTarget, key, sum string) (*pb.PrivateFileInfo, error) {
	result, err := m.Tx.ExecContext(ctx, `UPDATE platform.sys_file f SET status='ready',sha256=$1,verified_at=statement_timestamp()
 WHERE f.id=$2 AND f.uploaded_by=$3 AND f.status='pending' AND f.bucket=$4 AND f.object_key=$5
 AND EXISTS (SELECT FROM platform.sys_file_category c WHERE c.id=f.category_id AND c.enabled AND c.code LIKE 'private.%' FOR SHARE)`, sum, *target.Id, target.ActorId, m.Bucket, key)
	if err != nil {
		return nil, err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return nil, ErrFileState
	}
	obj, err := m.Object(ctx, target, false)
	if err != nil {
		return nil, err
	}
	return obj.Info, nil
}

// Delete 仅将记录标为 deleted，重入保留首次删除时间，不调用底层对象删除接口。
func (m Files) Delete(ctx context.Context, in *pb.PrivateFileTarget) (*pb.PrivateFileInfo, error) {
	obj, err := m.Object(ctx, in, true)
	if err != nil {
		return nil, err
	}
	if obj.Info.Status != "deleted" {
		if _, err = m.Tx.ExecContext(ctx, `UPDATE platform.sys_file SET status='deleted',deleted_at=statement_timestamp() WHERE id=$1`, *in.Id); err != nil {
			return nil, err
		}
		obj, err = m.Object(ctx, in, false)
		if err != nil {
			return nil, err
		}
	}
	return obj.Info, nil
}
