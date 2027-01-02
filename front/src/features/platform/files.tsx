import { Download, FileCheck2, FileClock, FileMinus2, Trash2, Upload } from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/files";
import { ApiError } from "@/api/session";
import { seconds, useAccess, useFilter, useRead, useTask } from "../shared/data";
import { checkedBlob, download, prepareFile } from "../shared/files";
import {
  Badge,
  Button,
  Drawer,
  Editor,
  Entry,
  Feedback,
  InputError,
  Line,
  Loading,
  Notice,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
  Table,
} from "../shared/ui";
import { type Group, GroupPage } from "./groups";

const names: Record<string, string> = { pending: "待核验", ready: "已核验", deleted: "已删除" };

// 表格展示紧凑单位，详情另外保留实际字节数。
function size(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  return bytes < 1048576
    ? `${(bytes / 1024).toFixed(1)} KiB`
    : `${(bytes / 1048576).toFixed(2)} MiB`;
}

// 已登记的文件未必可读，回读验证完成后才展示为已核验。
function Status({ value }: { value: string }) {
  return (
    <Badge tone={value === "ready" ? "success" : value === "pending" ? "warning" : "neutral"}>
      {names[value] ?? value}
    </Badge>
  );
}

// 不持久化临时地址，不导航至响应中的路径，只拆出本次目标的独立票据段。
async function retrieve(item: api.PrivateFileInfo) {
  const { id } = item;
  const link = await api.issuePrivateFileLink({ id });
  const prefix = `/api/v1/platform/files/${id}/content/`;
  const ticket = link.url.slice(prefix.length);
  if (
    !link.url.startsWith(prefix) ||
    !/^[A-Za-z0-9_-]{54}$/.test(ticket) ||
    link.expiresAt * 1000 <= Date.now()
  )
    throw new ApiError("invalid", "下载地址无效或已过期，请重新获取");
  const content = await api.downloadPrivateFile({ id, ticket });
  if (content.sha256.toLowerCase() !== item.sha256.toLowerCase() || content.name !== item.name)
    throw new ApiError("invalid", "文件信息已变更，请重新核对");
  const blob = await checkedBlob(content.contentBase64, item.sha256, "application/octet-stream");
  if (blob.size !== item.size) throw new ApiError("invalid", "原文大小不符，已取消下载");
  download(item.name, blob);
}

// 文件面板刷新最新元数据，分类被停用或文件未就绪时不允许下载。
function FileDetail({ id, group, close }: { id: string; group: Group; close: () => void }) {
  const { can } = useAccess();
  const [removing, remove] = useState(false);
  const query = useRead(
    ["platform-files", "file", id],
    // 只查询当前文件，不请求正文或链接。
    (signal) => api.getPrivateFile({ id }, signal),
  );
  const action = useTask();
  const file = query.data;
  return (
    <Drawer title="文件详情" description={group.name} busy={action.busy} onClose={close}>
      <div className="id-stack">
        <Loading query={query} />
        {file && file.categoryId !== group.id && (
          <Notice tone="warning">文件分类已变化，请刷新列表。</Notice>
        )}
        {file && file.categoryId === group.id && (
          <>
            <div className="biz-block">
              <div className="biz-row">
                <b className="pf-focus">{file.name}</b>
                <Status value={file.status} />
              </div>
              <Line label="文件编号">{file.id}</Line>
              <Line label="原文大小">{file.size.toLocaleString()} 字节</Line>
              <Line label="文件类型">{file.mime}</Line>
              <Line label="上传人编号">{file.uploadedBy}</Line>
              <Line label="上传时间">{seconds(file.createdAt)}</Line>
              <Line label="核验时间">{seconds(file.verifiedAt)}</Line>
              {file.deletedAt !== undefined && (
                <Line label="删除时间">{seconds(file.deletedAt)}</Line>
              )}
            </div>
            <div className="biz-section">
              <b>SHA-256</b>
              <code className="pf-code">{file.sha256 || "暂无摘要"}</code>
            </div>
            {!group.enabled && <Notice tone="warning">分类已停用，暂时不能下载文件。</Notice>}
            {file.status === "pending" && (
              <Notice>文件已登记，原文尚未核验，请先刷新状态再决定是否上传。</Notice>
            )}
            <div className="id-row">
              <Refresh query={query} label="刷新元数据" />
              {can("platform_file.download") && file.status === "ready" && group.enabled && (
                <Button
                  busy={action.busy}
                  variant="primary"
                  onClick={
                    // 单次签发、携带会话回读和核验后保存附件。
                    () =>
                      void action.run(
                        // 失败时不保存任何未校验的字节。
                        () => retrieve(file),
                      )
                  }
                >
                  <Download />
                  下载原文
                </Button>
              )}
              {can("platform_file.delete") && file.status !== "deleted" && (
                <Button
                  disabled={action.busy}
                  onClick={
                    // 实际软删除需另外确认。
                    () => remove(true)
                  }
                >
                  <Trash2 />
                  删除文件
                </Button>
              )}
            </div>
            <Feedback error={action.error} />
            {removing && can("platform_file.delete") && (
              <Editor
                title="删除文件"
                submit="确认删除"
                danger
                refresh="platform-files"
                onSave={
                  // 仅标记当前文件，不直接操作存储对象。
                  () => api.deletePrivateFile({ id })
                }
                onClose={
                  // 成功后回到详情查看后端记录的删除时间。
                  () => remove(false)
                }
              >
                <Notice tone="warning">删除后不能再下载，后台仍保留文件对象和记录。</Notice>
                <Line label="文件名">{file.name}</Line>
                <Line label="编号">{file.id}</Line>
              </Editor>
            )}
          </>
        )}
      </div>
    </Drawer>
  );
}

