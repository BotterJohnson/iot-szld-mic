//go:build integration

package model

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestLocalCatalog 在 V2 开发库的回滚事务内核对目录读写和停用产品的绑定限制。
func TestLocalCatalog(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("目录测试库配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开始目录测试事务")
	}
	// 即使断言中断也必须清除本次合成样本。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("目录测试事务回滚失败")
		}
	}()
	var database string
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("非预期开发库")
	}
	c := Catalog{DB: tx}
	key := rand.Text()
	first := CatalogItem{ID: -idgen.Device(), Code: "A" + key, Name: "首款", Enabled: true}
	second := CatalogItem{ID: -idgen.Device(), Code: "B" + key, Name: "另一款"}
	for _, product := range []CatalogItem{first, second} {
		if err := c.Create(ctx, ProductKind, product); err != nil {
			t.Fatal("新建产品失败")
		}
	}
	items, total, err := c.List(ctx, ProductKind, strings.ToLower(key), nil, nil, 1, 1)
	if err != nil || total != 2 || len(items) != 1 || items[0].ID != second.ID || items[0].Enabled {
		t.Fatal("目录应按主键升序且默认保留停用产品")
	}
	items, total, err = c.List(ctx, ProductKind, key, nil, nil, 3, 1)
	if err != nil || total != 2 || len(items) != 0 {
		t.Fatal("空页应保留过滤后的总数")
	}
	items, total, err = c.List(ctx, ProductKind, key, &second.Enabled, nil, 1, 10)
	if err != nil || total != 1 || len(items) != 1 || items[0].ID != second.ID {
		t.Fatal("停用筛选不得退化成全部")
	}
	for _, suffix := range []string{"%", "_"} {
		if _, total, err = c.List(ctx, ProductKind, key+suffix, nil, nil, 1, 10); err != nil || total != 0 {
			t.Fatal("关键词应按字面匹配")
		}
	}

	// 新的型号关联必须引用启用产品，失败后可以用同一编码改绑重试。
	entry := CatalogItem{ID: -idgen.Device(), Code: "M" + key, Name: "样机", Enabled: true, ProductID: &second.ID}
	if !errors.Is(c.Create(ctx, ModelKind, entry), ErrProductUnavailable) {
		t.Fatal("停用产品仍可新增型号")
	}
	entry.ProductID = &first.ID
	if err := c.Create(ctx, ModelKind, entry); err != nil {
		t.Fatal("启用产品无法新增型号")
	}
	fields, err := c.SetEnabled(ctx, ProductKind, first.ID, false)
	if err != nil || !slices.Equal(fields, []string{"enabled"}) {
		t.Fatal("产品停用未记录实际变化")
	}
	if fields, err = c.SetEnabled(ctx, ProductKind, first.ID, false); err != nil || len(fields) != 0 {
		t.Fatal("重复停用产生了虚假变更")
	}
	fields, err = c.Update(ctx, ModelKind, entry.ID, "改名"+key, &first.ID)
	if err != nil || !slices.Equal(fields, []string{"name"}) {
		t.Fatal("原产品停用不应阻止已有型号仅改名")
	}
	if _, err = c.Update(ctx, ModelKind, entry.ID, "不得保存", &second.ID); !errors.Is(err, ErrProductUnavailable) {
		t.Fatal("禁止换绑到停用产品")
	}
	items, total, err = c.List(ctx, ModelKind, "改名"+key, &entry.Enabled, &first.ID, 1, 10)
	if err != nil || total != 1 || len(items) != 1 || items[0].ProductID == nil || *items[0].ProductID != first.ID ||
		!items[0].Enabled || items[0].ProductEnabled || items[0].Code != entry.Code {
		t.Fatal("产品停用或失败的换绑影响了历史型号")
	}
	if _, err = c.SetEnabled(ctx, ModelKind, entry.ID, false); err != nil {
		t.Fatal("型号停用失败")
	}
	if _, err = c.SetEnabled(ctx, ModelKind, entry.ID, true); !errors.Is(err, ErrProductUnavailable) {
		t.Fatal("产品停用时不应允许启用型号")
	}
	if _, err = c.SetEnabled(ctx, ProductKind, second.ID, true); err != nil {
		t.Fatal("新产品启用失败")
	}
	fields, err = c.Update(ctx, ModelKind, entry.ID, "迁入", &second.ID)
	if err != nil || !slices.Equal(fields, []string{"name", "product_id"}) {
		t.Fatal("型号换绑时未准确记录字段")
	}
	if _, err = c.SetEnabled(ctx, ModelKind, entry.ID, true); err != nil {
		t.Fatal("新产品启用后其型号仍无法启用")
	}
	items, total, err = c.List(ctx, ModelKind, key, nil, &second.ID, 1, 10)
	if err != nil || total != 1 || len(items) != 1 || !items[0].ProductEnabled || !items[0].Enabled || items[0].Name != "迁入" {
		t.Fatal("换绑后的型号应显示当前产品状态")
	}
	if _, total, err = c.List(ctx, ModelKind, key, nil, &first.ID, 1, 10); err != nil || total != 0 {
		t.Fatal("换绑后原产品仍检索出该型号")
	}
	missing := -idgen.Device()
	if _, err = c.Update(ctx, ModelKind, entry.ID, entry.Name, &missing); !errors.Is(err, ErrProductUnavailable) {
		t.Fatal("型号不可换绑到不存在的产品")
	}
	if _, err = c.Update(ctx, ModelKind, missing, entry.Name, &second.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("缺失型号应区别于产品不可用")
	}
	if _, err = c.SetEnabled(ctx, ProductKind, missing, true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("启停不存在的产品必须明确返回无记录")
	}

	checkCatalogHardware(t, tx, c, key, entry.ID)

	// 唯一冲突会中断当前事务，留到最后验证，再统一回滚。
	entry.ID = -idgen.Device()
	entry.ProductID = &second.ID
	var pg *pgconn.PgError
	if err := c.Create(ctx, ModelKind, entry); !errors.As(err, &pg) || pg.Code != "23505" {
		t.Fatal("型号编码冲突应保留数据库唯一约束错误")
	}
}

