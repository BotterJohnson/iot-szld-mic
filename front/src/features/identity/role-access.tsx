import { useQuery } from "@tanstack/react-query";
import { useState, useSyncExternalStore } from "react";
import { accessKey, session } from "../../api/session";
import { usePaneActive } from "../../components/common/workspace-layer";
import { useTabGuard } from "../../layouts/tab-guard";
import type { Client } from "./menus-api";
import { type LinkTarget, loadAccess, replaceLinks } from "./role-access-api";
import { AccessChoices } from "./role-access-choices";
import { Button, Drawer, Feedback, Notice, SearchInput } from "./ui";

// 角色的页面入口和动作授权分别打开，避免合并两种全量写入。
interface RoleAccessProps {
  client: Client;
  roleId: string;
  kind: "menus" | "permissions";
  onClose: () => void;
}

// 页面关联动作只对页面节点生效。
interface MenuPermissionsProps {
  client: Client;
  menuId: string;
  onClose: () => void;
}

// 将角色授权入口映射到对应的读写资源。
export function RoleAccess({ client, roleId, kind, onClose }: RoleAccessProps) {
  return <AccessDrawer target={{ client, id: roleId, kind }} onClose={onClose} />;
}

// 管理页面可见性所需的全部动作。
export function MenuPermissions({ client, menuId, onClose }: MenuPermissionsProps) {
  return <AccessDrawer target={{ client, id: menuId, kind: "requirements" }} onClose={onClose} />;
}

const titles = { menus: "角色菜单授权", permissions: "角色动作授权", requirements: "页面所需动作" };
const hints = {
  menus: "同一角色需同时拥有页面及其要求的全部有效动作。移除菜单不会撤销接口权限。",
  permissions: "仅授予接口操作权限。页面入口需在角色菜单中单独配置。",
  requirements: "同一角色需同时拥有此页面及所选的全部有效动作。清空后页面将隐藏。",
};

// 三种关联都复用同一个抽屉，主体、入口或会话变化时重建草稿。
interface DrawerProps {
  target: LinkTarget;
  onClose: () => void;
}

// 操作小程序还须有额外管理权限。查询页面要求只需要菜单读取权限。
function AccessDrawer({ target, onClose }: DrawerProps) {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (state.status !== "authenticated") return null;
  const { profile } = state;
  const { client, kind, id } = target;
  const resource = kind === "permissions" ? "permission" : "menu";
  if (
    !profile.permissions.includes(`${resource}.read`) ||
    (client === "mini" && !profile.permissions.includes("mini.manage"))
  ) {
    return (
      <Drawer title={titles[kind]} onClose={onClose}>
        <Notice tone="warning">没有查看该授权的权限。</Notice>
      </Drawer>
    );
  }
  return (
    <AccessEditor
      key={JSON.stringify([accessKey(profile), client, kind, id])}
      target={target}
      onClose={onClose}
      userId={profile.userId}
      canList={kind === "menus" || profile.permissions.includes("permission.read")}
      canWrite={profile.permissions.includes(`${resource}.grant`)}
    />
  );
}

// 字典读取与写入权限独立判断。
interface EditorProps extends DrawerProps {
  userId: string;
  canList: boolean;
  canWrite: boolean;
}

