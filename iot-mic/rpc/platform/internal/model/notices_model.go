package model

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Notices 管理公告的状态转换和按入口隔离的阅读记录。
type Notices struct{ Tx *sql.Tx }

var (
	noticeBad      = status.Error(codes.InvalidArgument, "公告参数无效")
	noticeConflict = status.Error(codes.FailedPrecondition, "公告状态不允许此操作")
)

// noticePage 将每页最大正文控制在 RPC 传输限制内。
func noticePage(page, size int32) bool { return page > 0 && size > 0 && size <= 100 }

// noticeText 仅接受非空 UTF-8 纯文本。正文最多 8000 字符，不由服务端解释为 HTML。
func noticeText(title, content, audience string) bool {
	return (audience == "web" || audience == "mini" || audience == "all") &&
		utf8.ValidString(title) && utf8.ValidString(content) && strings.TrimSpace(title) != "" && strings.TrimSpace(content) != "" &&
		!strings.ContainsAny(title, "\x00\r\n") && !strings.ContainsRune(content, 0) && utf8.RuneCountInString(title) <= 200 && utf8.RuneCountInString(content) <= 8000
}

// noticeStamp 保留尚未发布、长期有效和未读三种缺省时间。
func noticeStamp(t *time.Time) *int64 {
	if t == nil {
		return nil
	}
	ms := t.UnixMilli()
	return &ms
}

// ListPlatformNotices 按管理条件检索所有状态，阅读数按账号和入口组合计数。
func (n Notices) ListPlatformNotices(ctx context.Context, in *pb.PlatformNoticeQuery) (*pb.PlatformNoticeList, error) {
	if !noticePage(in.Page, in.PageSize) || !utf8.ValidString(in.Keyword) || strings.ContainsRune(in.Keyword, 0) || utf8.RuneCountInString(in.Keyword) > 200 ||
		in.Audience != "" && in.Audience != "web" && in.Audience != "mini" && in.Audience != "all" ||
		in.Status != "" && in.Status != "draft" && in.Status != "published" && in.Status != "withdrawn" {
		return nil, noticeBad
	}
	const source = ` FROM platform.sys_notice n WHERE ($1::text='' OR audience=$1) AND ($2::text='' OR status=$2)
 AND ($3::text='' OR strpos(lower(title),lower($3))>0)`
	out := &pb.PlatformNoticeList{}
	if err := n.Tx.QueryRowContext(ctx, "SELECT count(*)"+source, in.Audience, in.Status, in.Keyword).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := n.Tx.QueryContext(ctx, `SELECT id,title,content,audience,status,published_at,expires_at,
 (SELECT count(*) FROM platform.sys_notice_read r WHERE r.notice_id=n.id)`+source+` ORDER BY updated_at DESC,id DESC LIMIT $4 OFFSET $5`, in.Audience, in.Status, in.Keyword, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		v := &pb.PlatformNotice{}
		var published, expires *time.Time
		if err = rows.Scan(&v.Id, &v.Title, &v.Content, &v.Audience, &v.Status, &published, &expires, &v.ReadCount); err != nil {
			return nil, err
		}
		v.PublishedAtMs, v.ExpiresAtMs = noticeStamp(published), noticeStamp(expires)
		out.Items = append(out.Items, v)
	}
	return out, rows.Err()
}

// CreatePlatformNotice 新增始终是草稿，禁止写入时隐式发布。
func (n Notices) CreatePlatformNotice(ctx context.Context, in *pb.PlatformNoticeCreate) (*pb.PlatformNoticeSaved, error) {
	if !noticeText(in.Title, in.Content, in.Audience) {
		return nil, noticeBad
	}
	out := &pb.PlatformNoticeSaved{Id: idgen.Platform(), Status: "draft", ChangedFields: []string{"title", "content", "audience"}}
	_, err := n.Tx.ExecContext(ctx, `INSERT INTO platform.sys_notice(id,title,content,audience,created_by,updated_by) VALUES($1,$2,$3,$4,$5,$5)`, out.Id, in.Title, in.Content, in.Audience, in.ActorId)
	return out, err
}

