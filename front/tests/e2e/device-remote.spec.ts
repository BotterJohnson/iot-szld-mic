import { expect, test } from "@playwright/test";
import { businessGateway } from "./business-gateway";

const target = {
  id: "7",
  deviceId: "100",
  batchId: "6",
  batchStatus: "finished",
  sequenceNo: 1,
  status: "transferred",
  reason: "",
  progress: 100,
  transferredAt: 1730000000,
  confirmation: "pending",
};
const version = "0124";
const point = {
  id: "7",
  longitude: 114.1,
  latitude: 22.6,
  accuracyM: 18,
  coordinateSystem: "WGS84",
  locatedAt: 1730000000,
  province: "广东省",
  city: "深圳市",
  district: "南山区",
  address: "测试位置",
};

// 完成传输的数量和确认版本的数量分别计算，未知证据不冒充成功。
test("升级任务以心跳为准并显示未匹配版本", async ({ page }) => {
  await businessGateway(
    page,
    { "/ota": "升级任务" },
    ["ota.read"],
    // 合成关闭任务中的三种证据，仍保留一项待复核。
    (path) => {
      if (path === "ota/tasks")
        return {
          total: 1,
          items: [
            {
              id: "8",
              version,
              status: "closed",
              total: 3,
              pendingReview: 1,
              createdAt: 1729999999,
            },
          ],
        };
      if (path === "ota/tasks/8")
        return {
          id: "8",
          version,
          status: "closed",
          items: [
            target,
            {
              ...target,
              id: "8",
              deviceId: "101",
              confirmation: "mismatch",
              reportedVersion: "0109",
              reportedAt: 1730000030,
            },
            {
              ...target,
              id: "9",
              deviceId: "102",
              confirmation: "confirmed",
              reportedVersion: version,
              reportedAt: 1730000060,
            },
          ],
        };
    },
  );
  await page.goto("/ota");
  await page
    .getByRole("button", { name: /查看任务/ })
    .first()
    .click();
  await expect(page.getByText("传输完成，版本待确认", { exact: true })).toBeVisible();
  await expect(page.getByText(/实报 0109/)).toBeVisible();
  await expect(page.getByText("版本已确认", { exact: true })).toHaveCount(1);
  await expect(page.getByRole("button", { name: /放行|标记复核|新建升级/ })).toHaveCount(0);
});

// 预览会创建任务，必须在提交前显示去重目标，不因预览成功而自动放行。
test("批量升级先核对去重范围，再展示排除原因", async ({ page }) => {
  const requests = await businessGateway(
    page,
    { "/ota": "升级任务" },
    ["ota.read", "firmware.upgrade", "firmware.read"],
    // 预览中有一台硬件不匹配，禁止提前派发。
    (path, req) => {
      if (path === "ota/firmware")
        return {
          total: 1,
          items: [
            {
              id: "29",
              version,
              hardwareId: "13",
              hardwareCode: "000F",
              fileId: "3",
              sha256: "f".repeat(64),
              enabled: true,
              releaseNotes: "合成版本",
            },
          ],
        };
      if (path === "ota/tasks" && req.method() === "GET") return { total: 0, items: [] };
      if (path === "ota/tasks" || path === "ota/tasks/8")
        return {
          id: "8",
          version,
          status: "approved",
          items: [
            {
              ...target,
              batchStatus: "waiting",
              status: "waiting",
              confirmation: "not_transferred",
              progress: 0,
            },
            {
              ...target,
              id: "8",
              deviceId: "101",
              batchStatus: "",
              batchId: undefined,
              reason: "hardware_mismatch",
              status: "excluded",
              progress: 0,
              confirmation: "not_transferred",
            },
          ],
        };
    },
  );
  await page.goto("/ota");
  await page.getByRole("button", { name: "新建升级" }).click();
  await page.getByLabel("目标固件", { exact: true }).selectOption("29");
  await page.getByLabel("设备主键清单").fill("100,101,100");
  await expect(page.getByText(/去重后 2 台/)).toBeVisible();
  await page.getByRole("button", { name: "创建预览任务" }).click();
  await expect(page.getByText("硬件不匹配", { exact: true })).toBeVisible();
  const writes = requests.filter(
    // 只有创建任务允许写入。
    (req) => req.method() === "POST",
  );
  expect(writes).toHaveLength(1);
  expect(writes[0]?.postDataJSON()).toMatchObject({ firmwareId: "29", deviceIds: ["100", "101"] });
});

