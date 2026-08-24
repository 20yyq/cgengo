// @@
// @ Author       : Eacher
// @ Date         : 2026-08-18 11:37:12
// @ LastEditTime : 2026-08-24 10:26:23
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package parser

import (
	"cgengo/generate"
	"cgengo/translate"
	"fmt"
	"go/ast"
	"go/token"
	"log/slog"
	"strconv"

	"modernc.org/cc/v4"
)

func _init(o *translate.Type, typedef *cc.InitDeclaratorList) *translate.Type {
	if o.CCDec == nil {
		return nil
	}
	if o.CCTypeSpec = o.CCDec.TypeSpecifier; o.CCDec.DeclarationSpecifiers != nil {
		o.CCTypeSpec = o.CCDec.DeclarationSpecifiers.TypeSpecifier
	}
	if typedef != nil {
		o.CCInit = typedef.InitDeclarator.Declarator
		if o.CCInit.DirectDeclarator.Case == cc.DirectDeclaratorFuncParam {
			if o.CCInit.IsTypename() {
				return _typedef(o)
			}
			o.Tok = token.FUNC
			o.Name = &ast.Ident{Name: o.CCInit.Name()}
			mutex.Lock()
			defer mutex.Unlock()
			if v, ok := typedefMaps[o.Name.Name]; ok {
				slog.Error("double func", "name", o.Name.Name, "cname", v.Type.(*ast.Ident).Name)
				return nil
			}
			typedefMaps[o.Name.Name] = o
			return o
		}
		if !o.CCInit.IsTypename() {
			slog.Error(o.CCInit.Type().String(), "IsExtern", o.CCInit.IsExtern(), "IsStatic", o.CCInit.IsStatic(), "IsInline", o.CCInit.IsInline())
			return nil
		}
		switch o.CCTypeSpec.Case {
		case cc.TypeSpecifierEnum, cc.TypeSpecifierStructOrUnion:
			if o.CCTypeSpec.StructOrUnionSpecifier != nil && o.CCTypeSpec.StructOrUnionSpecifier.Case != cc.StructOrUnionSpecifierTag {
				break
			}
			if o.CCTypeSpec.EnumSpecifier != nil && o.CCTypeSpec.EnumSpecifier.Case != cc.EnumSpecifierTag {
				break
			}
			fallthrough
		default:
			ptr := _typedef(o)
			// tptr := o.CCInit.Type().Typedef()
			// tag := tptr.NameTok()
			// fmt.Println("basetype: ", tag.SrcStr(), o.name.Name)
			return ptr
		}
	}
	return _makeType(o)
}

func _typedef(ptr *translate.Type) *translate.Type {
	ccDec, _, startN, lens := typedefInfo(ptr.CCInit.Type())
	ident, tag := &ast.Ident{Name: startN}, ptr.CCInit.Type().Typedef().NameTok()
	cname, _ := toBaseType(ccDec)
	name, ist := tag.SrcStr(), ptr.CCDec.Type().Typedef() != nil
	if ist {
		tag = ptr.CCDec.Type().Typedef().NameTok()
		cname = tag.SrcStr()
	}

	if len(lens) < 1 {
		ptr.Type = ident
	}
	var elt *ast.ArrayType
	for _, v := range lens {
		_elt := &ast.ArrayType{Len: &ast.Ident{Name: strconv.Itoa(int(v))}}
		if ptr.Type == nil {
			ptr.Type = _elt
		} else {
			elt.Elt = _elt
		}
		elt = _elt
	}
	ptr.Name, ptr.Tok = CheckName(0, name), token.TYPE
	if elt != nil {
		elt.Elt = ident
	}
	spex := ""
	switch ccDec.Kind() {
	case cc.Function:
		ptr.Tok = token.FUNC
		ptr.Type = nil
	case cc.Struct:
		spex = "C.struct_"
	case cc.Union:
		spex = "C.union_"
	case cc.Enum:
		spex = "C.enum_"
	case cc.Void:
		spex, cname = "unsafe.Pointer", ""
		if len(startN) > 0 {
			startN = startN[1:]
		}
	}
	mutex.Lock()
	defer mutex.Unlock()
	if v, ok := typedefMaps[name]; ok {
		slog.Error("double typedef", "name", name, "cname", v.Type.(*ast.Ident).Name)
		return nil
	}
	typedefMaps[name] = ptr
	if _, ok := typedefMaps[cname]; !ok {
		if ist {
			cname = fmt.Sprintf("C.%s", cname)
		} else {
			cname = fmt.Sprintf("%s%s", spex, cname)
		}
	}
	ident.Name = fmt.Sprintf("%s%s", ident.Name, cname)
	return ptr
}

