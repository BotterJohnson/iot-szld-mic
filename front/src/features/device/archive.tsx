import { Pencil, Plus, QrCode } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/fleet";
import { validId } from "@/api/id";
import { field, seconds, useAccess, useFilter, useRead } from "../shared/data";
import {
  Badge,
  Button,
  CheckField,
  Choice,
  Drawer,
  Editor,
  Field,
  Line,
  Loading,
  Notice,
  Pagination,
  Switcher,
} from "../shared/ui";
import { AssetCode, AssetEditor, AssetLines } from "./asset-editor";
import { eligibleParents } from "./fleet-tools";

// 单台设备所有子视图共享当前主键，跨设备切换时丢弃查询和编辑状态。
export function Archive({ id, close }: { id: string; close: () => void }) {
  const [section, setSection] = useState("asset");
  const [editing, setEditing] = useState(false);
  const { can } = useAccess();
  const item = useRead(
    ["devices", "asset", id],
    // 独立核对当前设备可见的档案字段。
    (signal) => api.getFleetDevice({ id }, signal),
  );
  const asset = item.data;
  return (
    <Drawer title="档案与能力" description={asset?.name || `设备 #${id}`} onClose={close}>
      <div className="id-stack">
        <Loading query={item} />
        {asset && (
          <>
            <Switcher
              label="档案范围"
              value={section}
              onChange={setSection}
              items={[
                ["asset", "基础资料"],
                ["code", "二维码"],
                ["capability", "单机能力"],
                ["groups", "分组"],
                ...(asset.status ? [["history", "生命周期"] as const] : []),
              ]}
            />
            {section === "asset" && (
              <>
                <div className="biz-block">
                  <Line label="主键">{id}</Line>
                  <AssetLines asset={asset} />
                </div>
                <div className="biz-row">
                  <Button
                    onClick={
                      // 仅使用明确可见的编号生成。
                      () => setSection("code")
                    }
                  >
                    <QrCode />
                    查看二维码
                  </Button>
                  {can("device.update") && (
                    <Button
                      variant="primary"
                      onClick={
                        // 按真实档案填充，不从心跳猜测字段。
                        () => setEditing(true)
                      }
                    >
                      <Pencil />
                      编辑档案
                    </Button>
                  )}
                </div>
                {editing && can("device.update") && (
                  <AssetEditor
                    asset={asset}
                    close={
                      // 返回刚才的档案。
                      () => setEditing(false)
                    }
                  />
                )}
              </>
            )}
            {section === "code" && <AssetCode asset={asset} />}
            {section === "capability" && <Capabilities id={id} />}
            {section === "groups" && <Members id={id} />}
            {section === "history" && asset.status && <History id={id} status={asset.status} />}
          </>
        )}
      </div>
    </Drawer>
  );
}

// 单机例外、型号默认值、总开关分列展示，写入只涉及当前能力。
function Capabilities({ id }: { id: string }) {
  const { can } = useAccess();
  const caps = useRead(
    ["devices", "capabilities", id],
    // 按单机权限读取最终效果。
    (signal) => api.getFleetCapabilities({ id }, signal),
  );
  const [edit, setEdit] = useState<api.FleetCapability>();
  return (
    <div className="biz-section">
      <Loading query={caps} empty={caps.data?.items.length === 0 && "尚无可见能力"} />
      {caps.data?.items.map(
        // 明确展示配置值和最终生效值，覆盖为 false 也属于例外。
        (cap) => (
          <article className="biz-block" key={cap.id}>
            <div className="biz-row">
              <h3>{cap.name}</h3>
              <Badge tone={cap.effective ? "success" : "neutral"}>
                {cap.effective ? "已生效" : "未生效"}
              </Badge>
            </div>
            <Line label="总开关 / 型号默认">
              {cap.enabled ? "开" : "关"} / {cap.modelDefault ? "开" : "关"}
            </Line>
            <Line label="单机例外">
              {cap.override === undefined ? "跟随型号" : cap.override ? "强制开启" : "强制关闭"}
            </Line>
            {cap.reason && <Line label="依据">{cap.reason}</Line>}
            {can("device.capability") && (
              <Button
                onClick={
                  // 选择一条能力进行变更。
                  () => setEdit(cap)
                }
              >
                设置例外
              </Button>
            )}
          </article>
        ),
      )}
      {edit && (
        <Override
          id={id}
          cap={edit}
          close={
            // 完成后回到重读的能力列表。
            () => setEdit(undefined)
          }
        />
      )}
    </div>
  );
}

