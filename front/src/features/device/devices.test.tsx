import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import { DeviceDetails } from "./device-inspector";
import Devices from "./devices";

const device = { id: "-9007199254740995", name: "巡检设备", sn: "00012" };

// 设备列表使用网关返回的原始标识符，并提供可由键盘操作的详情入口。
it("在设备列表中保留 SN 前导零和无名称设备的长编号", () => {
  const client = new QueryClient();
  client.setQueryData(["devices", "list", "", "", 1, 12], {
    items: [device, { id: "-9007199254740993" }],
    total: 2,
  });
  const html = renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <Devices />
    </QueryClientProvider>,
  );

  expect(html).toContain("卡片视图");
  expect(html).toContain("列表视图");
  expect(html).toContain("设备列表");
  expect(html).toContain("按 SN 或通信编号搜索");
  expect(html).toContain("巡检设备");
  expect(html).toContain("00012");
  expect(html).toContain("设备 -9007199254740993");
  expect(html).toContain('aria-pressed="false"');
});

// 获准但没有记录的字段提示未上报，未下发的字段不创建展示节点。
it("区别未上报的心跳和未获准的固件及通信编号", () => {
  const html = renderToStaticMarkup(
    <DeviceDetails device={{ ...device, lastHeartbeatAt: null }} />,
  );

  expect(html).toContain("最近心跳");
  expect(html).toContain("未上报");
  expect(html).not.toContain("固件版本");
  expect(html).not.toContain("通信编号");
  expect(html).not.toContain("在线");
});

// 最近心跳使用服务端 Unix 秒，固件以原始实际版本展示。
it("展示可读的心跳时间与包含前导零的实际固件版本", () => {
  const html = renderToStaticMarkup(
    <DeviceDetails
      device={{ ...device, lastHeartbeatAt: 1700000000, firmwareVersion: "001.02" }}
    />,
  );

  expect(html).toContain('<time dateTime="2023-11-14T22:13:20.000Z">');
  expect(html).toContain("固件版本");
  expect(html).toContain("001.02");
});