func _makeType(ptr *translate.Type) *translate.Type {
	tag, spex, isTag := cc.Token{}, "", false
	switch ptr.CCDec.Type().Kind() {
	case cc.Struct:
		// cc.Struct
		ccType := ptr.CCDec.Type().(*cc.StructType)
		tag, spex = ccType.Tag(), "C.struct_"
		isTag = ptr.CCTypeSpec.StructOrUnionSpecifier.Case == cc.StructOrUnionSpecifierTag
	case cc.Union:
		// cc.Union
		ccType := ptr.CCDec.Type().(*cc.UnionType)
		tag, spex = ccType.Tag(), "C.union_"
		isTag = ptr.CCTypeSpec.StructOrUnionSpecifier.Case == cc.StructOrUnionSpecifierTag
	case cc.Enum:
		// cc.Enum
		ccType := ptr.CCDec.Type().(*cc.EnumType)
		tag, spex = ccType.Tag(), "C.enum_"
		isTag = ptr.CCTypeSpec.EnumSpecifier.Case == cc.EnumSpecifierTag
	case cc.Function:
		slog.Error("makeType Function not supy", "Kind", ptr.CCDec.Type().Kind())
		return nil
	case cc.Void:
		fallthrough
	default:
		slog.Error("makeType not supy", "Kind", ptr.CCDec.Type().Kind())
		return nil
	}
	name := tag.SrcStr()
	ident := &ast.Ident{Name: name}
	if ptr.CCInit != nil && name == "" {
		name = ptr.CCInit.Name()
		ident.Name = name
	}
	ptr.Name, ptr.Tok = CheckName(0, name), token.TYPE
	if isTag && name != "" {
		ptr.Type = ident
		mutex.Lock()
		if _, ok := typedefMaps[name]; ptr.CCInit == nil && !ok {
			ident.Name = spex + name
		}
		typedefMaps[name] = ptr
		mutex.Unlock()
		return ptr
	}
	if name == "" {
		slog.Error("makeType name empty", "Type", ptr.CCDec.Type().String())
		return nil
	}
	var subtype *translate.Type
	if ptr.CCInit != nil && name != ptr.CCInit.Name() {
		obj := generate.GetType()
		obj.Type = translate.Type{Name: CheckName(0, ptr.CCInit.Name()), Tok: token.TYPE, Type: ptr.Name}
		subtype = &obj.Type
		obj.Close()
		// ptr.subtype.name = &ast.Ident{Name: ptr.CCInit.Name()}
	}
	mutex.Lock()
	typedefMaps[name] = ptr
	if subtype != nil {
		typedefMaps[ptr.CCInit.Name()] = subtype
	}
	mutex.Unlock()
	return ptr
}

