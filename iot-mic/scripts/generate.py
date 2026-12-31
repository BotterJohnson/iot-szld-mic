"""本地代码生成入口。只读开发库元数据，在临时 PostgreSQL 中适配 goctl。"""
import argparse
import json
import os
from pathlib import Path
import re
import secrets
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
COMPOSE = ["docker", "compose", "--project-directory", str(ROOT.parent/"docker")]
SCHEMAS = ("identity", "device", "rhythm", "platform", "integration", "alert", "assistant")
CATALOG = """
BEGIN READ ONLY;
SELECT json_build_array(n.nspname,c.relname,a.attname,t.typname,a.attnotnull,
       coalesce(col_description(c.oid,a.attnum),''),
       EXISTS(SELECT FROM pg_constraint k WHERE k.conrelid=c.oid AND k.contype='p'
              AND k.conkey=ARRAY[a.attnum]),a.atthasdef,a.attidentity,a.attgenerated)
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
JOIN pg_attribute a ON a.attrelid=c.oid JOIN pg_type t ON t.oid=a.atttypid
WHERE c.relkind IN ('r','p') AND NOT c.relispartition AND a.attnum>0 AND NOT a.attisdropped
AND n.nspname NOT LIKE 'pg_%' AND n.nspname<>'information_schema'
ORDER BY n.nspname,c.relname,a.attnum;
COMMIT;
"""


# 通过参数列表运行工具，失败时不打印环境变量。
def output(args, sql=None):
    return subprocess.check_output(args, input=sql, text=True, encoding="utf-8").strip()


# 仅允许当前项目的七个模式，裸表名存在歧义时要求指定所属服务。
def select_tables(tables, service, table):
    result = {k: v for k, v in tables.items()
              if (not service or k[0] == service) and (not table or k[1] == table)}
    if not result or (table and len(result) != 1):
        raise ValueError("表不存在或重名，请指定准确的 SERVICE 和 TABLE")
    return result


# 仅修改生成用的列投影。精确小数、数组和扩展类型按 PostgreSQL 文本传输。
def wire_type(kind):
    if kind in ("numeric", "cidr", "_text", "vector", "jsonb", "varchar", "text"):
        return "text"
    if kind in ("int2", "int4", "int8", "bool", "date", "timestamptz"):
        return kind
    raise ValueError(f"请先明确字段映射：{kind}")


# 只复制列定义和独立主键，不复制数据、业务索引、视图或凭证。
def projection(tables):
    sql = ["SET standard_conforming_strings=on;"]
    for schema in sorted({key[0] for key in tables}):
        sql.append(f'CREATE SCHEMA "{schema}";')
    for (schema, name), columns in tables.items():
        fields = []
        for col, kind, required, comment, pk, default, identity, generated in columns:
            if not all(re.fullmatch("[a-z][a-z0-9_]*", x) for x in (name, col)):
                raise ValueError(f"不支持的标识符 {schema}.{name}.{col}")
            if identity or generated or pk != (col == "id") or pk and (kind != "int8" or default):
                raise ValueError(f"请检查雪花主键和生成列 {schema}.{name}.{col}")
            suffix = " PRIMARY KEY" if pk else " NOT NULL" if required else ""
            fields.append(f'"{col}" {wire_type(kind)}{suffix}')
        if not any(c[4] for c in columns):
            raise ValueError(f"{schema}.{name} 缺少独立主键")
        sql.append(f'CREATE TABLE "{schema}"."{name}" ({", ".join(fields)});')
        for col, _, _, comment, *_ in columns:
            safe = " ".join(comment.splitlines()).replace("'", "''")
            sql.append(f"""COMMENT ON COLUMN "{schema}"."{name}"."{col}" IS '{safe}';""")
    return "\n".join(sql)


# 表名以 model 结尾时给行结构加后缀，避免与另一张表的 Model 接口重名。
def row_names(name, code):
    if name.endswith("_model"):
        symbol = "".join(part.capitalize() for part in name.split("_"))
        return re.sub(rf"\b{symbol}\b", symbol+"Row", code)
    return code


