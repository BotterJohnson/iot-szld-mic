import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { CatalogCreateAction, CatalogRowActions } from "./catalog";
import { CatalogFields, catalogInput } from "./catalog-editor";

const item = { id: "9007199254740993", code: "00AF", name: "协议甲", enabled: true };
const model = { ...item, productId: "9007199254740997", productEnabled: false };

// 静态渲染只检查动作可见性和禁用状态。
function noop() {}

// 普通设备管理权限不能代替目录写权限。
test("只在具备目录写权限时显示写入口", () => {
  const readonly = renderToStaticMarkup(
    <>
      <CatalogCreateAction label="协议硬件码" canWrite={false} onClick={noop} />
      <CatalogRowActions item={item} canWrite={false} open={noop} />
    </>,
  );
  expect(readonly).toBe("");
  const write = renderToStaticMarkup(
    <>
      <CatalogCreateAction label="协议硬件码" canWrite onClick={noop} />
      <CatalogRowActions item={item} canWrite open={noop} />
    </>,
  );
  expect(write).toContain("新增协议硬件码");
  expect(write).toContain("编辑");
  expect(write).toContain("停用");
});

// 所属产品停用时允许改名，禁止启用型号。
test("停用产品下的停用型号无法启用", () => {
  const view = renderToStaticMarkup(
    <CatalogRowActions item={{ ...model, enabled: false }} canWrite open={noop} />,
  );
  expect(view).toContain("编辑");
  expect(view).toMatch(/<button[^>]*disabled=""[^>]*>启用<\/button>/);
});

// 编码创建后保持不可编辑，硬件码输入按四位文本校验。
test("硬件码保留前导零并只在新增时填写", () => {
  expect(renderToStaticMarkup(<CatalogFields resource="hardware" />)).toContain(
    'pattern="[0-9a-fA-F]{4}"',
  );
  const edit = renderToStaticMarkup(<CatalogFields resource="hardware" item={item} />);
  expect(edit).toContain("00AF");
  expect(edit).not.toContain('name="code"');
  const form = new FormData();
  form.set("name", " 协议甲 ");
  form.set("code", "00af");
  expect(catalogInput("hardware", form, undefined, "")).toEqual({
    name: "协议甲",
    code: "00AF",
    enabled: false,
  });
});

// 型号编辑始终提交所属产品字符串，沿用停用产品时可单独改名。
test("编辑型号保留精确的所属产品主键", () => {
  const form = new FormData();
  form.set("name", "型号甲");
  expect(catalogInput("models", form, model, model.productId)).toEqual({
    name: "型号甲",
    productId: "9007199254740997",
  });
  expect(catalogInput("models", form, model, "")).toBe("请选择所属产品。");
});