// lock 写入时先锁公告并核验目标状态，防止编辑与发布交错。
func (n Notices) lock(ctx context.Context, id *int64, expected string) (*pb.PlatformNotice, error) {
	if id == nil {
		return nil, noticeBad
	}
	v := &pb.PlatformNotice{Id: *id}
	if err := n.Tx.QueryRowContext(ctx, `SELECT title,content,audience,status FROM platform.sys_notice WHERE id=$1 FOR UPDATE`, *id).Scan(&v.Title, &v.Content, &v.Audience, &v.Status); err != nil {
		return nil, err
	}
	if v.Status != expected {
		return nil, noticeConflict
	}
	return v, nil
}

// UpdatePlatformNotice 只编辑草稿，未变化时保留更新时间。
func (n Notices) UpdatePlatformNotice(ctx context.Context, in *pb.PlatformNoticeEdit) (*pb.PlatformNoticeSaved, error) {
	if !noticeText(in.Title, in.Content, in.Audience) {
		return nil, noticeBad
	}
	prev, err := n.lock(ctx, in.Id, "draft")
	if err != nil {
		return nil, err
	}
	out := &pb.PlatformNoticeSaved{Id: prev.Id, Status: prev.Status}
	if prev.Title != in.Title {
		out.ChangedFields = append(out.ChangedFields, "title")
	}
	if prev.Content != in.Content {
		out.ChangedFields = append(out.ChangedFields, "content")
	}
	if prev.Audience != in.Audience {
		out.ChangedFields = append(out.ChangedFields, "audience")
	}
	if len(out.ChangedFields) != 0 {
		_, err = n.Tx.ExecContext(ctx, `UPDATE platform.sys_notice SET title=$2,content=$3,audience=$4,updated_at=statement_timestamp(),updated_by=$5 WHERE id=$1`, prev.Id, in.Title, in.Content, in.Audience, in.ActorId)
	}
	return out, err
}

// PublishPlatformNotice 用数据库时间判定有效期，定时公告无需后台轮询切换状态。
func (n Notices) PublishPlatformNotice(ctx context.Context, in *pb.PlatformNoticePublish) (*pb.PlatformNoticeSaved, error) {
	for _, v := range []*int64{in.PublishedAtMs, in.ExpiresAtMs} {
		if v != nil && (*v < 0 || *v > 253402300799999) {
			return nil, noticeBad
		}
	}
	v, err := n.lock(ctx, in.Id, "draft")
	if err != nil {
		return nil, err
	}
	var at, expires *time.Time
	if in.PublishedAtMs != nil {
		t := time.UnixMilli(*in.PublishedAtMs)
		at = &t
	}
	if in.ExpiresAtMs != nil {
		t := time.UnixMilli(*in.ExpiresAtMs)
		expires = &t
	}
	var id int64
	err = n.Tx.QueryRowContext(ctx, `UPDATE platform.sys_notice SET status='published',published_at=coalesce($2::timestamptz,statement_timestamp()),expires_at=$3,
 updated_at=statement_timestamp(),updated_by=$4 WHERE id=$1 AND ($3::timestamptz IS NULL OR $3>greatest(statement_timestamp(),$2::timestamptz)) RETURNING id`, v.Id, at, expires, in.ActorId).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, noticeBad
	}
	out := &pb.PlatformNoticeSaved{Id: id, Status: "published", ChangedFields: []string{"status", "published_at"}}
	if expires != nil {
		out.ChangedFields = append(out.ChangedFields, "expires_at")
	}
	return out, err
}

// WithdrawPlatformNotice 立即撤回已发布或待生效公告，不变更首次阅读记录。
func (n Notices) WithdrawPlatformNotice(ctx context.Context, in *pb.PlatformNoticeTarget) (*pb.PlatformNoticeSaved, error) {
	v, err := n.lock(ctx, in.Id, "published")
	if err != nil {
		return nil, err
	}
	_, err = n.Tx.ExecContext(ctx, `UPDATE platform.sys_notice SET status='withdrawn',updated_at=statement_timestamp(),updated_by=$2 WHERE id=$1`, v.Id, in.ActorId)
	return &pb.PlatformNoticeSaved{Id: v.Id, Status: "withdrawn", ChangedFields: []string{"status"}}, err
}