# goctl 1.11 只给主状态写 schema。仅补齐契约已有的探活响应，公开和内部各用自己的类型。
def complete_health_responses(spec):
    for item in spec["paths"].values():
        responses = item.get("get", {}).get("responses", {})
        schema = responses.get("200", {}).get("schema", {})
        if schema.get("$ref") not in ("#/definitions/InternalStatus", "#/definitions/OpenStatus"):
            continue
        for status in ("200", "503"):
            if status not in responses:
                continue
            response = responses[status]
            if response.setdefault("schema", schema) != schema:
                continue
            ready = status == "200"
            response.setdefault("examples", {"application/json": {
                "code": 0 if ready else 503,
                "message": "OK" if ready else response["description"],
                "ready": ready,
                "traceId": "0123456789abcdef0123456789abcdef",
            }})


# goctl 1.11 忽略 header 的必填标记，也不生成 Set-Cookie，只补会话契约已有的操作。
def complete_session_docs(spec):
    # 请求由 encoding/json/v2 严格解码，不能在生成的请求字段标签里写 example=。
    for request in ("LoginRequest", "RegisterRequest"):
        fields = spec.get("definitions", {}).get(request, {}).get("properties", {})
        password = "REDACTED-DEMO" if request == "RegisterRequest" else "REDACTED"
        for name, example in (("username", "demo"), ("password", password), ("confirmPassword", password)):
            if name in fields:
                fields[name].setdefault("example", example)
        if "challengeId" in fields and "points" in fields:
            fields["challengeId"]["example"] = "demo-challenge"
            fields["points"].update(minItems=3, maxItems=3, example=[
                {"x": 45, "y": 100}, {"x": 251, "y": 196}, {"x": 152, "y": 105}])
    for item in spec["paths"].values():
        operation = item.get("post", {})
        success = operation.get("responses", {}).get("200", {})
        name = operation.get("operationId")
        if name not in ("authLogin", "authRestore", "authLogout"):
            continue
        for param in operation.get("parameters", []):
            if param.get("in") == "header" and param["name"] == "Cookie":
                param["required"] = True
        # 恢复仅使用请求 Cookie，避免迟到的响应覆盖其他标签页刚建立的会话。
        if name == "authRestore":
            continue
        action = "清除" if name == "authLogout" else "设置"
        success.setdefault("headers", {})["Set-Cookie"] = {
            "type": "string", "description": action+" HttpOnly 的 iot_session。"}


# 从管理端成功响应提取公共字段，只补已有错误状态。Swagger 2.0 用 x-nullable 和示例说明空数据。
def complete_business_errors(spec):
    for path, item in spec["paths"].items():
        media = path == "/media/avatars/{token}"
        if not path.startswith("/api/v1/") and not media:
            continue
        for method, operation in item.items():
            if not isinstance(operation, dict):
                continue
            responses = operation.get("responses", {})
            ref = responses.get("200", {}).get("schema", {}).get("$ref", "")
            if media and method == "get" and "200" in responses and "image/jpeg" in operation.get("produces", []):
                # 资源成功响应是原图，错误仍使用头像业务的公共 JSON 结构。
                responses["200"]["schema"] = {"type": "file"}
                ref = "#/definitions/AvatarLinkResponse"
            result = spec.get("definitions", {}).get(ref.removeprefix("#/definitions/"), {})
            fields = result.get("properties", {})
            if set(fields) != {"code", "message", "data", "traceId"}:
                continue
            for status, response in responses.items():
                # MaxBytesHandler 在业务处理前直接写 413，无 JSON 正文。
                if status == "413" and "multipart/form-data" in operation.get("consumes", []):
                    continue
                if not re.fullmatch("[45][0-9]{2}", status) or "schema" in response:
                    continue
                spec["definitions"].setdefault("BusinessError", {
                    "type": "object", "required": list(fields),
                    "properties": {
                        "code": {"type": fields["code"]["type"]},
                        "message": {"type": fields["message"]["type"]},
                        "traceId": fields["traceId"],
                        "data": {"type": "object", "x-nullable": True, "description": "失败时固定为 null。"},
                    },
                })
                response["schema"] = {"$ref": "#/definitions/BusinessError"}
                response.setdefault("examples", {"application/json": {
                    "code": int(status), "message": response["description"], "data": None,
                    "traceId": "0123456789abcdef0123456789abcdef",
                }})


# goctl 既生成定义又在引用处内联属性，两处的必填清单必须相同。
def correct_required(schema, name, optional):
    if "required" in schema and optional.get(name):
        required = [key for key in schema["required"] if key not in optional[name]]
        if required:
            schema["required"] = required
        else:
            del schema["required"]
    # 快照字段仅在有权时出现，字段存在但没有上报时允许显式 null。
    if name == "DeviceDetailData":
        for field in ("lastHeartbeatAt", "firmwareVersion"):
            if field in schema.get("properties", {}):
                schema["properties"][field]["x-nullable"] = True
    for prop in schema.get("properties", {}).values():
        if "$ref" in prop:
            correct_required(prop, prop.get("$ref", "").removeprefix("#/definitions/"), optional)


