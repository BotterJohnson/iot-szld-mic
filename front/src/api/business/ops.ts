// 对照 iot-mic/api/desc/device/ops.api 的管理端契约，保留每个动作独立的输入与结果。
import { integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// OpsHeartbeat 心跳采样的实际接收时刻和相邻真实心跳间隔。
export interface OpsHeartbeat {
  receivedAtMs: number;
  gapMs?: number;
  hardwareCode?: string;
  firmwareVersion?: string;
}

// 按网关契约核对OpsHeartbeat响应。
export const isOpsHeartbeat = shape<OpsHeartbeat>({
  receivedAtMs: integer,
  gapMs: optional(integer),
  hardwareCode: optional(stringValue),
  firmwareVersion: optional(stringValue),
});

// OpsPeriod 在线、离线或未知区间与查询窗口的交集。
export interface OpsPeriod {
  state: string;
  fromMs: number;
  toMs: number;
}

// 按网关契约核对OpsPeriod响应。
export const isOpsPeriod = shape<OpsPeriod>({
  state: stringValue,
  fromMs: integer,
  toMs: integer,
});

// OpsTimeline 展示查询窗口中的心跳及连续区间。
export interface OpsTimeline {
  samples: OpsHeartbeat[];
  periods: OpsPeriod[];
}

// 按网关契约核对OpsTimeline响应。
export const isOpsTimeline = shape<OpsTimeline>({
  samples: list(isOpsHeartbeat),
  periods: list(isOpsPeriod),
});

// OpsSession 展示使用时段和结束证据。
export interface OpsSession {
  id: string;
  startedAtMs: number;
  endedAtMs?: number;
  status: string;
  modeValue?: number;
  endReason?: string;
}

// 按网关契约核对OpsSession响应。
export const isOpsSession = shape<OpsSession>({
  id: stringValue,
  startedAtMs: integer,
  endedAtMs: optional(integer),
  status: stringValue,
  modeValue: optional(integer),
  endReason: optional(stringValue),
});

// OpsUsage 单列待核实数量，仅汇总有结束证据的时长。
export interface OpsUsage {
  total: number;
  completedMs: number;
  unresolved: number;
  items: OpsSession[];
}

// 按网关契约核对OpsUsage响应。
export const isOpsUsage = shape<OpsUsage>({
  total: integer,
  completedMs: integer,
  unresolved: integer,
  items: list(isOpsSession),
});

// OpsCommand 标明指令实际发送与应答证据，缺少应答时无 ackAtMs。
export interface OpsCommand {
  id: string;
  requestId: string;
  command: string;
  status: string;
  createdAtMs: number;
  sentAtMs?: number;
  ackAtMs?: number;
  reason?: string;
}

// 按网关契约核对OpsCommand响应。
export const isOpsCommand = shape<OpsCommand>({
  id: stringValue,
  requestId: stringValue,
  command: stringValue,
  status: stringValue,
  createdAtMs: integer,
  sentAtMs: optional(integer),
  ackAtMs: optional(integer),
  reason: optional(stringValue),
});

// OpsCommandList 返回指令总数和当前页。
export interface OpsCommandList {
  total: number;
  items: OpsCommand[];
}

// 按网关契约核对OpsCommandList响应。
export const isOpsCommandList = shape<OpsCommandList>({
  total: integer,
  items: list(isOpsCommand),
});

// OpsFault 展示人工故障、状态和结案证据。
export interface OpsFault {
  id: string;
  description: string;
  status: string;
  createdAtMs: number;
  closedAtMs?: number;
  resolution?: string;
}

// 按网关契约核对OpsFault响应。
export const isOpsFault = shape<OpsFault>({
  id: stringValue,
  description: stringValue,
  status: stringValue,
  createdAtMs: integer,
  closedAtMs: optional(integer),
  resolution: optional(stringValue),
});

// OpsFaultList 返回人工故障总数和当前页。
export interface OpsFaultList {
  total: number;
  items: OpsFault[];
}

// 按网关契约核对OpsFaultList响应。
export const isOpsFaultList = shape<OpsFaultList>({
  total: integer,
  items: list(isOpsFault),
});

// OpsRepair 展示故障维修过程记录。
export interface OpsRepair {
  id: string;
  detail: string;
  createdAtMs: number;
}

// 按网关契约核对OpsRepair响应。
export const isOpsRepair = shape<OpsRepair>({
  id: stringValue,
  detail: stringValue,
  createdAtMs: integer,
});

// OpsFaultDetail 展示单张故障单的私有附件编号和维修历史。
export interface OpsFaultDetail {
  fault: OpsFault;
  fileIds: string[];
  repairs: OpsRepair[];
}

// 按网关契约核对OpsFaultDetail响应。
export const isOpsFaultDetail = shape<OpsFaultDetail>({
  fault: isOpsFault,
  fileIds: list(stringValue),
  repairs: list(isOpsRepair),
});

// OpsResult 返回本次创建或处理的故障单主键。
export interface OpsResult {
  id: string;
}

// 按网关契约核对OpsResult响应。
export const isOpsResult = shape<OpsResult>({
  id: stringValue,
});

// OpsWindowRequest 按 Unix 毫秒查询闭开时间窗内的采样和区间，最长 31 天。
export interface OpsWindowRequest {
  id: string;
  fromMs: number;
  toMs: number;
}

// OpsListRequest 按设备主键分页查询运维记录。
export interface OpsListRequest {
  id: string;
  page?: number;
  pageSize?: number;
}

// OpsRunRequest 提供启动或停止指令的幂等请求号。
export interface OpsRunRequest {
  id: string;
  requestId: string;
}

// OpsModeRequest 提供模式切换请求号和协议模式值。
export interface OpsModeRequest {
  id: string;
  requestId: string;
  modeValue: number;
}

// OpsCommandsRequest 按请求号精确回查，省略则查询全部指令。
export interface OpsCommandsRequest {
  id: string;
  page?: number;
  pageSize?: number;
  requestId?: string;
}

// OpsFaultRequest 按设备及故障主键查询维修详情。
export interface OpsFaultRequest {
  id: string;
  faultId: string;
}

// OpsReportRequest 新增人工故障并关联私有附件编号。
export interface OpsReportRequest {
  id: string;
  description: string;
  fileIds?: string[];
}

// OpsRepairRequest 按设备和故障追加维修记录。
export interface OpsRepairRequest {
  id: string;
  faultId: string;
  detail: string;
}

// OpsCloseRequest 按设备和故障登记最终结果。
export interface OpsCloseRequest {
  id: string;
  faultId: string;
  resolution: string;
}

// 查询采样心跳和在线区间。需要 device_telemetry.read 和对应设备范围。
export async function getDeviceTimeline(
  input: OpsWindowRequest,
  signal?: AbortSignal,
): Promise<OpsTimeline> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/timeline`,
    { method: "GET", query: { fromMs: input.fromMs, toMs: input.toMs }, signal },
    isOpsTimeline,
  );
}

// 汇总并分页查询使用时段。需要 device_telemetry.read 和对应设备范围。
export async function getDeviceUsage(
  input: OpsListRequest,
  signal?: AbortSignal,
): Promise<OpsUsage> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/usage`,
    { method: "GET", query: { page: input.page, pageSize: input.pageSize }, signal },
    isOpsUsage,
  );
}