// ListPlatformInbox 固定同一个可见时间点，已读关联必须同时命中公告、当前入口和当前用户。
func (n Notices) ListPlatformInbox(ctx context.Context, in *pb.PlatformInboxQuery) (*pb.PlatformInboxList, error) {
	if !noticePage(in.Page, in.PageSize) || in.Client != "web" && in.Client != "mini" {
		return nil, noticeBad
	}
	const source = ` FROM platform.sys_notice n LEFT JOIN platform.sys_notice_read r ON r.notice_id=n.id AND r.client=$1 AND r.user_id=$2
 WHERE n.status='published' AND n.audience IN ('all',$1) AND n.published_at<=$3 AND (n.expires_at IS NULL OR n.expires_at>$3)`
	out := &pb.PlatformInboxList{}
	var asOf time.Time
	if err := n.Tx.QueryRowContext(ctx, "SELECT statement_timestamp()").Scan(&asOf); err != nil {
		return nil, err
	}
	if err := n.Tx.QueryRowContext(ctx, "SELECT count(*),count(*) FILTER (WHERE r.id IS NULL)"+source, in.Client, in.ActorId, asOf).Scan(&out.Total, &out.Unread); err != nil {
		return nil, err
	}
	if in.UnreadOnly {
		out.Total = out.Unread
	}
	rows, err := n.Tx.QueryContext(ctx, `SELECT n.id,n.title,n.content,n.published_at,n.expires_at,r.read_at`+source+` AND (NOT $4::boolean OR r.id IS NULL)
 ORDER BY n.published_at DESC,n.id DESC LIMIT $5 OFFSET $6`, in.Client, in.ActorId, asOf, in.UnreadOnly, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		v := &pb.PlatformInboxItem{}
		var at, expiry, read *time.Time
		if err = rows.Scan(&v.Id, &v.Title, &v.Content, &at, &expiry, &read); err != nil {
			return nil, err
		}
		v.PublishedAtMs, v.ExpiresAtMs, v.ReadAtMs = noticeStamp(at), noticeStamp(expiry), noticeStamp(read)
		out.Items = append(out.Items, v)
	}
	return out, rows.Err()
}

// MarkPlatformNoticeRead 先锁定入口可见的公告，再由数据库触发器按实际写入时间复核。冲突时独立语句读回首次时间。
func (n Notices) MarkPlatformNoticeRead(ctx context.Context, in *pb.PlatformInboxTarget) (*pb.PlatformFirstRead, error) {
	if in.Id == nil || in.Client != "web" && in.Client != "mini" {
		return nil, noticeBad
	}
	out := &pb.PlatformFirstRead{Id: *in.Id}
	if err := n.Tx.QueryRowContext(ctx, `SELECT id FROM platform.sys_notice WHERE id=$1 AND audience IN ('all',$2)
 AND status='published' AND published_at<=statement_timestamp() AND (expires_at IS NULL OR expires_at>statement_timestamp()) FOR SHARE`, out.Id, in.Client).Scan(&out.Id); err != nil {
		return nil, err
	}
	var at time.Time
	err := n.Tx.QueryRowContext(ctx, `INSERT INTO platform.sys_notice_read(id,notice_id,client,user_id) VALUES($1,$2,$3,$4)
 ON CONFLICT(notice_id,client,user_id) DO NOTHING RETURNING read_at`, idgen.Platform(), out.Id, in.Client, in.ActorId).Scan(&at)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23514" {
		return nil, sql.ErrNoRows
	}
	out.Created = err == nil
	if errors.Is(err, sql.ErrNoRows) {
		err = n.Tx.QueryRowContext(ctx, `SELECT read_at FROM platform.sys_notice_read WHERE notice_id=$1 AND client=$2 AND user_id=$3`, out.Id, in.Client, in.ActorId).Scan(&at)
	}
	out.ReadAtMs = at.UnixMilli()
	return out, err
}
