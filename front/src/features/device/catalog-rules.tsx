import { GitBranch, Pencil, Plus, SlidersHorizontal } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/fleet";
import type { CatalogItem } from "@/api/catalog";
import { field, useAccess, useRead } from "../shared/data";
import {
  Badge,
  Button,
  CheckField,
  Choice,
  Drawer,
  Editor,
  Enabled,
  Entry,
  Loading,
  Notice,
} from "../shared/ui";
import { eligibleParents } from "./fleet-tools";

// 设备组和能力字典复用现有产品目录授权，不额外要求具体设备的读取权。
export function CatalogRules() {
  const [view, setView] = useState("");
  // 退出附属目录，原有产品筛选不变。
  function close() {
    setView("");
  }
  return (
    <>
      <Button
        onClick={
          // 单独展开多级分组。
          () => setView("groups")
        }
      >
        <GitBranch />
        设备分组
      </Button>
      <Button
        onClick={
          // 进入能力总开关目录。
          () => setView("caps")
        }
      >
        <SlidersHorizontal />
        能力字典
      </Button>
      {view === "groups" && <Groups close={close} />}
      {view === "caps" && <CapabilityList close={close} />}
    </>
  );
}

// 组树按直接父级组织，禁用和断链节点仍可核对，不在异常环路中递归。
function Groups({ close }: { close: () => void }) {
  const { can } = useAccess();
  const query = useRead(["fleet", "groups"], api.listFleetGroups);
  const [edit, setEdit] = useState<api.FleetGroup | null>();
  const groups = query.data?.items ?? [];
  const parents = eligibleParents(groups, edit?.id);
  const write = can("device_catalog.write");
  const tree = new Map<string, api.FleetGroup[]>();
  const visited = new Set<string>();
  for (const item of groups) {
    const key = item.parentId ?? "";
    const level = tree.get(key) ?? [];
    level.push(item);
    tree.set(key, level);
  }
  // 以原生折叠控件展示分组，每个稳定主键最多出现一次。
  function branch(item: api.FleetGroup): React.ReactNode {
    if (visited.has(item.id)) return null;
    visited.add(item.id);
    const children = tree.get(item.id) ?? [];
    const button = write && (
      <Button
        variant="ghost"
        aria-label={`编辑分组 ${item.name}`}
        onClick={
          // 只提交允许修改的名称、状态和直接父组。
          () => setEdit(item)
        }
      >
        <Pencil />
      </Button>
    );
    const name = (
      <span>
        {item.name}{" "}
        <small className="id-muted">
          {item.code} · #{item.id}
        </small>
        {!item.enabled && <Badge>停用</Badge>}
      </span>
    );
    return (
      <div key={item.id} className="fleet-branch">
        {children.length ? (
          <details open>
            <summary>{name}</summary>
            {children.map(branch)}
          </details>
        ) : (
          <div>{name}</div>
        )}
        {button}
      </div>
    );
  }
  return (
    <Drawer title="设备分组" description="仅用于设备归类，成员关系不授予访问权。" onClose={close}>
      <div className="biz-section">
        <Loading query={query} empty={query.data && groups.length === 0 ? "暂无设备组" : false} />
        {write && (
          <Button
            onClick={
              // 根组使用空父级主键。
              () => setEdit(null)
            }
          >
            <Plus />
            新增分组
          </Button>
        )}
        <div>
          {tree.get("")?.map(branch)}
          {groups.map(branch)}
        </div>
        {write && edit !== undefined && (
          <Editor
            title={edit ? "编辑分组" : "新增分组"}
            onClose={
              // 返回原目录。
              () => setEdit(undefined)
            }
            refresh={["fleet", "devices"]}
            onSave={
              // 上级不允许选择自身、子孙或已停用路径。
              (data) => {
                const input = {
                  parentId: field(data, "parentId"),
                  name: field(data, "name"),
                  enabled: data.has("enabled"),
                };
                return edit
                  ? api.updateFleetGroup({ ...input, id: edit.id })
                  : api.createFleetGroup({ ...input, code: field(data, "code") });
              }
            }
          >
            <Choice label="上级分组" name="parentId" defaultValue={edit?.parentId ?? ""}>
              <option value="">根分组</option>
              {edit?.parentId &&
                !parents.some(
                  // 已停用上级仍需明确显示，防止编辑时意外变更父组。
                  (group) => group.id === edit.parentId,
                ) && <option value={edit.parentId}>当前上级 #{edit.parentId}（不可新绑定）</option>}
              {parents.map(
                // 通过主键区分同名分组。
                (group) => (
                  <option key={group.id} value={group.id}>
                    {group.name} · #{group.id}
                  </option>
                ),
              )}
            </Choice>
            <Entry label="名称" name="name" defaultValue={edit?.name} required maxLength={100} />
            <Entry
              label="分组编码"
              name="code"
              defaultValue={edit?.code}
              disabled={!!edit}
              required
              maxLength={64}
            />
            <CheckField name="enabled" defaultChecked={edit?.enabled ?? true} label="启用分组" />
          </Editor>
        )}
      </div>
    </Drawer>
  );
}

// 能力总开关覆盖所有型号与单机配置，停用时提示影响。
function CapabilityList({ close }: { close: () => void }) {
  const { can } = useAccess();
  const query = useRead(["fleet", "capabilities"], api.listFleetCapabilities);
  const [edit, setEdit] = useState<api.FleetCapability | null>();
  const write = can("device_catalog.write");
  return (
    <Drawer
      title="能力字典"
      description="关闭总开关会同时限制型号默认能力和单机例外。"
      onClose={close}
    >
      <div className="biz-section">
        {write && (
          <Button
            onClick={
              // 新能力默认关闭，启用需要明确勾选。
              () => setEdit(null)
            }
          >
            <Plus />
            新增能力
          </Button>
        )}
        <Loading query={query} empty={query.data?.items.length === 0 && "暂无能力"} />
        {query.data?.items.map(
          // 只显示字典开关，不将默认值当作单机生效值。
          (cap) => (
            <div className="biz-row biz-block" key={cap.id}>
              <div className="biz-push">
                <b>{cap.name}</b>
                <p className="id-code">{cap.code}</p>
              </div>
              <Enabled value={cap.enabled} />
              {write && (
                <Button
                  variant="ghost"
                  aria-label={`编辑能力 ${cap.name}`}
                  onClick={
                    // 能力编码创建后只读。
                    () => setEdit(cap)
                  }
                >
                  <Pencil />
                </Button>
              )}
            </div>
          ),
        )}
        {write && edit !== undefined && (
          <Editor
            title={edit ? "编辑能力" : "新增能力"}
            refresh={["devices", "fleet"]}
            onClose={
              // 退出能力编辑。
              () => setEdit(undefined)
            }
            onSave={
              // 只有新建时才传编码。
              (data) => {
                const name = field(data, "name"),
                  enabled = data.has("enabled");
                return edit
                  ? api.updateFleetCapability({ id: edit.id, name, enabled })
                  : api.createFleetCapability({ name, enabled, code: field(data, "code") });
              }
            }
          >
            <Entry label="名称" name="name" required maxLength={100} defaultValue={edit?.name} />
            <Entry
              label="能力编码"
              name="code"
              disabled={!!edit}
              required
              maxLength={64}
              defaultValue={edit?.code}
            />
            <CheckField name="enabled" defaultChecked={edit?.enabled} label="打开全局总开关" />
            <Notice tone="warning">
              此设置作用于所有使用该能力的型号和设备。关闭后会保留现有的单机例外。
            </Notice>
          </Editor>
        )}
      </div>
    </Drawer>
  );
}

// 型号默认变更必须先由服务端计算受影响范围，再以同一确认值保存。
export function ModelDefaults({ model }: { model: CatalogItem }) {
  const [open, setOpen] = useState(false);
  const [change, setChange] = useState<api.FleetCapability>();
  const { can } = useAccess();
  const query = useRead(
    ["fleet", "defaults", model.id],
    // 按型号读取能力，不为未打开面板的每一行发请求。
    (signal) => api.getFleetDefaults({ id: model.id }, signal),
    open,
  );
  return (
    <>
      <Button
        variant="ghost"
        onClick={
          // 保留本页型号和搜索条件。
          () => setOpen(true)
        }
      >
        默认能力
      </Button>
      {open && (
        <Drawer
          title="型号默认能力"
          description={`${model.name} · ${model.code}`}
          onClose={
            // 关闭后停止查询当前型号。
            () => setOpen(false)
          }
        >
          <div className="biz-section">
            <Loading query={query} empty={query.data?.items.length === 0 && "暂无可配置的能力"} />
            {query.data?.items.map(
              // 总开关与型号开关分开表示。
              (cap) => (
                <div className="biz-row biz-block" key={cap.id}>
                  <div>
                    <h3>{cap.name}</h3>
                    <p className="biz-caption">
                      总开关{cap.enabled ? "开" : "关"} · 型号默认{cap.modelDefault ? "开" : "关"}
                    </p>
                  </div>
                  {can("device_catalog.write") && (
                    <Button
                      onClick={
                        // 选择要反转的默认值。
                        () => setChange(cap)
                      }
                    >
                      预览{cap.modelDefault ? "关闭" : "开启"}
                    </Button>
                  )}
                </div>
              ),
            )}
            {change && (
              <ChangeDefault
                id={model.id}
                cap={change}
                close={
                  // 确认值不复用到下一次编辑。
                  () => setChange(undefined)
                }
              />
            )}
          </div>
        </Drawer>
      )}
    </>
  );
}

// 已配置例外且效果不变的设备不计入网关返回的实际范围。
function ChangeDefault({
  id,
  cap,
  close,
}: {
  id: string;
  cap: api.FleetCapability;
  close: () => void;
}) {
  const input = { id, capabilityId: cap.id, enabled: !cap.modelDefault };
  const preview = useRead(
    ["fleet", "impact", input],
    // 预览变化时以重新读取的摘要为准。
    (signal) => api.previewFleetDefault(input, signal),
  );
  const result = preview.data;
  return (
    <Editor
      title="核对默认能力变更"
      submit="确认变更"
      disabled={!result || preview.isFetching}
      onClose={close}
      refresh={["devices", "fleet"]}
      onSave={
        // 服务端锁内核对范围，过期时必须回到上一步。
        () => api.setFleetDefault({ ...input, confirmation: result?.confirmation ?? "" })
      }
    >
      <Loading query={preview} />
      {result && (
        <Notice tone="warning">
          {cap.name}将默认{input.enabled ? "开启" : "关闭"}，实际影响 {result.affected}{" "}
          台设备。保留已有单机例外。
        </Notice>
      )}
    </Editor>
  );
}
