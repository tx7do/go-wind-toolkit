package plugin

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// testFile 合成一个覆盖全标量 kind、map/repeated、消息、枚举与嵌套类型的
// FileDescriptor,供类型映射矩阵测试使用(protowalk 同款套路)。
func testFile(t *testing.T) protoreflect.FileDescriptor {
	t.Helper()

	str := func(s string) *string { return proto.String(s) }
	i32 := func(n int32) *int32 { return proto.Int32(n) }
	field := func(name string, num int32, typ descriptorpb.FieldDescriptorProto_Type, label descriptorpb.FieldDescriptorProto_Label, typeName string) *descriptorpb.FieldDescriptorProto {
		f := &descriptorpb.FieldDescriptorProto{
			Name:     str(name),
			Number:   i32(num),
			Label:    label.Enum(),
			Type:     typ.Enum(),
			JsonName: str(name),
		}
		if typeName != "" {
			f.TypeName = str(typeName)
		}
		return f
	}
	opt := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL
	rep := descriptorpb.FieldDescriptorProto_LABEL_REPEATED
	msg := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE

	fdp := &descriptorpb.FileDescriptorProto{
		Name:    str("tsplugin_test.proto"),
		Package: str("tsplugin.test"),
		Syntax:  str("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: str("Outer"),
				Field: []*descriptorpb.FieldDescriptorProto{
					field("strField", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, opt, ""),
					field("bytesField", 2, descriptorpb.FieldDescriptorProto_TYPE_BYTES, opt, ""),
					field("boolField", 3, descriptorpb.FieldDescriptorProto_TYPE_BOOL, opt, ""),
					field("int32Field", 4, descriptorpb.FieldDescriptorProto_TYPE_INT32, opt, ""),
					field("uint32Field", 5, descriptorpb.FieldDescriptorProto_TYPE_UINT32, opt, ""),
					field("fixed32Field", 6, descriptorpb.FieldDescriptorProto_TYPE_FIXED32, opt, ""),
					field("sfixed32Field", 7, descriptorpb.FieldDescriptorProto_TYPE_SFIXED32, opt, ""),
					field("sint32Field", 8, descriptorpb.FieldDescriptorProto_TYPE_SINT32, opt, ""),
					field("floatField", 9, descriptorpb.FieldDescriptorProto_TYPE_FLOAT, opt, ""),
					field("doubleField", 10, descriptorpb.FieldDescriptorProto_TYPE_DOUBLE, opt, ""),
					field("int64Field", 11, descriptorpb.FieldDescriptorProto_TYPE_INT64, opt, ""),
					field("uint64Field", 12, descriptorpb.FieldDescriptorProto_TYPE_UINT64, opt, ""),
					field("fixed64Field", 13, descriptorpb.FieldDescriptorProto_TYPE_FIXED64, opt, ""),
					field("sfixed64Field", 14, descriptorpb.FieldDescriptorProto_TYPE_SFIXED64, opt, ""),
					field("sint64Field", 15, descriptorpb.FieldDescriptorProto_TYPE_SINT64, opt, ""),
					field("enumField", 16, descriptorpb.FieldDescriptorProto_TYPE_ENUM, opt, ".tsplugin.test.Outer.Kind"),
					field("innerField", 17, msg, opt, ".tsplugin.test.Outer.Inner"),
					field("strList", 18, descriptorpb.FieldDescriptorProto_TYPE_STRING, rep, ""),
					field("innerList", 19, msg, rep, ".tsplugin.test.Outer.Inner"),
					field("strMap", 20, msg, rep, ".tsplugin.test.Outer.StrMapEntry"),
					field("innerMap", 21, msg, rep, ".tsplugin.test.Outer.InnerMapEntry"),
				},
				NestedType: []*descriptorpb.DescriptorProto{
					{Name: str("Inner")},
					{
						Name: str("StrMapEntry"),
						Field: []*descriptorpb.FieldDescriptorProto{
							field("key", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, opt, ""),
							field("value", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING, opt, ""),
						},
						Options: &descriptorpb.MessageOptions{MapEntry: proto.Bool(true)},
					},
					{
						Name: str("InnerMapEntry"),
						Field: []*descriptorpb.FieldDescriptorProto{
							field("key", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING, opt, ""),
							field("value", 2, msg, opt, ".tsplugin.test.Outer.Inner"),
						},
						Options: &descriptorpb.MessageOptions{MapEntry: proto.Bool(true)},
					},
				},
				EnumType: []*descriptorpb.EnumDescriptorProto{
					{
						Name: str("Kind"),
						Value: []*descriptorpb.EnumValueDescriptorProto{
							{Name: str("KIND_A"), Number: i32(0)},
						},
					},
				},
			},
		},
	}

	fd, err := protodesc.NewFile(fdp, nil)
	if err != nil {
		t.Fatalf("protodesc.NewFile: %v", err)
	}
	return fd
}

