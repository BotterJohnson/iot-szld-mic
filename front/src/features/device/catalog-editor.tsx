import { queryOptions, useQuery } from "@tanstack/react-query";
import { type FormEvent, useRef, useState } from "react";
import {
  type CatalogItem,
  type CatalogResource,
  createCatalogItem,
  getCatalog,
  setCatalogItemStatus,
  updateCatalogItem,
} from "@/api/catalog";
import { ApiError, accessKey, type Profile } from "@/api/session";
import { usePaneActive } from "@/components/common/workspace-layer";
import { useTabForm, useTabGuard } from "@/layouts/tab-guard";
import { Button, Drawer, Feedback, Field, Notice, SearchInput } from "../identity/ui";
import { beforeRead } from "../shared/data";

// 打开抽屉时固定操作类型和对象，后台刷新不会替换确认目标。
export type CatalogPanel =
  { kind: "create"; item?: undefined } | { kind: "edit" | "status"; item: CatalogItem };

// 型号列表比产品和硬件码多返回所属产品及开关状态。
export function modelProduct(item?: CatalogItem) {
  if (item && "productId" in item && typeof item.productId === "string" && "productEnabled" in item)
    return { id: item.productId, enabled: item.productEnabled === true };
}

// 构造网关写入字段，编码只在新增时提交，硬件码保留四位文本。
export function catalogInput(
  resource: CatalogResource,
  form: FormData,
  item: CatalogItem | undefined,
  productId: string,
) {
  const name = String(form.get("name") ?? "").trim();
  if (!name) return "请填写名称。";
  if (resource === "models" && !productId) return "请选择所属产品。";
  const product = resource === "models" ? { productId } : {};
  if (item) return { name, ...product };
  const code = String(form.get("code") ?? "").trim();
  if (!code) return "请填写编码。";
  if (resource === "hardware" && !/^[0-9a-f]{4}$/i.test(code)) {
    return "请输入四位十六进制硬件码，例如 00AF。";
  }
  return {
    name,
    ...product,
    code: resource === "hardware" ? code.toUpperCase() : code,
    enabled: form.has("enabled"),
  };
}

// 新建可显式选择启用，编辑只能修改名称和型号所属产品。
export function CatalogFields({
  resource,
  item,
}: {
  resource: CatalogResource;
  item?: CatalogItem;
}) {
  const hardware = resource === "hardware";
  return (
    <>
      <Field
        label="编码"
        hint={item ? "创建后不可修改" : hardware ? "四位十六进制字符，例如 00AF" : undefined}
      >
        {item ? (
          <input readOnly value={item.code} />
        ) : (
          <input
            name="code"
            required
            maxLength={hardware ? 4 : 64}
            pattern={hardware ? "[0-9a-fA-F]{4}" : undefined}
            spellCheck={false}
            autoComplete="off"
          />
        )}
      </Field>
      <Field label="名称">
        <input name="name" required maxLength={100} defaultValue={item?.name} />
      </Field>
      {!item && (
        <label className="device-catalog-toggle">
          <input name="enabled" type="checkbox" />
          创建后启用
        </label>
      )}
    </>
  );
}

// 筛选可选全部产品，编辑只提供启用产品和当前型号原所属产品。
interface ProductPickerProps {
  profile: Profile;
  value: string;
  onChange: (id: string) => void;
  current?: { id: string; enabled: boolean; name?: string };
  filter?: boolean;
}

// 型号表格和筛选下拉共用初始产品列表，能显示已查得的产品名称。
export function productOptions(profile: Profile, filter: boolean, keyword = "") {
  return queryOptions({
    queryKey: ["device-catalog", accessKey(profile), "product-options", filter, keyword],
    // 候选列表在读请求取消时停止网络访问。
    queryFn: async ({ signal }) => {
      await beforeRead(signal);
      return getCatalog(
        "products",
        { keyword, enabled: filter ? undefined : true, pageSize: 100 },
        signal,
      );
    },
  });
}

