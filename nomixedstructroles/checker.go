package nomixedstructroles

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// valueSafe lists, for messages, what a value may hold.
const valueSafe = "basic types, project values, empty structs and sealed sum types"

// checker holds what reporting a package needs.
type checker struct {
	Pass  *analysis.Pass
	Roles structroles.Result
}

// checkStructs reports each struct the package declares that breaks its
// class's rules.
func (c checker) checkStructs() {
	other, mixed := firstNonValue(c.Roles.Structs)
	for _, s := range c.Roles.Structs {
		switch s.Class {
		case structroles.ClassValue:
			c.checkValue(s)
			if mixed {
				c.Pass.Reportf(s.Type.Pos(), "package %s declares value %s beside %s %s: move the value to a package of values, apart from shells and records",
					c.Pass.Pkg.Name(), s.Type.Name(), other.Class, other.Type.Name())
			}
		case structroles.ClassRecord:
			c.checkRecordFields(s.Type.Name(), s.Fields)
			c.checkRecordMethods(s.Type)
		case structroles.ClassShell, structroles.ClassEmpty:
		}
	}
}

// firstNonValue returns the first of structs that is a shell or a record,
// and reports false when there is none.
func firstNonValue(structs []structroles.Struct) (structroles.Struct, bool) {
	for _, s := range structs {
		switch s.Class {
		case structroles.ClassShell, structroles.ClassRecord:
			return s, true
		case structroles.ClassValue, structroles.ClassEmpty:
		}
	}
	return structroles.Struct{}, false
}

// checkValue reports a value struct without a parse function, and its
// fields that a value can't have.
func (c checker) checkValue(s structroles.Struct) {
	if !c.Roles.HasParseFunction(s.Type) {
		name := s.Type.Name()
		if s.Type.Parent() == c.Pass.Pkg.Scope() {
			c.Pass.Reportf(s.Type.Pos(), "%s is a value by shape but has no parse function: give it a parse function, Parse… or parse…, returning (%s, error)",
				name, resultType(s.Type))
		} else {
			c.Pass.Reportf(s.Type.Pos(), "%s is a value by shape declared inside a function, where no parse function can return it: declare it at package level and give it a parse function, Parse… or parse…, returning (%s, error)",
				name, resultType(s.Type))
		}
	}
	c.checkValueFields(s.Type.Name(), s.Fields)
}

// resultType returns how a parse function of tn writes its first result:
// its name, with its type parameters for a generic type.
func resultType(tn *types.TypeName) string {
	named, ok := tn.Type().(*types.Named)
	if !ok || named.TypeParams().Len() == 0 {
		return tn.Name()
	}
	params := make([]string, 0, named.TypeParams().Len())
	for tp := range named.TypeParams().TypeParams() {
		params = append(params, tp.Obj().Name())
	}
	return tn.Name() + "[" + strings.Join(params, ", ") + "]"
}

// checkValueFields reports each of a value's fields, and of its anonymous
// struct fields, that is unexported or blank or holds a collection or a
// shell marker.
func (c checker) checkValueFields(owner string, fields []structroles.Field) {
	for _, f := range fields {
		c.checkFieldName(owner, structroles.ClassValue, f.Var)
		if len(f.Fields) > 0 {
			c.checkValueFields(owner, f.Fields)
			continue
		}
		switch f.Kind {
		case structroles.KindCollection:
			c.Pass.Reportf(f.Var.Pos(), "value %s holds a collection in field %s: a value holds no slice or map; hold an array or another value instead, or move the field to a shell",
				owner, f.Var.Name())
		case structroles.KindShellMarker:
			c.Pass.Reportf(f.Var.Pos(), "value %s holds a shell marker in field %s (%s): a value holds only %s; move the field to a shell",
				owner, f.Var.Name(), c.typeString(f.Var.Type()), valueSafe)
		case structroles.KindValueSafe:
		}
	}
}

// checkFieldName reports field when it is blank or unexported, in a
// struct of class.
func (c checker) checkFieldName(owner string, class structroles.Class, field *types.Var) {
	switch {
	case field.Name() == "_":
		c.Pass.Reportf(field.Pos(), "%s %s has blank field _: remove it; every field of a %s is exported", class, owner, class)
	case !field.Exported():
		c.Pass.Reportf(field.Pos(), "%s %s has unexported field %s: export it; every field of a %s is exported", class, owner, field.Name(), class)
	}
}

// checkRecordMethods reports each method that the record tn declares: a
// record holds data, and code that acts on it belongs to a shell.
func (c checker) checkRecordMethods(tn *types.TypeName) {
	named, ok := tn.Type().(*types.Named)
	if !ok {
		return
	}
	for method := range named.Methods() {
		c.Pass.Reportf(method.Pos(), "record %s declares method %s: a record holds only plain data that an adapter reads or writes at a boundary; move the method to a shell that holds the record, or, if %s is a shell, remove its field tags",
			tn.Name(), method.Name(), tn.Name())
	}
}

// checkRecordFields reports each of a record's fields, and of its
// anonymous struct fields, that is unexported or blank, has no tag, or
// holds a project type other than a record or an empty struct.
func (c checker) checkRecordFields(owner string, fields []structroles.Field) {
	for _, f := range fields {
		c.checkFieldName(owner, structroles.ClassRecord, f.Var)
		if f.Tag == "" {
			c.Pass.Reportf(f.Var.Pos(), "record %s has field %s with no tag: tag every field of a record with what it is called outside (json, db, arg)",
				owner, f.Var.Name())
		}
		if len(f.Fields) > 0 {
			c.checkRecordFields(owner, f.Fields)
			continue
		}
		c.eachHeldProjectType(f.Var.Type(), func(t types.Type, what string) {
			c.Pass.Reportf(f.Var.Pos(), "record %s has field %s holding %s, a project %s: a record holds only built-in, standard-library and other modules' types and other records, and slices, maps and pointers of these; have its adapter convert to and from project types",
				owner, f.Var.Name(), c.typeString(t), what)
		})
	}
}

