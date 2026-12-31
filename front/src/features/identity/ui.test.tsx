import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import { ApiError } from "../../api/session";
import {
  Badge,
  Button,
  ClientSwitch,
  Drawer,
  Feedback,
  Field,
  PageHeading,
  Pagination,
  SearchInput,
  StatusFilter,
  Table,
} from "./ui";

// 管理页只保留一个主标题，切换端和筛选状态均有可读选中态。
it("按当前客户端和当前状态展示页头与筛选", () => {
  // 静态渲染不触发切换。
  const noop = () => undefined;
  const html = renderToStaticMarkup(
    <>
      <PageHeading title="角色管理" actions={<Button>添加角色</Button>}>
        <ClientSwitch client="mini" onChange={noop} />
      </PageHeading>
      <StatusFilter label="角色状态" value="enabled" onChange={noop}>
        <option value="">全部状态</option>
        <option value="enabled">已启用</option>
      </StatusFilter>
    </>,
  );
  expect(html).toContain("<h1>角色管理</h1>");
  expect(html).toContain("添加角色");
  expect(html.match(/<button[^>]*aria-pressed="(true|false)"/g)).toEqual([
    expect.stringContaining('aria-pressed="false"'),
    expect.stringContaining('aria-pressed="true"'),
  ]);
  expect(html).toMatch(/<select[^>]*aria-label="角色状态"/);
  expect(html).toMatch(/<option[^>]*selected="">已启用/);
});

// 写入结果无法确定时要求核对，保留追踪号，不展示客户端异常详情。
it("区分提交未确认、明确拒绝和取消查询", () => {
  const trace = "abcde12345abcde12345abcde1234500";
  for (const error of [
    new ApiError("timeout", "超时"),
    new ApiError("network", "断网"),
    new ApiError("invalid", "响应异常", 200),
    new ApiError("http", "网关异常", 502, 1, trace),
  ]) {
    const html = renderToStaticMarkup(<Feedback error={error} write />);
    expect(html).toContain("结果未确认，请刷新核对");
    expect(html).toContain(error.message);
    if (error.traceId) expect(html).toContain(trace);
    expect(renderToStaticMarkup(<Feedback error={error} />)).not.toContain("结果未确认");
  }
  const rejected = renderToStaticMarkup(
    <Feedback error={new ApiError("http", "无权限", 403)} write />,
  );
  expect(rejected).toContain("无权限");
  expect(rejected).not.toContain("追踪号");
  expect(rejected).not.toContain("结果未确认");
  expect(renderToStaticMarkup(<Feedback error={new ApiError("cancelled", "取消")} />)).toBe("");
  expect(renderToStaticMarkup(<Feedback error={null} />)).toBe("");
  expect(renderToStaticMarkup(<Feedback error={new Error("私有细节")} />)).not.toContain(
    "私有细节",
  );
});

// 列表查询保留旧行，首次加载和无结果分开展示，翻页在首尾或请求中禁用。
it("列表播报查询状态并限制可用页码", () => {
  const table = { label: "账号列表", headers: ["账号", "操作"] };
  expect(
    renderToStaticMarkup(
      <Table {...table} loading>
        {[]}
      </Table>,
    ),
  ).toContain("正在加载");
  const empty = renderToStaticMarkup(
    <Table {...table} empty="无匹配账号">
      {false}
    </Table>,
  );
  expect(empty).toContain("无匹配账号");
  expect(empty).toContain('colSpan="2"');
  const refreshing = renderToStaticMarkup(
    <Table {...table} loading>
      <tr>
        <td>小李</td>
        <td>查看</td>
      </tr>
    </Table>,
  );
  expect(refreshing).toContain('aria-busy="true"');
  expect(refreshing).toContain("小李");
  expect(refreshing).not.toContain("暂无数据");
  // 服务端页码从一开始，最后一页不足整页时也可以返回。
  function pagination(page: number, disabled = false) {
    return renderToStaticMarkup(
      <Pagination
        page={page}
        pageSize={10}
        total={11}
        disabled={disabled}
        onChange={
          // 静态渲染不触发翻页。
          () => undefined
        }
      />,
    ).match(/<button[^>]*aria-label="(?:上一页|下一页)"[^>]*>/g);
  }
  expect(pagination(1)?.[0]).toContain(' disabled=""');
  expect(pagination(1)?.[1]).not.toContain(' disabled=""');
  expect(pagination(2)?.[0]).not.toContain(' disabled=""');
  expect(pagination(2)?.[1]).toContain(' disabled=""');
  expect(pagination(1, true)?.[1]).toContain(' disabled=""');
});

// 服务端数量再大，数字页码仍只展示当前页附近的有限窗口。
it("提供可直达的页码、总量单位和受控的每页条数", () => {
  // 静态渲染不实际请求分页。
  const noop = () => undefined;
  const html = renderToStaticMarkup(
    <Pagination
      page={23}
      pageSize={20}
      unit="位用户"
      total={9000}
      onPageSizeChange={noop}
      onChange={noop}
      disabled
    />,
  );
  expect(html).toContain("共 9000 位用户");
  expect(html).toMatch(/<select[^>]*aria-label="每页条数"[^>]*disabled/);
  expect(html).toMatch(/<option[^>]*selected="">20 条 \/ 页/);
  expect(html).toMatch(/<button[^>]*aria-current="page"[^>]*>23<\/button>/);
  expect(html).toContain(">24</button>");
  expect(html).not.toContain(">34</button>");
  expect(html.match(/<button[^>]*disabled/g)).toHaveLength(7);
});

// 操作按钮默认不提交表单，显式提交按钮在忙碌期间不可重复点击。
it("保留控件的原生语义和状态文字", () => {
  const html = renderToStaticMarkup(
    <form>
      <Field label="账号" hint="必填">
        <input required id="account" />
      </Field>
      <SearchInput placeholder="搜索账号" />
      <Badge tone="success">已启用</Badge>
      <Button>取消</Button>
      <Button type="submit" busy>
        提交
      </Button>
    </form>,
  );
  expect(html).toContain('aria-label="搜索账号"');
  expect(html).toContain("已启用");
  expect(html).toContain('for="account"');
  expect(html).toContain('aria-describedby="');
  expect(html).toMatch(/<label[^>]*>.*账号.*<input required.*<\/label>/);
  const buttons = html.match(/<button[^>]*>/g);
  expect(buttons?.[0]).toContain('type="button"');
  expect(buttons?.[0]).not.toContain(' disabled=""');
  expect(buttons?.[1]).toContain('type="submit"');
  expect(buttons?.[1]).toContain(' disabled=""');
  expect(buttons?.[1]).toContain('aria-busy="true"');
});

// 详情抽屉应在页面内保留自身语义、关闭按钮和表单，不得默认锁住整个文档。
it("业务抽屉允许工作区切换标签并保留编辑草稿", () => {
  const html = renderToStaticMarkup(
    <Drawer
      title="修改角色"
      description="角色说明"
      busy
      onClose={
        // 静态检查不执行关闭。
        () => undefined
      }
    >
      <input defaultValue="角色草稿" />
    </Drawer>,
  );
  expect(html).toContain("修改角色");
  expect(html).toContain("角色说明");
  expect(html).toContain('value="角色草稿"');
  expect(html).toContain("关闭面板");
  expect(html).toContain('aria-busy="true"');
  expect(html).not.toContain('aria-modal="true"');
});
