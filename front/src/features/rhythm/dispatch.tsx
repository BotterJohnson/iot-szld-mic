import { Send } from "lucide-react";
import { useState } from "react";
import {
  getRhythmCatalog,
  type RhythmCatalogLevel,
  type RhythmCommand,
  type RhythmSendRequest,
  sendRhythmLevel,
} from "@/api/business/execute";
import { listDeviceCommands } from "@/api/business/ops";
import { ApiError } from "@/api/session";
import { CommandEvidence } from "../device/operations";
import { rejectedBeforeDispatch, useAccess, useRead } from "../shared/data";
import {
  Badge,
  Button,
  Drawer,
  Editor,
  Line,
  Loading,
  Notice,
  Refresh,
  SearchBar,
} from "../shared/ui";
import { MediaLink } from "./media";

// 确认时冻结已选版本和档位，展示参数单独保存，禁止混入指令请求。
interface Selection {
  input: RhythmSendRequest;
  protocol: string;
  version: string;
  level: RhythmCatalogLevel;
}
const labels: Record<string, string> = {
  queued: "已登记，等待派发证据",
  sent: "已发送，等待应答",
  ack: "收到设备应答，执行进度未知",
  failed: "派发失败",
  timeout: "设备应答超时",
};

// 设备目录按服务端已匹配的协议展示，回查只读取原请求号，无重发或降级行为。
export function RhythmDrawer({
  id,
  enabled,
  close,
}: {
  id: string;
  enabled: boolean;
  close: () => void;
}) {
  const { can } = useAccess();
  const [version, pick] = useState("");
  const [selection, choose] = useState<Selection>();
  const [request, setRequest] = useState("");
  const [reply, setReply] = useState<RhythmCommand>();
  const [lookup, check] = useState("");
  const catalog = useRead(
    ["rhythm", "device", id, version],
    // 仅在设备可用时查询，实际型号、协议与能力由网关判定。
    (signal) => getRhythmCatalog({ id, dataVersion: version || undefined }, signal),
    enabled,
  );
  const commands = useRead(
    ["devices", "rhythm-command", id, lookup],
    // 回查没有写权限依赖，只有查询应答获准时才请求。
    (signal) => listDeviceCommands({ id, requestId: lookup }, signal),
    !!lookup && can("device_command.read"),
  );
  const current = commands.data?.items.find(
    // 仅用同一请求的通信证据更新状态。
    (item) => item.requestId === request && item.command === "rhythm",
  );
  const state = current?.status ?? reply?.status;
  const blocked =
    !!request &&
    (!state || state === "queued" || state === "sent" || current?.reason === "outcome_unknown");
  const data = catalog.data;
  // 确认面板只允许派发一次，网络结果未知时仍保留原请求号供回查。
  async function send() {
    if (!selection) return;
    const { input, protocol } = selection;
    setRequest(input.requestId);
    setReply(undefined);
    check("");
    try {
      const result = await sendRhythmLevel(input);
      if (result.requestId !== input.requestId || result.protocol !== protocol)
        throw new ApiError("invalid", "返回信息与原指令不一致");
      setReply(result);
    } catch (error) {
      if (rejectedBeforeDispatch(error)) setRequest("");
      throw error;
    }
  }
  return (
    <Drawer title="设备律动" description={`设备 #${id}`} onClose={close}>
      <div className="id-stack">
        {request && (
          <div className="biz-section">
            <Notice tone={blocked ? "warning" : "info"}>
              {state ? (labels[state] ?? state) : "结果未知，请先核实流水"}
              <p className="id-code">{request}</p>
            </Notice>
            {can("device_command.read") && (
              <>
                <Button
                  busy={commands.isFetching}
                  onClick={
                    // 再次点击仅刷新已有请求号。
                    () => {
                      if (request === lookup) void commands.refetch();
                      else check(request);
                    }
                  }
                >
                  回查应答
                </Button>
                {lookup && (
                  <Loading
                    query={commands}
                    empty={commands.data?.total === 0 && "暂未找到对应流水，请稍后再查"}
                  />
                )}
                {current && <CommandEvidence item={current} />}
              </>
            )}
          </div>
        )}
        {!enabled ? (
          <Notice tone="warning">仅启用中的设备可读取律动目录。</Notice>
        ) : (
          <>
            <SearchBar label="客户端版本，留空用默认版" onSearch={pick}>
              <Refresh query={catalog} label="重新读取目录" />
            </SearchBar>
            <Loading
              query={catalog}
              empty={data?.categories.length === 0 && "该版本没有适配此设备的模式"}
            />
            {data && (
              <>
                <div className="biz-row">
                  <b>目录 {data.version}</b>
                  <Badge tone="info">
                    {data.protocol === "09CA" ? "动态频率" : "静态频率"} · {data.protocol}
                  </Badge>
                </div>
                {data.categories.map(
                  // 分类及档位已在设备服务核对，不二次猜测适配范围。
                  (category) => (
                    <section key={category.id} className="biz-section">
                      <div className="id-row">
                        <h3>{category.name}</h3>
                        <MediaLink label="分类图标" id={category.icon} />
                      </div>
                      {category.modes.map(
                        // 模式仅负责组织档位，不将模式主键当作指令目标。
                        (mode) => (
                          <div className="biz-block biz-section" key={mode.id}>
                            <div className="id-row">
                              <h4>{mode.name}</h4>
                              <MediaLink label="图标" id={mode.icon} />
                              <MediaLink label="背景" id={mode.background} />
                            </div>
                            {mode.levels.map(
                              // 静态使用原值，动态按服务端给出的处方号识别展示。
                              (level) => (
                                <div className="biz-inset biz-section" key={level.id}>
                                  <div className="biz-row">
                                    <strong>{level.name}</strong>
                                    <span>{level.totalMinutes} 分钟</span>
                                  </div>
                                  {data.protocol === "09CA" ? (
                                    <>
                                      <p>处方号 {level.prescriptionNo} · 应答 09CB</p>
                                      <code>{level.payloadHex}</code>
                                    </>
                                  ) : (
                                    <p>静态原值 {level.staticRate}</p>
                                  )}
                                  {can("rhythm_device.send") && (
                                    <Button
                                      disabled={blocked}
                                      onClick={
                                        // 唯一请求号在确认前分配，确认时不会改换版本或补入任何原始设备参数。
                                        () =>
                                          choose({
                                            input: {
                                              id,
                                              versionId: data.versionId,
                                              levelId: level.id,
                                              dataVersion: version || undefined,
                                              requestId: crypto.randomUUID(),
                                            },
                                            protocol: data.protocol,
                                            version: data.version,
                                            level,
                                          })
                                      }
                                    >
                                      <Send />
                                      下发档位
                                    </Button>
                                  )}
                                </div>
                              ),
                            )}
                          </div>
                        ),
                      )}
                    </section>
                  ),
                )}
              </>
            )}
          </>
        )}
      </div>
      {selection && can("rhythm_device.send") && (
        <Editor
          title="确认设备律动"
          submit="确认下发"
          disabled={request === selection.input.requestId}
          onSave={send}
          onClose={
            // 关闭后保留原请求号与应答证据。
            () => choose(undefined)
          }
        >
          <Notice tone="warning">确认后会向实际设备发送一次指令。应答仅代表设备已响应。</Notice>
          <div>
            <Line label="设备">{id}</Line>
            <Line label="版本">{selection.version}</Line>
            <Line label="档位">{selection.level.name}</Line>
            <Line label="协议">{selection.protocol}</Line>
            <Line label="时长">{selection.level.totalMinutes} 分钟</Line>
            <Line label="请求号">{selection.input.requestId}</Line>
          </div>
        </Editor>
      )}
    </Drawer>
  );
}
