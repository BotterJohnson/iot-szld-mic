import { ArrowRight, ScanLine } from "lucide-react";
import { useId, useState } from "react";
import {
  createFleetDevice,
  type FleetDevice,
  type FleetFields,
  type FleetPreview,
  getFleetCode,
  previewFleetModel,
  scanFleetCode,
  updateFleetDevice,
} from "@/api/business/fleet";
import { getCatalog } from "@/api/catalog";
import { validId } from "@/api/id";
import { field, useAccess, useRead } from "../shared/data";
import {
  Badge,
  Button,
  Drawer,
  Editor,
  Entry,
  InputError,
  Line,
  Loading,
  Notice,
  Switcher,
} from "../shared/ui";
import { fieldKeys, fieldLabels } from "./fleet-tools";

// 型号候选只读取有权访问的目录，仍允许按主键精确填写其他页的型号。
export function ModelField({
  value,
  onChange,
}: {
  value: string;
  onChange: (value: string) => void;
}) {
  const { can } = useAccess();
  const models = useRead(
    ["device-catalog", "picker", "models"],
    // 只提供启用且产品可用的参考选项。
    (signal) => getCatalog("models", { enabled: true, pageSize: 100 }, signal),
    can("device_catalog.read"),
  );
  const list = useId();
  return (
    <>
      <Entry
        name="modelId"
        label="型号编号"
        list={list}
        placeholder="留空表示不绑定型号"
        value={value}
        onChange={
          // 更换目标使之前的预览立即失效。
          (e) => onChange(e.target.value)
        }
      />
      <datalist id={list}>
        {models.data?.items.map(
          // 已停用的上级产品不允许建立新绑定。
          (m) =>
            m.productEnabled ? (
              <option key={m.id} value={m.id}>
                {m.name} · {m.code}
              </option>
            ) : null,
        )}
      </datalist>
      {models.error && <Loading query={models} />}
    </>
  );
}

// 新增使用完整必填项，编辑仅提交差异，型号切换必须确认能力预览。
export function AssetEditor({ asset, close }: { asset?: FleetDevice; close: () => void }) {
  const [model, setModel] = useState(asset?.modelId ?? "");
  const [preview, setPreview] = useState<FleetPreview>();
  const needPreview = !!asset && model.trim() !== (asset.modelId ?? "") && !preview;
  // 只比较经过 trim 的实际字段，空串仅用于显式清空可选值。
  async function save(data: FormData) {
    const fields: FleetFields = {};
    for (const key of fieldKeys) {
      const value = field(data, key);
      if (value !== (asset?.[key] ?? "")) fields[key] = value;
    }
    if (fields.modelId && !validId(fields.modelId)) throw new InputError("请填写有效的型号编号");
    if (!Object.keys(fields).length) throw new InputError("尚未修改任何档案字段");
    if (!asset) return createFleetDevice({ fields });
    if (needPreview) {
      setPreview(await previewFleetModel({ id: asset.id, modelId: model.trim() }));
      return;
    }
    try {
      return await updateFleetDevice({ id: asset.id, fields, confirmation: preview?.confirmation });
    } catch (error) {
      setPreview(undefined);
      throw error;
    }
  }
  return (
    <Editor
      title={asset ? "编辑档案" : "新建设备"}
      description={asset ? "仅保存发生变化的字段。" : "通信编号和 SN 独立判重，建档后待激活。"}
      onClose={close}
      submit={needPreview ? "预览变更" : preview ? "确认保存" : "保存"}
      onSave={save}
      refresh={needPreview ? undefined : "devices"}
      onSaved={
        // 展示预览后保持原有表单内容。
        () => {
          if (!needPreview) close();
        }
      }
    >
      <div className="id-grid">
        {fieldKeys.map(
          // 允许清空未绑定的字段，业务编号始终按文本录入。
          (key) =>
            key === "modelId" ? (
              <ModelField
                key={key}
                value={model}
                onChange={
                  // 修改型号后需要重新核验。
                  (value) => {
                    setModel(value);
                    setPreview(undefined);
                  }
                }
              />
            ) : (
              <Entry
                key={key}
                name={key}
                label={fieldLabels[key]}
                defaultValue={asset?.[key]}
                required={
                  (key === "deviceNo" || key === "name") && (!asset || asset[key] !== undefined)
                }
                maxLength={
                  key === "deviceNo" || key === "sn" ? 256 : key === "languageCode" ? 64 : 128
                }
              />
            ),
        )}
      </div>
      {preview && (
        <section className="biz-inset biz-section">
          <h3>
            能力变化 · {asset?.modelId || "未绑定"} → {model || "解除绑定"}
          </h3>
          {!preview.items.length && <p>没有受影响的能力</p>}
          {preview.items.map(
            // 逐项呈现真实生效值，并标记已有单机例外。
            (item) => (
              <div className="biz-row" key={item.id}>
                <span>{item.name}</span>
                <div className="id-row">
                  {item.override !== undefined && <Badge>单机例外</Badge>}
                  {item.before ? "开" : "关"}
                  <ArrowRight size={14} />
                  <Badge tone={item.after ? "success" : "neutral"}>
                    {item.after ? "开" : "关"}
                  </Badge>
                </div>
              </div>
            ),
          )}
        </section>
      )}
    </Editor>
  );
}

