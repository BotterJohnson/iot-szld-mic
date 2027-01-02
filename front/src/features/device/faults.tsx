import { ArrowRight, Camera, Plus, Wrench } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/ops";
import { getFaultImage, uploadFaultImage } from "@/api/business/ota";
import { field, time, useAccess, useFilter, useRead } from "../shared/data";
import { prepareFile } from "../shared/files";
import {
  Badge,
  Button,
  Drawer,
  Editor,
  Field,
  InputError,
  Loading,
  Notice,
  Pagination,
  Refresh,
} from "../shared/ui";

const labels: Record<string, string> = { open: "待维修", processing: "维修中", closed: "已关闭" };

// 人工故障与自动告警分开，创建和读写动作独立验证。
export function Faults({ id, close }: { id: string; close: () => void }) {
  const { can } = useAccess();
  const read = can("device_fault.read");
  const [selected, select] = useState("");
  const [create, setCreate] = useState(false);
  const [saved, setSaved] = useState("");
  const f = useFilter(10);
  const faults = useRead(
    ["devices", "faults", id, f.page, f.pageSize],
    // 每页只取列表，不批量下载附件和维修内容。
    (signal) => api.listDeviceFaults({ id, page: f.page, pageSize: f.pageSize }, signal),
    read,
  );
  return (
    <Drawer title="故障与维修" onClose={close} description={`设备 #${id} · 人工故障单`}>
      <div className="biz-section">
        <div className="biz-row">
          {read && <Refresh query={faults} />}
          {can("device_fault.report") && (
            <Button
              variant="primary"
              onClick={
                // 只在主动报告时展示上传入口。
                () => setCreate(true)
              }
            >
              <Plus />
              报告故障
            </Button>
          )}
        </div>
        {saved && <Notice tone="success">已登记故障 #{saved}</Notice>}
        {read && (
          <>
            <Loading query={faults} empty={faults.data?.total === 0 && "暂无人工故障"} />
            {faults.data?.items.map(
              // 稳定的故障主键决定当前维修时间线。
              (item) => (
                <button
                  type="button"
                  key={item.id}
                  className="biz-shortcut"
                  onClick={
                    // 文件只在有权读取对应故障后提供。
                    () => select(item.id)
                  }
                >
                  <Wrench />
                  <span>
                    <b>{item.description}</b>
                    <small>
                      {time(item.createdAtMs)} · #{item.id}
                    </small>
                  </span>
                  <Badge tone={item.status === "closed" ? "success" : "warning"}>
                    {labels[item.status] ?? item.status}
                  </Badge>
                  <ArrowRight />
                </button>
              ),
            )}
            {faults.data && <Pagination {...f.pagination} total={faults.data.total} />}
          </>
        )}
        {create && (
          <Report
            id={id}
            done={setSaved}
            close={
              // 完成或取消后释放选择的文件。
              () => setCreate(false)
            }
          />
        )}
        {selected && read && (
          <FaultDetail
            id={id}
            faultId={selected}
            close={
              // 返回原页码和故障列表。
              () => select("")
            }
          />
        )}
      </div>
    </Drawer>
  );
}

// 上传使用与设备绑定的私有文件接口，先检查整批再按序上传。
function Report({
  id,
  done,
  close,
}: {
  id: string;
  done: (id: string) => void;
  close: () => void;
}) {
  const [files, setFiles] = useState<File[]>([]);
  const [progress, setProgress] = useState("");
  const [stored] = useState(
    // 在当前表单内复用已经核验的图片，避免后续某张失败时重复上传。
    () => new Map<File, string>(),
  );
  // 限制格式与张数，上传完成后只提交私有文件主键。
  async function save(data: FormData) {
    const description = field(data, "description");
    if (!description) throw new InputError("请填写故障描述");
    if (
      files.length > 9 ||
      files.some(
        // 在发出第一条上传前检查所有图片。
        (file) =>
          !["image/png", "image/jpeg"].includes(file.type) || file.size > 2097152 || !file.size,
      )
    )
      throw new InputError("最多选择 9 张 JPEG 或 PNG，每张不超过 2 MiB");
    const fileIds: string[] = [];
    for (const file of files) {
      setProgress(`核验图片 ${fileIds.length + 1} / ${files.length}`);
      if (!stored.has(file)) {
        const { name, contentBase64 } = await prepareFile(file);
        const uploaded = await uploadFaultImage({ id, name, contentBase64 });
        stored.set(file, uploaded.id);
      }
      const saved = stored.get(file);
      if (saved) fileIds.push(saved);
    }
    setProgress("正在登记故障…");
    const result = await api.reportDeviceFault({ id, description, fileIds });
    done(result.id);
  }
  return (
    <Editor
      title="报告故障"
      description={`设备 #${id}`}
      onClose={close}
      refresh="devices"
      submit="确认登记"
      onSave={
        // 上传失败后清除进行中的进度提示。
        (data) =>
          save(data).finally(
            // 关闭前结束进度播报。
            () => setProgress(""),
          )
      }
    >
      <Field label="故障描述">
        <textarea name="description" required maxLength={2000} />
      </Field>
      <Field label="故障照片" hint="仅限 JPEG、PNG，最多 9 张，每张不超过 2 MiB。">
        <input
          type="file"
          multiple
          accept="image/jpeg,image/png"
          onChange={
            // 文件不写入浏览器持久存储。
            (e) => setFiles(Array.from(e.target.files ?? []))
          }
        />
      </Field>
      {files.map(
        // 用原文件名称和字节数核对附件。
        (file) => (
          <div key={file.name + file.lastModified + file.size} className="biz-row">
            <Camera size={16} />
            <span className="biz-push">{file.name}</span>
            <small>{Math.ceil(file.size / 1024)} KiB</small>
          </div>
        ),
      )}
      {progress && <Notice>{progress}</Notice>}
    </Editor>
  );
}

// 已关闭的故障只展示历史，不再提供维修或重复关闭操作。
function FaultDetail({ id, faultId, close }: { id: string; faultId: string; close: () => void }) {
  const { can } = useAccess();
  const [edit, setEdit] = useState("");
  const query = useRead(
    ["devices", "fault", id, faultId],
    // 设备和故障双主键共同限定授权。
    (signal) => api.getDeviceFault({ id, faultId }, signal),
  );
  const data = query.data;
  const closing = edit === "close";
  return (
    <Drawer title={`故障单 #${faultId}`} onClose={close}>
      <div className="biz-section">
        <Loading query={query} />
        {data && (
          <>
            <div className="biz-inset">
              <Badge>{labels[data.fault.status] ?? data.fault.status}</Badge>
              <p className="mt-2">{data.fault.description}</p>
              <small>{time(data.fault.createdAtMs)}</small>
            </div>
            {data.fileIds.length > 0 && (
              <div className="biz-choice-grid">
                {data.fileIds.map(
                  // 文件内容仅在用户点击后加载。
                  (fileId) => (
                    <FaultImage key={fileId} id={id} fileId={fileId} />
                  ),
                )}
              </div>
            )}
            <div className="biz-row">
              <h3>维修记录</h3>
              {can("device_fault.repair") && data.fault.status !== "closed" && (
                <div className="id-row">
                  <Button
                    onClick={
                      // 本次处理只追加维修记录。
                      () => setEdit("repair")
                    }
                  >
                    登记维修
                  </Button>
                  <Button
                    onClick={
                      // 要求输入最终处理结果。
                      () => setEdit("close")
                    }
                  >
                    关闭故障
                  </Button>
                </div>
              )}
            </div>
            <ol className="biz-story">
              {data.repairs.map(
                // 保留每一次追加的处理记录。
                (item) => (
                  <li key={item.id}>
                    <b>{item.detail}</b>
                    <small>{time(item.createdAtMs)}</small>
                  </li>
                ),
              )}
              {data.fault.closedAtMs !== undefined && (
                <li data-tone="success">
                  <b>已关闭 · {data.fault.resolution}</b>
                  <small>{time(data.fault.closedAtMs)}</small>
                </li>
              )}
            </ol>
            {!data.repairs.length && !data.fault.closedAtMs && (
              <p className="biz-empty">暂无维修记录</p>
            )}
            {edit && (
              <Editor
                title={closing ? "关闭故障" : "登记维修"}
                description={`故障单 #${faultId}`}
                refresh="devices"
                onClose={
                  // 操作结束后保留时间线。
                  () => setEdit("")
                }
                onSave={
                  // 两种动作分别发送明确的文本字段。
                  (data) =>
                    closing
                      ? api.closeDeviceFault({ id, faultId, resolution: field(data, "detail") })
                      : api.addDeviceRepair({ id, faultId, detail: field(data, "detail") })
                }
              >
                <Field label={closing ? "最终处理结果" : "维修经过"}>
                  <textarea name="detail" required maxLength={2000} />
                </Field>
              </Editor>
            )}
          </>
        )}
      </div>
    </Drawer>
  );
}

// 只显示网关核验后的 JPEG 与 PNG，关闭图片后释放内容。
function FaultImage({ id, fileId }: { id: string; fileId: string }) {
  const [open, setOpen] = useState(false);
  const content = useRead(
    ["devices", "fault-image", id, fileId],
    // 同设备附件也需要逐个核验。
    (signal) => getFaultImage({ id, fileId }, signal),
    open,
  );
  const item = content.data;
  return (
    <div className="biz-section">
      <Button
        onClick={
          // 缩略信息不预取原始图片。
          () => setOpen(!open)
        }
      >
        <Camera />
        {open ? "收起" : "查看"}照片
      </Button>
      {open && (
        <>
          <Loading query={content} />
          {item &&
            (["image/jpeg", "image/png"].includes(item.mime) ? (
              <img
                src={`data:${item.mime};base64,${item.contentBase64}`}
                alt={`故障照片 #${fileId}`}
              />
            ) : (
              <Notice tone="warning">图片格式无法预览</Notice>
            ))}
        </>
      )}
    </div>
  );
}