func Parser(ptr *translate.Type) error {
	if ptr.Type != nil {
		return nil
	}
	if ptr.Tok == token.FUNC {
		fu := _func{}
		err := fu.init(ptr.CCInit)
		if err != nil {
			return err
		}
		if err = fu.results(); err != nil {
			return err
		}
		if err = fu.params(); err != nil {
			return err
		}
		if ptr.Type = &fu._type; ptr.CCInit.IsTypename() {
			ptr.Tok = token.TYPE
			return nil
		}
		if err = fu.body(); err != nil {
			return err
		}
		ptr.Body = &fu._body
		return nil
	}

	switch ptr.CCDec.Type().Kind() {
	case cc.Struct:
		st := _struct_union[cc.StructType](ptr.CCTypeSpec)
		ptr.Type = st
	case cc.Union:
		st := _struct_union[cc.UnionType](ptr.CCTypeSpec)
		ptr.Type = st
	case cc.Enum:
		_ident, _decl := _enum(ptr.CCTypeSpec)
		if _ident == nil {
			slog.Error("Parser Enum error nil")
			return nil
		}
		if len(_decl.Specs) > 0 {
			_decl.Specs[0].(*ast.ValueSpec).Type = ptr.Name
		}
		ptr.Type, ptr.Const = _ident, _decl
	}
	return nil
}

func _field_type(cname string, ccDec cc.Type, typedef *cc.Declarator, startN string, lens []int64, i int) ast.Expr {
	ident := CheckName(i, cname)
	switch ccDec.Kind() {
	case cc.Struct:
		if !checkTypeName(cname) {
			name := "C.struct_" + ident.Name
			if typedef != nil {
				name = "C." + typedef.Name()
			}
			ident.Name = name
		}
	case cc.Union:
		if !checkTypeName(cname) {
			name := "C.union_" + ident.Name
			if typedef != nil {
				name = "C." + typedef.Name()
			}
			ident.Name = name
		}
	case cc.Enum:
		if !checkTypeName(cname) {
			name := "C.enum_" + ident.Name
			if typedef != nil {
				name = "C." + typedef.Name()
			}
			ident.Name = name
		}
	case cc.Function:
		slog.Error("not sud Function", "base", cname, typedef.Name())
	case cc.Void:
		if len(startN) > 0 {
			startN = startN[1:]
		}
	}
	ident.Name = startN + ident.Name

	var elt *ast.ArrayType
	var expr ast.Expr
	for _, v := range lens {
		_elt := &ast.ArrayType{Len: &ast.Ident{Name: strconv.Itoa(int(v))}}
		if expr == nil {
			expr = _elt
		} else {
			elt.Elt = _elt
		}
		elt = _elt
	}
	if elt != nil {
		elt.Elt = ident
	} else {
		expr = ident
	}
	return expr
}

func _struct_union[T cc.StructType | cc.UnionType](ccTypeSpec *cc.TypeSpecifier) *ast.StructType {
	if ccTypeSpec.Case != cc.TypeSpecifierStructOrUnion || ccTypeSpec.StructOrUnionSpecifier.Case == cc.StructOrUnionSpecifierTag {
		return nil
	}
	var (
		ccType interface {
			NumFields() int
			FieldByIndex(i int) *cc.Field
		}
		ptr *T
	)
	switch any(ptr).(type) {
	case *cc.StructType:
		ccType = ccTypeSpec.StructOrUnionSpecifier.Type().(*cc.StructType)
	case *cc.UnionType:
		ccType = ccTypeSpec.StructOrUnionSpecifier.Type().(*cc.UnionType)
	}
	st := &ast.StructType{Fields: &ast.FieldList{}}
	st.Fields.List = make([]*ast.Field, ccType.NumFields())
	list := ccTypeSpec.StructOrUnionSpecifier.StructDeclarationList

	for i := range ccType.NumFields() {
		st.Fields.List[i] = &ast.Field{Names: []*ast.Ident{{}}}
		field, ccfield := st.Fields.List[i], ccType.FieldByIndex(i)
		ident := CheckName(i, ccfield.Name())
		field.Names[0].Name, ccTypeSpec = ident.Name, list.StructDeclaration.SpecifierQualifierList.TypeSpecifier

		switch ccfield.Type().Kind() {
		case cc.Struct:
			_st := _struct_union[cc.StructType](ccTypeSpec)
			if _st != nil {
				field.Type = _st
			}
		case cc.Union:
			_st := _struct_union[cc.UnionType](ccTypeSpec)
			if _st != nil {
				field.Type = _st
			}
		case cc.Enum:
			// TODO field Enum NOT
			if _ident, _ := _enum(ccTypeSpec); _ident != nil {
				field.Type = _ident
			}
		}
		if field.Type == nil {
			ccDec, typedef, startN, lens := typedefInfo(ccfield.Type())
			cname, base := toBaseType(ccDec)
			if !base && typedef.Name() != "" {
				cname = typedef.Name()
			}
			if ccfield.Type().Typedef() != nil && typedef.Name() == ccfield.Type().Typedef().Name() {
				startN, lens = "", []int64{}
			}
			field.Type = _field_type(cname, ccDec, typedef, startN, lens, i)
		}
		list = list.StructDeclarationList
	}
	return st
}

