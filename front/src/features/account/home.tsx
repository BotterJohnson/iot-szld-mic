import { Clock3, RefreshCw, ShieldCheck, UsersRound } from "lucide-react";
import { useState, useSyncExternalStore } from "react";
import { session } from "@/api/session";
import { Badge, Button, PageHeading } from "../identity/ui";
import { UserWave } from "../identity/users-wave";
import { AvatarEditor } from "./avatar";
import { formatTime, permissionNames } from "./labels";
import "./account-work.css";

// 直接消费认证响应中的身份及会话截止时间，刷新时重新查询后端授权。
export function Home() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  const [busy, setBusy] = useState(false);
  if (state.status !== "authenticated") return null;
  const { profile, expiresAt } = state;
  const name = profile.displayName || profile.username;
  // 刷新期间保留原布局，响应由会话层检查账号和权限是否变化。
  async function refresh() {
    setBusy(true);
    try {
      await session.refresh();
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="account-work id-page">
      <div className="id-panel">
        <PageHeading
          title="个人主页"
          actions={
            <Button aria-label="刷新" title="刷新" disabled={busy} onClick={refresh}>
              <RefreshCw className={busy ? "animate-spin" : ""} />
            </Button>
          }
        />
        <div className="account-columns">
          <section className="account-profile" aria-label="个人资料">
            <div className="users-wave-banner">
              <UserWave />
            </div>
            <div className="account-summary">
              <AvatarEditor
                target={{ kind: "self" }}
                name={name}
                editable={profile.permissions.includes("account.view")}
              />
              <div className="account-name">
                <h2>{name}</h2>
                <Badge tone="success">已登录</Badge>
              </div>
              <p>{profile.username}</p>
              <h3>账号与会话</h3>
              <dl>
                <div>
                  <dt>
                    <UsersRound size={16} />
                    所属角色
                  </dt>
                  <dd>{profile.roles.length ? profile.roles.join("、") : "未分配角色"}</dd>
                </div>
                <div>
                  <dt>
                    <Clock3 size={16} />
                    会话到期时间
                  </dt>
                  <dd>{formatTime(expiresAt)}</dd>
                </div>
              </dl>
            </div>
          </section>
          <section className="account-permissions">
            <div className="account-permissions-head">
              <ShieldCheck size={19} />
              <h2>我的权限</h2>
              <span>{profile.permissions.length} 项</span>
            </div>
            <ul aria-label="我的权限">
              {profile.permissions.map(
                // 已接入的权限展示中文含义，其余保留服务端原始权限码。
                (code) => (
                  <li key={code}>
                    {permissionNames.has(code) && <span>{permissionNames.get(code)}</span>}
                    <code className="id-code">{code}</code>
                  </li>
                ),
              )}
            </ul>
          </section>
        </div>
      </div>
    </div>
  );
}