// 上传文件仅保留在当前表单，签名使用原始字节，未收到结果时提示核对同名记录。
function UploadFile({
  group,
  close,
  saved,
}: {
  group: Group;
  close: () => void;
  saved: (file: api.PrivateFileInfo) => void;
}) {
  const [file, choose] = useState<File>();
  const invalid = file && (!file.size || file.size > 2097152 || file.name.length > 255);
  return (
    <Editor
      title="上传文件"
      submit="确认上传"
      onClose={close}
      refresh="platform-files"
      disabled={!file || invalid}
      onSave={
        // 只在明确确认后读取文件和生成摘要。
        async () => {
          if (!file || invalid) throw new InputError("请选择有效文件");
          const input = await prepareFile(file);
          const result = await api.uploadPrivateFile({ categoryId: group.id, ...input });
          saved(result);
        }
      }
    >
      <Line label="私有分类">
        {group.name} · {group.code}
      </Line>
      <Entry
        label="本地文件"
        type="file"
        required
        onChange={
          // 文件未提交前只使用浏览器提供的基础属性。
          (e) => choose(e.target.files?.[0])
        }
      />
      {file && <Line label="大小">{size(file.size)}</Line>}
      {invalid ? (
        <Notice tone="warning">请选择 1 字节至 2 MiB 的文件，名称不得超过 255 个字符。</Notice>
      ) : (
        <Notice>原文最多 2 MiB，上传前计算 SHA-256。若未收到结果，请先核对同名文件状态。</Notice>
      )}
    </Editor>
  );
}

// 文件列表保留已登记和已删除记录，范围描述取自独立授权。
function FileList({ group }: { group: Group }) {
  const { can } = useAccess();
  const [selected, pick] = useState("");
  const [upload, show] = useState(false);
  const [result, saved] = useState<api.PrivateFileInfo>();
  const [state, change] = useState("");
  const filter = useFilter();
  const params = { categoryId: group.id, status: state || undefined, ...filter.params };
  const query = useRead(
    ["platform-files", "list", params],
    // 分类和状态都参与查询隔离，当前目录不混入其他文件。
    (signal) => api.listPrivateFiles(params, signal),
  );
  return (
    <>
      <div className="biz-row">
        <Switcher
          label="文件状态"
          items={[
            ["", "全部"],
            ["ready", "已核验"],
            ["pending", "待核验"],
            ["deleted", "已删除"],
          ]}
          value={state}
          onChange={
            // 过滤变更时重置页码。
            (v) => {
              change(v);
              filter.reset();
            }
          }
        />
        {can("platform_file.upload") && group.enabled && (
          <Button
            onClick={
              // 当前分类内发起上传。
              () => {
                show(true);
                saved(undefined);
              }
            }
          >
            <Upload />
            上传文件
          </Button>
        )}
      </div>
      <SearchBar label="搜索文件名" onSearch={filter.search}>
        <Refresh query={query} />
      </SearchBar>
      <p className="biz-caption">
        {can("platform_file.all")
          ? "可查看所有上传人的通用私有文件"
          : "仅展示本人上传的通用私有文件"}
      </p>
      {result && (
        <Notice tone={result.status === "ready" ? "success" : "warning"}>
          {result.name} · {names[result.status] ?? result.status} · 文件编号 {result.id}
        </Notice>
      )}
      {query.error != null ? (
        <Loading query={query} />
      ) : (
        <Table
          label="私有文件"
          headers={["文件名", "大小", "状态", "上传时间"]}
          loading={query.isLoading}
          empty="此分类下暂无匹配文件"
        >
          {query.data?.items.map(
            // 文件名是查看详情的按钮，点击不签发下载地址。
            (item) => (
              <tr key={item.id} aria-selected={item.id === selected}>
                <td>
                  <div className="id-row">
                    {item.status === "ready" ? (
                      <FileCheck2 size={17} />
                    ) : item.status === "deleted" ? (
                      <FileMinus2 size={17} />
                    ) : (
                      <FileClock size={17} />
                    )}
                    <button
                      type="button"
                      className="pf-link"
                      onClick={
                        // 详情再次按文件主键核对。
                        () => pick(item.id)
                      }
                    >
                      {item.name}
                    </button>
                  </div>
                </td>
                <td>{size(item.size)}</td>
                <td>
                  <Status value={item.status} />
                </td>
                <td>{seconds(item.createdAt)}</td>
              </tr>
            ),
          )}
        </Table>
      )}
      {query.data && <Pagination {...filter.pagination} total={query.data.total} />}
      {selected && (
        <FileDetail
          id={selected}
          group={group}
          close={
            // 关闭后停留在当前列表页。
            () => pick("")
          }
        />
      )}
      {upload && group.enabled && can("platform_file.upload") && (
        <UploadFile
          group={group}
          saved={saved}
          close={
            // 清理浏览器内待上传文件引用。
            () => show(false)
          }
        />
      )}
    </>
  );
}

// 只处理通用私有分类，不跨用固件、故障或律动素材的权限。
export function Files() {
  return (
    <GroupPage kind="files">
      {
        // 文件查询按选中分类绑定。
        (group) => <FileList group={group} />
      }
    </GroupPage>
  );
}
