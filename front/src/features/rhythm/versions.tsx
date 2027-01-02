import { AudioLines, Copy, GitBranch, Plus, RefreshCw, ScanSearch } from "lucide-react";
import { useState } from "react";
import * as drafts from "@/api/business/drafts";
import * as api from "@/api/business/releases";
import { ApiError } from "@/api/session";
import { field, seconds, useAccess, useFilter, useRead } from "../shared/data";
import {
  Badge,
  Button,
  Drawer,
  Editor,
  Entry,
  InputError,
  Line,
  Loading,
  Notice,
  Page,
  Pagination,
  Refresh,
  SearchBar,
  Switcher,
} from "../shared/ui";
import { Catalog } from "./catalog";
import "./rhythm.css";

const labels: Record<string, string> = { draft: "草稿", published: "已发布", disabled: "已停用" };
const actions = {
  publish: "发布版本",
  disable: "停用版本",
  makeDefault: "设为默认",
  rollback: "回退到此版本",
  refresh: "刷新目录缓存",
};

// 发布和草稿变更使用不同权限，并携带打开确认面板时的完整版本。
type Action =
  | { kind: "new" | "selection" }
  | { kind: "copy" | "rename" | keyof typeof actions; version: drafts.RhythmVersionDetail };

// 服务端负责实际命中逻辑，输入为字符串，保留前导零及无匹配时的默认回退。
function Selection({ close }: { close: () => void }) {
  const [lookup, choose] = useState<{ dataVersion?: string }>();
  const query = useRead(
    ["rhythm", "selection", lookup],
    // 已发布目录是只读快照，不借用草稿选择。
    (signal) => api.selectRhythmRelease(lookup ?? {}, signal),
    !!lookup,
  );
  return (
    <Drawer title="选版预览" description="留空或无匹配时回落到默认版本。" onClose={close}>
      <div className="biz-wide id-stack">
        <form
          className="id-row"
          onSubmit={
            // 空字符串按省略查询，重复匹配时重新向服务端核对。
            (e) => {
              e.preventDefault();
              if (lookup) void query.refetch();
              else
                choose({
                  dataVersion: field(new FormData(e.currentTarget), "version") || undefined,
                });
            }
          }
        >
          <Entry
            label="客户端版本"
            name="version"
            maxLength={64}
            placeholder="例如 01.10"
            onChange={
              // 新输入不再展示原命中版本。
              () => choose(undefined)
            }
          />
          <Button type="submit" variant="primary" busy={query.isFetching}>
            匹配版本
          </Button>
        </form>
        {lookup && (
          <>
            {query.error instanceof ApiError &&
            query.error.status === 404 &&
            query.error.traceId ? (
              <Notice tone="warning">
                暂无已发布版本，无法匹配目录。请在完成发布后重新查询。
                <p className="id-code">追踪号 {query.error.traceId}</p>
              </Notice>
            ) : (
              <Loading query={query} />
            )}
            {query.data && (
              <>
                <div className="biz-inset biz-row">
                  <b>命中版本 {query.data.version}</b>
                  <span>
                    {query.data.name} {query.data.isDefault && "· 默认版"}
                  </span>
                </div>
                <Catalog version={query.data} key={query.data.id} readOnly />
              </>
            )}
          </>
        )}
      </div>
    </Drawer>
  );
}

// 首次发布和重新启用都需要具备完整的层级与可编码分段，引用有效性继续由服务端判断。
function missingItems(version: drafts.RhythmVersionDetail) {
  if (!version.categories.length) return "请先创建分类";
  for (const category of version.categories) {
    if (!category.modes.length) return `「${category.name}」还没有模式`;
    for (const mode of category.modes) {
      if (!mode.levels.length) return `「${mode.name}」还没有档位`;
      for (const level of mode.levels) {
        if (!level.payloadHex || !level.segments.length || level.totalMinutes <= 0)
          return `请检查「${level.name}」的分段`;
      }
    }
  }
}