const testPkg = protoreflect.FullName("tsplugin.test")

// outerMessage 取合成文件里的 Outer 消息。
func outerMessage(t *testing.T, fd protoreflect.FileDescriptor) protoreflect.MessageDescriptor {
	t.Helper()
	md := fd.Messages().ByName("Outer")
	if md == nil {
		t.Fatal("合成文件缺少 Outer 消息")
	}
	return md
}

// TestNamedTypeFromFieldScalarMatrix 标量类型映射矩阵:
// 32 位整型/浮点→number、64 位整型→string(proto3 JSON 字符串形态)、
// bytes→string(base64)、其余直映射。
func TestNamedTypeFromFieldScalarMatrix(t *testing.T) {
	fd := testFile(t)
	md := outerMessage(t, fd)

	cases := []struct {
		field string
		want  string
	}{
		{"strField", "string"},
		{"bytesField", "string"},
		{"boolField", "boolean"},
		{"int32Field", "number"},
		{"uint32Field", "number"},
		{"fixed32Field", "number"},
		{"sfixed32Field", "number"},
		{"sint32Field", "number"},
		{"floatField", "number"},
		{"doubleField", "number"},
		// 64 位整型:JS number 仅 53 位安全整数,映射为 string(30020d3 口径)
		{"int64Field", "string"},
		{"uint64Field", "string"},
		{"fixed64Field", "string"},
		{"sfixed64Field", "string"},
		{"sint64Field", "string"},
	}
	for _, tc := range cases {
		fdField := md.Fields().ByName(protoreflect.Name(tc.field))
		if fdField == nil {
			t.Fatalf("合成文件缺少字段 %s", tc.field)
		}
		got := namedTypeFromField(testPkg, fdField)
		if got.Name != tc.want {
			t.Errorf("%s → %s, 期望 %s", tc.field, got.Name, tc.want)
		}
		if !got.IsNamed {
			t.Errorf("%s 应为命名类型", tc.field)
		}
	}
}

// TestTypeFromFieldCompositeShape map/repeated/消息/枚举的组合形态。
func TestTypeFromFieldCompositeShape(t *testing.T) {
	fd := testFile(t)
	md := outerMessage(t, fd)

	t.Run("enum", func(t *testing.T) {
		got := typeFromField(testPkg, md.Fields().ByName("enumField"))
		// 同包嵌套枚举:Outer_ 前缀 + Kind
		if got.Name != "Outer_Kind" {
			t.Errorf("enumField → %q, 期望 %q", got.Name, "Outer_Kind")
		}
	})
	t.Run("message", func(t *testing.T) {
		got := typeFromField(testPkg, md.Fields().ByName("innerField"))
		if got.Name != "Outer_Inner" {
			t.Errorf("innerField → %q, 期望 %q", got.Name, "Outer_Inner")
		}
	})
	t.Run("repeated string", func(t *testing.T) {
		got := typeFromField(testPkg, md.Fields().ByName("strList"))
		if !got.IsList || got.Underlying == nil || got.Underlying.Name != "string" {
			t.Errorf("strList 应为 List<string>, got %+v", got)
		}
	})
	t.Run("repeated message", func(t *testing.T) {
		got := typeFromField(testPkg, md.Fields().ByName("innerList"))
		if !got.IsList || got.Underlying == nil || got.Underlying.Name != "Outer_Inner" {
			t.Errorf("innerList 应为 List<Outer_Inner>, got %+v", got)
		}
	})
	t.Run("map string", func(t *testing.T) {
		got := typeFromField(testPkg, md.Fields().ByName("strMap"))
		if !got.IsMap || got.Underlying == nil || got.Underlying.Name != "string" {
			t.Errorf("strMap 应为 Map<String, string>, got %+v", got)
		}
	})
	t.Run("map message", func(t *testing.T) {
		got := typeFromField(testPkg, md.Fields().ByName("innerMap"))
		if !got.IsMap || got.Underlying == nil || got.Underlying.Name != "Outer_Inner" {
			t.Errorf("innerMap 应为 Map<String, Outer_Inner>, got %+v", got)
		}
	})
}

