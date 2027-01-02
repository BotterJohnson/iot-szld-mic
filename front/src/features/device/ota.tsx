import { ArrowUpRight, Cpu, FileUp, Layers, Plus } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/ota";
import { getCatalog } from "@/api/catalog";
import { validId } from "@/api/id";
import { field, seconds, useAccess, useFilter, useRead } from "../shared/data";
import { prepareFile } from "../shared/files";
import {
  Badge,
  Button,
  CheckField,
  Drawer,
  Editor,
  Enabled,
  Entry,
  Field,
  InputError,
  Line,
  Loading,
  Notice,
  Page,
  Pagination,
  Refresh,
  SearchBar,
  Table,
} from "../shared/ui";
import { taskLabels, UpgradeFlow } from "./upgrade";
import "./ota.css";

// 固件库查询真实硬件码，版本号不转换为数字。
export function Firmware() {
  const f = useFilter();
  const { can } = useAccess();
  const [edit, setEdit] = useState<api.OtaFirmware | null>();
  const [selected, setSelected] = useState<api.OtaFirmware>();
  const data = useRead(
    ["ota", "firmware", f.params],
    // 按硬件码或版本关键字检索。
    (signal) => api.listFirmware(f.params, signal),
  );
  const write = can("firmware.write");
  return (
    <Page
      title="固件库"
      actions={
        <>
          <Refresh query={data} />
          {write && (
            <Button
              variant="primary"
              onClick={
                // 私有文件核验通过后才登记。
                () => setEdit(null)
              }
            >
              <FileUp />
              登记固件
            </Button>
          )}
        </>
      }
    >
      <div className="id-toolbar">
        <SearchBar label="搜索硬件码或版本" onSearch={f.search} />
      </div>
      <Loading query={data} empty={data.data?.total === 0 && "没有匹配的固件"} />
      {data.data && (
        <>
          <div className="ota-library">
            {data.data.items.map(
              // 一张卡片只代表一个硬件版本，点击后可核对完整摘要。
              (item) => (
                <button
                  key={item.id}
                  type="button"
                  className="ota-firmware"
                  onClick={
                    // 打开只读版本清单。
                    () => setSelected(item)
                  }
                >
                  <span className="biz-row">
                    <span className="ota-chip">
                      <Cpu /> {item.hardwareCode}
                    </span>
                    <Enabled value={item.enabled} />
                  </span>
                  <strong>{item.version}</strong>
                  <span className="ota-notes">{item.releaseNotes || "暂无发布说明"}</span>
                  <span className="biz-row">
                    <code className="id-code">
                      SHA-256　{item.sha256 ? `${item.sha256.slice(0, 12)}…` : "未核验"}
                    </code>
                    <ArrowUpRight size={16} />
                  </span>
                </button>
              ),
            )}
          </div>
          <Pagination {...f.pagination} total={data.data.total} />
        </>
      )}
      {selected && (
        <Drawer
          title={`固件 ${selected.version}`}
          description={`硬件码 ${selected.hardwareCode}`}
          onClose={
            // 只读核对结束。
            () => setSelected(undefined)
          }
        >
          <div className="id-stack">
            <div className="biz-block">
              <Line label="固件编号">{selected.id}</Line>
              <Line label="硬件编号">{selected.hardwareId}</Line>
              <Line label="文件编号">{selected.fileId}</Line>
              <Line label="状态">
                <Enabled value={selected.enabled} />
              </Line>
            </div>
            <div className="biz-inset">
              <h3>SHA-256</h3>
              <code className="id-code">{selected.sha256 || "未核验"}</code>
            </div>
            <p className="whitespace-pre-wrap">{selected.releaseNotes || "暂无发布说明"}</p>
            {write && (
              <Button
                onClick={
                  // 编辑时固定原有硬件和版本号。
                  () => {
                    setEdit(selected);
                    setSelected(undefined);
                  }
                }
              >
                编辑固件
              </Button>
            )}
          </div>
        </Drawer>
      )}
      {write && edit !== undefined && (
        <FirmwareEditor
          item={edit}
          close={
            // 成功后刷新列表，不复用私有文件。
            () => setEdit(undefined)
          }
        />
      )}
    </Page>
  );
}

