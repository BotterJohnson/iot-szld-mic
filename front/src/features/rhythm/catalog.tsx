import {
  ArrowUpRight,
  Copy,
  LockKeyhole,
  Plus,
  ScanLine,
  SlidersHorizontal,
  Trash2,
} from "lucide-react";
import { useState } from "react";
import * as api from "@/api/business/drafts";
import { field, terms, useAccess, useRead } from "../shared/data";
import {
  Badge,
  Button,
  Choice,
  Drawer,
  Editor,
  Entry,
  Field,
  InputError,
  Line,
  Loading,
  Notice,
} from "../shared/ui";
import { MediaField, MediaLink } from "./media";
import { editorSegments, Score } from "./score";
import { LevelEditor } from "./segments";

// 编辑目标包含打开时的父子主键，避免切换行后将数据写给另一项。
type Target =
  | { kind: "category"; category?: api.RhythmCategoryView }
  | {
      kind: "revise" | "unlink" | "mode";
      category: api.RhythmCategoryView;
      mode?: api.RhythmModeView;
    }
  | {
      kind: "dropMode" | "rules" | "fit" | "level";
      mode: api.RhythmModeView;
      level?: api.RhythmLevelView;
    }
  | { kind: "dropLevel"; level: api.RhythmLevelView };

// 适配模拟只提交测试条件，省略未知型号，零主键仍需保留。
function FitPreview({
  id,
  mode,
  close,
}: {
  id: string;
  mode: api.RhythmModeView;
  close: () => void;
}) {
  const [test, set] = useState<api.RhythmFitPreview>();
  const preview = useRead(
    ["rhythm", "fit", test],
    // 规则预览不访问真实设备。
    (signal) => api.previewRhythmFit(test ?? { id, modeId: mode.id, capabilities: [] }, signal),
    !!test,
  );
  return (
    <Drawer title="适配预览" description={mode.name} onClose={close}>
      <form
        className="id-stack"
        onChange={
          // 清除过期结果，输入变化后须重新预览。
          () => set(undefined)
        }
        onSubmit={
          // 按接口格式拆成去重后的能力编码。
          (e) => {
            e.preventDefault();
            const data = new FormData(e.currentTarget);
            const next = {
              id,
              modeId: mode.id,
              modelId: field(data, "modelId") || undefined,
              capabilities: terms(field(data, "capabilities")),
            };
            if (test) void preview.refetch();
            else set(next);
          }
        }
      >
        <Entry
          label="模拟型号编号"
          name="modelId"
          pattern="-?[0-9]+"
          placeholder="留空模拟未知型号"
        />
        <Field label="模拟能力">
          <textarea name="capabilities" rows={3} placeholder="用空格或逗号分隔" />
        </Field>
        <Button type="submit" variant="primary" busy={preview.isFetching}>
          开始匹配
        </Button>
        {test && (
          <>
            <Loading query={preview} />
            {preview.data && (
              <Notice tone={preview.data.matched ? "success" : "warning"}>
                <strong>{preview.data.matched ? "符合适配条件" : "未通过适配"}</strong>
                <p>{preview.data.modelMatched ? "型号匹配" : "型号不匹配"}</p>
                {preview.data.missingCapabilities.length > 0 && (
                  <p>缺少能力 · {preview.data.missingCapabilities.join("、")}</p>
                )}
              </Notice>
            )}
          </>
        )}
      </form>
    </Drawer>
  );
}