// 搜索从服务端查找更多产品，缩小范围不会清除当前选择。
export function ProductPicker({
  profile,
  value,
  onChange,
  current,
  filter = false,
}: ProductPickerProps) {
  const active = usePaneActive();
  const [text, setText] = useState("");
  const [keyword, setKeyword] = useState("");
  const [selected, setSelected] = useState<CatalogItem>();
  const products = useQuery({
    ...productOptions(profile, filter, keyword),
    enabled: active,
  });
  const items = products.data?.items ?? [];
  const hasSelected = items.some(
    // 保留搜索结果中已存在的选择，避免重复选项。
    (item) => item.id === value,
  );
  const selectedLabel =
    selected?.id === value
      ? selected.name
      : (current?.id === value && current.name) || `产品 #${value}`;

  // 搜索产品的回车只更新候选列表，避免触发编辑表单提交。
  function search() {
    const next = text.trim();
    if (next === keyword) void products.refetch();
    else setKeyword(next);
  }

  return (
    <div className="device-catalog-product-picker">
      <Field
        label="所属产品"
        hint={
          current?.enabled === false && value === current.id
            ? "当前产品已停用。可保留归属并修改型号名称。"
            : undefined
        }
      >
        <select
          value={value}
          required={!filter}
          className="id-control"
          onChange={
            // 原所属产品在停用状态下仍可选择，以允许只改名称。
            (event) => {
              const id = event.currentTarget.value;
              setSelected(
                items.find(
                  // 缓存被选产品的名称以跨搜索保留选项。
                  (choice) => choice.id === id,
                ),
              );
              onChange(id);
            }
          }
        >
          <option value="">{filter ? "全部产品" : "请选择产品"}</option>
          {!!current &&
            current.id !== value &&
            !items.some(
              // 允许改回原所属产品，无需重新绑定。
              (item) => item.id === current.id,
            ) && (
              <option value={current.id}>
                {current.name || `产品 #${current.id}`}
                {current.enabled ? "" : "（已停用）"}
              </option>
            )}
          {value && !hasSelected && (
            <option value={value}>
              {selectedLabel}
              {current?.id === value && !current.enabled ? "（已停用）" : ""}
            </option>
          )}
          {items.map(
            // 名称相同的产品用编码区分。
            (item) => (
              <option key={item.id} value={item.id}>
                {item.name} · {item.code}
                {item.enabled ? "" : "（已停用）"}
              </option>
            ),
          )}
        </select>
      </Field>
      <div className="device-catalog-product-search">
        <SearchInput
          placeholder="搜索产品编码或名称"
          maxLength={128}
          value={text}
          onChange={
            // 输入词与当前已提交的产品检索分开。
            (event) => setText(event.currentTarget.value)
          }
          onKeyDown={
            // 支持键盘检索，并保留输入法的回车选字。
            (event) => {
              if (event.key !== "Enter" || event.nativeEvent.isComposing) return;
              event.preventDefault();
              search();
            }
          }
        />
        <Button onClick={search} busy={products.isFetching}>
          找产品
        </Button>
      </div>
      {products.data && products.data.total > items.length && (
        <small className="id-muted">共 {products.data.total} 个产品，请搜索以缩小范围。</small>
      )}
      {!!keyword && products.data?.total === 0 && (
        <small className="id-muted">没有匹配的产品。</small>
      )}
      <Feedback error={products.error} />
    </div>
  );
}

// 编辑器在用户关窗前保留草稿，提交成功后由目录统一刷新相关列表。
interface CatalogEditorProps {
  panel: CatalogPanel;
  profile: Profile;
  resource: CatalogResource;
  label: string;
  productName?: string;
  close: () => void;
  done: (message: string) => void;
}

// 启停显示具体影响。写入结果不明确时锁定当次提交，关闭后可刷新核对。
export function CatalogEditor({
  panel,
  profile,
  resource,
  label,
  productName,
  close,
  done,
}: CatalogEditorProps) {
  const form = useTabForm();
  const { item, kind } = panel;
  const product = modelProduct(item);
  const [productId, setProductId] = useState(product?.id ?? "");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [hint, setHint] = useState("");
  const lock = useRef(false);
  useTabGuard(productId !== (product?.id ?? ""), busy);
  const disabling = kind === "status" && item.enabled;
  const operation =
    kind === "create" ? "新增" : kind === "edit" ? "编辑" : disabling ? "停用" : "启用";
  const uncertain =
    error != null &&
    (!(error instanceof ApiError) ||
      error.status >= 500 ||
      ["timeout", "network", "invalid"].includes(error.kind));

  // 每次提交只发一个网关写请求，成功后释放抽屉。
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (lock.current || uncertain) return;
    setHint("");
    setError(undefined);
    lock.current = true;
    setBusy(true);
    try {
      if (kind === "status") {
        await setCatalogItemStatus(resource, item.id, !item.enabled);
      } else {
        const body = catalogInput(resource, new FormData(event.currentTarget), item, productId);
        if (typeof body === "string") {
          setHint(body);
          return;
        }
        if ("code" in body && body.code !== undefined) await createCatalogItem(resource, body);
        else if (item) await updateCatalogItem(resource, item.id, body);
      }
      done(
        kind === "status"
          ? `已${operation}「${item.name}」。`
          : label + (item ? "已更新。" : "已创建。"),
      );
    } catch (failure) {
      setError(failure);
    } finally {
      lock.current = false;
      setBusy(false);
    }
  }

  return (
    <Drawer
      title={operation + label}
      description={item?.name}
      busy={busy}
      onClose={close}
      footer={
        <>
          <Button onClick={close} disabled={busy}>
            {uncertain ? "关闭并核对" : "取消"}
          </Button>
          <Button
            type="submit"
            form={form.id}
            busy={busy}
            disabled={uncertain}
            variant={disabling ? "danger" : "primary"}
          >
            {kind === "status" ? `确认${operation}` : kind === "create" ? "创建" : "保存"}
          </Button>
        </>
      }
    >
      <form {...form} onSubmit={submit} className="id-stack">
        {kind === "status" ? (
          <>
            <code className="id-code">{item.code}</code>
            <Notice tone={disabling ? "warning" : "info"}>
              {disabling
                ? resource === "products"
                  ? "停用后不能新增或移入型号，旗下型号将暂停用于新绑定，现有型号开关和设备档案保留。"
                  : resource === "models"
                    ? "停用后该型号不能用于新绑定，现有设备档案保留。"
                    : "停用后该硬件码不再用于新的适配配置，设备已上报的硬件码保留。"
                : resource === "products"
                  ? "启用后可新增或移入型号，旗下型号仍按各自开关生效。"
                  : "启用后，该目录项可用于后续配置。"}
            </Notice>
          </>
        ) : (
          <fieldset className="id-stack" disabled={busy || uncertain}>
            <CatalogFields resource={resource} item={item} />
            {resource === "models" && (
              <ProductPicker
                profile={profile}
                value={productId}
                onChange={setProductId}
                current={product && { ...product, name: productName }}
              />
            )}
          </fieldset>
        )}
        {hint && <Notice tone="warning">{hint}</Notice>}
        <Feedback error={error} write />
      </form>
    </Drawer>
  );
}