func _enum(ccTypeSpec *cc.TypeSpecifier) (*ast.Ident, *ast.GenDecl) {
	if ccTypeSpec.Case != cc.TypeSpecifierEnum {
		return nil, nil
	}
	decl, ident, name := &ast.GenDecl{Tok: token.CONST}, &ast.Ident{Name: "int64"}, ""
	v, maps, ccType := int64(-999999), map[string]int64{}, ccTypeSpec.EnumSpecifier.Type().(*cc.EnumType)
	for k, next := range ccType.Enumerators() {
		name = next.Token.SrcStr()
		maps[name] = v
		if next.Case == cc.EnumeratorExpr {
			switch val := next.Value().(type) {
			case cc.StringValue:
				v1, _ := strconv.Atoi(string(val))
				maps[name] = int64(v1)
			case cc.Int64Value:
				maps[name] = int64(val)
			case cc.UInt64Value:
				maps[name] = int64(val)
				ident.Name = "uint64"
			default:
				maps[name] = 0
			}
		}
		if k == 0 {
			if maps[name] == -999999 {
				maps[name], v = 0, 0
			}
		}
		v = maps[name]
		decl.Specs = append(decl.Specs, &ast.ValueSpec{
			Names:  []*ast.Ident{{Name: name}},
			Values: []ast.Expr{&ast.Ident{Name: strconv.Itoa(int(v))}},
		})
		v++
	}
	return ident, decl
}

type _func struct {
	list           *cc.ParameterList
	ccType         *cc.FunctionType
	_type          ast.FuncType
	_body          ast.BlockStmt
	name, rst, rsv string
	rskv           ast.Ident
}

func (ptr *_func) init(ccInit *cc.Declarator) error {
	ptr._type.Results, ptr._type.Params, ptr.list = &ast.FieldList{}, &ast.FieldList{}, ccInit.DirectDeclarator.ParameterTypeList.ParameterList
	tag, _t := ccInit.NameTok(), ccInit.Type()
	if _t.Kind() == cc.Ptr {
		ccptr := _t.(*cc.PointerType)
		for ccptr != nil {
			_t = ccptr.Elem()
			ccptr, _ = _t.(*cc.PointerType)
		}
	}
	ptr.ccType, ptr.name = _t.(*cc.FunctionType), tag.SrcStr()
	return nil
}

func (ptr *_func) results() error {
	results, field := ptr._type.Results, &ast.Field{}
	if ptr.ccType.Result().Kind() != cc.Void {
		ccDec, typedef, startN, lens := typedefInfo(ptr.ccType.Result())
		cname, base := toBaseType(ccDec)
		if !base && typedef.Name() != "" {
			cname = typedef.Name()
		}
		if ptr.ccType.Result().Typedef() != nil && typedef.Name() == ptr.ccType.Result().Typedef().Name() {
			startN, lens = "", []int64{}
		}
		field.Type = _field_type(cname, ccDec, typedef, startN, lens, 0)
		switch field.Type.(type) {
		case *ast.Ident:
			ptr.rst, ptr.rskv.Name = field.Type.(*ast.Ident).Name, "___r0"
		case *ast.ArrayType:

		}
		results.List = append(results.List, field)
	}
	results.List = append(results.List, &ast.Field{Type: &ast.Ident{Name: "error"}})
	return nil
}

