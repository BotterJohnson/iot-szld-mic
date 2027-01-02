import type { FleetFields, FleetGroup } from "@/api/business/fleet";

export const fieldLabels = {
  deviceNo: "通信编号",
  name: "名称",
  sn: "SN",
  modelId: "型号编号",
  clientType: "客户端类型",
  languageCode: "语言代码",
  bluetoothMac: "蓝牙 MAC",
  sensorMac: "传感器 MAC",
  iccid: "ICCID",
} satisfies Record<keyof FleetFields, string>;
export const fieldKeys = Object.keys(fieldLabels) as (keyof FleetFields)[];

// 识别表格粘贴及 UTF-8 CSV，双引号中允许分隔符和成对引号。
export function parseImport(raw: string): FleetFields[] {
  const source = raw
    .replace(/^\uFEFF/, "")
    .replace(/\r\n?/g, "\n")
    .replace(/\n+$/, "");
  if (!source) return [];
  const sep = source.split("\n", 1)[0]?.includes("\t") ? "\t" : ",";
  const records: string[][] = [];
  let quoted = false,
    closed = false,
    value = "",
    row: string[] = [];
  for (let i = 0; i <= source.length; i++) {
    const ch = source[i] ?? "\n";
    if (quoted) {
      if (ch === '"') {
        if (source[i + 1] === '"') {
          value += '"';
          i++;
        } else {
          quoted = false;
          closed = true;
        }
      } else value += ch;
    } else if (ch === sep || ch === "\n") {
      row.push(value.trim());
      value = "";
      closed = false;
      if (ch === "\n") {
        records.push(row);
        row = [];
      }
    } else if (ch === '"' && !value && !closed) {
      quoted = true;
    } else if (closed || ch === '"')
      throw new Error(`引号位置有误，请检查第 ${records.length + 1} 行`);
    else value += ch;
  }
  if (quoted) throw new Error("表格中的引号未闭合");
  const header = records.shift() ?? [];
  const keys = header.map(
    // 表头接受契约字段名和中文标签，其余列不做猜测。
    (label) => {
      const key = fieldKeys.find(
        // SN 和 ICCID 也接受小写字段名。
        (name) => name === label || fieldLabels[name] === label,
      );
      if (!key) throw new Error(`无法识别列名「${label}」`);
      return key;
    },
  );
  if (new Set(keys).size !== keys.length || !keys.includes("deviceNo") || !keys.includes("name"))
    throw new Error("请保留通信编号和名称，且每列仅出现一次");
  if (!records.length || records.length > 200) throw new Error("每次导入 1 至 200 行，不含表头");
  return records.map(
    // 缺失可选值时不要求相应写权限，必填缺值交由网关逐行反馈。
    (record, index) => {
      if (record.length !== keys.length) throw new Error(`第 ${index + 2} 行列数与表头不一致`);
      const fields: FleetFields = {};
      for (const [i, key] of keys.entries()) if (record[i]) fields[key] = record[i];
      return fields;
    },
  );
}

// 分页导出只去除相同表头，保留网关的公式防护、文本标识和字段转义。
export function mergeCsv(pages: string[]) {
  let head: string | undefined;
  const chunks: string[] = [];
  for (const page of pages) {
    const csv = page.replace(/^\uFEFF/, "");
    const first = csv.split(/\r?\n/, 1)[0];
    if (!first || (head && head !== first)) throw new Error("导出字段已变化，请重新核对权限");
    head = first;
    const rows = csv
      .slice(first.length)
      .replace(/^\r?\n/, "")
      .replace(/\r?\n$/, "");
    if (rows) chunks.push(rows);
  }
  return [head, ...chunks].join("\r\n");
}

// 选取启用且祖先链完整的组，移动时排除当前组及所有子孙。
export function eligibleParents(groups: FleetGroup[], current?: string) {
  const index = new Map(
    groups.map(
      // 按稳定主键寻找祖先，不依赖接口返回的顺序。
      (group) => [group.id, group],
    ),
  );
  return groups.filter(
    // 受限或异常链路不作为候选，避免遇到循环时无限遍历。
    (group) => {
      const seen = new Set<string>();
      let node: FleetGroup | undefined = group;
      while (node) {
        if (!node.enabled || node.id === current || seen.has(node.id)) return false;
        if (!node.parentId) return true;
        seen.add(node.id);
        node = index.get(node.parentId);
      }
      return false;
    },
  );
}