// 草稿从同一份完整快照开始。编辑期间避免窗口切换触发的后台刷新覆盖选择。
function AccessEditor({ target, onClose, userId, canList, canWrite }: EditorProps) {
  const active = usePaneActive();
  const { client, id, kind } = target;
  const { data, error, isFetching, refetch } = useQuery({
    queryKey: ["identity-access", userId, client, id, kind, canList],
    // 仅重新打开抽屉时获取新快照，切换标签不覆盖当前授权。
    enabled: active,
    staleTime: Infinity,
    refetchOnMount: "always",
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    // 关闭面板时取消未结束的两项读取。
    queryFn: ({ signal }) => loadAccess(target, canList, signal),
  });
  const [keyword, setKeyword] = useState("");
  const [draft, setDraft] = useState<Set<string>>();
  const [review, setReview] = useState(false);
  const [saving, setSaving] = useState(false);
  const [failure, setFailure] = useState<unknown>();
  const [saved, setSaved] = useState(false);
  const ready = data && !isFetching && !error ? data : undefined;
  const selected = draft ?? ready?.before;
  const editable = canList && canWrite && !!ready?.items;
  let added = 0;
  let removed = 0;
  if (ready && selected) {
    for (const value of selected) if (!ready.before.has(value)) added++;
    for (const value of ready.before) if (!selected.has(value)) removed++;
  }

  // 每次从全量集合复制，保留筛选外和已停用的未改动项。
  function toggle(value: string) {
    if (!editable || !selected || review) return;
    const next = new Set(selected);
    if (!next.delete(value)) next.add(value);
    setDraft(next);
  }

  // 写入未确认时必须先回查，禁止直接重试。
  function reload() {
    setDraft(undefined);
    setKeyword("");
    setReview(false);
    setFailure(undefined);
    void refetch();
  }

  // 仅从复核页提交一次，变更成功后复核可能受影响的当前账号。
  async function save() {
    if (!editable || !draft || !review || saving || failure || saved || !(added + removed)) return;
    setSaving(true);
    try {
      await replaceLinks(target, draft);
      setSaved(true);
      void session.refresh();
    } catch (reason) {
      setFailure(reason);
    } finally {
      setSaving(false);
    }
  }

  const changes = added + removed;
  useTabGuard(changes > 0 && !saved, false);
  const clear = selected?.size === 0;
  const subject = kind === "requirements" ? "页面" : "角色";
  const footer = (
    <>
      {selected && (
        <span className="id-muted mr-auto" aria-live="polite">
          已选 {selected.size} 项
        </span>
      )}
      {error || failure ? (
        <Button onClick={reload} disabled={isFetching}>
          重新读取
        </Button>
      ) : saved || !editable ? (
        <Button onClick={onClose}>完成</Button>
      ) : review ? (
        <>
          <Button
            onClick={
              // 复核后可返回原搜索结果继续调整。
              () => setReview(false)
            }
            disabled={saving}
          >
            返回修改
          </Button>
          <Button variant={clear ? "danger" : "primary"} busy={saving} onClick={save}>
            {clear ? "确认清空" : "确认保存"}
          </Button>
        </>
      ) : (
        <>
          <Button onClick={onClose}>取消</Button>
          <Button
            variant="primary"
            disabled={!changes}
            onClick={
              // 提交前集中展示所有新增与移除。
              () => setReview(true)
            }
          >
            核对变更{changes ? ` (${changes})` : ""}
          </Button>
        </>
      )}
    </>
  );

  return (
    <Drawer
      title={titles[kind]}
      description={`${client === "web" ? "Web" : "小程序"} · ${subject} ID ${id}`}
      onClose={onClose}
      busy={saving}
      footer={footer}
    >
      <div
        className="id-stack"
        ref={
          // 查看长清单后进入复核或收到提交异常时，让顶部结果回到视野内。
          (node) => {
            if (node && (review || failure) && node.parentElement) node.parentElement.scrollTop = 0;
          }
        }
      >
        {isFetching ? <p role="status">正在读取授权…</p> : <Feedback error={error} />}
        <Feedback error={failure} write />
        {ready &&
          selected &&
          (saved ? (
            <Notice tone="success">
              已保存，新增 {added} 项，移除 {removed} 项。
            </Notice>
          ) : !ready.items ? (
            <>
              <Notice tone="neutral">没有查看动作字典的权限，仅显示已绑定的动作编号。</Notice>
              <p className="id-code">{[...selected].join("、") || "尚未绑定动作"}</p>
            </>
          ) : (
            <>
              {review ? (
                <Notice tone={removed ? "warning" : "info"}>
                  {clear ? "将清空全部关联。" : ""}新增 {added} 项，移除 {removed} 项，保留{" "}
                  {selected.size - added} 项。
                  {clear && kind === "requirements" ? "页面将隐藏。" : ""}
                </Notice>
              ) : (
                <>
                  <p className="id-muted">{hints[kind]}</p>
                  {!canWrite && <Notice tone="neutral">仅可查看，无权修改授权。</Notice>}
                  <SearchInput
                    placeholder="搜索名称、编码或编号"
                    value={keyword}
                    onChange={
                      // 只过滤列表，不重置当前勾选。
                      (event) => setKeyword(event.currentTarget.value)
                    }
                  />
                </>
              )}
              <AccessChoices
                items={ready.items}
                before={ready.before}
                selected={selected}
                keyword={keyword}
                review={review}
                onToggle={editable && !review ? toggle : undefined}
              />
            </>
          ))}
      </div>
    </Drawer>
  );
}
