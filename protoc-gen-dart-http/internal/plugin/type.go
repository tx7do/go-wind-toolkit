package plugin

import "google.golang.org/protobuf/reflect/protoreflect"

type Type struct {
	IsNamed bool
	Name    string

	IsList     bool
	IsMap      bool
	Underlying *Type
}

// Reference returns the Dart type string for this type.
// All proto3 scalar fields are nullable in JSON, so we append "?"
// for non-list, non-map types.
func (typ Type) Reference() string {
	switch {
	case typ.IsMap:
		return "Map<String, " + typ.Underlying.Reference() + ">"
	case typ.IsList:
		return "List<" + typ.Underlying.Reference() + ">"
	default:
		return typ.Name
	}
}

// fieldCategory classifies a field for serialization purposes.
type fieldCategory int

const (
	categoryScalar  fieldCategory = iota // String, int, double, bool, dynamic
	categoryMessage                      // message type → needs fromJson/toJson
	categoryEnum                         // enum type → needs fromString/value
)

func typeFromField(pkg protoreflect.FullName, field protoreflect.FieldDescriptor) Type {
	switch {
	case field.IsMap():
		underlying := namedTypeFromField(pkg, field.MapValue())
		return Type{
			IsMap:      true,
			Underlying: &underlying,
		}
	case field.IsList():
		underlying := namedTypeFromField(pkg, field)
		return Type{
			IsList:     true,
			Underlying: &underlying,
		}
	default:
		return namedTypeFromField(pkg, field)
	}
}

func namedTypeFromField(pkg protoreflect.FullName, field protoreflect.FieldDescriptor) Type {
	switch field.Kind() {
	case protoreflect.StringKind:
		return Type{IsNamed: true, Name: "String"}
	case protoreflect.BytesKind:
		return Type{IsNamed: true, Name: "String"} // base64 encoded in JSON
	case protoreflect.BoolKind:
		return Type{IsNamed: true, Name: "bool"}
	// 64 位整型在 proto3 JSON 中序列化为字符串(Dart VM int 是 64 位,但
	// flutter web 平台受 JS number 53 位精度限制,uint64 ID 以 int 承载会
	// 静默失真),因此直接映射为 String,与线上格式一致——口径对齐
	// protoc-gen-typescript-http 与 go-wind-admin。
	case
		protoreflect.Int64Kind,
		protoreflect.Uint64Kind,
		protoreflect.Fixed64Kind,
		protoreflect.Sfixed64Kind,
		protoreflect.Sint64Kind:
		return Type{IsNamed: true, Name: "String"}
	case
		protoreflect.Int32Kind,
		protoreflect.Uint32Kind,
		protoreflect.Fixed32Kind,
		protoreflect.Sfixed32Kind,
		protoreflect.Sint32Kind:
		return Type{IsNamed: true, Name: "int"}
	case protoreflect.DoubleKind, protoreflect.FloatKind:
		return Type{IsNamed: true, Name: "double"}
	case protoreflect.MessageKind:
		return typeFromMessage(pkg, field.Message())
	case protoreflect.EnumKind:
		desc := field.Enum()
		if wkt, ok := WellKnownType(field.Enum()); ok {
			return Type{IsNamed: true, Name: wkt.DartType()}
		}
		return Type{IsNamed: true, Name: scopedDescriptorTypeName(pkg, desc)}
	default:
		return Type{IsNamed: true, Name: "dynamic"}
	}
}

func typeFromMessage(pkg protoreflect.FullName, message protoreflect.MessageDescriptor) Type {
	if wkt, ok := WellKnownType(message); ok {
		return Type{IsNamed: true, Name: wkt.DartType()}
	}
	return Type{IsNamed: true, Name: scopedDescriptorTypeName(pkg, message)}
}

// isInt64StringField 直接 64 位整型标量字段——Dart 侧承载类型为 String
// (见 namedTypeFromField)。不含 Int64Value/UInt64Value wrapper:wrapper
// 保持 int 口径,与 protoc-gen-typescript-http 一致。
func isInt64StringField(field protoreflect.FieldDescriptor) bool {
	switch field.Kind() {
	case protoreflect.Int64Kind, protoreflect.Uint64Kind,
		protoreflect.Fixed64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Sint64Kind:
		return true
	}
	return false
}

// isInt64Field returns true if the field is a 64-bit integer type or the
// well-known Int64Value/UInt64Value wrapper.
// In proto3 JSON encoding these are represented as JSON strings to avoid
// precision loss, so deserialization must accept both String and int.
// 直接 64 位标量走 isInt64StringField 的 String 通道;本函数现仅剩 wrapper
// 分支在 JSON 层被消费(wrapper 的 Dart 类型仍是 int,需 int.parse)。
func isInt64Field(field protoreflect.FieldDescriptor) bool {
	switch field.Kind() {
	case protoreflect.Int64Kind, protoreflect.Uint64Kind,
		protoreflect.Fixed64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Sint64Kind:
		return true
	case protoreflect.MessageKind:
		if wkt, ok := WellKnownType(field.Message()); ok {
			return wkt == WellKnownInt64Value || wkt == WellKnownUInt64Value
		}
	}
	return false
}

// fieldCategoryOf returns the serialization category for a field.
func fieldCategoryOf(field protoreflect.FieldDescriptor) fieldCategory {
	if field.Kind() == protoreflect.MessageKind {
		if IsWellKnownType(field.Message()) {
			return categoryScalar
		}
		return categoryMessage
	}
	if field.Kind() == protoreflect.EnumKind {
		if IsWellKnownType(field.Enum()) {
			return categoryScalar
		}
		return categoryEnum
	}
	return categoryScalar
}

// mapValueCategoryOf returns the serialization category for a map field's value.
func mapValueCategoryOf(field protoreflect.FieldDescriptor) fieldCategory {
	return fieldCategoryOf(field.MapValue())
}
