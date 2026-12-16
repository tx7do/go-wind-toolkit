package plugin

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestIsInt64StringKind 二进制 wire 层的 64 位整型 kind 集合——Dart 侧承载
// 类型为 String,编解码在边界做 int.parse/toString 转换。
func TestIsInt64StringKind(t *testing.T) {
	int64Kinds := []protoreflect.Kind{
		protoreflect.Int64Kind,
		protoreflect.Uint64Kind,
		protoreflect.Fixed64Kind,
		protoreflect.Sfixed64Kind,
		protoreflect.Sint64Kind,
	}
	for _, k := range int64Kinds {
		if !isInt64StringKind(k) {
			t.Errorf("%v 应判定为 64 位 String kind", k)
		}
	}

	otherKinds := []protoreflect.Kind{
		protoreflect.Int32Kind, protoreflect.Uint32Kind,
		protoreflect.Fixed32Kind, protoreflect.Sfixed32Kind, protoreflect.Sint32Kind,
		protoreflect.StringKind, protoreflect.BoolKind,
		protoreflect.FloatKind, protoreflect.DoubleKind,
	}
	for _, k := range otherKinds {
		if isInt64StringKind(k) {
			t.Errorf("%v 不应判定为 64 位 String kind", k)
		}
	}
}

// TestWireScalarWriter 标量写出方法名映射(含 64 位五件套)。
func TestWireScalarWriter(t *testing.T) {
	cases := []struct {
		kind protoreflect.Kind
		want string
	}{
		{protoreflect.BoolKind, "writeBool"},
		{protoreflect.Int32Kind, "writeInt32"},
		{protoreflect.Uint32Kind, "writeUint32"},
		{protoreflect.Int64Kind, "writeInt64"},
		{protoreflect.Uint64Kind, "writeUint64"},
		{protoreflect.Sint32Kind, "writeSint32"},
		{protoreflect.Sint64Kind, "writeSint64"},
		{protoreflect.Fixed32Kind, "writeFixed32"},
		{protoreflect.Sfixed32Kind, "writeSfixed32"},
		{protoreflect.Fixed64Kind, "writeFixed64"},
		{protoreflect.Sfixed64Kind, "writeSfixed64"},
		{protoreflect.FloatKind, "writeFloat"},
		{protoreflect.DoubleKind, "writeDouble"},
		{protoreflect.StringKind, "writeString"},
		{protoreflect.MessageKind, ""}, // 不支持→空串,由调用方抛 UnsupportedError
	}
	for _, tc := range cases {
		if got := wireScalarWriter(tc.kind); got != tc.want {
			t.Errorf("wireScalarWriter(%v) = %q, 期望 %q", tc.kind, got, tc.want)
		}
	}
}

// TestWireScalarReader 标量读取方法名映射。
func TestWireScalarReader(t *testing.T) {
	cases := []struct {
		kind protoreflect.Kind
		want string
	}{
		{protoreflect.BoolKind, "readBool()"},
		{protoreflect.Int64Kind, "readInt64()"},
		{protoreflect.Uint64Kind, "readUint64()"},
		{protoreflect.Sint64Kind, "readSint64()"},
		{protoreflect.Fixed64Kind, "readFixed64()"},
		{protoreflect.Sfixed64Kind, "readSfixed64()"},
		{protoreflect.StringKind, "readString()"},
		{protoreflect.MessageKind, ""},
	}
	for _, tc := range cases {
		if got := wireScalarReader(tc.kind); got != tc.want {
			t.Errorf("wireScalarReader(%v) = %q, 期望 %q", tc.kind, got, tc.want)
		}
	}
}

// TestWirePackedReader packed repeated 的读取表达式(运行时兼容 packed/单值)。
func TestWirePackedReader(t *testing.T) {
	cases := []struct {
		kind protoreflect.Kind
		want string
	}{
		{protoreflect.Int64Kind, "readVarintList()"},
		{protoreflect.Uint64Kind, "readVarintList()"},
		{protoreflect.Sint64Kind, "readZigzag64List()"},
		{protoreflect.Fixed64Kind, "readFixed64List()"},
		{protoreflect.Sfixed64Kind, "readFixed64List()"},
		{protoreflect.BoolKind, "readBoolList()"},
		{protoreflect.DoubleKind, "readDoubleList()"},
	}
	for _, tc := range cases {
		if got := wirePackedReader(tc.kind); got != tc.want {
			t.Errorf("wirePackedReader(%v) = %q, 期望 %q", tc.kind, got, tc.want)
		}
	}
}

// TestWireMapKeyWriteExpr Dart 侧 String 键按 proto 键型还原。
func TestWireMapKeyWriteExpr(t *testing.T) {
	if got := wireMapKeyWriteExpr(protoreflect.StringKind); got != "k" {
		t.Errorf("string key expr = %q", got)
	}
	if got := wireMapKeyWriteExpr(protoreflect.BoolKind); got != "(k == 'true')" {
		t.Errorf("bool key expr = %q", got)
	}
	if got := wireMapKeyWriteExpr(protoreflect.Int64Kind); got != "int.parse(k)" {
		t.Errorf("int key expr = %q", got)
	}
	if got := wireMapKeyWriteExpr(protoreflect.Sint32Kind); got != "int.parse(k)" {
		t.Errorf("sint32 key expr = %q", got)
	}
}
