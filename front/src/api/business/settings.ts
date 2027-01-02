// 对照 iot-mic/api/desc/platform/settings.api 的管理端契约，保留每个动作独立的输入与结果。
import { bool, integer, list, optional, shape, stringValue, target } from "../business-guards";
import { protectedRequest } from "../session";

// SettingDictType 返回字典类型的维护信息。
export interface SettingDictType {
  id: string;
  code: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// 按网关契约核对SettingDictType响应。
export const isSettingDictType = shape<SettingDictType>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  description: optional(stringValue),
  sortOrder: integer,
  enabled: bool,
});

// SettingDictTypeList 返回字典类型分页结果。
export interface SettingDictTypeList {
  total: number;
  items: SettingDictType[];
}

// 按网关契约核对SettingDictTypeList响应。
export const isSettingDictTypeList = shape<SettingDictTypeList>({
  total: integer,
  items: list(isSettingDictType),
});

// SettingSaved 返回变更记录主键。
export interface SettingSaved {
  id: string;
}

// 按网关契约核对SettingSaved响应。
export const isSettingSaved = shape<SettingSaved>({
  id: stringValue,
});

// SettingDictItem 返回字典条目的维护信息。
export interface SettingDictItem {
  id: string;
  typeId: string;
  value: string;
  label: string;
  color?: string;
  icon?: string;
  sortOrder: number;
  enabled: boolean;
  typeEnabled: boolean;
}

// 按网关契约核对SettingDictItem响应。
export const isSettingDictItem = shape<SettingDictItem>({
  id: stringValue,
  typeId: stringValue,
  value: stringValue,
  label: stringValue,
  color: optional(stringValue),
  icon: optional(stringValue),
  sortOrder: integer,
  enabled: bool,
  typeEnabled: bool,
});

// SettingDictItemList 返回字典条目分页结果。
export interface SettingDictItemList {
  total: number;
  items: SettingDictItem[];
}

// 按网关契约核对SettingDictItemList响应。
export const isSettingDictItemList = shape<SettingDictItemList>({
  total: integer,
  items: list(isSettingDictItem),
});

