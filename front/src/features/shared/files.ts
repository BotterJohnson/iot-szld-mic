import { ApiError } from "@/api/session";

// 浏览器只下载内存中的文件，不导航到外部地址。
export function download(name: string, blob: Blob) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = name.replace(/[\\/]/g, "_");
  anchor.click();
  // 等浏览器接管本次下载后释放短期对象地址。
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

// 摘要针对文件原始字节计算，使用浏览器内建 SHA-256。
async function digest(bytes: ArrayBuffer) {
  const hash = new Uint8Array(await crypto.subtle.digest("SHA-256", bytes));
  return Array.from(
    hash,
    // 每个字节固定两位十六进制。
    (byte) => byte.toString(16).padStart(2, "0"),
  ).join("");
}

// 私有附件和固件均限制原文大小，分块转换以避免大数组展开溢出。
export async function prepareFile(file: File) {
  if (!file.size || file.size > 2097152)
    throw new ApiError("business", "请选择非空且不超过 2 MiB 的文件", 400);
  const raw = await file.arrayBuffer();
  const bytes = new Uint8Array(raw);
  let binary = "";
  for (let i = 0; i < bytes.length; i += 16384)
    binary += String.fromCharCode(...bytes.subarray(i, i + 16384));
  return { name: file.name, contentBase64: btoa(binary), sha256: await digest(raw) };
}

// 下载前按文件记录核验内容，不把陌生类型以内联 HTML 方式打开。
export async function checkedBlob(content: string, expected: string, mime: string) {
  const binary = atob(content);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
  if ((await digest(bytes.buffer)) !== expected.toLowerCase())
    throw new ApiError("invalid", "文件内容校验失败，已停止下载");
  return new Blob([bytes], { type: mime });
}
