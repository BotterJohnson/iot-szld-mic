import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Boxes, Cpu, Layers3, Pencil, Plus, RefreshCw } from "lucide-react";
import { type FormEvent, useEffect, useState, useSyncExternalStore } from "react";
import { type CatalogItem, type CatalogResource, getCatalog } from "@/api/catalog";
import { accessKey, type Profile, session } from "@/api/session";
import { usePaneActive } from "@/components/common/workspace-layer";
import {
  Badge,
  Button,
  Feedback,
  Notice,
  PageHeading,
  Pagination,
  SearchInput,
  StatusFilter,
  Table,
} from "../identity/ui";
import { beforeRead } from "../shared/data";
import {
  CatalogEditor,
  type CatalogPanel,
  modelProduct,
  ProductPicker,
  productOptions,
} from "./catalog-editor";
import "./catalog.css";
import { CatalogRules, ModelDefaults } from "./catalog-rules";

const sections = [
  { resource: "products", label: "产品系列", Icon: Layers3 },
  { resource: "models", label: "型号", Icon: Boxes },
  { resource: "hardware", label: "协议硬件码", Icon: Cpu },
] as const;

// 列表使用当前资源的查询条件和服务端分页。
interface Filter {
  keyword: string;
  status: string;
  page: number;
  pageSize: number;
  productId?: string;
}
const initialFilter: Filter = { keyword: "", status: "", page: 1, pageSize: 20 };

// 新增入口与行操作均由 Web 产品目录写权限控制。
export function CatalogCreateAction({
  label,
  canWrite,
  onClick,
}: {
  label: string;
  canWrite: boolean;
  onClick: () => void;
}) {
  if (!canWrite) return null;
  return (
    <Button variant="primary" onClick={onClick}>
      <Plus aria-hidden />
      {`新增${label}`}
    </Button>
  );
}

// 停用产品下的型号可以编辑或停用，重新启用需要先恢复产品。
export function CatalogRowActions({
  item,
  canWrite,
  open,
}: {
  item: CatalogItem;
  canWrite: boolean;
  open: (panel: CatalogPanel) => void;
}) {
  if (!canWrite) return null;
  const blocked = !item.enabled && modelProduct(item)?.enabled === false;
  return (
    <div className="id-table-actions device-catalog-row-actions">
      <Button
        variant="ghost"
        onClick={
          // 使用列表中的精确主键打开编辑面板。
          () => open({ kind: "edit", item })
        }
      >
        <Pencil aria-hidden />
        编辑
      </Button>
      <Button
        variant="ghost"
        disabled={blocked}
        title={blocked ? "请先启用所属产品" : undefined}
        onClick={
          // 先显示启停影响，等待用户确认后再写入。
          () => open({ kind: "status", item })
        }
      >
        {item.enabled ? "停用" : "启用"}
      </Button>
    </div>
  );
}

// 读权限丢失时卸载整个目录，防止沿用旧身份的列表或打开的编辑框。
export default function Catalog() {
  const state = useSyncExternalStore(session.subscribe, session.getSnapshot);
  if (
    state.status !== "authenticated" ||
    !state.profile.permissions.includes("device_catalog.read")
  )
    return null;
  return <CatalogPage key={accessKey(state.profile)} profile={state.profile} />;
}

