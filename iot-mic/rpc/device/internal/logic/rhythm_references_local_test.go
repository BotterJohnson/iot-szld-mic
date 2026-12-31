//go:build integration

package logic

import (
	"crypto/rand"
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"testing"
)

// TestLocalRhythmReferences 在回滚事务校验型号、上级产品和全局能力的可用性。
func TestLocalRhythmReferences(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("本地数据库不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启事务")
	}
	defer tx.Rollback()
	var name string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&name) != nil || name != "iot_szld_v2" {
		t.Fatal("非预期开发库")
	}
	// 只在本次事务写入合成样本。
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	product, deviceModel, capID, code := idgen.Device(), -idgen.Device(), idgen.Device(), rand.Text()
	exec("INSERT INTO device.device_product(id,code,name) VALUES($1,$2,'产品')", product, code)
	exec("INSERT INTO device.device_model(id,product_id,code,name) VALUES($1,$2,$3,'型号')", deviceModel, product, code)
	exec("INSERT INTO device.device_capability(id,code,name) VALUES($1,$2,'能力')", capID, code)
	l := NewValidateRhythmReferencesLogic(ctx, &svc.ServiceContext{Catalog: model.Catalog{DB: tx}})
	// 是同一事务中的最新启停状态决定能否建立律动引用。
	check := func(models []int64, caps []string, want bool) {
		t.Helper()
		r, err := l.ValidateRhythmReferences(&pb.RhythmReferences{ModelIds: models, Capabilities: caps})
		if err != nil || r == nil || r.Valid != want {
			t.Fatal("引用判定错误", err)
		}
	}
	check([]int64{deviceModel}, []string{code}, true)
	check([]int64{deviceModel}, nil, true)
	check(nil, []string{code}, true)
	check(nil, []string{code, code + "x"}, false)
	exec("UPDATE device.device_product SET enabled=false WHERE id=$1", product)
	check([]int64{deviceModel}, []string{code}, false)
	exec("UPDATE device.device_capability SET enabled=false WHERE id=$1", capID)
	check(nil, []string{code}, false)
}
