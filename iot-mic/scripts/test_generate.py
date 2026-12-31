"""生成入口回归测试，只向临时目录写文件。"""
import json
import tempfile
import unittest
from pathlib import Path

import generate


# 校验生成边界和手写扩展的保护规则。
class GenerationTest(unittest.TestCase):
    # 设备表的接口与设备型号行结构体默认同名，单表生成也要稳定消歧。
    def test_row_name(self):
        code = "DeviceModel struct {}\nfunc (*DeviceModelModel) Insert(data *DeviceModel) {}"
        self.assertEqual(generate.row_names("device_model", code),
                         "DeviceModelRow struct {}\nfunc (*DeviceModelModel) Insert(data *DeviceModelRow) {}")

    # Swagger 时间戳变化不能导致无意义的版本差异。
    def test_swagger(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"swagger.json"
            path.write_text('{"x-date": "old", "paths": {}}')
            generate.save_spec(path, b'{"x-date": "new", "paths": {}}')
            self.assertIn("old", path.read_text())
            generate.save_spec(path, b'{"x-date": "new", "paths": {"/new": {}}}')
            self.assertIn("/new", path.read_text())

    # 严格 JSON 解码不能识别 goctl 的示例标签，登录示例只进入文档。
    def test_login_example(self):
        spec = {"paths": {}, "definitions": {"LoginRequest": {
            "properties": {"username": {"type": "string"}, "password": {"type": "string"}},
        }}}
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"swagger.json"
            generate.save_spec(path, json.dumps(spec).encode())
            fields = json.loads(path.read_bytes())["definitions"]["LoginRequest"]["properties"]
            self.assertEqual(fields["password"].get("example"), "REDACTED")
            self.assertEqual(fields["username"].get("example"), "demo")

    # 注册示例只显示脱敏账号及两次相同的占位密码，不能写入会话 Cookie。
    def test_register_example(self):
        fields = {name: {"type": "string"} for name in ("username", "password", "confirmPassword")}
        operation = {"operationId": "authRegister", "responses": {"200": {"schema": {"$ref": "#/definitions/RegisterResponse"}}}}
        generate.complete_session_docs({"paths": {"/register": {"post": operation}},
                                        "definitions": {"RegisterRequest": {"properties": fields}}})
        self.assertEqual(fields["username"].get("example"), "demo")
        self.assertEqual(fields["password"].get("example"), "REDACTED-DEMO")
        self.assertEqual(fields["confirmPassword"].get("example"), "REDACTED-DEMO")
        self.assertNotIn("Set-Cookie", operation["responses"]["200"].get("headers", {}))

    # 登录和注册都按顺序提交三次点击，示例采用虚构编号和坐标。
    def test_captcha_inputs(self):
        for name in ("LoginRequest", "RegisterRequest"):
            fields = {"challengeId": {"type": "string"}, "points": {"type": "array"}}
            generate.complete_session_docs({"paths": {}, "definitions": {name: {"properties": fields}}})
            self.assertTrue(fields["challengeId"].get("example"))
            points = fields["points"]
            self.assertEqual((points["minItems"], points["maxItems"]), (3, 3))
            self.assertEqual(len(points["example"]), 3)
            for point in points["example"]:
                self.assertTrue(0 <= point["x"] < 320 and 60 <= point["y"] < 240)

    # 仅补齐管理端会话的 Cookie 约定，不能把可选的访问令牌改为必传。
    def test_session_headers(self):
        cookie = {"in": "header", "name": "Cookie"}
        bearer = {"in": "header", "name": "Authorization"}
        result = {"schema": {"$ref": "#/definitions/LogoutResponse"}}
        operation = {"operationId": "authLogout", "parameters": [cookie, bearer], "responses": {"200": result}}
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"swagger.json"
            generate.save_spec(path, json.dumps({"paths": {"/logout": {"post": operation}}}).encode())
            saved = json.loads(path.read_bytes())["paths"]["/logout"]["post"]
            self.assertTrue(saved["parameters"][0].get("required"))
            self.assertEqual(saved["parameters"][1], bearer)
            header = saved["responses"]["200"]["headers"]["Set-Cookie"]
            self.assertEqual(header["type"], "string")
            self.assertIn("iot_session", header["description"])

    # 恢复和登录返回同一类型，只有登录可以设置会话，迟到的恢复响应不能覆盖其他标签页的账号。
    def test_restore_does_not_write_cookie(self):
        schema = {"$ref": "#/definitions/SessionResponse"}
        login = {"operationId": "authLogin", "responses": {"200": {"schema": schema}}}
        restore = {"operationId": "authRestore", "parameters": [{"in": "header", "name": "Cookie"}],
                   "responses": {"200": {"schema": schema}, "401": {}}}
        generate.complete_session_docs({"paths": {"/login": {"post": login}, "/restore": {"post": restore}}})
        self.assertTrue(restore["parameters"][0].get("required"))
        self.assertIn("Set-Cookie", login["responses"]["200"]["headers"])
        for response in restore["responses"].values():
            self.assertNotIn("Set-Cookie", response.get("headers", {}))

    # 持链读取只在成功时返回图片，失效或不存在时沿用标准 JSON 错误。
    def test_avatar_media(self):
        path = "/media/avatars/{token}"
        operation = {"produces": ["image/jpeg", "image/png", "image/webp", "application/json"],
                     "responses": {"200": {"description": "头像图片"}, "404": {"description": "资源不存在"}}}
        spec = {"paths": {path: {"get": operation}}, "definitions": {
            "AvatarLinkResponse": {"properties": {"code": {"type": "integer"}, "message": {"type": "string"},
                                                  "traceId": {"type": "string"}, "data": {"type": "object"}}}}}
        generate.complete_business_errors(spec)
        self.assertEqual(operation["responses"]["200"].get("schema"), {"type": "file"})
        self.assertEqual(operation["responses"]["404"]["schema"], {"$ref": "#/definitions/BusinessError"})
        self.assertIsNone(operation["responses"]["404"]["examples"]["application/json"]["data"])

    # 读取和上传均返回头像链接，只有上传接收文件，请求体超限由框架直接返回空正文。
    def test_avatar_operations(self):
        user = "/api/v1/identity/users/{id}/avatar"
        link = {"produces": ["application/json"],
                "responses": {"200": {"schema": {"$ref": "#/definitions/AvatarLinkResponse"}},
                              "404": {"description": "资源不存在"}}}
        upload = {"parameters": [{"name": "client", "in": "formData", "type": "string", "required": True},
                                 {"name": "file", "in": "formData", "type": "array", "items": {"type": "integer"}, "required": True}],
                  "responses": {"200": {"schema": {"$ref": "#/definitions/AvatarLinkResponse"}},
                                "413": {"description": "请求体过大"}}}
        spec = {"paths": {user: {"get": link, "post": upload}}, "definitions": {
            "AvatarLinkResponse": {"properties": {"code": {"type": "integer"}, "message": {"type": "string"},
                                                  "traceId": {"type": "string"}, "data": {"type": "object"}}}}}
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"swagger.json"
            generate.save_spec(path, json.dumps(spec).encode())
            saved = json.loads(path.read_bytes())["paths"][user]
        link, upload = saved["get"], saved["post"]
        self.assertEqual(upload["consumes"], ["multipart/form-data"])
        client, file = upload["parameters"]
        self.assertEqual(client["in"], "query")
        self.assertEqual(file, {"name": "file", "in": "formData", "type": "file", "required": True})
        self.assertEqual(link["produces"], ["application/json"])
        for operation in (link, upload):
            self.assertEqual(operation["responses"]["200"]["schema"], {"$ref": "#/definitions/AvatarLinkResponse"})
        self.assertEqual(link["responses"]["404"]["schema"], {"$ref": "#/definitions/BusinessError"})
        self.assertNotIn("schema", upload["responses"]["413"])
        self.assertNotIn("examples", upload["responses"]["413"])

    # 管理接口只按契约标出的可省略字段调整必填项，不能把所有指针都改成选填。
    def test_identity_required_fields(self):
        data = {"paths": {}, "definitions": {
            "UserAdminCreateRequest": {"required": ["client", "username", "mobile", "password", "profile"]},
            "UserAdminStatusRequest": {"required": ["client", "enabled"]},
            "PreviewPermissionRequest": {"required": ["deviceId", "writeFields"]},
            "DeviceAdminOption": {"required": ["id", "sn", "name"]},
            "UserAdminDetailData": {"properties": {"profile": {"$ref": "#/definitions/UserAdminProfile",
                                                                "required": ["realName", "avatarKey"]}}},
        }}
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"swagger.json"
            generate.save_spec(path, json.dumps(data).encode())
            defs = json.loads(path.read_bytes())["definitions"]
            self.assertEqual(defs["UserAdminCreateRequest"]["required"], ["client"])
            self.assertEqual(defs["UserAdminStatusRequest"]["required"], ["client", "enabled"])
            self.assertEqual(defs["PreviewPermissionRequest"]["required"], ["writeFields"])
            self.assertEqual(defs["DeviceAdminOption"]["required"], ["id"])
            self.assertEqual(defs["UserAdminDetailData"]["properties"]["profile"]["required"], ["realName"])

    # 设备授权字段不能标为必填，只有可读但未上报的快照字段允许 null。
    def test_device_query_contract(self):
        props = {"id": {}, "sn": {}, "lastHeartbeatAt": {}, "firmwareVersion": {}}
        page = {"in": "query", "name": "page", "required": True, "default": 1}
        data = {"paths": {"/api/v1/devices": {"get": {"parameters": [page]}}},
                "definitions": {"DeviceDetailData": {"required": list(props), "properties": props},
                                "DeviceSummary": {"required": ["id", "sn"]}}}
        generate.complete_management_docs(data)
        for item in data["definitions"].values():
            self.assertEqual(item["required"], ["id"])
        self.assertFalse(page.get("required"))
        self.assertNotIn("x-nullable", props["sn"])
        for field in ("lastHeartbeatAt", "firmwareVersion"):
            self.assertTrue(props[field]["x-nullable"])

    # 目录分页可省略，布尔值与所属产品筛选提供时不能是空字符串。
    def test_catalog_filters(self):
        for resource in ("products", "models", "hardware"):
            page = {"in": "query", "name": "pageSize", "required": True, "default": 20}
            flag = {"in": "query", "name": "enabled", "allowEmptyValue": True}
            product = {"in": "query", "name": "productId", "allowEmptyValue": True}
            params = [page, flag] + ([product] if resource == "models" else [])
            path = "/api/v1/device-catalog/" + resource
            generate.complete_management_docs({"paths": {path: {"get": {"parameters": params}}}})
            self.assertNotIn("required", page)
            for param in params[1:]:
                self.assertFalse(param.get("allowEmptyValue"))

    # 删除角色从查询参数取入口，列表有默认页码时不要求客户端显式传参。
    def test_identity_query_parameters(self):
        role = "/api/v1/identity/roles/{id}"
        users = "/api/v1/identity/users"
        client = {"in": "formData", "name": "client", "required": True}
        page = {"in": "query", "name": "page", "required": True, "default": 1}
        paths = {role: {"delete": {"parameters": [client]}}, users: {"get": {"parameters": [page]}}}
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"swagger.json"
            generate.save_spec(path, json.dumps({"paths": paths}).encode())
            saved = json.loads(path.read_bytes())["paths"]
            self.assertEqual(saved[role]["delete"]["parameters"][0], {**client, "in": "query"})
            self.assertFalse(saved[users]["get"]["parameters"][0].get("required"))

    # 业务错误不返回成功数据，且不能影响已有的探活响应格式。
    def test_business_error(self):
        operation = {"responses": {
            "200": {"schema": {"$ref": "#/definitions/ProfileResponse"}},
            "401": {"description": "未登录或凭证无效"},
        }}
        spec = {"paths": {"/api/v1/me": {"get": operation}}, "definitions": {
            "ProfileResponse": {"required": ["code", "message", "data", "traceId"], "properties": {
                "code": {"type": "integer"}, "message": {"type": "string", "example": "OK"},
                "traceId": {"type": "string"}, "data": {"$ref": "#/definitions/Profile"},
            }}
        }}
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"swagger.json"
            generate.save_spec(path, json.dumps(spec).encode())
            saved = json.loads(path.read_bytes())
            responses = saved["paths"]["/api/v1/me"]["get"]["responses"]
            self.assertEqual(responses["401"].get("schema"), {"$ref": "#/definitions/BusinessError"})
            example = responses["401"]["examples"]["application/json"]
            self.assertEqual(example["code"], 401)
            self.assertIsNone(example["data"])
            self.assertEqual(example["message"], "未登录或凭证无效")
            self.assertTrue(saved["definitions"]["BusinessError"]["properties"]["data"]["x-nullable"])
            self.assertEqual(saved["definitions"]["ProfileResponse"], spec["definitions"]["ProfileResponse"])

    # 探活失败沿用该入口的响应类型，不能给存活探测或其他业务补造失败契约。
    def test_health_responses(self):
        for name in ("OpenStatus", "InternalStatus", "OtherResult"):
            schema = {"$ref": "#/definitions/"+name}
            live = {"200": {"schema": schema}}
            check = {"200": {"schema": schema}, "503": {"description": "服务暂不可用"}}
            generate.complete_health_responses({"paths": {
                "/live": {"get": {"responses": live}},
                "/check": {"get": {"responses": check}},
            }})
            self.assertEqual(set(live), {"200"})
            if name == "OtherResult":
                self.assertEqual(check, {"200": {"schema": schema}, "503": {"description": "服务暂不可用"}})
                continue
            self.assertEqual(check["503"].get("schema"), schema)
            for status, code, message in [("200", 0, "OK"), ("503", 503, "服务暂不可用")]:
                example = check[status]["examples"]["application/json"]
                self.assertRegex(example.pop("traceId"), "^(?!0{32})[0-9a-f]{32}$")
                self.assertEqual(example, {"code": code, "message": message, "ready": code == 0})

    # 单表匹配必须唯一，拒绝空结果和同名歧义。
    def test_scope(self):
        tables = {("device", "item"): [], ("platform", "item"): []}
        for table in ("item", "missing", "*"):
            with self.assertRaises(ValueError):
                generate.select_tables(tables, None, table)
        self.assertEqual(list(generate.select_tables(tables, "device", "item")), [("device", "item")])

    # 手写文件必须保持原样，生成文件允许更新。
    def test_publish(self):
        with tempfile.TemporaryDirectory() as tmp:
            src, dst = Path(tmp)/"src", Path(tmp)/"dst"
            src.mkdir()
            dst.mkdir()
            for name in ("user_model.go", "user_model_gen.go"):
                (src/name).write_text("// Code generated by goctl. DO NOT EDIT.\nnew")
                (dst/name).write_text("// Code generated by goctl. DO NOT EDIT.\nold")
            generate.publish(src, dst)
            self.assertTrue((dst/"user_model.go").read_text().endswith("old"))
            self.assertTrue((dst/"user_model_gen.go").read_text().endswith("new"))

    # 无法确认来源的文件即使与生成文件同名也不覆盖。
    def test_conflict(self):
        with tempfile.TemporaryDirectory() as tmp:
            src, dst = Path(tmp)/"src", Path(tmp)/"dst"
            src.mkdir()
            dst.mkdir()
            (src/"x_model_gen.go").write_text("new")
            (dst/"x_model_gen.go").write_text("handwritten")
            with self.assertRaises(ValueError):
                generate.publish(src, dst)
            self.assertEqual((dst/"x_model_gen.go").read_text(), "handwritten")

    # 明确特殊字段映射，不能静默丢失小数精度或把未知类型降级。
    def test_types(self):
        for kind in ("numeric", "cidr", "_text", "vector", "jsonb"):
            self.assertEqual(generate.wire_type(kind), "text")
        with self.assertRaises(ValueError):
            generate.wire_type("unknown_type")
