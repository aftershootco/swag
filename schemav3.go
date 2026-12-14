package swag

import (
	"errors"
	"go/ast"
	"math"
	pathpkg "path"
	"strconv"
	"strings"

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

// knownType is the JSON form of a library type that implements json.Marshaler, so documenting its
// Go fields would describe the wrong shape.
type knownType struct {
	goType    string // a Go basic type with the same JSON form, schema from golangPrimitiveSchemaV3
	format    string // otherwise a string with this format, or a number when "double"
	nullable  bool   // marshals to null when its Valid field is false
	omitEmpty bool   // json omitempty can omit it: it is not a struct or array type
}

const (
	pgtypePath         = "github.com/jackc/pgx/v5/pgtype."
	mongoPrimitivePath = "go.mongodb.org/mongo-driver/bson/primitive."
	mongoV2BSONPath    = "go.mongodb.org/mongo-driver/v2/bson."
)

// knownTypes maps "<import path>.<type>" to the type's JSON form, as its MarshalJSON writes it.
var knownTypes = map[string]knownType{
	"time.Time": {format: "date-time"},

	// pgx v5: each type writes its value, or null when Valid is false. Timestamps and dates can
	// also be "infinity" or "-infinity", and Numeric "NaN", when the database holds those values.
	pgtypePath + "Text":        {goType: "string", nullable: true},
	pgtypePath + "Bool":        {goType: "bool", nullable: true},
	pgtypePath + "Int2":        {goType: "int16", nullable: true},
	pgtypePath + "Int4":        {goType: "int32", nullable: true},
	pgtypePath + "Int8":        {goType: "int64", nullable: true},
	pgtypePath + "Float4":      {goType: "float32", nullable: true},
	pgtypePath + "Float8":      {goType: "float64", nullable: true},
	pgtypePath + "Numeric":     {format: "double", nullable: true},
	pgtypePath + "UUID":        {format: "uuid", nullable: true},
	pgtypePath + "Date":        {format: "date", nullable: true},
	pgtypePath + "Timestamptz": {format: "date-time", nullable: true},
	pgtypePath + "Timestamp":   {format: "date-time-local", nullable: true},

	// MongoDB: an ObjectID is its 24-character hex string and a DateTime (an int64) an RFC 3339
	// string.
	mongoPrimitivePath + "ObjectID": {},
	mongoPrimitivePath + "DateTime": {format: "date-time", omitEmpty: true},
	mongoV2BSONPath + "ObjectID":    {},
	mongoV2BSONPath + "DateTime":    {format: "date-time", omitEmpty: true},
}

// knownTypeOf returns the knownTypes entry of typeName as written in file (e.g. "pgtype.Text"),
// resolving the package name through file's imports.
func knownTypeOf(typeName string, file *ast.File) (knownType, bool) {
	pkg, name, ok := strings.Cut(typeName, ".")
	if !ok {
		return knownType{}, false
	}

	known, ok := knownTypes[importPathOf(pkg, file)+"."+name]

	return known, ok
}

// typeExprName returns a named type as written in source ("T" or "pkg.T"), or "" for other types.
func typeExprName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok {
			return pkg.Name + "." + t.Sel.Name
		}
	}

	return ""
}

// importPathOf returns the import path that pkg names in file, or pkg itself when file is nil or
// does not import it.
func importPathOf(pkg string, file *ast.File) string {
	if file == nil {
		return pkg
	}

	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}

		name := pathpkg.Base(path)
		if imp.Name != nil {
			name = imp.Name.Name
		} else if len(name) > 1 && name[0] == 'v' && strings.Trim(name[1:], "0123456789") == "" {
			name = pathpkg.Base(pathpkg.Dir(path)) // ".../v2" is the package one level up
		}

		if name == pkg {
			return path
		}
	}

	return pkg
}

// schema builds the known type's schema.
func (k knownType) schema() *spec.RefOrSpec[spec.Schema] {
	if k.goType != "" {
		return golangPrimitiveSchemaV3(k.goType)
	}

	result := PrimitiveSchemaV3(STRING)
	if k.format == "double" {
		result = PrimitiveSchemaV3(NUMBER)
	}
	result.Spec.Format = k.format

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
