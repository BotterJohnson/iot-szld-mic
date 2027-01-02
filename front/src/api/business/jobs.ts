// 对照 iot-mic/api/desc/platform/jobs.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// JobView 展示任务定义和下次调度时间，时间为 Unix 秒。
export interface JobView {
  id: string;
  code: string;
  name: string;
  handlerKey: string;
  cronExpr: string;
  timezone: string;
  timeoutSeconds: number;
  maxRetries: number;
  retryDelaySeconds: number;
  overlapPolicy: string;
  enabled: boolean;
  nextRunAt?: number;
}

// 按网关契约核对JobView响应。
export const isJobView = shape<JobView>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  handlerKey: stringValue,
  cronExpr: stringValue,
  timezone: stringValue,
  timeoutSeconds: integer,
  maxRetries: integer,
  retryDelaySeconds: integer,
  overlapPolicy: stringValue,
  enabled: bool,
  nextRunAt: optional(integer),
});

// JobList 展示任务列表和服务支持的处理器。
export interface JobList {
  total: number;
  items: JobView[];
  handlers: string[];
}

// 按网关契约核对JobList响应。
export const isJobList = shape<JobList>({
  total: integer,
  items: list(isJobView),
  handlers: list(stringValue),
});

// JobSaved 返回任务主键和内部审计字段名。
export interface JobSaved {
  id: string;
}

// 按网关契约核对JobSaved响应。
export const isJobSaved = shape<JobSaved>({
  id: stringValue,
});

// JobTriggered 返回首次尝试的流水及是否新登记。
export interface JobTriggered {
  id: string;
  runKey: string;
  status: string;
  created: boolean;
}

// 按网关契约核对JobTriggered响应。
export const isJobTriggered = shape<JobTriggered>({
  id: stringValue,
  runKey: stringValue,
  status: stringValue,
  created: bool,
});

// JobLogView 展示每次执行的脱敏信息，时间为 Unix 秒。
export interface JobLogView {
  id: string;
  jobId: string;
  runKey: string;
  attempt: number;
  triggerType: string;
  status: string;
  scheduledAt: number;
  startedAt?: number;
  finishedAt?: number;
  expiresAt?: number;
  summary: string;
}

// 按网关契约核对JobLogView响应。
export const isJobLogView = shape<JobLogView>({
  id: stringValue,
  jobId: stringValue,
  runKey: stringValue,
  attempt: integer,
  triggerType: stringValue,
  status: stringValue,
  scheduledAt: integer,
  startedAt: optional(integer),
  finishedAt: optional(integer),
  expiresAt: optional(integer),
  summary: stringValue,
});

// JobLogList 分页返回任务执行记录。
export interface JobLogList {
  total: number;
  items: JobLogView[];
}

// 按网关契约核对JobLogList响应。
export const isJobLogList = shape<JobLogList>({
  total: integer,
  items: list(isJobLogView),
});

// RetentionCounts 显示未设期限、按当前天数立即过期及已到期数量。
export interface RetentionCounts {
  unset: number;
  wouldExpire: number;
  expired: number;
}

// 按网关契约核对RetentionCounts响应。
export const isRetentionCounts = shape<RetentionCounts>({
  unset: integer,
  wouldExpire: integer,
  expired: integer,
});

// RetentionBatch 返回本次实际处理的记录数。
export interface RetentionBatch {
  affected: number;
}

// 按网关契约核对RetentionBatch响应。
export const isRetentionBatch = shape<RetentionBatch>({
  affected: integer,
});

// JobPage 查询任务定义。
export interface JobPage {
  page?: number;
  pageSize?: number;
  keyword?: string;
  enabled?: boolean;
}

// JobCreate 创建任务并默认停用。
export interface JobCreate {
  code: string;
  name: string;
  handlerKey: string;
  cronExpr: string;
  timezone?: string;
  timeoutSeconds?: number;
  maxRetries?: number;
  retryDelaySeconds?: number;
  overlapPolicy?: string;
}

// JobUpdate 编辑停用任务的调度配置。
export interface JobUpdate {
  id: string;
  name: string;
  handlerKey: string;
  cronExpr: string;
  timezone?: string;
  timeoutSeconds?: number;
  maxRetries?: number;
  retryDelaySeconds?: number;
  overlapPolicy?: string;
}

// JobSwitch 启用或停用自动调度。
export interface JobSwitch {
  id: string;
  enabled: boolean;
}

// JobTrigger 以请求号幂等触发任务。
export interface JobTrigger {
  id: string;
  requestId: string;
}

// JobLogPage 按任务、运行批次或状态查询执行记录。
export interface JobLogPage {
  page?: number;
  pageSize?: number;
  jobId?: string;
  runKey?: string;
  status?: string;
}