func (ptr *_func) params() error {
	params, field := ptr._type.Params, &ast.Field{}
	list := ptr.list
	for k, next := range ptr.ccType.Parameters() {
		if next.Type().Kind() == cc.Void {
			break
		}
		ident, tptr := CheckName(k, next.Name()), list.ParameterDeclaration.DeclarationSpecifiers.Type()
		if ident.Name == "C" {
			ident.Name = fmt.Sprintf("C%d", k)
		}
		field = new(ast.Field)
		field.Names = append(field.Names, ident)
		ccDec, typedef, _startN, lens := typedefInfo(tptr)
		cname, base := toBaseType(ccDec)
		baseName := cname
		if !base && typedef.Name() != "" {
			cname = typedef.Name()
		}
		if tptr.Typedef() != nil && typedef.Name() == tptr.Typedef().Name() {
			if !base {
				baseName = typedef.Name()
			}
			lens = []int64{}
			cname = baseName
		}
		startN := ""
		_, typedef, startN, _ = typedefInfo(next.Type())
		if !base {
			if tptr.Typedef() != nil {
				if tptr.Kind() == cc.Ptr {
					_startN = startN[len(_startN):]
					if typedef.Name() == tptr.Typedef().Name() {
						startN = _startN
					}
				}
			} else {
				_startN = startN
			}
		} else {
			_startN += startN
		}
		field.Type = _field_type(baseName, ccDec, typedef, _startN, lens, k)
		{
			slice := ""
			for _, v := range lens {
				slice = fmt.Sprintf("%s[%d]", slice, v)
			}
			ctype := to_Ctype(ccDec, typedef, &startN)
			if startN != "" || slice != "" {
				ctype = fmt.Sprintf("(%s%s%s)", slice, startN, ctype)
			}
			cname = ident.Name
			if next.Type().Kind() == cc.Ptr {
				cname = fmt.Sprintf("unsafe.Pointer(%s)", cname)
			}
			ptr.rsv = fmt.Sprintf("%s%s(%s), ", ptr.rsv, ctype, cname)
		}
		list = list.ParameterList
		params.List = append(params.List, field)
	}
	return nil
}

func (ptr *_func) body() error {
	if ptr.rst != "" {
		ptr.rst = fmt.Sprintf("%s(%s), ", ptr.rst, ptr.rskv.Name)
		ptr.rskv.Name = ptr.rskv.Name + " :="
	}
	if len(ptr.rsv) > 2 {
		ptr.rsv = ptr.rsv[:len(ptr.rsv)-2]
	}

	ptr.rskv.Name = fmt.Sprintf("%s C.%s(%s)", ptr.rskv.Name, ptr.name, ptr.rsv)
	rs := &ast.ReturnStmt{}
	rs.Results = append(rs.Results, &ast.Ident{Name: fmt.Sprintf("%s nil", ptr.rst)})
	ptr._body.List = append(ptr._body.List, &ast.ExprStmt{X: &ptr.rskv}, rs)
	return nil
}

func to_Ctype(ccDec cc.Type, typedef *cc.Declarator, startN *string) string {
	cname := ""
	if typedef != nil {
		tag := typedef.NameTok()
		cname = "C." + tag.SrcStr()
		return cname
	}

	base := findBaseType(ccDec)
	if base != nil {
		cname = aliasBasicMaps[ccDec.Kind()]
		return cname
	}
	switch ccDec.Kind() {
	case cc.Struct:
		tag := ccDec.(*cc.StructType).Tag()
		cname = "C.struct_" + tag.SrcStr()
	case cc.Union:
		tag := ccDec.(*cc.UnionType).Tag()
		cname = "C.union_" + tag.SrcStr()
	case cc.Enum:
		tag := ccDec.(*cc.EnumType).Tag()
		cname = "C.enum_" + tag.SrcStr()
	case cc.Void:
		cname = "unsafe.Pointer"
		if len(*startN) > 0 {
			*startN = (*startN)[1:]
		}
	}
	return cname
}