// 三个目录各自保留筛选与页码，无写权限时仍可读取列表与状态。
function CatalogPage({ profile }: { profile: Profile }) {
  const active = usePaneActive();
  const queries = useQueryClient();
  const canWrite = profile.permissions.includes("device_catalog.write");
  const [resource, setResource] = useState<CatalogResource>("products");
  const [filters, setFilters] = useState<Partial<Record<CatalogResource, Filter>>>({});
  const filter = filters[resource] ?? initialFilter;
  const [text, setText] = useState("");
  const [panel, setPanel] = useState<CatalogPanel>();
  const [message, setMessage] = useState("");
  const label =
    sections.find(
      // 当前资源取其统一标签，以便表格和抽屉保持一致。
      (section) => section.resource === resource,
    )?.label ?? "产品系列";
  const queryKey = ["device-catalog", accessKey(profile)] as const;
  const list = useQuery({
    queryKey: [...queryKey, resource, filter],
    enabled: active,
    // 资源或筛选切换时取消旧请求，迟到结果不会占据当前表格。
    queryFn: async ({ signal }) => {
      await beforeRead(signal);
      return getCatalog(
        resource,
        {
          keyword: filter.keyword || undefined,
          enabled: filter.status ? filter.status === "enabled" : undefined,
          productId: resource === "models" ? filter.productId || undefined : undefined,
          page: filter.page,
          pageSize: filter.pageSize,
        },
        signal,
      );
    },
  });
  const products = useQuery({
    ...productOptions(profile, true),
    enabled: active && resource === "models",
  });
  const productNames = new Map(
    products.data?.items.map(
      // 接口只提供列表，未包含在候选页中的产品仍以主键标识。
      (product) => [product.id, product.name],
    ),
  );
  const total = list.data?.total;
  // 通过后台编辑或启停使最后一页为空时，回到仍有数据的最后一页。
  useEffect(() => {
    if (total === undefined) return;
    const lastPage = Math.max(1, Math.ceil(total / filter.pageSize));
    if (filter.page <= lastPage) return;
    setFilters(
      // 仅修正当前目录页码，保留其他目录的筛选条件。
      (previous) => ({ ...previous, [resource]: { ...filter, page: lastPage } }),
    );
  }, [total, filter, resource]);

  // 关键词、状态及产品筛选从第一页重新查询。
  function update(next: Partial<Filter>) {
    setMessage("");
    setFilters({ ...filters, [resource]: { ...filter, page: 1, ...next } });
  }
  // 切回资源时恢复已提交的查询，丢弃尚未提交的输入。
  function select(next: CatalogResource) {
    if (next === resource) return;
    setResource(next);
    setText(filters[next]?.keyword ?? "");
    setMessage("");
  }
  // 只在显式搜索时发送编码或名称，空输入清除关键词。
  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const keyword = text.trim();
    if (keyword === filter.keyword && filter.page === 1) {
      setMessage("");
      void list.refetch();
      return;
    }
    update({ keyword });
  }
  // 每次打开抽屉都固定操作目标并清除上一笔消息。
  function open(next: CatalogPanel) {
    setMessage("");
    setPanel(next);
  }
  // 关闭后保持列表页码，刷新核对超时写入或近期的目录变更。
  function close() {
    setPanel(undefined);
    void queries.invalidateQueries({ queryKey });
  }
  // 产品启停影响型号可用性，因此统一使当前身份的目录查询失效。
  function done(result: string) {
    close();
    setMessage(result);
  }
  const filtered = !!(filter.keyword || filter.status || filter.productId);
  const models = resource === "models";
  return (
    <section className="id-page device-catalog" aria-label="产品目录">
      <div className="id-panel">
        <PageHeading
          title="产品目录"
          actions={
            <>
              <CatalogRules />
              <CatalogCreateAction
                label={label}
                canWrite={canWrite}
                onClick={
                  // 新增不依赖当前页是否存在记录。
                  () => open({ kind: "create" })
                }
              />
            </>
          }
        />
        <fieldset className="id-tabs device-catalog-resources" aria-label="目录类别">
          {sections.map(
            // 使用按钮语义和可读名称，支持原生键盘聚焦与激活。
            ({ resource: next, label: name, Icon }) => (
              <button
                key={next}
                type="button"
                aria-pressed={next === resource}
                onClick={
                  // 只切换当前目录，保留其上一次筛选及分页。
                  () => select(next)
                }
              >
                <Icon size={15} aria-hidden />
                {name}
              </button>
            ),
          )}
        </fieldset>
        {message && <Notice tone="success">{message}</Notice>}
        <div className="id-toolbar device-catalog-toolbar">
          <form onSubmit={search} className="device-catalog-search">
            <SearchInput
              placeholder="搜索编码或名称"
              maxLength={128}
              value={text}
              onChange={
                // 保留输入法组合输入，由搜索按钮或回车提交。
                (event) => setText(event.currentTarget.value)
              }
            />
            <Button type="submit">搜索</Button>
          </form>
          <StatusFilter
            value={filter.status}
            onChange={
              // 空选项保留启用和停用记录。
              (status) => update({ status })
            }
          >
            <option value="">全部状态</option>
            <option value="enabled">已启用</option>
            <option value="disabled">已停用</option>
          </StatusFilter>
          <Button
            aria-label="刷新"
            title="刷新"
            busy={list.isFetching}
            onClick={
              // 刷新目录并重读可能已停用的产品候选。
              () => {
                setMessage("");
                void queries.invalidateQueries({ queryKey });
              }
            }
          >
            <RefreshCw aria-hidden />
          </Button>
        </div>
        {models && (
          <ProductPicker
            profile={profile}
            value={filter.productId ?? ""}
            onChange={
              // 型号查询使用所属产品的精确字符串主键。
              (productId) => update({ productId })
            }
            filter
          />
        )}
        {list.error ? (
          <Feedback error={list.error} />
        ) : (
          <Table
            label={label}
            headers={[
              "名称",
              "编码",
              ...(models ? ["所属产品"] : []),
              "状态",
              ...(canWrite || models ? ["操作"] : []),
            ]}
            loading={list.isFetching}
            empty={filtered ? `没有匹配的${label}` : `暂无${label}`}
          >
            {list.data?.items.map(
              // 型号自身开关与产品开关分开显示。
              (item) => {
                const product = modelProduct(item);
                return (
                  <tr key={item.id} aria-selected={panel?.item?.id === item.id}>
                    <td className="device-catalog-name">{item.name}</td>
                    <td>
                      <code className="id-code">{item.code}</code>
                    </td>
                    {models && (
                      <td>
                        {product && (
                          <div className="device-catalog-parent">
                            {productNames.get(product.id) ?? (
                              <code className="id-code">产品 #{product.id}</code>
                            )}
                            {!product.enabled && <Badge tone="warning">产品已停用</Badge>}
                          </div>
                        )}
                      </td>
                    )}
                    <td>
                      <Badge tone={item.enabled ? "success" : "neutral"}>
                        {item.enabled ? "已启用" : "已停用"}
                      </Badge>
                    </td>
                    {(canWrite || models) && (
                      <td>
                        <div className="id-row">
                          {models && <ModelDefaults model={item} />}
                          <CatalogRowActions item={item} canWrite={canWrite} open={open} />
                        </div>
                      </td>
                    )}
                  </tr>
                );
              },
            )}
          </Table>
        )}
        <Pagination
          page={filter.page}
          pageSize={filter.pageSize}
          total={total ?? 0}
          disabled={list.isFetching || !!list.error}
          onChange={
            // 页码由服务端分页读取。
            (page) => update({ page })
          }
          onPageSizeChange={
            // 变更每页条数时重新从首条记录开始。
            (pageSize) => update({ pageSize })
          }
        />
      </div>
      {canWrite && panel && (
        <CatalogEditor
          profile={profile}
          panel={panel}
          resource={resource}
          label={label}
          productName={productNames.get(modelProduct(panel.item)?.id ?? "")}
          close={close}
          done={done}
        />
      )}
    </section>
  );
}
