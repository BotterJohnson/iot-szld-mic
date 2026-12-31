package logic

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestOperationInput 拒绝匿名写入、含值的变更字段、无条件和越权查询。
func TestOperationInput(t *testing.T) {
	sc := &svc.ServiceContext{}
	writer := NewRecordOperationLogic(t.Context(), sc)
	event := &pb.RecordOperationRequest{Client: "web", Action: "user.update", ResourceType: "user", RequestId: "test", Result: "success"}
	if _, err := writer.RecordOperation(event); status.Code(err) != codes.InvalidArgument {
		t.Error("不应接受无操作者记录")
	}
	var zero int64
	event.UserId = &zero
	event.ChangedFields = []string{"name=example"}
	if _, err := writer.RecordOperation(event); status.Code(err) != codes.InvalidArgument {
		t.Error("不应保留字段原值")
	}
	event.ChangedFields = []string{"name"}
	if _, err := writer.RecordOperation(event); status.Code(err) != codes.Unavailable {
		t.Error("合法零值用户的写入在缺库时应明确失败")
	}
	reader := NewListMiniOperationsLogic(t.Context(), sc)
	req := &pb.ListMiniOperationsRequest{Page: 1, PageSize: 10}
	if _, err := reader.ListMiniOperations(req); status.Code(err) != codes.InvalidArgument {
		t.Error("至少应提供一个过滤条件")
	}
	req.DeviceId = &zero
	if _, err := reader.ListMiniOperations(req); status.Code(err) != codes.PermissionDenied {
		t.Error("禁止查询未授权设备")
	}
}

// TestLocalOperations 在开发库回滚事务内检验审计写入、分页和跨入口隔离。
func TestLocalOperations(t *testing.T) {
	if os.Getenv("IOT_PLATFORM_AUDIT_TEST") != "1" {
		t.Skip("仅显式启用时访问本地开发库")
	}
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("开发库配置不可用")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("开发库事务不可用")
	}
	// 任何断言提前退出都回滚合成审计记录。
	defer func() {
		if err := tx.Rollback(); err != nil {
			t.Error("回滚失败")
		}
	}()
	var database string
	if err := tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("开发库核对失败")
	}
	sc := &svc.ServiceContext{DB: tx}
	writer := NewRecordOperationLogic(ctx, sc)
	reader := NewListMiniOperationsLogic(ctx, sc)
	user, other, device, hidden := idgen.Platform(), idgen.Platform(), -idgen.Platform(), idgen.Platform()
	trace := strconv.FormatInt(user, 10)
	event := &pb.RecordOperationRequest{Client: "mini", UserId: &user, Action: "device.update", ResourceType: "device", ResourceId: &device, DeviceId: &device, RequestId: trace, ChangedFields: []string{"name"}, Result: "success", RoleIds: []int64{11}, GroupIds: []int64{22}, AddedIds: []int64{33}, RemovedIds: []int64{44}}
	if _, err := writer.RecordOperation(event); err != nil {
		t.Fatal(err)
	}
	var valid bool
	if err := tx.QueryRowContext(ctx, `select summary like '%11%22%33%44%' AND changed_fields = ARRAY['name'] AND resource_id = $1 from platform.sys_operation_log where user_id=$2 and request_id=$3`, device, user, trace).Scan(&valid); err != nil || !valid {
		t.Fatal("操作记录缺少变更字段、资源或授权摘要")
	}
	// 被拒绝的明文不能写入摘要，安全长摘要保留授权来源并按字符截断。
	event.Client = "web"
	for i, summary := range []string{"手机号 13800000000", "Bearer example", strings.Repeat("名称已修改", 120), "name hidden → read"} {
		event.ChangeSummary = summary
		event.RequestId = trace + "-summary-" + strconv.Itoa(i)
		if _, err := writer.RecordOperation(event); err != nil {
			t.Fatal(err)
		}
		var actual string
		if err := tx.QueryRowContext(ctx, `SELECT summary FROM platform.sys_operation_log WHERE request_id=$1 AND user_id=$2`, event.RequestId, user).Scan(&actual); err != nil {
			t.Fatal("读取脱敏差异失败")
		}
		if !strings.Contains(actual, "11") || i < 2 && strings.Contains(actual, summary) || i == 2 && (len([]rune(actual)) > 500 || !strings.HasSuffix(actual, "（已截断）")) || i == 3 && !strings.Contains(actual, summary) {
			t.Error("摘要未脱敏、截断或保留有效变更")
		}
	}
	event.Client = "mini"
	event.ChangeSummary = ""
	event.RequestId = trace
	event.Result = "denied"
	event.ReasonCode = "scope_denied"
	if _, err := writer.RecordOperation(event); err != nil {
		t.Fatal(err)
	}
	event.Client = "web"
	if _, err := writer.RecordOperation(event); err != nil {
		t.Fatal(err)
	}
	event.Client = "mini"
	event.UserId = &other
	if _, err := writer.RecordOperation(event); err != nil {
		t.Fatal(err)
	}
	event.UserId = &user
	event.DeviceId = &hidden
	if _, err := writer.RecordOperation(event); err != nil {
		t.Fatal(err)
	}
	req := &pb.ListMiniOperationsRequest{UserId: &user, AllowedDeviceIds: []int64{device}, Page: 1, PageSize: 1}
	reply, err := reader.ListMiniOperations(req)
	if err != nil || reply.GetTotal() != 2 || len(reply.GetItems()) != 1 || reply.Items[0].Result != "denied" {
		t.Fatal("应先按操作者、设备范围和入口过滤再分页")
	}
	req.Page = 2
	req.DeviceId = &device
	req.AllDevices = true
	reply, err = reader.ListMiniOperations(req)
	if err != nil || reply.GetTotal() != 2 || len(reply.GetItems()) != 1 || reply.Items[0].Result != "success" || len(reply.Items[0].ChangedFields) != 1 {
		t.Fatal("用户和设备条件应取交集，保留字段名")
	}
	req.Page = 3
	reply, err = reader.ListMiniOperations(req)
	if err != nil || reply.GetTotal() != 2 || len(reply.GetItems()) != 0 {
		t.Fatal("超出末页仍应返回授权记录总数")
	}
}
