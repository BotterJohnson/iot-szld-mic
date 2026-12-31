import { renderToStaticMarkup } from "react-dom/server";
import { expect, it, vi } from "vitest";
import DeviceViews from "./device-views";

// 卡片用原始字符串标识设备并展示已下发的快照字段。
it("保留通信编号和 SN 的前导零，并按稳定 ID 标记选中卡片", () => {
  const html = renderToStaticMarkup(
    <DeviceViews
      items={[
        {
          id: "-9007199254740995",
          deviceNo: "00012",
          sn: "00098",
          name: "巡检设备",
          snapshot: { reported: true, connectivity: "online", firmwareVersion: "001.02" },
        },
      ]}
      list={false}
      selected="-9007199254740995"
      onSelect={vi.fn()}
    />,
  );

  expect(html).toContain('data-device-id="-9007199254740995"');
  expect(html).toContain('aria-pressed="true"');
  expect(html).toContain("00012");
  expect(html).toContain("00098");
  expect(html).toContain("巡检设备");
  expect(html).toContain("001.02");
  expect(html).toContain("在线");
  expect(html).not.toContain("硬件码");
  expect(html).not.toContain("最近心跳");
});

// 整页缺少字段时省去对应表头，无身份字段的设备仍能从原始 ID 打开。
it("表格隐藏整页未下发的字段并保留设备入口", () => {
  const html = renderToStaticMarkup(
    <DeviceViews items={[{ id: "00037" }]} list={true} onSelect={vi.fn()} />,
  );

  expect(html).toContain("设备 00037");
  expect(html).toContain('data-device-id="00037"');
  expect(html).toContain('aria-pressed="false"');
  expect(html).not.toContain("通信编号");
  expect(html).not.toContain("SN");
  expect(html).not.toContain("连接状态");
  expect(html).not.toContain("固件版本");
  expect(html).not.toContain("离线");
});

// 已授权但从未上报的连接状态应与离线状态区分，零值时间照原毫秒值展示。
it("列表明确展示未上报状态并以毫秒解析最近心跳", () => {
  const html = renderToStaticMarkup(
    <DeviceViews
      items={[
        { id: "1", snapshot: { reported: false, connectivity: "unknown" } },
        { id: "2", snapshot: { reported: true, connectivity: "online", lastHeartbeatAtMs: 0 } },
      ]}
      list={true}
      onSelect={vi.fn()}
    />,
  );

  expect(html).toContain("连接状态");
  expect(html).toContain("未上报");
  expect(html).toContain("最近心跳");
  expect(html).toContain('dateTime="1970-01-01T00:00:00.000Z"');
  expect(html).not.toContain("离线");
});
