import { Activity, AudioLines, CloudUpload, FolderCog, MapPin, Radio, Wrench } from "lucide-react";
import { useState } from "react";
import type { DeviceAsset } from "@/api/device";
import { RhythmDrawer } from "../rhythm/dispatch";
import { useAccess } from "../shared/data";
import { Shortcut } from "../shared/ui";
import { Archive } from "./archive";
import { Faults } from "./faults";
import { LocationDrawer } from "./location-detail";
import { Commands, Timeline } from "./operations";
import { UpgradeSettings } from "./upgrade";

// 每台设备单独挂载操作面板，切换主键后不保留旧目标和录入内容。
export function DeviceActions({ asset }: { asset: DeviceAsset }) {
  const [panel, setPanel] = useState("");
  const { can } = useAccess();
  const commands = can("device_command.read") || can("device_command.send");
  const faults = can("device_fault.read") || can("device_fault.report");
  // 退出子面板后保留详情和列表焦点。
  function close() {
    setPanel("");
  }
  return (
    <div className="biz-section">
      <div className="biz-overline">设备操作</div>
      <div className="biz-choice-grid">
        <Shortcut
          icon={<FolderCog />}
          title="档案与能力"
          onClick={
            // 当前设备的基础读取权限来自列表授权。
            () => setPanel("archive")
          }
        />
        {can("device_telemetry.read") && (
          <Shortcut
            icon={<Activity />}
            title="运维时间线"
            onClick={
              // 心跳与使用记录各自分权限查询。
              () => setPanel("timeline")
            }
          />
        )}
        {commands && (
          <Shortcut
            icon={<Radio />}
            title="指令与应答"
            onClick={
              // 进入指令核对页时不产生派发。
              () => setPanel("commands")
            }
          />
        )}
        {faults && (
          <Shortcut
            icon={<Wrench />}
            title="故障与维修"
            onClick={
              // 报告与查看故障分别授权。
              () => setPanel("faults")
            }
          />
        )}
        {can("location.read") && (
          <Shortcut
            icon={<MapPin />}
            title="设备定位"
            onClick={
              // 单机计划、日历与历史定位任务。
              () => setPanel("location")
            }
          />
        )}
        {can("rhythm_device.read") && (
          <Shortcut
            icon={<AudioLines />}
            title="设备律动"
            onClick={
              // 读取实际设备可用的已发布目录。
              () => setPanel("rhythm")
            }
          />
        )}
        {can("ota.read") && (
          <Shortcut
            icon={<CloudUpload />}
            title="升级偏好"
            onClick={
              // 单机升级同样需要先预览后放行。
              () => setPanel("ota")
            }
          />
        )}
      </div>
      {panel === "archive" && <Archive id={asset.id} close={close} />}
      {panel === "rhythm" && can("rhythm_device.read") && (
        <RhythmDrawer id={asset.id} enabled={asset.status === "enabled"} close={close} />
      )}
      {panel === "faults" && faults && <Faults id={asset.id} close={close} />}
      {panel === "location" && can("location.read") && (
        <LocationDrawer id={asset.id} close={close} />
      )}
      {panel === "ota" && can("ota.read") && <UpgradeSettings id={asset.id} close={close} />}
      {panel === "timeline" && can("device_telemetry.read") && (
        <Timeline
          id={asset.id}
          close={close}
          onCommands={
            commands
              ? // 从心跳证据直接转到同一台设备的应答核对。
                () => setPanel("commands")
              : undefined
          }
        />
      )}
      {panel === "commands" && commands && (
        <Commands id={asset.id} enabled={asset.status === "enabled"} close={close} />
      )}
    </div>
  );
}