// SettingConfigGroup 返回参数分组的维护信息。
export interface SettingConfigGroup {
  id: string;
  code: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// 按网关契约核对SettingConfigGroup响应。
export const isSettingConfigGroup = shape<SettingConfigGroup>({
  id: stringValue,
  code: stringValue,
  name: stringValue,
  description: optional(stringValue),
  sortOrder: integer,
  enabled: bool,
});

// SettingConfigGroupList 返回参数分组分页结果。
export interface SettingConfigGroupList {
  total: number;
  items: SettingConfigGroup[];
}

// 按网关契约核对SettingConfigGroupList响应。
export const isSettingConfigGroupList = shape<SettingConfigGroupList>({
  total: integer,
  items: list(isSettingConfigGroup),
});

// SettingParameter 返回系统参数的维护信息。
export interface SettingParameter {
  id: string;
  configKey: string;
  groupId: string;
  name: string;
  description?: string;
  enabled: boolean;
  stringValue?: string;
  numberValue?: number;
  booleanValue?: boolean;
  valueType: string;
  groupEnabled: boolean;
}

// 按网关契约核对SettingParameter响应。
export const isSettingParameter = shape<SettingParameter>({
  id: stringValue,
  configKey: stringValue,
  groupId: stringValue,
  name: stringValue,
  description: optional(stringValue),
  enabled: bool,
  stringValue: optional(stringValue),
  numberValue: optional(integer),
  booleanValue: optional(bool),
  valueType: stringValue,
  groupEnabled: bool,
});

// SettingParameterList 返回系统参数分页结果。
export interface SettingParameterList {
  total: number;
  items: SettingParameter[];
}

// 按网关契约核对SettingParameterList响应。
export const isSettingParameterList = shape<SettingParameterList>({
  total: integer,
  items: list(isSettingParameter),
});

// SettingPage 按关键字与启用状态分页查询。
export interface SettingPage {
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
}

// NewDictType 新增字典类型。
export interface NewDictType {
  code: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// EditDictType 修改字典类型，保留稳定业务标识。
export interface EditDictType {
  id: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// DictionaryItemPage 分页检索字典条目。
export interface DictionaryItemPage {
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
  typeId?: string;
}

// NewDictItem 新增字典条目。
export interface NewDictItem {
  typeId: string;
  value: string;
  label: string;
  color?: string;
  icon?: string;
  sortOrder: number;
  enabled: boolean;
}

// EditDictItem 修改字典条目，保留稳定业务标识。
export interface EditDictItem {
  id: string;
  label: string;
  color?: string;
  icon?: string;
  sortOrder: number;
  enabled: boolean;
}

// NewConfigGroup 新增参数分组。
export interface NewConfigGroup {
  code: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// EditConfigGroup 修改参数分组，保留稳定业务标识。
export interface EditConfigGroup {
  id: string;
  name: string;
  description?: string;
  sortOrder: number;
  enabled: boolean;
}

// ParameterPage 按分组分页检索已注册参数。
export interface ParameterPage {
  keyword?: string;
  enabled?: boolean;
  page?: number;
  pageSize?: number;
  groupId?: string;
}

// NewParameter 新增系统参数。
export interface NewParameter {
  configKey: string;
  groupId: string;
  name: string;
  description?: string;
  enabled: boolean;
  stringValue?: string;
  numberValue?: number;
  booleanValue?: boolean;
}

// EditParameter 修改系统参数，保留稳定业务标识。
export interface EditParameter {
  id: string;
  groupId: string;
  name: string;
  description?: string;
  enabled: boolean;
  stringValue?: string;
  numberValue?: number;
  booleanValue?: boolean;
}

// DictionaryOptionsQuery 按类型编码分页查找可选条目。
export interface DictionaryOptionsQuery {
  code: string;
  page?: number;
  pageSize?: number;
}

// DictionaryHistoryQuery 按类型编码与业务值查询历史显示内容。
export interface DictionaryHistoryQuery {
  code: string;
  value: string;
}

// ParameterLookup 按稳定键读取当前有效参数。
export interface ParameterLookup {
  configKey: string;
}

// 分页检索字典类型。需要 platform_dict.read。
export async function listDictTypes(
  input: SettingPage = {},
  signal?: AbortSignal,
): Promise<SettingDictTypeList> {
  return protectedRequest(
    "/api/v1/platform/dict-types",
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
    isSettingDictTypeList,
  );
}

// 新增字典类型。需要 platform_dict.write。
export async function createDictType(input: NewDictType): Promise<SettingSaved> {
  return protectedRequest(
    "/api/v1/platform/dict-types",
    {
      method: "POST",
      body: {
        code: input.code,
        name: input.name,
        description: input.description,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isSettingSaved,
  );
}

// 修改或启停字典类型。需要 platform_dict.write。
export async function updateDictType(input: EditDictType): Promise<SettingSaved> {
  return protectedRequest(
    `/api/v1/platform/dict-types/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        name: input.name,
        description: input.description,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isSettingSaved,
  );
}

// 分页检索字典条目。需要 platform_dict.read。
export async function listDictItems(
  input: DictionaryItemPage = {},
  signal?: AbortSignal,
): Promise<SettingDictItemList> {
  return protectedRequest(
    "/api/v1/platform/dict-items",
    {
      method: "GET",
      query: {
        keyword: input.keyword,
        enabled: input.enabled,
        page: input.page,
        pageSize: input.pageSize,
        typeId: input.typeId,
      },
      signal,
    },
    isSettingDictItemList,
  );
}

// 新增字典条目。需要 platform_dict.write。
export async function createDictItem(input: NewDictItem): Promise<SettingSaved> {
  return protectedRequest(
    "/api/v1/platform/dict-items",
    {
      method: "POST",
      body: {
        typeId: input.typeId,
        value: input.value,
        label: input.label,
        color: input.color,
        icon: input.icon,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isSettingSaved,
  );
}

// 修改或启停字典条目。需要 platform_dict.write。
export async function updateDictItem(input: EditDictItem): Promise<SettingSaved> {
  return protectedRequest(
    `/api/v1/platform/dict-items/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        label: input.label,
        color: input.color,
        icon: input.icon,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isSettingSaved,
  );
}

// 分页检索参数分组。需要 platform_config.read。
export async function listConfigGroups(
  input: SettingPage = {},
  signal?: AbortSignal,
): Promise<SettingConfigGroupList> {
  return protectedRequest(
    "/api/v1/platform/config-groups",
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
    isSettingConfigGroupList,
  );
}

// 新增参数分组。需要 platform_config.write。
export async function createConfigGroup(input: NewConfigGroup): Promise<SettingSaved> {
  return protectedRequest(
    "/api/v1/platform/config-groups",
    {
      method: "POST",
      body: {
        code: input.code,
        name: input.name,
        description: input.description,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isSettingSaved,
  );
}

// 修改或启停参数分组。需要 platform_config.write。
export async function updateConfigGroup(input: EditConfigGroup): Promise<SettingSaved> {
  return protectedRequest(
    `/api/v1/platform/config-groups/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        name: input.name,
        description: input.description,
        sortOrder: input.sortOrder,
        enabled: input.enabled,
      },
    },
    isSettingSaved,
  );
}

// 分页检索系统参数。需要 platform_config.read。
export async function listParameters(
  input: ParameterPage = {},
  signal?: AbortSignal,
): Promise<SettingParameterList> {
  return protectedRequest(
    "/api/v1/platform/configs",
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
    isSettingParameterList,
  );
}

// 新增系统参数。需要 platform_config.write。
export async function createParameter(input: NewParameter): Promise<SettingSaved> {
  return protectedRequest(
    "/api/v1/platform/configs",
    {
      method: "POST",
      body: {
        configKey: input.configKey,
        groupId: input.groupId,
        name: input.name,
        description: input.description,
        enabled: input.enabled,
        stringValue: input.stringValue,
        numberValue: input.numberValue,
        booleanValue: input.booleanValue,
      },
    },
    isSettingSaved,
  );
}

// 修改或启停系统参数。需要 platform_config.write。
export async function updateParameter(input: EditParameter): Promise<SettingSaved> {
  return protectedRequest(
    `/api/v1/platform/configs/${target(input.id)}`,
    {
      method: "PUT",
      body: {
        groupId: input.groupId,
        name: input.name,
        description: input.description,
        enabled: input.enabled,
        stringValue: input.stringValue,
        numberValue: input.numberValue,
        booleanValue: input.booleanValue,
      },
    },
    isSettingSaved,
  );
}

// 分页查询可选字典条目。需要 platform_dict.read。
export async function listDictOptions(
  input: DictionaryOptionsQuery,
  signal?: AbortSignal,
): Promise<SettingDictItemList> {
  return protectedRequest(
    "/api/v1/platform/dict-options",
    {
      method: "GET",
      query: { code: input.code, page: input.page, pageSize: input.pageSize },
      signal,
    },
    isSettingDictItemList,
  );
}

// 回显历史字典值。需要 platform_dict.read。
export async function resolveDictHistory(
  input: DictionaryHistoryQuery,
  signal?: AbortSignal,
): Promise<SettingDictItem> {
  return protectedRequest(
    "/api/v1/platform/dict-history",
    { method: "GET", query: { code: input.code, value: input.value }, signal },
    isSettingDictItem,
  );
}

// 按键读取有效参数。需要 platform_config.read。
export async function getEffectiveParameter(
  input: ParameterLookup,
  signal?: AbortSignal,
): Promise<SettingParameter> {
  return protectedRequest(
    "/api/v1/platform/effective-config",
    { method: "GET", query: { configKey: input.configKey }, signal },
    isSettingParameter,
  );
}