// 分类、模式、档位各自走对应的动作接口，冻结分类只允许修改关联顺序。
function DraftEditor({ id, target, close }: { id: string; target: Target; close: () => void }) {
  const common = { onClose: close, refresh: "rhythm" };
  switch (target.kind) {
    case "fit":
      return <FitPreview id={id} mode={target.mode} close={close} />;
    case "level":
      return <LevelEditor id={id} modeId={target.mode.id} level={target.level} close={close} />;
    case "rules":
      return (
        <Editor
          {...common}
          title="适配限制"
          description={target.mode.name}
          onSave={
            // 明确传递两个集合，留空时移除该维度限制。
            async (data) => {
              const modelIds = terms(field(data, "modelIds")),
                capabilities = terms(field(data, "capabilities"));
              if (
                modelIds.length > 200 ||
                capabilities.length > 200 ||
                modelIds.some(
                  // 保留带符号的型号主键。
                  (v) => !/^-?\d+$/.test(v),
                )
              )
                throw new InputError("每个清单最多 200 项，型号请填写整数编号");
              await api.setRhythmFit({ id, modeId: target.mode.id, modelIds, capabilities });
            }
          }
        >
          <Notice>用空格或逗号分隔，每项最多 200 个值。留空将清除对应限制。</Notice>
          <Field label="允许的型号编号">
            <textarea rows={4} name="modelIds" defaultValue={target.mode.modelIds.join(" ")} />
          </Field>
          <Field label="必须同时具备的能力">
            <textarea
              rows={4}
              name="capabilities"
              defaultValue={target.mode.capabilities.join(" ")}
            />
          </Field>
        </Editor>
      );
    case "revise":
      return (
        <Editor
          {...common}
          title="创建修订"
          submit="复制为新修订"
          onSave={
            // 仅替换当前草稿内的关联，发布历史不受影响。
            () => api.reviseRhythmCategory({ id, categoryId: target.category.id })
          }
        >
          <p>
            将「{target.category.name}」修订 {target.category.revision} 及其{" "}
            {target.category.modes.length} 个模式复制到当前草稿。复制后可独立修改内容。
          </p>
        </Editor>
      );
    case "unlink":
      return (
        <Editor
          {...common}
          title="移出分类"
          submit="确认移出"
          danger
          onSave={
            // 解除关联不删除其他版本中的分类。
            () => api.removeRhythmCategory({ id, categoryId: target.category.id })
          }
        >
          <p>
            从当前草稿移出「{target.category.name}」及其 {target.category.modes.length}{" "}
            个模式，保留已发布修订。
          </p>
        </Editor>
      );
    case "dropMode":
      return (
        <Editor
          {...common}
          title="移除模式"
          submit="移除模式和档位"
          danger
          onSave={
            // 同时移除当前模式的限制、档位和分段。
            () => api.removeRhythmMode({ id, modeId: target.mode.id })
          }
        >
          <p>
            将移除「{target.mode.name}」的适配限制及全部 {target.mode.levels.length} 个档位和分段。
          </p>
        </Editor>
      );
    case "dropLevel":
      return (
        <Editor
          {...common}
          title="移除档位"
          submit="移除档位和分段"
          danger
          onSave={
            // 按实际档位编号操作，处方号并非唯一主键。
            () => api.removeRhythmLevel({ id, levelId: target.level.id })
          }
        >
          <p>
            将移除「{target.level.name}」及其 {target.level.segments.length} 个分段，共{" "}
            {target.level.totalMinutes} 分钟。
          </p>
        </Editor>
      );
    case "category":
    case "mode": {
      const cat = target.kind === "category",
        item = cat ? target.category : target.mode;
      const frozen = cat && target.category?.frozen;
      return (
        <Editor
          {...common}
          title={frozen ? "调整顺序" : (item ? "编辑" : "新增") + (cat ? "分类" : "模式")}
          onSave={
            // 分类编码不可变，冻结分类只发送目录排序值。
            async (data) => {
              const sortOrder = Number(field(data, "sortOrder"));
              const code = field(data, "code"),
                content = {
                  name: field(data, "name"),
                  nameEn: field(data, "nameEn"),
                  icon: field(data, "icon"),
                };
              if (!cat)
                await api.saveRhythmMode({
                  id,
                  categoryId: target.category.id,
                  modeId: item?.id,
                  code,
                  sortOrder,
                  ...content,
                  background: field(data, "background"),
                });
              else if (item)
                await api.updateRhythmCategory({
                  id,
                  categoryId: item.id,
                  sortOrder,
                  content: frozen ? undefined : content,
                });
              else await api.createRhythmCategory({ id, code, sortOrder, ...content });
            }
          }
        >
          {frozen ? (
            <Line label="冻结分类">{item?.name}</Line>
          ) : (
            <>
              <Entry
                label="中文名"
                name="name"
                maxLength={128}
                defaultValue={item?.name}
                required
              />
              <Entry label="英文名" name="nameEn" maxLength={160} defaultValue={item?.nameEn} />
              <Entry
                label="编码"
                name="code"
                readOnly={cat && !!item}
                maxLength={64}
                defaultValue={item?.code}
                required
              />
              <MediaField label="图标" name="icon" initial={item?.icon} />
              {!cat && (
                <MediaField label="背景" name="background" initial={target.mode?.background} />
              )}
            </>
          )}
          <Entry
            label="顺序"
            name="sortOrder"
            type="number"
            min={-2147483648}
            max={2147483647}
            required
            defaultValue={item?.sortOrder ?? 0}
          />
        </Editor>
      );
    }
  }
}

