// 对照 iot-mic/api/desc/rhythm/legacy.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// LegacyMode 返回独立设备模式的配置和显示顺序。
export interface LegacyMode {
  id: string;
  code: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  protocolValue: number;
  rate: number;
  durationMinutes: number;
}

// 按网关契约核对LegacyMode响应。
export const isLegacyMode = shape<LegacyMode>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  nameEn: optional(stringValue),
  icon: optional(stringValue),
  animation: optional(stringValue),
  color: optional(stringValue),
  enabled: bool,
  sortOrder: integer,
  protocolValue: integer,
  rate: integer,
  durationMinutes: integer,
});

// LegacyModeList 返回符合条件的独立设备模式总数和当前页。
export interface LegacyModeList {
  total: number;
  items: LegacyMode[];
}

// 按网关契约核对LegacyModeList响应。
export const isLegacyModeList = shape<LegacyModeList>({
  total: integer,
  items: list(isLegacyMode),
});

// LegacySaved 返回单条新增或更新记录的主键。
export interface LegacySaved {
  id: string;
}

// 按网关契约核对LegacySaved响应。
export const isLegacySaved = shape<LegacySaved>({
  id: stringValue,
});

// LegacyGroup 返回一级处方分类的配置和显示顺序。
export interface LegacyGroup {
  id: string;
  code: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  rate?: number;
}

// 按网关契约核对LegacyGroup响应。
export const isLegacyGroup = shape<LegacyGroup>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  nameEn: optional(stringValue),
  icon: optional(stringValue),
  animation: optional(stringValue),
  color: optional(stringValue),
  enabled: bool,
  sortOrder: integer,
  rate: optional(integer),
});

// LegacyGroupList 返回符合条件的一级处方分类总数和当前页。
export interface LegacyGroupList {
  total: number;
  items: LegacyGroup[];
}

// 按网关契约核对LegacyGroupList响应。
export const isLegacyGroupList = shape<LegacyGroupList>({
  total: integer,
  items: list(isLegacyGroup),
});

// LegacyRx 返回二级处方的配置和显示顺序。
export interface LegacyRx {
  id: string;
  code: string;
  groupId: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  protocolValue: number;
  rate: number;
  durationMinutes: number;
  groupEnabled: boolean;
}

// 按网关契约核对LegacyRx响应。
export const isLegacyRx = shape<LegacyRx>({
  id: stringValue,
  code: stringValue,
  groupId: stringValue,
  name: stringValue,
  nameEn: optional(stringValue),
  icon: optional(stringValue),
  animation: optional(stringValue),
  color: optional(stringValue),
  enabled: bool,
  sortOrder: integer,
  protocolValue: integer,
  rate: integer,
  durationMinutes: integer,
  groupEnabled: bool,
});

// LegacyRxList 返回符合条件的二级处方总数和当前页。
export interface LegacyRxList {
  total: number;
  items: LegacyRx[];
}

// 按网关契约核对LegacyRxList响应。
export const isLegacyRxList = shape<LegacyRxList>({
  total: integer,
  items: list(isLegacyRx),
});

// LegacyPage 分页查询独立设备模式或处方分类。
export interface LegacyPage {
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
}

// LegacyNewMode 新增独立设备模式，编码创建后保持稳定。
export interface LegacyNewMode {
  code: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  protocolValue: number;
  rate: number;
  durationMinutes: number;
}

// LegacyEditMode 完整修改独立设备模式，保留历史主键和编码。
export interface LegacyEditMode {
  id: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  protocolValue: number;
  rate: number;
  durationMinutes: number;
}

// LegacyNewGroup 新增一级处方分类，编码创建后保持稳定。
export interface LegacyNewGroup {
  code: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  rate?: number;
}

// LegacyEditGroup 完整修改一级处方分类，保留历史主键和编码。
export interface LegacyEditGroup {
  id: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  rate?: number;
}

// LegacyRxPage 分页查询处方，支持指定所属分类。
export interface LegacyRxPage {
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
  groupId?: string;
}

// LegacyNewRx 新增二级处方，编码创建后保持稳定。
export interface LegacyNewRx {
  code: string;
  groupId: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  protocolValue: number;
  rate: number;
  durationMinutes: number;
}

// LegacyEditRx 完整修改二级处方，保留历史主键和编码。
export interface LegacyEditRx {
  id: string;
  groupId: string;
  name: string;
  nameEn?: string;
  icon?: string;
  animation?: string;
  color?: string;
  enabled: boolean;
  sortOrder: number;
  protocolValue: number;
  rate: number;
  durationMinutes: number;
}

