package model

import (
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// TestSettingsParameterRules 校验系统参数三种类型的边界、互斥和白名单，拒绝携带凭据的输入。
func TestSettingsParameterRules(t *testing.T) {
	for _, tc := range []struct {
		key    string
		text   *string
		number *int32
		flag   *bool
		want   string
	}{
		{"display.size", nil, proto.Int32(1), nil, "1"},
		{"display.size", nil, proto.Int32(100), nil, "100"},
		{"display.size", nil, proto.Int32(101), nil, ""},
		{"display.size", nil, proto.Int32(0), nil, ""},
		{"display.size", proto.String("25"), nil, nil, ""},
		{"display.compact", nil, nil, proto.Bool(false), "false"},
		{"display.compact", nil, nil, proto.Bool(true), "true"},
		{"display.compact", nil, nil, nil, ""},
		{"display.compact", nil, proto.Int32(1), proto.Bool(true), ""},
		{"display.theme", proto.String("light"), nil, nil, `"light"`},
		{"display.theme", proto.String("system"), nil, nil, `"system"`},
		{"display.theme", proto.String("SENSITIVE_TOKEN"), nil, nil, ""},
		{"display.theme", proto.String("dark"), nil, proto.Bool(false), ""},
		{"vendor.password", proto.String("SENSITIVE_PASSWORD"), nil, nil, ""},
	} {
		got, err := parameterJSON(tc.key, tc.text, tc.number, tc.flag)
		if got != tc.want || tc.want != "" && err != nil || tc.want == "" && (status.Code(err) != codes.InvalidArgument || strings.Contains(err.Error(), "SENSITIVE")) {
			t.Fatal("参数键、类型与取值必须匹配")
		}
	}
	for _, text := range []string{"密码", "Token", "secret", "api_key", "private-key", "Bearer", "https://test:pass@example.invalid"} {
		if validParameterMeta(text, "", proto.Int64(0), proto.Bool(false)) || validParameterMeta("展示", text, proto.Int64(0), proto.Bool(false)) {
			t.Fatal("参数元数据含凭据标志")
		}
	}
}

// TestSettingsDictionaryRules 格式化样式只接受六位颜色和内置图标标识。
func TestSettingsDictionaryRules(t *testing.T) {
	order, enabled := proto.Int32(0), proto.Bool(false)
	if !validDictStyle("正常", "#0099fF", "circle-check", order, enabled) || validDictStyle("正常", "#ABC", "", order, enabled) || validDictStyle("正常", "", "https://invalid.example/image", order, enabled) || validDictStyle("正常", "", "", order, nil) || validStableValue(" normal ") || validStableValue("x\x00") {
		t.Fatal("字典样式、显式状态或稳定值校验错误")
	}
}
