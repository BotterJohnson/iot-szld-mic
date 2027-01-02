import { Image as ImageIcon, Upload } from "lucide-react";
import { useState } from "react";
import { getRhythmMedia, uploadRhythmMedia } from "@/api/business/media";
import { useAccess, useRead } from "../shared/data";
import { prepareFile } from "../shared/files";
import { Button, Drawer, Editor, Entry, InputError, Line, Loading, Notice } from "../shared/ui";

const imageTypes = ["image/png", "image/jpeg", "image/gif"];

// 查看原文必须有独立授权，只在主动打开面板后读取已核验的图片。
function MediaPreview({ id, close }: { id: string; close: () => void }) {
  const query = useRead(
    ["rhythm-media", id],
    // 使用鉴权读取，传给图片元素的只有受限格式的数据。
    (signal) => getRhythmMedia({ id }, signal),
  );
  const content = query.data;
  return (
    <Drawer title="素材预览" description={`文件编号 ${id}`} onClose={close}>
      <Loading query={query} />
      {content &&
        (imageTypes.includes(content.mime) ? (
          <img
            className="rh-preview"
            src={`data:${content.mime};base64,${content.contentBase64}`}
            alt="律动私有素材"
          />
        ) : (
          <Notice tone="warning">无法预览该文件类型</Notice>
        ))}
    </Drawer>
  );
}

// 素材名称和文件主键没有地址语义，拒绝将历史内容当作外链。
export function MediaLink({ label, id }: { label: string; id?: string }) {
  const { can } = useAccess();
  const [visible, set] = useState(false);
  if (!id || !can("rhythm_media.read") || !/^-?\d+$/.test(id)) return null;
  return (
    <>
      <Button
        variant="link"
        onClick={
          // 部分目录包含多份文件，各自按点击加载。
          () => set(true)
        }
      >
        <ImageIcon />
        {label}
      </Button>
      {visible && (
        <MediaPreview
          id={id}
          close={
            // 卸载后不在不可见面板渲染原文。
            () => set(false)
          }
        />
      )}
    </>
  );
}

// 确认图片和实际大小以后再上传，目录保存仍是独立的一步。
function MediaUpload({ onFile, close }: { onFile: (id: string) => void; close: () => void }) {
  const [file, choose] = useState<File>();
  return (
    <Editor
      title="上传律动素材"
      submit="上传并使用"
      onClose={close}
      disabled={!file}
      onSave={
        // 原始字节限量编码，真实格式和尺寸交由平台服务复核。
        async () => {
          if (!file || !imageTypes.includes(file.type))
            throw new InputError("请选择 PNG、JPEG 或 GIF 图片");
          const { name, contentBase64 } = await prepareFile(file);
          const saved = await uploadRhythmMedia({ name, contentBase64 });
          onFile(saved.id);
        }
      }
    >
      <Notice>新文件将保存到私有文件库，放弃目录修改也会保留该文件。</Notice>
      <Entry
        label="选择图片"
        type="file"
        accept={imageTypes.join(",")}
        hint="单个文件不超过 2 MiB，单边不超过 8192 像素，总像素不超过 1600 万。"
        onChange={
          // 选文件时仅展示大小，不自动上传。
          (e) => choose(e.target.files?.[0])
        }
      />
      {file && <Line label="原文大小">{file.size.toLocaleString()} 字节</Line>}
    </Editor>
  );
}

// 草稿和独立目录共用文件编号输入，上传与查看动作分别检查权限。
export function MediaField({
  label,
  name,
  initial,
}: {
  label: string;
  name: string;
  initial?: string;
}) {
  const { can } = useAccess();
  const [id, change] = useState(initial ?? "");
  const [upload, set] = useState(false);
  return (
    <div className="biz-section">
      <Entry
        label={`${label}文件编号`}
        name={name}
        value={id}
        pattern="-?[0-9]+"
        maxLength={20}
        placeholder="留空清除"
        onChange={
          // 保持主键字符串原样，避免长整数精度损失。
          (e) => change(e.target.value)
        }
      />
      <div className="id-row">
        <MediaLink label="查看" id={id} />
        {can("rhythm_media.write") && (
          <Button
            onClick={
              // 打开单独的上传确认面板。
              () => set(true)
            }
          >
            <Upload />
            上传{label}
          </Button>
        )}
      </div>
      {upload && can("rhythm_media.write") && (
        <MediaUpload
          onFile={change}
          close={
            // 成功后当前输入仅保留已上传的文件主键。
            () => set(false)
          }
        />
      )}
    </div>
  );
}