// 只读目录与可编辑草稿共用选中路径。分类、模式联动时按稳定主键保留上下文。
export function Catalog({
  version,
  readOnly = false,
}: {
  version: api.RhythmVersionDetail;
  readOnly?: boolean;
}) {
  const { can } = useAccess();
  const [categoryId, pickCategory] = useState("");
  const [modeId, pickMode] = useState("");
  const [target, edit] = useState<Target>();
  const category =
    version.categories.find(
      // 找不到原分类时回退到服务端顺序的首项。
      (c) => c.id === categoryId,
    ) ?? version.categories[0];
  const mode =
    category?.modes.find(
      // 模式必须属于选中的分类。
      (m) => m.id === modeId,
    ) ?? category?.modes[0];
  const draft = !readOnly && version.status === "draft" && can("rhythm.write");
  const editable = draft && category && !category.frozen;
  return (
    <div className="biz-section rh-catalog">
      <div className="biz-row">
        <h3>
          分类 <span className="biz-caption">{version.categories.length}</span>
        </h3>
        {draft && (
          <Button
            onClick={
              // 分类始终新增在当前版本。
              () => edit({ kind: "category" })
            }
          >
            <Plus />
            新增分类
          </Button>
        )}
      </div>
      {!category ? (
        <div className="biz-empty">目录中还没有分类</div>
      ) : (
        <>
          <div className="rh-chapters">
            {version.categories.map(
              // 每枚标签显示修订和模式数，冻结状态也用文字标出。
              (c) => (
                <button
                  type="button"
                  key={c.id}
                  aria-pressed={category.id === c.id}
                  onClick={
                    // 切换上级后按新分类重新选择首个模式。
                    () => {
                      pickCategory(c.id);
                      pickMode("");
                    }
                  }
                >
                  <strong>{c.name}</strong>
                  <span>
                    {c.frozen && <LockKeyhole size={12} />}修订 {c.revision} · {c.modes.length}{" "}
                    个模式
                  </span>
                </button>
              ),
            )}
          </div>
          <div className="biz-row">
            <div className="id-row">
              <Badge tone={category.frozen ? "neutral" : "info"}>
                {category.frozen ? "已冻结" : "未冻结"}
              </Badge>
              <span className="biz-caption">
                {category.code}
                {category.nameEn && ` · ${category.nameEn}`}
              </span>
              <MediaLink label="图标" id={category.icon} />
            </div>
            {draft && (
              <div className="id-row">
                {category.frozen && (
                  <Button
                    onClick={
                      // 冻结内容编辑前须复制出自己的修订。
                      () => edit({ kind: "revise", category })
                    }
                  >
                    <Copy />
                    创建修订
                  </Button>
                )}
                <Button
                  variant="ghost"
                  onClick={
                    // 编辑器按冻结标志控制字段。
                    () => edit({ kind: "category", category })
                  }
                >
                  {category.frozen ? "调整顺序" : "编辑分类"}
                </Button>
                <Button
                  variant="ghost"
                  onClick={
                    // 进入解除关联确认。
                    () => edit({ kind: "unlink", category })
                  }
                >
                  移出分类
                </Button>
              </div>
            )}
          </div>
          <div className="biz-row">
            {mode ? (
              <Choice
                label="当前模式"
                value={mode.id}
                onChange={
                  // 模式切换立即刷新档位总览。
                  (e) => pickMode(e.target.value)
                }
              >
                {category.modes.map(
                  // 保留同名模式各自的编码。
                  (m) => (
                    <option key={m.id} value={m.id}>
                      {m.name} · {m.code}
                    </option>
                  ),
                )}
              </Choice>
            ) : (
              <span className="id-muted">分类内还没有模式</span>
            )}
            {editable && (
              <div className="id-row">
                <Button
                  onClick={
                    // 新模式继承分类归属。
                    () => edit({ kind: "mode", category })
                  }
                >
                  <Plus />
                  新增模式
                </Button>
                {mode && (
                  <>
                    <Button
                      onClick={
                        // 修改所选模式及媒体引用。
                        () => edit({ kind: "mode", category, mode })
                      }
                    >
                      编辑模式
                    </Button>
                    <Button
                      title="移除模式"
                      aria-label="移除模式"
                      variant="ghost"
                      onClick={
                        // 展示级联影响范围。
                        () => edit({ kind: "dropMode", mode })
                      }
                    >
                      <Trash2 />
                    </Button>
                  </>
                )}
              </div>
            )}
          </div>
          {mode && (
            <>
              <div className="biz-block biz-section rh-fit">
                <div className="biz-row">
                  <div className="id-row">
                    <SlidersHorizontal size={15} />
                    <h4>适配条件</h4>
                  </div>
                  <div className="id-row">
                    {editable && (
                      <Button
                        variant="ghost"
                        onClick={
                          // 完整编辑型号和能力限制。
                          () => edit({ kind: "rules", mode })
                        }
                      >
                        设置限制
                      </Button>
                    )}
                    <Button
                      onClick={
                        // 已发布或冻结的模式仍可做只读匹配。
                        () => edit({ kind: "fit", mode })
                      }
                    >
                      <ScanLine />
                      适配预览
                    </Button>
                  </div>
                </div>
                <div className="biz-caption">
                  <span>型号 · {mode.modelIds.join("、") || "不限"}</span>
                  <span>能力 · {mode.capabilities.join("、") || "不限"}</span>
                </div>
                {(mode.icon || mode.background) && (
                  <div className="id-row">
                    <MediaLink label="模式图标" id={mode.icon} />
                    <MediaLink label="背景" id={mode.background} />
                  </div>
                )}
              </div>
              <div className="biz-row">
                <h3>
                  档位 <span className="biz-caption">{mode.levels.length}</span>
                </h3>
                {editable && (
                  <Button
                    onClick={
                      // 从所选模式开始独立的分段编辑。
                      () => edit({ kind: "level", mode })
                    }
                  >
                    <Plus />
                    新增档位
                  </Button>
                )}
              </div>
              {!mode.levels.length && <div className="biz-empty">模式内还没有档位</div>}
              {mode.levels.map(
                // 数据区由服务端生成，仅展示并用真实档位主键操作。
                (level) => (
                  <article key={level.id} className="biz-section rh-level">
                    <div className="biz-row">
                      <div className="id-row">
                        <h4>{level.name}</h4>
                        <span className="biz-caption">
                          {level.code} · {level.segments.length} 段
                        </span>
                      </div>
                      <b>{level.totalMinutes} 分钟</b>
                    </div>
                    <Score segments={editorSegments(level.segments)} />
                    <div className="biz-row">
                      <span className="biz-caption">
                        静态原值 {level.staticRate} · 处方号 {level.prescriptionNo}
                      </span>
                      {editable && (
                        <div className="id-row">
                          <Button
                            onClick={
                              // 打开保留完整原始参数的编辑面板。
                              () => edit({ kind: "level", mode, level })
                            }
                          >
                            编辑档位
                            <ArrowUpRight />
                          </Button>
                          <Button
                            variant="ghost"
                            aria-label="移除档位"
                            title="移除档位"
                            onClick={
                              // 展示将被移除的分段数量和总时长。
                              () => edit({ kind: "dropLevel", level })
                            }
                          >
                            <Trash2 />
                          </Button>
                        </div>
                      )}
                    </div>
                    <details>
                      <summary className="biz-caption">分段明细与协议数据</summary>
                      {level.segments.map(
                        // 键盘或读屏用户可逐行核对图中所有分段。
                        (segment) => (
                          <Line key={segment.position} label={`第 ${segment.position} 段`}>
                            {(segment.rateTenths / 10).toFixed(1)} Hz · {segment.durationMinutes}{" "}
                            分钟
                          </Line>
                        ),
                      )}
                      <code>{level.payloadHex || "尚无有效数据区"}</code>
                    </details>
                  </article>
                ),
              )}
            </>
          )}
        </>
      )}
      {target && (target.kind === "fit" || draft) && (
        <DraftEditor
          id={version.id}
          target={target}
          close={
            // 关闭后回到当前目录的选中位置。
            () => edit(undefined)
          }
        />
      )}
    </div>
  );
}