// 总开关关闭时不能创建开启例外，删除例外恢复当下的型号配置。
function Override({ id, cap, close }: { id: string; cap: api.FleetCapability; close: () => void }) {
  const [value, setValue] = useState(
    cap.override !== undefined ? "inherit" : cap.enabled && !cap.modelDefault ? "on" : "off",
  );
  return (
    <Editor
      title="单机例外"
      description={`${cap.name} · 设备 #${id}`}
      refresh="devices"
      onClose={close}
      onSave={
        // 删除只发送能力编号，覆盖必须附带操作理由。
        (data) =>
          value === "inherit"
            ? api.removeFleetOverride({ id, capabilityId: cap.id })
            : api.setFleetOverride({
                id,
                capabilityId: cap.id,
                enabled: value === "on",
                reason: field(data, "reason"),
              })
      }
    >
      <Choice
        label="生效方式"
        value={value}
        onChange={
          // 表单按生效方式展示需要的字段。
          (e) => setValue(e.target.value)
        }
      >
        {cap.override !== undefined && <option value="inherit">恢复型号默认值</option>}
        <option value="on" disabled={!cap.enabled}>
          强制开启
        </option>
        <option value="off">强制关闭</option>
      </Choice>
      {value === "inherit" ? (
        <Notice>
          恢复后按当前总开关与型号配置{cap.enabled && cap.modelDefault ? "开启" : "关闭"}。
        </Notice>
      ) : (
        <Field label="设置依据">
          <textarea name="reason" required maxLength={512} />
        </Field>
      )}
    </Editor>
  );
}

// 直接所属组只改变业务归类，不改变用户的设备访问范围。
function Members({ id }: { id: string }) {
  const { can } = useAccess();
  const current = useRead(
    ["devices", "groups", id],
    // 所属组与整个目录权限独立。
    (signal) => api.getFleetGroups({ id }, signal),
  );
  const [editing, setEditing] = useState(false);
  const items = current.data?.items;
  return (
    <div className="biz-section">
      <Loading query={current} empty={items?.length === 0 && "尚未加入设备组"} />
      {items?.map(
        // 停用关系保留展示。
        (item) => (
          <Line key={item.id} label={item.name}>
            {item.code} · {item.enabled ? "已启用" : "已停用"}
          </Line>
        ),
      )}
      {items && can("device.members") && (
        <Button
          onClick={
            // 显式打开编辑，避免未授权目录的后台查询。
            () => setEditing(true)
          }
        >
          <Plus />
          调整分组
        </Button>
      )}
      {editing && items && (
        <EditMembers
          id={id}
          current={items}
          close={
            // 取消不修改任何分组关系。
            () => setEditing(false)
          }
        />
      )}
    </div>
  );
}