// RetentionQuery 预览保留设置和清理范围。
export interface RetentionQuery {
  kind?: string;
  days?: number;
}

// RetentionApply 明确为一批未设置期限的已结束记录设置保留天数。
export interface RetentionApply {
  kind: string;
  days: number;
  limit: number;
  confirmed: boolean;
}

// RetentionPurge 明确同意清理一批已过期记录。
export interface RetentionPurge {
  kind: string;
  limit: number;
  confirmed: boolean;
}

// 分页查看任务和可选处理器。需要 platform_job.read。
export async function listPlatformJobs(
  input: JobPage = {},
  signal?: AbortSignal,
): Promise<JobList> {
  return protectedRequest(
    "/api/v1/platform/jobs",
    {
      method: "GET",
      query: {
        page: input.page,
        pageSize: input.pageSize,
        keyword: input.keyword,
        enabled: input.enabled,
      },
      signal,
    },
    isJobList,
  );
}

// 新增停用任务。需要 platform_job.write。
export async function createPlatformJob(input: JobCreate): Promise<JobSaved> {
  return protectedRequest(
    "/api/v1/platform/jobs",
    {
      method: "POST",
      body: {
        code: input.code,
        name: input.name,
        handlerKey: input.handlerKey,
        cronExpr: input.cronExpr,
        timezone: input.timezone,
        timeoutSeconds: input.timeoutSeconds,
        maxRetries: input.maxRetries,
        retryDelaySeconds: input.retryDelaySeconds,
        overlapPolicy: input.overlapPolicy,
      },
    },
    isJobSaved,
  );
}

// 修改停用任务。需要 platform_job.write。
export async function updatePlatformJob(input: JobUpdate): Promise<JobSaved> {
  return protectedRequest(
    `/api/v1/platform/jobs/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        name: input.name,
        handlerKey: input.handlerKey,
        cronExpr: input.cronExpr,
        timezone: input.timezone,
        timeoutSeconds: input.timeoutSeconds,
        maxRetries: input.maxRetries,
        retryDelaySeconds: input.retryDelaySeconds,
        overlapPolicy: input.overlapPolicy,
      },
    },
    isJobSaved,
  );
}

// 设置自动调度状态。需要 platform_job.write。
export async function setPlatformJobEnabled(input: JobSwitch): Promise<JobSaved> {
  return protectedRequest(
    `/api/v1/platform/jobs/${target(input.id)}/enabled`,
    { method: "PUT", body: { enabled: input.enabled } },
    isJobSaved,
  );
}

// 手动触发任务。需要 platform_job.run。
export async function triggerPlatformJob(input: JobTrigger): Promise<JobTriggered> {
  return protectedRequest(
    `/api/v1/platform/jobs/${target(input.id)}/trigger`,
    { method: "POST", body: { requestId: input.requestId } },
    isJobTriggered,
  );
}

// 查看执行尝试与重试结果。需要 platform_job_log.read。
export async function listPlatformJobLogs(
  input: JobLogPage = {},
  signal?: AbortSignal,
): Promise<JobLogList> {
  return protectedRequest(
    "/api/v1/platform/job-logs",
    {
      method: "GET",
      query: {
        page: input.page,
        pageSize: input.pageSize,
        jobId: input.jobId,
        runKey: input.runKey,
        status: input.status,
      },
      signal,
    },
    isJobLogList,
  );
}

// 预览日志保留范围。需要 platform_retention.manage。
export async function previewPlatformRetention(
  input: RetentionQuery = {},
  signal?: AbortSignal,
): Promise<RetentionCounts> {
  return protectedRequest(
    "/api/v1/platform/log-retention/preview",
    { method: "GET", query: { kind: input.kind, days: input.days }, signal },
    isRetentionCounts,
  );
}

// 为一批未设期限记录设置保留天数。需要 platform_retention.manage。
export async function applyPlatformRetention(input: RetentionApply): Promise<RetentionBatch> {
  return protectedRequest(
    "/api/v1/platform/log-retention/apply",
    {
      method: "POST",
      body: { kind: input.kind, days: input.days, limit: input.limit, confirmed: input.confirmed },
    },
    isRetentionBatch,
  );
}

// 分批清理已到期日志。需要 platform_retention.manage。
export async function purgePlatformLogs(input: RetentionPurge): Promise<RetentionBatch> {
  return protectedRequest(
    "/api/v1/platform/log-retention/purge",
    { method: "POST", body: { kind: input.kind, limit: input.limit, confirmed: input.confirmed } },
    isRetentionBatch,
  );
}