// eachHeldProjectType calls visit with each project type t holds that a
// record can't, and what it is, looking through unnamed pointers, slices,
// arrays, maps, chans and structs.
func (c checker) eachHeldProjectType(t types.Type, visit func(types.Type, string)) {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		c.eachHeldProjectNamed(u, visit)
	case *types.Pointer:
		c.eachHeldProjectType(u.Elem(), visit)
	case *types.Slice:
		c.eachHeldProjectType(u.Elem(), visit)
	case *types.Array:
		c.eachHeldProjectType(u.Elem(), visit)
	case *types.Chan:
		c.eachHeldProjectType(u.Elem(), visit)
	case *types.Map:
		c.eachHeldProjectType(u.Key(), visit)
		c.eachHeldProjectType(u.Elem(), visit)
	case *types.Struct:
		for f := range u.Fields() {
			c.eachHeldProjectType(f.Type(), visit)
		}
	}
}

// eachHeldProjectNamed calls visit with named, or each project type it
// holds, when a record can't hold it, and what it is. A record may hold a
// type that isn't the project's, a project record or empty struct, and a
// project named pointer, slice, map or array of these.
func (c checker) eachHeldProjectNamed(named *types.Named, visit func(types.Type, string)) {
	if !c.Roles.IsProjectType(named) {
		return
	}
	if class, ok := c.Roles.ClassOf(named); ok {
		switch class {
		case structroles.ClassRecord, structroles.ClassEmpty:
		case structroles.ClassValue:
			visit(named, "value type")
		case structroles.ClassShell:
			visit(named, "shell struct")
		}
		return
	}
	if c.Roles.IsValueType(named) {
		visit(named, "value type")
		return
	}
	switch u := named.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Array:
		c.eachHeldProjectType(u, visit)
	default:
		visit(named, "type that isn't a record")
	}
}

// checkInstances reports each instantiation of a generic project value
// struct with a type argument that isn't value-safe: one spelled out, or
// one in the parameters or results of an instantiated generic function.
func (c checker) checkInstances() {
	ids := make([]*ast.Ident, 0, len(c.Pass.TypesInfo.Instances))
	for id := range c.Pass.TypesInfo.Instances {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a *ast.Ident, b *ast.Ident) int { return cmp.Compare(a.Pos(), b.Pos()) })
	for _, id := range ids {
		switch t := c.Pass.TypesInfo.Instances[id].Type.(type) {
		case *types.Named:
			c.checkTypeArgs(id.Pos(), t)
		case *types.Signature:
			report := func(named *types.Named) { c.checkTypeArgs(id.Pos(), named) }
			eachInstance(t.Params(), report)
			eachInstance(t.Results(), report)
		}
	}
}

// eachInstance calls visit with each instantiated named type in vars'
// types, looking through unnamed types and type arguments.
func eachInstance(vars *types.Tuple, visit func(*types.Named)) {
	for v := range vars.Variables() {
		eachInstanceIn(v.Type(), visit)
	}
}

// eachInstanceIn calls visit with each instantiated named type in t,
// looking through unnamed types and type arguments.
func eachInstanceIn(t types.Type, visit func(*types.Named)) {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		if u.TypeArgs().Len() == 0 {
			return
		}
		visit(u)
		for arg := range u.TypeArgs().Types() {
			eachInstanceIn(arg, visit)
		}
	case *types.Pointer:
		eachInstanceIn(u.Elem(), visit)
	case *types.Slice:
		eachInstanceIn(u.Elem(), visit)
	case *types.Array:
		eachInstanceIn(u.Elem(), visit)
	case *types.Chan:
		eachInstanceIn(u.Elem(), visit)
	case *types.Map:
		eachInstanceIn(u.Key(), visit)
		eachInstanceIn(u.Elem(), visit)
	case *types.Struct:
		for f := range u.Fields() {
			eachInstanceIn(f.Type(), visit)
		}
	case *types.Signature:
		eachInstance(u.Params(), visit)
		eachInstance(u.Results(), visit)
	}
}

// checkTypeArgs reports, at pos, each type argument of named that isn't
// value-safe, when named instantiates a generic project value struct.
func (c checker) checkTypeArgs(pos token.Pos, named *types.Named) {
	class, ok := c.Roles.ClassOf(named)
	if !ok || class != structroles.ClassValue {
		return
	}
	for arg := range named.TypeArgs().Types() {
		kind := c.Roles.KindOf(arg)
		if kind == structroles.KindValueSafe {
			continue
		}
		c.Pass.Reportf(pos, "%s is instantiated with %s, a %s: instantiate a value only with types a value may hold: %s",
			c.objectString(named.Obj()), c.typeString(arg), kind, valueSafe)
	}
}

// typeString returns t as the package being analyzed would write it.
func (c checker) typeString(t types.Type) string {
	return types.TypeString(t, c.qualifier)
}

// objectString returns tn's name as the package being analyzed would write
// it.
func (c checker) objectString(tn *types.TypeName) string {
	if q := c.qualifier(tn.Pkg()); q != "" {
		return q + "." + tn.Name()
	}
	return tn.Name()
}

// qualifier names pkg by its package name, and the package being analyzed
// by nothing.
func (c checker) qualifier(pkg *types.Package) string {
	if pkg == nil || pkg == c.Pass.Pkg {
		return ""
	}
	return pkg.Name()
}