# 头像读取直接使用契约的 JSON 链接响应，仅需校正上传文件和查询参数。
def complete_avatar_docs(item):
    upload = item.get("post", {})
    for param in upload.get("parameters", []):
        if param["in"] == "formData" and param["name"] == "file":
            upload["consumes"] = ["multipart/form-data"]
            param["type"] = "file"
            param.pop("items", None)
        if param["name"] == "client":
            param["in"] = "query"


# goctl 1.11 不识别 omitempty，且把 DELETE 的查询参数当成表单。只校正管理契约中已生成的字段。
def complete_management_docs(spec):
    optional = {}
    for source in (ROOT/"api/desc").glob("*/*.api"):
        # 管理端将选填 JSON 字段显式标为 omitempty，指针本身不表示可省略。
        for name, body in re.findall(r"(?ms)^type\s+(\w+)\s*\{(.*?)^\}", source.read_text(encoding="utf-8")):
            optional[name] = set(re.findall(r'json:"(\w+),omitempty"', body))
    for name, schema in spec.get("definitions", {}).items():
        correct_required(schema, name, optional)
    for path, item in spec["paths"].items():
        if path in ("/api/v1/account/avatar", "/api/v1/identity/users/{id}/avatar"):
            complete_avatar_docs(item)
        catalog = path.startswith("/api/v1/device-catalog/")
        if not catalog and not path.startswith(("/api/v1/identity/", "/api/v1/fleet/", "/api/v1/devices/",
                                               "/api/v1/device-location/", "/api/v1/ota/", "/api/v1/rhythm/", "/api/v1/platform/")) and path != "/api/v1/devices":
            continue
        for method in ("get", "delete"):
            for param in item.get(method, {}).get("parameters", []):
                if method == "delete" and param["in"] == "formData":
                    param["in"] = "query"
                if param["in"] == "query" and "default" in param:
                    param.pop("required", None)
                # 目录只允许 keyword 是空字符串，选填的布尔值和主键不能显式传空。
                if catalog and param["in"] == "query" and param["name"] != "keyword":
                    param.pop("allowEmptyValue", None)


# 仅在契约内容变化时更新文档，忽略 goctl 每次写入的生成时间。
def save_spec(path, data):
    current = json.loads(data)
    complete_health_responses(current)
    complete_session_docs(current)
    complete_management_docs(current)
    complete_business_errors(current)
    data = json.dumps(current, ensure_ascii=False, indent=2).encode("utf-8")
    current.pop("x-date", None)
    if path.exists():
        old = json.loads(path.read_bytes())
        old.pop("x-date", None)
        if old == current:
            return
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(data)


# 只更新带生成标记的文件，已有扩展和公共定义始终保留。
def publish(src, dst, check=False):
    for file in src.glob("*.go"):
        target = dst/file.name
        if target.exists():
            if not file.name.endswith("_gen.go"):
                continue
            if not target.read_bytes().startswith(b"// Code generated by goctl. DO NOT EDIT."):
                raise ValueError(f"检测到手写文件 {target}")
            if target.read_bytes() == file.read_bytes():
                continue
        if not check:
            dst.mkdir(parents=True, exist_ok=True)
            target.write_bytes(file.read_bytes())


