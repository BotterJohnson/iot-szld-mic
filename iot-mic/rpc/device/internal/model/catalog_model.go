package model

import (
	"context"
	"database/sql"
	"errors"
)

// Catalog 复用设备服务连接池，测试可传入同一回滚事务。
type Catalog struct {
	DB GrantDB
}

// CatalogKind 由设备服务的各目录方法固定，不能由请求指定表名。
type CatalogKind uint8

const (
	ProductKind CatalogKind = iota + 1
	ModelKind
	HardwareKind
)

// ErrProductUnavailable 表示新绑定或启用型号时所属产品不存在或已停用。
var ErrProductUnavailable = errors.New("所属产品不可用")

// CatalogItem 仅型号携带所属产品主键及产品本身的启用状态。
type CatalogItem struct {
	ID             int64
	Code, Name     string
	Enabled        bool
	ProductID      *int64
	ProductEnabled bool
}

// table 只允许拼接预先确定的三个表名，所有业务值均通过参数传入。
func (kind CatalogKind) table() (string, error) {
	switch kind {
	case ProductKind:
		return "device.device_product", nil
	case ModelKind:
		return "device.device_model", nil
	case HardwareKind:
		return "device.device_hardware", nil
	default:
		return "", errors.New("不支持的设备目录")
	}
}

// List 按目录本身的开关筛选，型号同时回显所属产品状态。空页也返回同一快照下的总数。
func (c Catalog) List(ctx context.Context, kind CatalogKind, keyword string, enabled *bool, productID *int64, page, pageSize int32) ([]CatalogItem, int64, error) {
	table, err := kind.table()
	if err != nil {
		return nil, 0, err
	}
	source := `SELECT id,code,name,enabled,NULL::bigint AS product_id,false AS product_enabled FROM ` + table
	if kind == ModelKind {
		source = `SELECT m.id,m.code,m.name,m.enabled,m.product_id,p.enabled AS product_enabled
			FROM device.device_model m JOIN device.device_product p ON p.id=m.product_id`
	}
	query := `WITH entries AS (` + source + `), matched AS (
		SELECT * FROM entries WHERE ($1::text='' OR strpos(lower(code),lower($1))>0 OR strpos(lower(name),lower($1))>0)
			AND ($2::boolean IS NULL OR enabled=$2)
			AND ($3::bigint IS NULL OR product_id=$3)
	)
	SELECT counts.total,p.id,coalesce(p.code,''),coalesce(p.name,''),coalesce(p.enabled,false),
		p.product_id,coalesce(p.product_enabled,false)
	FROM (SELECT count(*) AS total FROM matched) counts
	LEFT JOIN (SELECT * FROM matched ORDER BY id LIMIT $4 OFFSET $5) p ON true
	ORDER BY p.id`
	rows, err := c.DB.QueryContext(ctx, query, keyword, enabled, productID, pageSize, int64(page-1)*int64(pageSize))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var total int64
	var items []CatalogItem
	for rows.Next() {
		var id sql.NullInt64
		var item CatalogItem
		if err := rows.Scan(&total, &id, &item.Code, &item.Name, &item.Enabled, &item.ProductID, &item.ProductEnabled); err != nil {
			return nil, 0, err
		}
		if id.Valid {
			item.ID = id.Int64
			items = append(items, item)
		}
	}
	return items, total, rows.Err()
}

// Create 创建稳定编码的目录项。型号插入前以共享行锁校验产品，避免并发停用绕过检查。
func (c Catalog) Create(ctx context.Context, kind CatalogKind, item CatalogItem) error {
	table, err := kind.table()
	if err != nil {
		return err
	}
	var id int64
	if kind == ModelKind {
		const insert = `INSERT INTO device.device_model(id,code,name,enabled,product_id)
			SELECT $1,$2,$3,$4,id FROM device.device_product WHERE id=$5 AND enabled FOR SHARE
			RETURNING id`
		err := c.DB.QueryRowContext(ctx, insert, item.ID, item.Code, item.Name, item.Enabled, item.ProductID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrProductUnavailable
		}
		return err
	}
	return c.DB.QueryRowContext(ctx, `INSERT INTO `+table+` (id,code,name,enabled) VALUES($1,$2,$3,$4) RETURNING id`,
		item.ID, item.Code, item.Name, item.Enabled).Scan(&id)
}