// 可查询目录时勾选有效组，否则按已知编号编辑直接归属。
function EditMembers({
  id,
  current,
  close,
}: {
  id: string;
  current: api.FleetGroup[];
  close: () => void;
}) {
  const { can } = useAccess();
  const groups = useRead(["fleet", "groups"], api.listFleetGroups, can("device_catalog.read"));
  const [selected, setSelected] = useState(
    current.map(
      // 初始包含已有停用组，避免无意移除。
      (group) => group.id,
    ),
  );
  const [manual, setManual] = useState("");
  const choices = new Map<string, api.FleetGroup>();
  for (const group of [...current, ...eligibleParents(groups.data?.items ?? [])])
    choices.set(group.id, group);
  return (
    <Editor
      title="调整直接所属组"
      submit="确认分组"
      description={`设备 #${id}`}
      onClose={close}
      refresh="devices"
      disabled={selected.length > 200}
      onSave={
        // 全量替换前给出精确范围，空数组表示全部移出。
        () => api.setFleetGroups({ id, groupIds: selected })
      }
    >
      <Loading query={groups} />
      <div className="biz-scroll">
        {[...choices.values()].map(
          // 按主键勾选，多组成员关系不额外授予访问权。
          (item) => (
            <CheckField
              key={item.id}
              label={`${item.name} · #${item.id}`}
              checked={selected.includes(item.id)}
              onChange={
                // 合并目录选项和手动输入。
                (e) => {
                  const next = new Set(selected);
                  if (e.target.checked) next.add(item.id);
                  else next.delete(item.id);
                  setSelected([...next]);
                }
              }
            />
          ),
        )}
      </div>
      <div className="id-row items-end">
        <Field label="补充设备组编号">
          <input
            value={manual}
            onChange={
              // 编辑中的主键不直接加入待保存范围。
              (e) => setManual(e.target.value)
            }
          />
        </Field>
        <Button
          disabled={!validId(manual) || selected.includes(manual)}
          onClick={
            // 只接受完整十进制主键，最终由网关独立鉴权。
            () => {
              setSelected([...selected, manual]);
              setManual("");
            }
          }
        >
          加入
        </Button>
      </div>
      {selected.map(
        // 未在目录内的手工选项同样能单独撤销。
        (key) =>
          !choices.has(key) && (
            <Button
              key={key}
              onClick={
                // 移除选中的手动编号。
                () =>
                  setSelected(
                    selected.filter(
                      // 保留其他所有选项。
                      (item) => item !== key,
                    ),
                  )
              }
            >
              移除 #{key}
            </Button>
          ),
      )}
      <Notice tone={selected.length ? "info" : "warning"}>
        {selected.length
          ? `将保留以下 ${selected.length} 个组：${selected.join("、")}`
          : "保存后将移出所有直接所属组。"}{" "}
        分组不改变访问权限。
      </Notice>
    </Editor>
  );
}

const statuses: Record<string, string> = {
  inactive: "未激活",
  enabled: "已启用",
  disabled: "已禁用",
};

// 按真实事件时间排列，禁用不等同设备离线。
function History({ id, status }: { id: string; status: string }) {
  const { can } = useAccess();
  const f = useFilter(10);
  const log = useRead(
    ["devices", "history", id, f.page, f.pageSize],
    // 服务器分页，时间字段采用 Unix 秒。
    (signal) => api.getFleetHistory({ id, page: f.page, pageSize: f.pageSize }, signal),
  );
  const [eventId, setEvent] = useState("");
  const activate = status === "inactive";
  const label = activate ? "激活" : status === "enabled" ? "禁用" : "恢复";
  return (
    <div className="biz-section">
      <div className="biz-row">
        <Badge>{statuses[status]}</Badge>
        {statuses[status] && can(activate ? "device.activate" : "device.status") && (
          <Button
            onClick={
              // 一次明确操作使用同一事件号。
              () => setEvent(crypto.randomUUID())
            }
          >
            {label}设备
          </Button>
        )}
      </div>
      <Loading query={log} empty={log.data?.total === 0 && "暂无生命周期事件"} />
      <ol className="biz-story">
        {log.data?.items.map(
          // 以事件号区分同一秒内发生的多次变更。
          (event) => (
            <li key={event.eventId}>
              <b>
                {event.fromStatus ? statuses[event.fromStatus] : "建档"} →{" "}
                {statuses[event.toStatus]}
              </b>
              <p>{event.reason}</p>
              <small className="id-muted">
                {seconds(event.occurredAt)} · 操作人 {event.operatorId ?? "—"}
              </small>
              <code className="id-code">{event.eventId}</code>
            </li>
          ),
        )}
      </ol>
      {log.data && <Pagination {...f.pagination} total={log.data.total} />}
      {eventId && (
        <Editor
          title={`${label}设备`}
          submit={`确认${label}`}
          danger={status === "enabled"}
          description={`设备 #${id} · ${eventId}`}
          refresh="devices"
          onClose={
            // 下次独立操作重新分配事件号。
            () => setEvent("")
          }
          onSave={
            // 激活和启停各有自己的授权与端点。
            (data) => {
              const request = { id, eventId, reason: field(data, "reason") };
              return activate
                ? api.activateFleetDevice(request)
                : api.setFleetStatus({ ...request, enabled: status === "disabled" });
            }
          }
        >
          <Notice>
            {statuses[status]} →{" "}
            {status === "enabled" ? "已禁用，设备可能仍在线，运行指令将被拒绝" : "已启用"}
          </Notice>
          <Field label="操作原因">
            <textarea name="reason" required maxLength={512} />
          </Field>
        </Editor>
      )}
    </div>
  );
}
