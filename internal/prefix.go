package golang

import (
	"path"
	"strings"
)

// ParseQueryPrefix parses a query name with underscore-separated prefixes.
// The last segment after the final underscore is treated as the query name,
// and everything before it forms the package path.
//
// Examples:
//
//	"svc1_GetUser"                -> ("svc1", "GetUser")
//	"api_handler1_CreateAccount"  -> ("api/handler1", "CreateAccount")
//	"GetUser"                     -> ("", "GetUser")
func ParseQueryPrefix(name string) (pkgPath string, queryName string) {
	idx := strings.LastIndex(name, "_")
	if idx == -1 {
		return "", name
	}

	prefix := name[:idx]
	queryName = name[idx+1:]

	// Convert underscore-separated prefix parts into a path
	parts := strings.Split(prefix, "_")
	pkgPath = path.Join(parts...)

	return pkgPath, queryName
}

// PackageNameFromPath returns the last element of a package path,
// which is used as the Go package name.
//
// Examples:
//
//	"svc1"          -> "svc1"
//	"api/handler1"  -> "handler1"
func PackageNameFromPath(pkgPath string) string {
	return path.Base(pkgPath)
}

// qualifyModelTypes returns a copy of queries with model type references
// prefixed by the parent package name. This is used when generating
// sub-packages that reference types defined in the root models package.
func qualifyModelTypes(queries []Query, modelTypes map[string]struct{}, parentPkg string) []Query {
	qualify := func(typ string) string {
		// Handle pointer and slice prefixes
		prefix := ""
		t := typ
		for strings.HasPrefix(t, "*") || strings.HasPrefix(t, "[]") {
			if strings.HasPrefix(t, "*") {
				prefix += "*"
				t = t[1:]
			} else {
				prefix += "[]"
				t = t[2:]
			}
		}
		if _, ok := modelTypes[t]; ok {
			return prefix + parentPkg + "." + t
		}
		return typ
	}

	result := make([]Query, len(queries))
	for i, q := range queries {
		result[i] = q

		// Qualify return type
		if q.Ret.Struct != nil && !q.Ret.Emit {
			// Non-emitted struct = model struct, qualify its name
			newStruct := *q.Ret.Struct
			newStruct.Name = qualify(newStruct.Name)
			result[i].Ret.Struct = &newStruct
		} else if q.Ret.Struct != nil && q.Ret.Emit {
			// Emitted struct (e.g., XxxRow) - qualify its field types
			newStruct := *q.Ret.Struct
			newFields := make([]Field, len(newStruct.Fields))
			for j, f := range newStruct.Fields {
				newFields[j] = f
				newFields[j].Type = qualify(f.Type)
			}
			newStruct.Fields = newFields
			result[i].Ret.Struct = &newStruct
		} else if q.Ret.Typ != "" {
			result[i].Ret.Typ = qualify(q.Ret.Typ)
		}

		// Qualify argument type
		if q.Arg.Struct != nil && q.Arg.Emit {
			// Emitted params struct - qualify its field types
			newStruct := *q.Arg.Struct
			newFields := make([]Field, len(newStruct.Fields))
			for j, f := range newStruct.Fields {
				newFields[j] = f
				newFields[j].Type = qualify(f.Type)
			}
			newStruct.Fields = newFields
			result[i].Arg.Struct = &newStruct
		} else if q.Arg.Struct != nil && !q.Arg.Emit {
			// Non-emitted arg struct - qualify field types
			newStruct := *q.Arg.Struct
			newFields := make([]Field, len(newStruct.Fields))
			for j, f := range newStruct.Fields {
				newFields[j] = f
				newFields[j].Type = qualify(f.Type)
			}
			newStruct.Fields = newFields
			result[i].Arg.Struct = &newStruct
		} else if q.Arg.Typ != "" {
			result[i].Arg.Typ = qualify(q.Arg.Typ)
		}
	}
	return result
}