// 文件只上传一次，若登记冲突允许复用本表单已核验的文件主键。
function FirmwareEditor({ item, close }: { item: api.OtaFirmware | null; close: () => void }) {
  const { can } = useAccess();
  const hardware = useRead(
    ["device-catalog", "hardware-picker"],
    // 目录权限独立，缺失时允许手工填写编号。
    (signal) => getCatalog("hardware", { pageSize: 100, enabled: true }, signal),
    !item && can("device_catalog.read"),
  );
  const [file, setFile] = useState<File>();
  const [stored, setStored] = useState<api.OtaStoredFile>();
  // 文件摘要由原始字节计算并核对服务器回执，保存后不得修改原版本和硬件。
  async function save(data: FormData) {
    const hardwareId = field(data, "hardwareId");
    if (!item && !validId(hardwareId)) throw new InputError("请填写正确的硬件编号");
    let fileId = item?.fileId;
    if (file) {
      let info = stored;
      if (!info) {
        const payload = await prepareFile(file);
        info = await api.uploadFirmware(payload);
        if (info.sha256.toLowerCase() !== payload.sha256 || info.size !== file.size)
          throw new InputError("上传回执与本地文件不符，已停止登记");
        setStored(info);
      }
      fileId = info.id;
    }
    if (!fileId) throw new InputError("请选择固件文件");
    const input = { fileId, releaseNotes: field(data, "notes"), enabled: data.has("enabled") };
    return item
      ? api.updateFirmware({ ...input, id: item.id })
      : api.createFirmware({ ...input, hardwareId, version: field(data, "version") });
  }
  return (
    <Editor title={item ? "编辑固件" : "登记固件"} onClose={close} onSave={save} refresh="ota">
      <Entry
        label="硬件编号"
        list="ota-hardware"
        name="hardwareId"
        required
        defaultValue={item?.hardwareId}
        disabled={!!item}
      />
      <datalist id="ota-hardware">
        {hardware.data?.items.map(
          // 选项同时展示协议硬件码和名称。
          (h) => (
            <option key={h.id} value={h.id}>
              {h.code} · {h.name}
            </option>
          ),
        )}
      </datalist>
      <Loading query={hardware} />
      <Entry
        label="版本号"
        name="version"
        defaultValue={item?.version}
        disabled={!!item}
        required
        maxLength={64}
      />
      <Entry
        label={item ? "替换文件（可选）" : "固件文件"}
        type="file"
        required={!item}
        hint="最多 2 MiB，按原文件核对 SHA-256。已被任务或偏好引用的文件不能替换。"
        onChange={
          // 重新选择后原回执不再有效。
          (e) => {
            setFile(e.target.files?.[0]);
            setStored(undefined);
          }
        }
      />
      {stored && <Notice>文件已核验 · #{stored.id}</Notice>}
      <Field label="发布说明">
        <textarea name="notes" defaultValue={item?.releaseNotes} maxLength={2000} />
      </Field>
      <CheckField label="启用此版本" name="enabled" defaultChecked={item?.enabled} />
    </Editor>
  );
}

// 只在用户进入任务详情后读取逐台进度，保留原搜索和分页。
export function Upgrades() {
  const { can } = useAccess();
  const f = useFilter();
  const [panel, setPanel] = useState("");
  const list = useRead(
    ["ota", "tasks", f.params],
    // 服务器汇总当前角色可见的任务目标。
    (signal) => api.listOtaTasks(f.params, signal),
  );
  return (
    <Page
      title="升级任务"
      actions={
        <>
          <Refresh query={list} />
          {can("firmware.upgrade") && (
            <Button
              variant="primary"
              onClick={
                // 新任务进入范围预览，不会自动放行。
                () => setPanel("new")
              }
            >
              <Plus />
              新建升级
            </Button>
          )}
        </>
      }
    >
      <div className="id-toolbar">
        <SearchBar label="搜索目标版本" onSearch={f.search} />
      </div>
      <Loading query={list} />
      {list.data && (
        <>
          <Table
            label="升级任务"
            headers={["目标版本", "任务阶段", "可见设备", "待复核", "创建时间", "详情"]}
            empty="暂无升级任务"
          >
            {list.data.items.map(
              // 任务关闭不等同于设备版本确认。
              (item) => (
                <tr key={item.id}>
                  <td>
                    <div className="id-row">
                      <Layers size={17} className="text-primary" />
                      <b>{item.version}</b>
                    </div>
                    <span className="id-muted">#{item.id}</span>
                  </td>
                  <td>
                    <Badge tone={item.status === "running" ? "info" : "neutral"}>
                      {taskLabels[item.status] ?? item.status}
                    </Badge>
                  </td>
                  <td>{item.total} 台</td>
                  <td>
                    {item.pendingReview ? (
                      <Badge tone="warning">{item.pendingReview} 台</Badge>
                    ) : (
                      "—"
                    )}
                  </td>
                  <td>{seconds(item.createdAt)}</td>
                  <td>
                    <Button
                      variant="ghost"
                      onClick={
                        // 按任务主键查看每台设备的传输与版本证据。
                        () => setPanel(item.id)
                      }
                    >
                      查看任务
                      <ArrowUpRight />
                    </Button>
                  </td>
                </tr>
              ),
            )}
          </Table>
          <Pagination {...f.pagination} total={list.data.total} />
        </>
      )}
      {panel && (
        <UpgradeFlow
          taskId={panel}
          close={
            // 任务标识只保留在当前工作区。
            () => setPanel("")
          }
        />
      )}
    </Page>
  );
}