// Update 保留稳定编码，只有型号允许更换所属产品。重复提交不刷新时间或记录虚假变更。
func (c Catalog) Update(ctx context.Context, kind CatalogKind, id int64, name string, productID *int64) ([]string, error) {
	table, err := kind.table()
	if err != nil {
		return nil, err
	}
	if kind == ModelKind {
		return c.updateModel(ctx, id, name, productID)
	}
	query := `WITH prior AS (SELECT id,name FROM ` + table + ` WHERE id=$1 FOR UPDATE),
		saved AS (
			UPDATE ` + table + ` t SET name=$2,updated_at=statement_timestamp()
			FROM prior WHERE t.id=prior.id AND prior.name<>$2 RETURNING t.id
		)
		SELECT EXISTS(SELECT FROM saved) FROM prior`
	var changed bool
	if err := c.DB.QueryRowContext(ctx, query, id, name).Scan(&changed); err != nil || !changed {
		return nil, err
	}
	return []string{"name"}, nil
}

// updateModel 先锁定型号取得原归属。原产品停用仍允许仅改名，换绑失败则名称也不更新。
func (c Catalog) updateModel(ctx context.Context, id int64, name string, productID *int64) ([]string, error) {
	if productID == nil {
		return nil, ErrProductUnavailable
	}
	const query = `WITH prior AS (
		SELECT id,name,product_id FROM device.device_model WHERE id=$1 FOR UPDATE
	), saved AS (
		UPDATE device.device_model m SET name=$2,product_id=$3,updated_at=statement_timestamp()
		FROM prior WHERE m.id=prior.id AND (prior.name<>$2 OR prior.product_id<>$3)
		  AND (prior.product_id=$3 OR EXISTS (
			SELECT FROM device.device_product WHERE id=$3 AND enabled FOR SHARE
		  ))
		RETURNING m.id
	)
	SELECT name<>$2,product_id<>$3,EXISTS(SELECT FROM saved) FROM prior`
	var renamed, moved, saved bool
	if err := c.DB.QueryRowContext(ctx, query, id, name, *productID).Scan(&renamed, &moved, &saved); err != nil {
		return nil, err
	}
	if moved && !saved {
		return nil, ErrProductUnavailable
	}
	var fields []string
	if renamed {
		fields = append(fields, "name")
	}
	if moved {
		fields = append(fields, "product_id")
	}
	return fields, nil
}

// SetEnabled 只切换本项状态，启用型号前锁定并核验其当前产品，不级联修改已部署设备。
func (c Catalog) SetEnabled(ctx context.Context, kind CatalogKind, id int64, enabled bool) ([]string, error) {
	table, err := kind.table()
	if err != nil {
		return nil, err
	}
	prior := `SELECT id,enabled FROM ` + table + ` WHERE id=$1 FOR UPDATE`
	allowed := "true"
	if kind == ModelKind {
		prior = `SELECT id,enabled,product_id FROM device.device_model WHERE id=$1 FOR UPDATE`
		allowed = `NOT $2 OR EXISTS (SELECT FROM device.device_product WHERE id=prior.product_id AND enabled FOR SHARE)`
	}
	query := `WITH prior AS (` + prior + `), checked AS (
		SELECT id,enabled,(` + allowed + `) AS allowed FROM prior
	), saved AS (
		UPDATE ` + table + ` t SET enabled=$2,updated_at=statement_timestamp()
		FROM checked WHERE t.id=checked.id AND checked.allowed AND checked.enabled<>$2 RETURNING t.id
	)
	SELECT allowed,EXISTS(SELECT FROM saved) FROM checked`
	var permitted, changed bool
	if err := c.DB.QueryRowContext(ctx, query, id, enabled).Scan(&permitted, &changed); err != nil {
		return nil, err
	}
	if !permitted {
		return nil, ErrProductUnavailable
	}
	if !changed {
		return nil, nil
	}
	return []string{"enabled"}, nil
}
