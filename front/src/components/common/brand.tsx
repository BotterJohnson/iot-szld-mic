// 通用品牌入口，在收起的侧栏里保留图标与可读名称。
export function Brand({ compact = false }: { compact?: boolean }) {
  return (
    <div className="brand">
      <img alt={compact ? "设备云管理平台" : ""} src="/device-cloud.svg" width="36" height="36" />
      {!compact && (
        <span className="brand-name">
          <strong>DeviceCloud</strong>
          <span>设备云管理平台</span>
        </span>
      )}
    </div>
  );
}