// 分页查询独立设备模式。需要 rhythm_legacy.read。
export async function listLegacyModes(
  input: LegacyPage = {},
  signal?: AbortSignal,
): Promise<LegacyModeList> {
  return protectedRequest(
    "/api/v1/rhythm/device-modes",
    {
      method: "GET",
      query: {
        keyword: input.keyword,
        enabled: input.enabled,
        page: input.page,
        pageSize: input.pageSize,
      },
      signal,
    },
    isLegacyModeList,
  );
}

// 新增独立设备模式。需要 rhythm_legacy.write。
export async function createLegacyMode(input: LegacyNewMode): Promise<LegacySaved> {
  return protectedRequest(
    "/api/v1/rhythm/device-modes",
    {
      method: "POST",
      body: {
        code: input.code,
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        animation: input.animation,
        color: input.color,
        enabled: input.enabled,
        sortOrder: input.sortOrder,
        protocolValue: input.protocolValue,
        rate: input.rate,
        durationMinutes: input.durationMinutes,
      },
    },
    isLegacySaved,
  );
}

// 修改独立设备模式。需要 rhythm_legacy.write。
export async function updateLegacyMode(input: LegacyEditMode): Promise<LegacySaved> {
  return protectedRequest(
    `/api/v1/rhythm/device-modes/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        animation: input.animation,
        color: input.color,
        enabled: input.enabled,
        sortOrder: input.sortOrder,
        protocolValue: input.protocolValue,
        rate: input.rate,
        durationMinutes: input.durationMinutes,
      },
    },
    isLegacySaved,
  );
}

// 分页查询一级处方分类。需要 rhythm_legacy.read。
export async function listPrescriptionGroups(
  input: LegacyPage = {},
  signal?: AbortSignal,
): Promise<LegacyGroupList> {
  return protectedRequest(
    "/api/v1/rhythm/prescription-groups",
    {
      method: "GET",
      query: {
        keyword: input.keyword,
        enabled: input.enabled,
        page: input.page,
        pageSize: input.pageSize,
      },
      signal,
    },
    isLegacyGroupList,
  );
}

// 新增一级处方分类。需要 rhythm_legacy.write。
export async function createPrescriptionGroup(input: LegacyNewGroup): Promise<LegacySaved> {
  return protectedRequest(
    "/api/v1/rhythm/prescription-groups",
    {
      method: "POST",
      body: {
        code: input.code,
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        animation: input.animation,
        color: input.color,
        enabled: input.enabled,
        sortOrder: input.sortOrder,
        rate: input.rate,
      },
    },
    isLegacySaved,
  );
}

// 修改一级处方分类。需要 rhythm_legacy.write。
export async function updatePrescriptionGroup(input: LegacyEditGroup): Promise<LegacySaved> {
  return protectedRequest(
    `/api/v1/rhythm/prescription-groups/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        animation: input.animation,
        color: input.color,
        enabled: input.enabled,
        sortOrder: input.sortOrder,
        rate: input.rate,
      },
    },
    isLegacySaved,
  );
}

// 分页查询二级处方。需要 rhythm_legacy.read。
export async function listLegacyPrescriptions(
  input: LegacyRxPage = {},
  signal?: AbortSignal,
): Promise<LegacyRxList> {
  return protectedRequest(
    "/api/v1/rhythm/prescriptions",
    {
      method: "GET",
      query: {
        keyword: input.keyword,
        enabled: input.enabled,
        page: input.page,
        pageSize: input.pageSize,
        groupId: input.groupId,
      },
      signal,
    },
    isLegacyRxList,
  );
}

// 新增二级处方。需要 rhythm_legacy.write。
export async function createLegacyPrescription(input: LegacyNewRx): Promise<LegacySaved> {
  return protectedRequest(
    "/api/v1/rhythm/prescriptions",
    {
      method: "POST",
      body: {
        code: input.code,
        groupId: input.groupId,
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        animation: input.animation,
        color: input.color,
        enabled: input.enabled,
        sortOrder: input.sortOrder,
        protocolValue: input.protocolValue,
        rate: input.rate,
        durationMinutes: input.durationMinutes,
      },
    },
    isLegacySaved,
  );
}

// 修改二级处方。需要 rhythm_legacy.write。
export async function updateLegacyPrescription(input: LegacyEditRx): Promise<LegacySaved> {
  return protectedRequest(
    `/api/v1/rhythm/prescriptions/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        groupId: input.groupId,
        name: input.name,
        nameEn: input.nameEn,
        icon: input.icon,
        animation: input.animation,
        color: input.color,
        enabled: input.enabled,
        sortOrder: input.sortOrder,
        protocolValue: input.protocolValue,
        rate: input.rate,
        durationMinutes: input.durationMinutes,
      },
    },
    isLegacySaved,
  );
}