// 提交启动指令。需要 device_command.send 和对应设备范围。
export async function startDeviceRun(input: OpsRunRequest): Promise<OpsCommand> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/commands/start`,
    { method: "POST", body: { requestId: input.requestId } },
    isOpsCommand,
  );
}

// 提交停止指令。需要 device_command.send 和对应设备范围。
export async function stopDeviceRun(input: OpsRunRequest): Promise<OpsCommand> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/commands/stop`,
    { method: "POST", body: { requestId: input.requestId } },
    isOpsCommand,
  );
}

// 提交模式切换指令。需要 device_command.send 和对应设备范围。
export async function applyDeviceMode(input: OpsModeRequest): Promise<OpsCommand> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/commands/mode`,
    { method: "POST", body: { requestId: input.requestId, modeValue: input.modeValue } },
    isOpsCommand,
  );
}

// 按请求号回查或分页查询通信记录。需要 device_command.read 和对应设备范围。
export async function listDeviceCommands(
  input: OpsCommandsRequest,
  signal?: AbortSignal,
): Promise<OpsCommandList> {
  // 不把其他请求的结果当成本次指令的回查证据。
  function matches(value: unknown): value is OpsCommandList {
    return (
      isOpsCommandList(value) &&
      (!input.requestId ||
        value.items.every(
          // 列表不带设备主键，可独立核验的字段是原请求号。
          (item) => item.requestId === input.requestId,
        ))
    );
  }
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/commands`,
    {
      method: "GET",
      query: { page: input.page, pageSize: input.pageSize, requestId: input.requestId },
      signal,
    },
    matches,
  );
}

// 分页查询人工故障反馈。需要 device_fault.read 和对应设备范围。
export async function listDeviceFaults(
  input: OpsListRequest,
  signal?: AbortSignal,
): Promise<OpsFaultList> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/faults`,
    { method: "GET", query: { page: input.page, pageSize: input.pageSize }, signal },
    isOpsFaultList,
  );
}

// 读取故障详情、附件编号和维修时间线。需要 device_fault.read 和对应设备范围。
export async function getDeviceFault(
  input: OpsFaultRequest,
  signal?: AbortSignal,
): Promise<OpsFaultDetail> {
  // 同时核对详情主键，防止展示错位的数据。
  function matches(value: unknown): value is OpsFaultDetail {
    return isOpsFaultDetail(value) && value.fault.id === input.faultId;
  }
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/faults/${target(input.faultId)}`,
    { method: "GET", signal },
    matches,
  );
}

// 登记人工故障和已核验的私有图片。需要 device_fault.report 和对应设备范围。
export async function reportDeviceFault(input: OpsReportRequest): Promise<OpsResult> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/faults`,
    { method: "POST", body: { description: input.description, fileIds: input.fileIds } },
    isOpsResult,
  );
}

// 追加故障维修记录。需要 device_fault.repair 和对应设备范围。
export async function addDeviceRepair(input: OpsRepairRequest): Promise<OpsResult> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/faults/${target(input.faultId)}/repairs`,
    { method: "POST", body: { detail: input.detail } },
    isOpsResult,
  );
}

// 登记最终结果并关闭故障单。需要 device_fault.repair 和对应设备范围。
export async function closeDeviceFault(input: OpsCloseRequest): Promise<OpsResult> {
  return protectedRequest(
    `/api/v1/devices/${target(input.id)}/faults/${target(input.faultId)}/close`,
    { method: "POST", body: { resolution: input.resolution } },
    isOpsResult,
  );
}
