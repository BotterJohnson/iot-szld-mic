import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderToStaticMarkup } from "react-dom/server";
import { expect, it, vi } from "vitest";
import DeviceInspector, { DeviceDetails } from "./device-inspector";

const device = { id: "42", name: "巡检设备", sn: "00042" };

// 抽屉应有相邻设备切换和返回列表入口，处于边界时停用对应入口。
it("始终使用抽屉并保留相邻设备导航", () => {
  const client = new QueryClient();
  const html = renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <DeviceInspector id={device.id} onClose={vi.fn()} onNext={vi.fn()} />
    </QueryClientProvider>,
  );

  expect(html).toContain("<dialog");
  expect(html).toContain("设备详情");
  expect(html).toContain("上一台");
  expect(html).toContain("下一台");
  expect(html).toContain("返回列表");
  expect(html).toMatch(/<button[^>]+aria-disabled="true"[^>]*>[^<]*<svg.*?<\/svg>上一台/);
});

// 无快照仅能显示未知，未下发的硬件、运行和受限标识不创建展示节点。
it("按快照证据与字段权限展示设备详情", () => {
  const html = renderToStaticMarkup(
    <DeviceDetails
      device={{ id: device.id }}
      snapshot={{ reported: false, connectivity: "unknown" }}
    />,
  );

  expect(html).toContain("连接状态");
  expect(html).toContain("未知");
  expect(html).toContain("未收到设备上报");
  expect(html).not.toContain("离线");
  expect(html).not.toContain("实报硬件码");
  expect(html).not.toContain("使用状态");
  expect(html).not.toContain("通信编号");
});

// 实报心跳使用毫秒精度，零值和有前导零的硬件码需要原样保留。
it("展示网关返回的连接状态和零值遥测", () => {
  const html = renderToStaticMarkup(
    <DeviceDetails
      device={{ ...device, lastHeartbeatAt: 1700000000 }}
      snapshot={{
        reported: true,
        connectivity: "online",
        lastHeartbeatAtMs: 1700000060123,
        hardwareCode: "00AA",
        usageState: "idle",
        modeValue: 0,
      }}
    />,
  );

  expect(html).toContain("在线");
  expect(html).toContain("空闲");
  expect(html).toContain("2023-11-14T22:14:20.123Z");
  expect(html).toContain("00AA");
  expect(html).toContain("<dt>模式值</dt><dd>0</dd>");
});

// 重名设备用可见通信编号区分，标题和名称均可直接核对。
it("详情标题优先显示通信编号", () => {
  const html = renderToStaticMarkup(<DeviceDetails device={{ ...device, deviceNo: "008001" }} />);
  expect(html).toContain("<h3>008001</h3>");
  expect(html).toContain("巡检设备");
});