// 汇总即将生效的版本和影响，回退时仅在明确选择后同时停用问题版。
function VersionDialog({
  action,
  close,
  selected,
}: {
  action: Action;
  close: () => void;
  selected: (id: string) => void;
}) {
  const common = { onClose: close, refresh: "rhythm" };
  if (action.kind === "selection") return <Selection close={close} />;
  if (action.kind === "new" || action.kind === "copy" || action.kind === "rename") {
    const source = "version" in action ? action.version : undefined;
    const edit = action.kind === "rename";
    return (
      <Editor
        {...common}
        title={edit ? "编辑版本" : source ? "复制为草稿" : "新建草稿"}
        onSave={
          // 复制源与修改目标互斥，创建成功后直接读取返回的新目录。
          async (data) => {
            const values = { version: field(data, "version"), name: field(data, "name") };
            const saved =
              edit && source
                ? await drafts.updateRhythmDraft({ ...values, id: source.id })
                : await drafts.createRhythmDraft({ ...values, sourceId: source?.id });
            selected(saved.versionId);
          }
        }
      >
        {source && !edit && (
          <Notice>
            从 {source.version} · {source.name} 复制目录。已冻结的分类会沿用原修订。
          </Notice>
        )}
        <Entry
          label="版本号"
          name="version"
          required
          maxLength={64}
          defaultValue={edit ? source?.version : ""}
          pattern="[0-9]+([.][0-9]+){1,3}"
          placeholder="例如 1.02"
          hint="用小数点分隔 2 至 4 个数字段，保留前导零。"
        />
        <Entry label="目录名称" name="name" required maxLength={128} defaultValue={source?.name} />
      </Editor>
    );
  }
  if (!("version" in action)) return null;
  const { version, kind } = action;
  const id = version.id;
  const warning = kind === "publish" ? missingItems(version) : undefined;
  const description = {
    publish: "首次发布将冻结分类和下级内容。若尚无已发布版本，本版本自动成为默认版。",
    disable: "停用后客户端将无法再匹配本版本，已下载的离线内容仍保留。",
    makeDefault: "没有指定匹配版本的客户端将使用本版本，其他发布版继续可用。",
    rollback: "恢复并设为默认版本。如需同时停用问题版本，请填写对应的版本主键。",
    refresh: "将从数据库重新生成此版本的缓存目录，不改变默认版本。",
  };
  return (
    <Editor
      {...common}
      title={actions[kind]}
      submit={`确认${actions[kind]}`}
      danger={kind === "disable" || kind === "rollback"}
      disabled={!!warning}
      onSave={
        // 各状态动作走各自的路由，不在客户端拆成多次独立写入。
        async (data) => {
          switch (kind) {
            case "publish":
              return api.publishRhythmRelease({ id });
            case "disable":
              return api.disableRhythmRelease({ id });
            case "makeDefault":
              return api.setRhythmDefault({ id });
            case "refresh":
              return api.refreshRhythmRelease({ id });
            case "rollback": {
              const disableId = field(data, "disableId") || undefined;
              if (disableId === id) throw new InputError("不能同时停用回退目标");
              return api.rollbackRhythmRelease({ id, disableId });
            }
          }
        }
      }
    >
      <div className="biz-block">
        <Line label="版本">
          {version.version} · {version.name}
        </Line>
        <Line label="版本主键">{version.id}</Line>
        <Line label="当前状态">
          {labels[version.status]}
          {version.isDefault && " · 默认"}
        </Line>
      </div>
      <Notice tone={warning ? "warning" : "info"}>{warning ?? description[kind]}</Notice>
      {kind === "rollback" && (
        <Entry
          label="同时停用的版本主键"
          name="disableId"
          pattern="-?[0-9]+"
          placeholder="留空仅回退默认版"
        />
      )}
    </Editor>
  );
}