// checkCatalogHardware 验证目录停用不会改写已部署设备的客户端类型、型号和硬件快照。
func checkCatalogHardware(t *testing.T, tx *sql.Tx, c Catalog, key string, modelID int64) {
	t.Helper()
	ctx := t.Context()
	// 在本事务内选择未占用的四位码，避免与已有开发样本重复。
	hardware := CatalogItem{ID: -idgen.Device(), Name: "硬件", Enabled: true}
	if err := tx.QueryRowContext(ctx, `SELECT code FROM (
		SELECT upper(lpad(to_hex(n),4,'0')) AS code FROM generate_series(0,4095) n
	) codes WHERE NOT EXISTS (SELECT FROM device.device_hardware h WHERE h.code=codes.code) ORDER BY random() LIMIT 1`).Scan(&hardware.Code); err != nil {
		t.Fatal("缺少带前导零的空闲硬件码")
	}
	if err := c.Create(ctx, HardwareKind, hardware); err != nil {
		t.Fatal("创建硬件码失败")
	}
	fields, err := c.Update(ctx, HardwareKind, hardware.ID, "硬件"+key, nil)
	if err != nil || !slices.Equal(fields, []string{"name"}) {
		t.Fatal("硬件改名失败")
	}
	if fields, err = c.Update(ctx, HardwareKind, hardware.ID, "硬件"+key, nil); err != nil || len(fields) != 0 {
		t.Fatal("重复提交相同名称不应记录变更字段")
	}
	items, total, err := c.List(ctx, HardwareKind, key, nil, nil, 1, 10)
	if err != nil || total != 1 || len(items) != 1 || items[0].Code != hardware.Code || items[0].ProductID != nil {
		t.Fatal("硬件码应保留前导零且不绑定产品")
	}
	deviceID := -idgen.Device()
	if _, err := tx.ExecContext(ctx, `INSERT INTO device.device(id,device_no,name,model_id,client_type)
		VALUES($1,$2,'样机',$3,'APP1')`, deviceID, key, modelID); err != nil {
		t.Fatal("建立目录关联样机失败")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO device.device_state(id,device_id,hardware_id,reported_hardware_code)
		VALUES($1,$2,$3,$4)`, -idgen.Device(), deviceID, hardware.ID, hardware.Code); err != nil {
		t.Fatal("建立样机硬件快照失败")
	}
	if _, err := c.SetEnabled(ctx, HardwareKind, hardware.ID, false); err != nil {
		t.Fatal("已使用的硬件码无法停用")
	}
	if _, err := c.SetEnabled(ctx, ModelKind, modelID, false); err != nil {
		t.Fatal("已使用的型号无法停用")
	}
	var preserved bool
	if err := tx.QueryRowContext(ctx, `SELECT d.client_type='APP1' AND d.model_id=$2 AND s.hardware_id=$3
			AND s.reported_hardware_code=$4 AND NOT h.enabled AND NOT m.enabled AND h.updated_at>h.created_at
		FROM device.device d JOIN device.device_state s ON s.device_id=d.id
		JOIN device.device_hardware h ON h.id=s.hardware_id JOIN device.device_model m ON m.id=d.model_id
		WHERE d.id=$1`, deviceID, modelID, hardware.ID, hardware.Code).Scan(&preserved); err != nil || !preserved {
		t.Fatal("停用未更新目录状态和时间，或影响了设备原有型号、客户端类型和实报码")
	}
}