// 扫码枪输入和复制的二维码文本都通过网关精确匹配，结果不写入地址栏。
export function ScanDevice({ close }: { close: () => void }) {
  const [payload, setPayload] = useState("");
  const query = useRead(
    ["devices", "scan", payload],
    // 下一次扫码取消前一次检索。
    (signal) => scanFleetCode({ payload }, signal),
    !!payload,
  );
  return (
    <Drawer title="扫码查档" onClose={close}>
      <div className="id-stack">
        <form
          className="id-stack"
          onSubmit={
            // 兼容扫码枪输入后的回车。
            (e) => {
              e.preventDefault();
              const value = field(new FormData(e.currentTarget), "payload");
              if (value === payload && value) void query.refetch();
              else setPayload(value);
            }
          }
        >
          <Entry
            name="payload"
            label="二维码文本、SN 或通信编号"
            required
            maxLength={1024}
            onChange={
              // 输入变化后不显示上次命中的档案。
              () => setPayload("")
            }
          />
          <Button type="submit" variant="primary" busy={query.isFetching}>
            <ScanLine />
            查找设备
          </Button>
        </form>
        <Loading query={query} />
        {query.data && (
          <div className="biz-block">
            <Line label="设备主键">{query.data.id}</Line>
            <AssetLines asset={query.data} />
          </div>
        )}
      </div>
    </Drawer>
  );
}

// 缺少权限的字段不渲染，已授权的业务标识保留原始文本。
export function AssetLines({ asset }: { asset: FleetDevice }) {
  return fieldKeys.map(
    // 只渲染服务端明确提供的键。
    (key) =>
      asset[key] !== undefined ? (
        <Line key={key} label={fieldLabels[key]}>
          {asset[key]}
        </Line>
      ) : null,
  );
}

// 仅对当前设备可见且有值的标识生成二维码。
export function AssetCode({ asset }: { asset: FleetDevice }) {
  const [preferred, setKey] = useState(asset.sn ? "sn" : "device_no");
  const key = asset.sn && (!asset.deviceNo || preferred === "sn") ? "sn" : "device_no";
  const expected = `fleet:v1:${key}:${key === "sn" ? asset.sn : asset.deviceNo}`;
  const code = useRead(
    ["devices", "code", asset.id, key, asset.sn, asset.deviceNo],
    // 标识类型和设备主键共同决定二维码。
    (signal) => getFleetCode({ id: asset.id, field: key }, signal),
    !!(asset.sn || asset.deviceNo),
  );
  if (!asset.sn && !asset.deviceNo) return <Notice>当前档案没有可生成二维码的标识。</Notice>;
  return (
    <div className="biz-section">
      {asset.sn && asset.deviceNo && (
        <Switcher
          label="标识类型"
          value={key}
          items={[
            ["sn", "SN"],
            ["device_no", "通信编号"],
          ]}
          onChange={setKey}
        />
      )}
      <Loading query={code} />
      {code.data && code.data.payload !== expected && (
        <Notice tone="warning">标识已变化，请重新打开档案核对。</Notice>
      )}
      {code.data?.payload === expected && (
        <div className="biz-inset biz-section">
          <img
            width={220}
            height={220}
            className="mx-auto"
            src={`data:image/png;base64,${code.data.pngBase64}`}
            alt="设备档案二维码"
          />
          <p className="text-center id-code">{code.data.payload}</p>
          <a
            className="text-center text-primary"
            href={`data:image/png;base64,${code.data.pngBase64}`}
            download="设备二维码.png"
          >
            下载二维码
          </a>
        </div>
      )}
    </div>
  );
}