// 按当前状态收拢允许的动作，避免在默认版上显示停用。
function VersionActions({
  version,
  open,
}: {
  version: drafts.RhythmVersionDetail;
  open: (action: Action) => void;
}) {
  const { can } = useAccess();
  const published = version.status === "published",
    draft = version.status === "draft";
  return (
    <div className="biz-row">
      <div className="id-row">
        {can("rhythm.write") && (
          <>
            <Button
              onClick={
                // 从所选版本创建独立草稿。
                () => open({ kind: "copy", version })
              }
            >
              <Copy />
              复制为草稿
            </Button>
            {draft && (
              <Button
                onClick={
                  // 修改未发布的版本元数据。
                  () => open({ kind: "rename", version })
                }
              >
                编辑版本
              </Button>
            )}
          </>
        )}
        {published && can("rhythm.refresh") && (
          <Button
            onClick={
              // 刷新缓存需要显式确认，普通页面刷新只读数据。
              () => open({ kind: "refresh", version })
            }
          >
            <RefreshCw />
            刷新目录缓存
          </Button>
        )}
      </div>
      {can("rhythm.publish") && (
        <div className="id-row">
          {!draft && !version.isDefault && (
            <Button
              onClick={
                // 历史版本可作为回退目标。
                () => open({ kind: "rollback", version })
              }
            >
              回退到此版本
            </Button>
          )}
          {published && !version.isDefault && (
            <>
              <Button
                onClick={
                  // 默认版必须先明确切换，不允许直接停用。
                  () => open({ kind: "disable", version })
                }
              >
                停用版本
              </Button>
              <Button
                variant="primary"
                onClick={
                  // 独立确认默认版变更。
                  () => open({ kind: "makeDefault", version })
                }
              >
                设为默认
              </Button>
            </>
          )}
          {!published && (
            <Button
              variant="primary"
              onClick={
                // 先展示发布条件和冻结影响。
                () => open({ kind: "publish", version })
              }
            >
              {draft ? "发布版本" : "重新启用"}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}

// 左侧版本轨道联动右侧分类、模式、档位，查询条件与目录详情分别保存。
export function Versions() {
  const filter = useFilter();
  const { can } = useAccess();
  const [status, change] = useState("");
  const [selected, choose] = useState("");
  const [action, open] = useState<Action>();
  const params = { ...filter.params, status: status || undefined };
  const list = useRead(
    ["rhythm", "versions", params],
    // 版本列表分页读取，避免将全部目录装入首屏。
    (signal) => drafts.listRhythmVersions(params, signal),
  );
  const id = selected || list.data?.items[0]?.id || "";
  const detail = useRead(
    ["rhythm", "detail", id],
    // 详情按稳定编号隔离，切换时取消旧请求。
    (signal) => drafts.getRhythmVersion({ id }, signal),
    !!id && !!list.data,
  );
  const version = detail.data;
  return (
    <Page
      title="律动编排"
      actions={
        <>
          <Button
            onClick={
              // 客户端命中结果在只读抽屉中展开。
              () => open({ kind: "selection" })
            }
          >
            <ScanSearch />
            选版预览
          </Button>
          {can("rhythm.write") && (
            <Button
              variant="primary"
              onClick={
                // 从空草稿开始。
                () => open({ kind: "new" })
              }
            >
              <Plus />
              新建草稿
            </Button>
          )}
        </>
      }
    >
      <div className="biz-tools">
        <SearchBar
          label="版本号或目录名称"
          onSearch={
            // 查询改变后选中新的首条结果。
            (v) => {
              choose("");
              filter.search(v);
            }
          }
        />
        <Switcher
          label="发布状态"
          items={[
            ["", "全部"],
            ["draft", "草稿"],
            ["published", "已发布"],
            ["disabled", "已停用"],
          ]}
          value={status}
          onChange={
            // 回到当前状态的第一页。
            (value) => {
              choose("");
              change(value);
              filter.setPage(1);
            }
          }
        />
        <Refresh query={list} label="刷新版本列表" />
      </div>
      <Loading
        query={list}
        empty={!selected && list.data?.total === 0 && "没有符合条件的律动版本"}
      />
      {list.data && id && (
        <div className="biz-split">
          <div className="biz-rail">
            {list.data.items.map(
              // 版本号、状态和默认标识并列，配合名称区分多份草稿。
              (item) => (
                <button
                  className="biz-option"
                  key={item.id}
                  type="button"
                  aria-pressed={item.id === id}
                  onClick={
                    // 只替换目录，保留搜索和分页。
                    () => choose(item.id)
                  }
                >
                  <GitBranch size={16} />
                  <span>
                    <strong>
                      {item.version} · {item.name}
                    </strong>
                    <small>
                      {labels[item.status] ?? item.status}
                      {item.isDefault && " · 默认版"}
                    </small>
                  </span>
                </button>
              ),
            )}
          </div>
          <div className="id-stack">
            <Loading query={detail} />
            {version && (
              <>
                <div className="biz-row">
                  <div className="id-row">
                    <AudioLines size={22} />
                    <h2 className="rh-title">
                      {version.version} · {version.name}
                    </h2>
                    <Badge tone={version.isDefault ? "success" : "info"}>
                      {labels[version.status]}
                      {version.isDefault && " · 默认"}
                    </Badge>
                  </div>
                  <div className="id-row">
                    <div className="biz-caption">
                      版本主键 {version.id}
                      {version.publishedAt !== undefined &&
                        ` · 首次发布 ${seconds(version.publishedAt)}`}
                    </div>
                    <Refresh query={detail} label="重新读取此版本" />
                  </div>
                </div>
                <VersionActions version={version} open={open} />
                <Catalog key={version.id} version={version} />
              </>
            )}
          </div>
        </div>
      )}
      {list.data && (
        <Pagination
          {...filter.pagination}
          total={list.data.total}
          onChange={
            // 分页时不沿用上页的详情目标。
            (n) => {
              choose("");
              filter.setPage(n);
            }
          }
          onPageSizeChange={
            // 重新取得首条目录。
            (n) => {
              choose("");
              filter.pagination.onPageSizeChange(n);
            }
          }
        />
      )}
      {action && (
        <VersionDialog
          action={action}
          selected={choose}
          close={
            // 保留版本列表的浏览位置。
            () => open(undefined)
          }
        />
      )}
    </Page>
  );
}
