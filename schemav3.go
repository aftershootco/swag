package swag

import (
	"errors"
	"math"

	"github.com/sv-tools/openapi/spec"
)

// PrimitiveSchemaV3 build a primitive schema.
func PrimitiveSchemaV3(refType string) *spec.RefOrSpec[spec.Schema] {
	result := spec.NewSchemaSpec()
	result.Spec.Type = &spec.SingleOrArray[string]{refType}

	return result
}

// golangPrimitiveSchemaV3 builds the schema of a Go basic type, the way huma does.
//
// Integers use only OpenAPI's built-in int32 and int64 formats, which client generators map to
// native signed types. int8, int16, uint8 and uint16 are int32 with their value range, since the
// int32 format alone would advertise values they can't hold; unsigned types get minimum 0. Go's int
// and uint are 64-bit on every platform swag targets. Floats use the built-in float and double
// formats.
func golangPrimitiveSchemaV3(typeName string) *spec.RefOrSpec[spec.Schema] {
	result := PrimitiveSchemaV3(TransToValidSchemeType(typeName))
	schema := result.Spec

	bounds := func(format string, lo, hi int) {
		schema.Format = format
		schema.Minimum, schema.Maximum = &lo, &hi
	}

	switch typeName {
	case "int", "int64":
		schema.Format = "int64"
	case "int32", "rune":
		schema.Format = "int32"
	case "int8":
		bounds("int32", math.MinInt8, math.MaxInt8)
	case "int16":
		bounds("int32", math.MinInt16, math.MaxInt16)
	case "uint8", "byte":
		bounds("int32", 0, math.MaxUint8)
	case "uint16":
		bounds("int32", 0, math.MaxUint16)
	case "uint32":
		zero := 0
		schema.Format = "int32"
		schema.Minimum = &zero
	case "uint", "uint64", "uintptr":
		zero := 0
		schema.Format = "int64"
		schema.Minimum = &zero
	case "float32":
		schema.Format = "float"
	case "float64":
		schema.Format = "double"
	}

	return result
}

// IsComplexSchemaV3 whether a schema is complex and should be a ref schema
func IsComplexSchemaV3(schema *SchemaV3) bool {
	// a enum type should be complex
	if len(schema.Enum) > 0 {
		return true
	}

	// a schema without type (i.e. `any`) cannot be complex
	if schema.Type == nil {
		return false
	}

	// a deep array type is complex, how to determine deep? here more than 2 ,for example: [][]object,[][][]int
	if len(*schema.Type) > 2 {
		return true
	}

	//Object included, such as Object or []Object
	for _, st := range *schema.Type {
		if st == OBJECT {
			return true
		}
	}
	return false
}

// RefSchemaV3 build a reference schema.
func RefSchemaV3(refType string) *spec.RefOrSpec[spec.Schema] {
	return spec.NewRefOrSpec[spec.Schema](spec.NewRef("#/components/schemas/"+refType), nil)
}

// BuildCustomSchemaV3 build custom schema specified by tag swaggertype.
func BuildCustomSchemaV3(types []string) (*spec.RefOrSpec[spec.Schema], error) {
	if len(types) == 0 {
		return nil, nil
	}

	switch types[0] {
	case PRIMITIVE:
		if len(types) == 1 {
			return nil, errors.New("need primitive type after primitive")
		}

		return BuildCustomSchemaV3(types[1:])
	case ARRAY:
		if len(types) == 1 {
			return nil, errors.New("need array item type after array")
		}

		schema, err := BuildCustomSchemaV3(types[1:])
		if err != nil {
			return nil, err
		}

		// TODO: check if this is correct
		result := spec.NewSchemaSpec()
		result.Spec.Type = &spec.SingleOrArray[string]{ARRAY}
		result.Spec.AdditionalProperties = spec.NewBoolOrSchema(true, schema)

		return result, nil
	case OBJECT:
		if len(types) == 1 {
			return PrimitiveSchemaV3(types[0]), nil
		}

		schema, err := BuildCustomSchemaV3(types[1:])
		if err != nil {
			return nil, err
		}

		result := spec.NewSchemaSpec()
		result.Spec.AdditionalProperties = spec.NewBoolOrSchema(true, schema)
		result.Spec.Type = &spec.SingleOrArray[string]{OBJECT}

		return result, nil
	default:
		err := CheckSchemaType(types[0])
		if err != nil {
			return nil, err
		}

		return PrimitiveSchemaV3(types[0]), nil
	}
}

// TransToValidCollectionFormatV3 determine valid collection format.
func TransToValidCollectionFormatV3(format, in string) string {
	switch in {
	case "query":
		switch format {
		case "form", "spaceDelimited", "pipeDelimited", "deepObject":
			return format
		case "ssv":
			return "spaceDelimited"
		case "pipes":
			return "pipe"
		case "multi":
			return "form"
		case "csv":
			return "form"
		default:
			return ""
		}
	case "path":
		switch format {
		case "matrix", "label", "simple":
			return format
		case "csv":
			return "simple"
		default:
			return ""
		}
	case "header":
		switch format {
		case "form", "simple":
			return format
		case "csv":
			return "simple"
		default:
			return ""
		}
	case "cookie":
		switch format {
		case "form":
			return format
		}
	}

	return ""
}
