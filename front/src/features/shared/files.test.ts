import { expect, it } from "vitest";
import * as binary from "./files";

// 传输使用原始字节，不能对 Base64 文本求摘要。
it("以已知字节核对标准编码、大小和摘要", async () => {
  const result = await binary.prepareFile(new File(["abc"], "demo.bin"));
  expect(result).toEqual({
    name: "demo.bin",
    contentBase64: "YWJj",
    sha256: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
  });
  await expect(binary.checkedBlob("YWJj", result.sha256, "text/plain")).resolves.toMatchObject({
    size: 3,
  });
  await expect(binary.checkedBlob("YWJk", result.sha256, "text/plain")).rejects.toThrow();
});
// 服务器限制为 2 MiB，超限或空内容不能进入上传。
it("读取前阻止空文件和过大的文件", async () => {
  await expect(binary.prepareFile(new File([], "empty"))).rejects.toThrow();
  await expect(
    binary.prepareFile(new File([new Uint8Array(2097153)], "too-large")),
  ).rejects.toThrow();
});