// 位置数据按设备授权，空点位留在列表。计划次数不得计入成功。
test("位置联动、未定位设备和计划日历", async ({ page }) => {
  await businessGateway(
    page,
    { "/device-location": "定位复核" },
    ["location.read"],
    // 把未来计划和历史成功分成两天。
    (path) => {
      if (path === "device-location/latest")
        return { total: 2, items: [{ deviceId: "100", point }, { deviceId: "101" }] };
      if (path === "device-location/devices/100/setting")
        return { deviceId: "100", enabled: false, policyEnabled: false };
      if (path === "device-location/devices/100/calendar")
        return {
          today: "2026-12-31",
          days: [
            { date: "2026-12-31", success: 1, failed: 0, planned: 0, pending: 0 },
            { date: "2027-01-01", success: 0, failed: 0, planned: 3, pending: 0 },
          ],
        };
      if (path?.endsWith("/tasks")) return { total: 0, items: [] };
    },
  );
  await page.goto("/device-location");
  await expect(page.getByText("暂无定位", { exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "设备 100", exact: true }).first().click();
  await page.getByRole("button", { name: "定位日历" }).click();
  await expect(page.getByRole("button", { name: /2027-01-01.*计划 3/ })).toBeVisible();
  await expect(page.getByText("实际成功 1 次")).toBeVisible();
  await expect(page.getByRole("button", { name: /手动定位|设置定位/ })).toHaveCount(0);
});

// 零预算有业务意义，不能被默认值替代。
test("定位策略保留零月限额", async ({ page }) => {
  const requests = await businessGateway(
    page,
    { "/location-policies": "定位策略" },
    ["location_policy.read", "location_policy.write"],
    // 写入成功后允许按原条件重新读取。
    (path, req) =>
      path === "device-location/policies"
        ? req.method() === "GET"
          ? { total: 0, items: [] }
          : { id: "2" }
        : undefined,
  );
  await page.goto("/location-policies");
  await page.getByRole("button", { name: "新建策略" }).click();
  await page.getByLabel("策略名称").fill("低频定位");
  await page.getByLabel("渠道模式").fill("cell");
  await page.getByLabel("月限额").fill("0");
  await page.getByRole("button", { name: "保存", exact: true }).click();
  await expect
    .poll(
      // 检查网关收到的数值为零。
      () =>
        requests
          .find(
            // 只取新增请求。
            (req) => req.method() === "POST",
          )
          ?.postDataJSON(),
    )
    .toMatchObject({ monthlyLimit: 0, queryMode: "cell" });
});

// 明确的参数拒绝不产生定位任务，编辑退出后仍能主动修正，绝不自动补发。
test("手动定位未受理不锁死", async ({ page }) => {
  await businessGateway(
    page,
    { "/device-location": "定位复核" },
    ["location.read", "location.request"],
    // 提供已绑定的设备和空的任务记录。
    (path) => {
      if (path === "device-location/latest")
        return { total: 1, items: [{ deviceId: "100", point }] };
      if (path === "device-location/devices/100/setting")
        return { deviceId: "100", enabled: false, policyEnabled: true, policyId: "20" };
      if (path.endsWith("/tasks")) return { total: 0, items: [] };
    },
  );
  let posts = 0;
  await page.route(
    "**/api/v1/device-location/devices/100/tasks",
    // 拦截手动请求，只允许模拟查询继续走网关桩。
    (route) => {
      if (route.request().method() === "GET") return route.fallback();
      posts += 1;
      return route.fulfill({
        status: 400,
        json: {
          code: 400,
          message: "参数错误",
          data: null,
          traceId: "0123456789abcdef0123456789abcdef",
        },
      });
    },
  );
  await page.goto("/device-location");
  const manual = page.getByRole("button", { name: "手动定位", exact: true });
  await manual.click();
  await page.getByRole("button", { name: "确认定位", exact: true }).click();
  await expect(page.getByRole("alert").last()).toBeVisible();
  await page.getByRole("button", { name: "取消", exact: true }).click();
  await expect(manual).toBeEnabled();
  await expect(page.getByText(/待核对原请求/)).toHaveCount(0);
  expect(posts).toBe(1);
});

// 字段权限会隐藏报告版本，缺失后续心跳或出现矛盾证据时不可宣称版本已确认。
test("升级确认核对后续心跳并兼容受限版本", async ({ page }) => {
  await businessGateway(
    page,
    { "/ota": "升级任务" },
    ["ota.read"],
    // 一条仅有确认结论且字段受限，其他目标故意与确认标识冲突。
    (path) => {
      if (path === "ota/tasks")
        return {
          total: 1,
          items: [
            {
              id: "8",
              version,
              status: "closed",
              total: 5,
              pendingReview: 0,
              createdAt: 1729999999,
            },
          ],
        };
      if (path === "ota/tasks/8")
        return {
          id: "8",
          version,
          status: "closed",
          items: [
            { reportedAt: 1730000010 },
            {},
            { reportedAt: 1729999990 },
            { reportedAt: 1730000010, reportedVersion: "0198" },
            { progress: 48, status: "sending" },
          ].map(
            // 保留每台设备唯一的目标号，模拟下游部分证据缺失的结果。
            (extra, i) => ({
              ...target,
              confirmation: "confirmed",
              id: String(i + 1),
              deviceId: String(i + 111),
              ...extra,
            }),
          ),
        };
    },
  );
  await page.goto("/ota");
  await page
    .getByRole("button", { name: /查看任务/ })
    .first()
    .click();
  await expect(page.getByText("传输完成，版本待确认", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("版本已确认", { exact: true })).toHaveCount(1);
  await expect(page.getByText("已确认 1 台", { exact: true })).toBeVisible();
  await expect(page.getByText("版本不匹配", { exact: true })).toBeVisible();
  await expect(page.getByText("实报 0198 · 目标 0124", { exact: true })).toBeVisible();
  await expect(page.locator(".ota-track [data-state=confirmed]")).toHaveCount(1);
});