// TestTypeReferenceString 形态渲染:TS 索引签名/数组风格。
func TestTypeReferenceString(t *testing.T) {
	inner := Type{IsNamed: true, Name: "Foo"}
	if got := (Type{IsMap: true, Underlying: &inner}).Reference(); got != "{ [key: string]: Foo }" {
		t.Errorf("map Reference = %q", got)
	}
	if got := (Type{IsList: true, Underlying: &inner}).Reference(); got != "Foo[]" {
		t.Errorf("list Reference = %q", got)
	}
	if got := inner.Reference(); got != "Foo" {
		t.Errorf("scalar Reference = %q", got)
	}
}

// TestScopedDescriptorTypeName 跨包引用加 PascalCase 前缀,同包裸名。
func TestScopedDescriptorTypeName(t *testing.T) {
	fd := testFile(t)
	md := outerMessage(t, fd)
	inner := md.Messages().ByName("Inner")
	if inner == nil {
		t.Fatal("合成文件缺少嵌套 Inner")
	}

	if got := scopedDescriptorTypeName(testPkg, inner); got != "Outer_Inner" {
		t.Errorf("同包嵌套 → %q, 期望 %q", got, "Outer_Inner")
	}
	if got := scopedDescriptorTypeName("other.pkg.v1", inner); got != "tsplugintest_Outer_Inner" {
		t.Errorf("跨包嵌套 → %q, 期望 %q", got, "tsplugintest_Outer_Inner")
	}
}

// TestPackagePrefix 包名压平拼接为前缀(与 admin 生成客户端的
// permissionservicev1_ 形态一致)。
func TestPackagePrefix(t *testing.T) {
	if got := packagePrefix("tsplugin.test"); got != "tsplugintest_" {
		t.Errorf("packagePrefix(tsplugin.test) = %q", got)
	}
	if got := packagePrefix("permission.service.v1"); got != "permissionservicev1_" {
		t.Errorf("packagePrefix(permission.service.v1) = %q", got)
	}
}

// TestTSSingleQuote 字符串单引号包装与转义。
func TestTSSingleQuote(t *testing.T) {
	cases := []struct{ in, want string }{
		{"plain", "'plain'"},
		{"it's", `'it\'s'`},
		{`back\slash`, `'back\\slash'`},
		{"", "''"},
	}
	for _, tc := range cases {
		if got := tsSingleQuote(tc.in); got != tc.want {
			t.Errorf("tsSingleQuote(%q) = %q, 期望 %q", tc.in, got, tc.want)
		}
	}
}

// TestWellKnownTypeDetection WKT/google.type 前缀识别与短名。
func TestWellKnownTypeDetection(t *testing.T) {
	if _, ok := WellKnownType(fakeMessage(t, "google.protobuf.Timestamp")); !ok {
		t.Error("google.protobuf.Timestamp 应识别为 WKT")
	}
	if _, ok := WellKnownType(fakeMessage(t, "google.type.LatLng")); !ok {
		t.Error("google.type.LatLng 应识别为 WKT")
	}
	if _, ok := WellKnownType(fakeMessage(t, "tsplugin.test.Outer")); ok {
		t.Error("业务消息不应识别为 WKT")
	}
	if got := (WellKnown("google.protobuf.FieldMask")).Name(); got != "wellKnownFieldMask" {
		t.Errorf("WKT Name = %q", got)
	}
}

// fakeMessage 合成一个只含单个消息的文件,消息 FullName 即给定值——
// WKT 识别是 FullName 前缀匹配,无需真实 google.protobuf 依赖。
func fakeMessage(t *testing.T, fullName string) protoreflect.MessageDescriptor {
	t.Helper()

	pkg := fullName
	if i := lastIndexByte(pkg, '.'); i >= 0 {
		pkg = pkg[:i]
	}
	name := fullName
	if i := lastIndexByte(fullName, '.'); i >= 0 {
		name = fullName[i+1:]
	}

	fdp := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("fake.proto"),
		Package: proto.String(pkg),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String(name)},
		},
	}
	fd, err := protodesc.NewFile(fdp, nil)
	if err != nil {
		t.Fatalf("protodesc.NewFile(%s): %v", fullName, err)
	}
	md := fd.Messages().ByName(protoreflect.Name(name))
	if md == nil {
		t.Fatalf("合成文件缺少 %s", name)
	}
	return md
}

func lastIndexByte(s string, b byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == b {
			return i
		}
	}
	return -1
}