# 复用本地镜像启动一次性实例，随机口令只通过进程环境传递。
def generate_models(service, table):
    rows = output(COMPOSE + ["exec", "-T", "postgres", "sh", "-ec",
        'PGPASSWORD="$POSTGRES_PASSWORD" psql -XqAt -v ON_ERROR_STOP=1 -h 127.0.0.1 -U "$POSTGRES_USER" -d iot_szld_v2'], CATALOG)
    tables = {}
    for line in rows.splitlines():
        schema, name, *column = json.loads(line)
        if schema in SCHEMAS:
            tables.setdefault((schema, name), []).append(column)
    tables = select_tables(tables, service, table)
    ddl = projection(tables)
    image = output(["docker", "inspect", "--format", "{{.Image}}", output(COMPOSE+["ps", "-q", "postgres"])])
    password = secrets.token_hex(24)
    container = subprocess.check_output(["docker", "run", "-d", "--rm", "--pull=never",
        "--tmpfs", "/var/lib/postgresql", "-p", "127.0.0.1::5432", "-e", "POSTGRES_PASSWORD", image],
        env=dict(os.environ, POSTGRES_PASSWORD=password), text=True).strip()
    try:
        port = output(["docker", "port", container, "5432/tcp"]).split(":")[-1]
        for _ in range(60):
            if subprocess.run(["docker", "exec", container, "pg_isready", "-q", "-h", "127.0.0.1", "-U", "postgres"]).returncode == 0:
                break
            time.sleep(.5)
        else:
            raise RuntimeError("临时数据库启动超时")
        output(["docker", "exec", "-i", container, "psql", "-Xq", "-v", "ON_ERROR_STOP=1", "-U", "postgres"], ddl)
        with tempfile.TemporaryDirectory(dir=ROOT) as tmp:
            staged = []
            for schema in sorted({key[0] for key in tables}):
                src = Path(tmp)/schema/"model"
                dst = ROOT/"rpc"/schema/"internal"/"model"
                subprocess.run(["goctl", "model", "pg", "datasource", "--url",
                    f"postgres://postgres@127.0.0.1:{port}/postgres?sslmode=disable",
                    "--schema", schema, "--table", "*", "--dir", src, "--style", "go_zero",
                    "--home", ROOT/"scripts"/"templates"], check=True, env=dict(os.environ, PGPASSWORD=password))
                for (owner, name), columns in tables.items():
                    if owner != schema:
                        continue
                    path = src/f"{name}_model_gen.go"
                    code = path.read_text(encoding="utf-8")
                    if name.endswith("_model"):
                        path.write_text(row_names(name, code), encoding="utf-8", newline="\n")
                        subprocess.run(["gofmt", "-w", path], check=True)
                    if (f'"{owner}"."{name}"' not in code or 'data.Id' not in code or
                            re.findall(r'db:"([^"]+)"', code) != [col[0] for col in columns]):
                        raise ValueError(f"模型与表结构不一致 {owner}.{name}")
                publish(src, dst, check=True)
                staged.append((src, dst))
            subprocess.run(["go", "test", "./"+Path(tmp).name+"/..."], check=True)
            for src, dst in staged:
                publish(src, dst)
            print(f"已生成 {len(tables)} 张表的模型")
    finally:
        output(["docker", "rm", "-f", container])


# 保留原有契约生成流程，分项生成不要求安装无关工具。
def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("target", choices=["gen", "contracts", "model", "api", "rpc", "swagger"])
    parser.add_argument("--service", choices=SCHEMAS)
    parser.add_argument("--table")
    args = parser.parse_args()
    if (args.service or args.table) and args.target != "model":
        parser.error("SERVICE 和 TABLE 仅用于 model")
    os.chdir(ROOT)
    if os.name == "nt":
        os.environ["PATH"] = str(ROOT/".tools/protoc/bin")+os.pathsep+os.environ["PATH"]
    if " 1.11.0 " not in output(["goctl", "--version"]):
        raise RuntimeError("需要 goctl 1.11.0")
    contracts = args.target in ("contracts", "gen")
    if contracts or args.target == "rpc":
        for tool, version in [("protoc", "37.1"), ("protoc-gen-go", "v1.36.12"), ("protoc-gen-go-grpc", "1.6.2")]:
            if output([tool, "--version"]).split()[-1] != version:
                raise RuntimeError(f"需要 {tool} {version}")
    if args.target in ("gen", "model"):
        generate_models(args.service, args.table)
    if contracts or args.target == "rpc":
        for proto in sorted(Path("rpc").glob("*/*.proto")):
            subprocess.run(["goctl", "rpc", "protoc", proto.name, "--go_out=./pb",
                            "--go-grpc_out=./pb", "--zrpc_out=."], cwd=proto.parent, check=True)
    if contracts or args.target == "api":
        subprocess.run(["goctl", "api", "go", "--api", "api/desc/api.api", "--dir", "api"], check=True)
    if contracts or args.target == "swagger":
        for name, audience in [("api", "internal"), ("open", "open")]:
            with tempfile.TemporaryDirectory() as tmp:
                subprocess.run(["goctl", "api", "swagger", "--api", f"api/desc/{name}.api",
                                "--dir", tmp, "--filename", "swagger"], check=True)
                save_spec(Path("swagger")/audience/"swagger.json", (Path(tmp)/"swagger.json").read_bytes())


if __name__ == "__main__":
    main()
