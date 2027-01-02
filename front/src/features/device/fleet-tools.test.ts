import { expect, it } from "vitest";
import { eligibleParents, mergeCsv, parseImport } from "./fleet-tools";

// 实际表头顺序可变，前导零与带分隔符的名称应原样传给网关。
it("接受中文 CSV 和表格粘贴，保留文本标识", () => {
  expect(parseImport('\uFEFFSN,名称,通信编号\r\n0003,"北区, ""一""",001\r\n')).toEqual([
    { sn: "0003", name: '北区, "一"', deviceNo: "001" },
  ]);
  expect(parseImport("deviceNo\tname\n01\t甲\n01\t乙")).toEqual([
    { deviceNo: "01", name: "甲" },
    { deviceNo: "01", name: "乙" },
  ]);
});
// 重复表头、未知字段、错列及超量提交不得产生部分写入。
it("拒绝无法可靠识别的导入数据", () => {
  for (const raw of [
    "名称,通信编号,SN,sn\n甲,01,a,a",
    "名称,备注\n甲,01",
    "名称,通信编号\n甲,01,02",
    '通信编号,名称\n1,"甲',
    `名称,通信编号\n${"甲,1\n".repeat(201)}`,
  ])
    expect(
      // 非法结构必须阻止提交。
      () => parseImport(raw),
    ).toThrow();
});
// 服务端按页生成表头，不得在导出文件中重复插入，也不应重解释公式防护。
it("拼接导出结果时只保留首个表头", () => {
  expect(mergeCsv(["编号,名称\r\n'001,甲\r\n", "编号,名称\r\n'002,乙"])).toBe(
    "编号,名称\r\n'001,甲\r\n'002,乙",
  );
  expect(
    // 跨页出现异构表头时终止合并。
    () => mergeCsv(["编号,名称\n1,甲", "编号\n2"]),
  ).toThrow();
});
// 分组不能移动至子孙、停用祖先的后代或已经循环的路径。
it("只显示可作为当前组上级的候选项", () => {
  const items = [
    { id: "0", name: "根", code: "A", enabled: true },
    { id: "1", parentId: "0", name: "子", code: "B", enabled: true },
    { id: "2", parentId: "1", name: "孙", code: "C", enabled: true },
    { id: "3", name: "停", code: "D", enabled: false },
    { id: "4", parentId: "3", name: "四", code: "E", enabled: true },
    { id: "5", parentId: "5", name: "环", code: "F", enabled: true },
  ];
  expect(eligibleParents(items, "1")).toEqual([items[0]]);
});

// 表格粘贴末行的制表分隔符代表可选空列，不能随尾部换行清除。
it("保留末行未填写的可选列", () => {
  expect(parseImport("通信编号\t名称\tSN\n001\t甲\t\r\n")).toEqual([
    { deviceNo: "001", name: "甲" },
  ]);
});
