// @@
// @ Author       : Eacher
// @ Date         : 2026-08-18 11:37:12
// @ LastEditTime : 2026-09-04 16:06:10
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
	"go/types"
	"log/slog"
	"strconv"
	"strings"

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
				switch ptr := v.Type.(type) {
				case *ast.Ident:
					slog.Error("double typedef", "name", o.Name.Name, "cname", ptr.Name)
				case *ast.FuncType:
					slog.Error("double typedef", "name", o.Name.Name, "cnamefunc")
				default:
					slog.Error("double typedef", "name", o.Name.Name, "cname default")
				}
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
	startN, lens := decSlicePtr(ptr.CCInit)
	cname, spex, ident, tag := "", "", &ast.Ident{Name: startN}, ptr.CCInit.Type().Typedef().NameTok()
	name, ist := tag.SrcStr(), ptr.CCDec.Type().Typedef() != nil
	ptr.Name = CheckName(0, name)

	_, ccDec, _, _ := baseSlicePtr(ptr.CCInit.Type())
	if ccDec.Kind() == cc.Function {
		ptr.Tok = token.FUNC
	} else {
		ptr.Type, ptr.Tok = _field2Expr(ident, lens), token.TYPE
		var base *types.Basic
		base, ccDec, _, _ = baseSlicePtr(ptr.CCDec.Type())
		switch ccDec.Kind() {
		case cc.Struct:
			tag := ccDec.(*cc.StructType).Tag()
			spex, cname = "C.struct_", tag.SrcStr()
		case cc.Union:
			tag := ccDec.(*cc.UnionType).Tag()
			spex, cname = "C.union_", tag.SrcStr()
		case cc.Enum:
			tag := ccDec.(*cc.EnumType).Tag()
			spex, cname = "C.enum_", tag.SrcStr()
		case cc.Void:
			spex, cname = "unsafe.Pointer", ""
			if len(startN) > 0 {
				startN = startN[1:]
			}
		default:
			cname = base.Name()
		}
		if ist {
			tag = ptr.CCDec.Type().Typedef().NameTok()
			cname = tag.SrcStr()
		}
	}
	mutex.Lock()
	defer mutex.Unlock()
	if v, ok := typedefMaps[name]; ok {
		switch ptr := v.Type.(type) {
		case *ast.Ident:
			slog.Error("double typedef", "name", name, "cname", ptr.Name)
		case *ast.FuncType:
			slog.Error("double typedef", "name", name, "cnamefunc")
		default:
			slog.Error("double typedef", "name", name, "cname default")
		}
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
		if err = fu.results(ptr.CCDec); err != nil {
			return err
		}
		if err = fu.params(); err != nil {
			return err
		}
		if ptr.Type = &fu._type; ptr.CCInit.IsTypename() {
			ptr.Tok = token.TYPE
			return nil
		}
		ptr.Name.Name = parser.prefix + ptr.Name.Name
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

type Declaration[T cc.DeclarationSpecifiers | cc.StructDeclaration] struct {
	ccType *T
	ccDec  cc.Type
}

func _objectField2Expr[T cc.DeclarationSpecifiers | cc.StructDeclaration](ccType *Declaration[T], startN string, lens []int64, i int) (string, string, string, []int64) {
	var (
		ccDec      cc.Type
		ccTypeSpec *cc.TypeSpecifier
	)
	switch ptr := any(ccType).(type) {
	case *Declaration[cc.DeclarationSpecifiers]:
		ccDec, ccTypeSpec = ptr.ccDec, ptr.ccType.TypeSpecifier
		if ccTypeSpec == nil {
			ccDec = ptr.ccDec
			slist := ptr.ccType.DeclarationSpecifiers
			for slist.Case != cc.DeclarationSpecifiersTypeSpec {
				slist = slist.DeclarationSpecifiers
			}
			ccTypeSpec = slist.TypeSpecifier
		}
	case *Declaration[cc.StructDeclaration]:
		ccDec, ccTypeSpec = ptr.ccDec, ptr.ccType.SpecifierQualifierList.TypeSpecifier
		if ccTypeSpec == nil {
			slist := ptr.ccType.SpecifierQualifierList
			for slist.Case != cc.SpecifierQualifierListTypeSpec {
				slist = slist.SpecifierQualifierList
			}
			ccTypeSpec = slist.TypeSpecifier
		}
	}

	prefix, typedef := "", ""
	if ccTypeSpec.Case == cc.TypeSpecifierTypeName {
		startN, lens, typedef = "", []int64{}, ccTypeSpec.Token.SrcStr()
	} else {
		switch ccDec.Kind() {
		case cc.Struct:
			tag := ccDec.(*cc.StructType).Tag()
			prefix, typedef = "struct_", tag.SrcStr()
		case cc.Union:
			tag := ccDec.(*cc.UnionType).Tag()
			prefix, typedef = "union_", tag.SrcStr()
		case cc.Enum:
			tag := ccDec.(*cc.EnumType).Tag()
			prefix, typedef = "enum_", tag.SrcStr()
		case cc.Function:
			slog.Error("not sud Function")
		case cc.Void:
			if len(startN) > 0 {
				startN = startN[1:]
			}
			typedef = "unsafe.Pointer"
		}
	}
	if ccDec.Kind() != cc.Void && !checkTypeName(typedef) {
		prefix = "C." + prefix
	}
	return prefix, typedef, startN, lens
}

func _field2Expr(ident *ast.Ident, lens []int64) ast.Expr {
	var elt *ast.ArrayType
	var expr ast.Expr = ident
	for k, v := range lens {
		_elt := &ast.ArrayType{Len: &ast.Ident{Name: strconv.Itoa(int(v))}}
		if k == 0 {
			expr = _elt
		} else {
			elt.Elt = _elt
		}
		elt = _elt
	}
	if elt != nil {
		elt.Elt = ident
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
			startN, lens := decSlicePtr(list.StructDeclaration.StructDeclaratorList.StructDeclarator.Declarator)
			base, ccDec, _startN, _lens := baseSlicePtr(ccfield.Type())

			ident := &ast.Ident{Name: ""}
			if base != nil {
				ident.Name = _startN + base.Name()
				lens = _lens
			} else {
				st := Declaration[cc.StructDeclaration]{ccType: list.StructDeclaration, ccDec: ccDec}
				prefix, typedef, _, _ := _objectField2Expr(&st, _startN, _lens, i)
				if _, ok := strings.CutPrefix(prefix, "C."); prefix != "" && !ok {
					prefix = "C." + prefix
				}
				typedef = prefix + typedef
				ident = CheckName(i, typedef)
				ident.Name = startN + ident.Name
			}
			field.Type = _field2Expr(ident, lens)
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

func (ptr *_func) results(ccType *cc.DeclarationSpecifiers) error {
	results, field := ptr._type.Results, &ast.Field{}
	if ptr.ccType.Result().Kind() != cc.Void {
		startN, lens := "", []int64{}
		base, ccDec, _startN, _lens := baseSlicePtr(ptr.ccType.Result())
		var ident *ast.Ident
		if base != nil {
			startN += _startN
			ident = &ast.Ident{Name: startN + base.Name()}
			lens = append(lens, _lens...)
		} else {
			var prefix, typedef string
			st := Declaration[cc.DeclarationSpecifiers]{ccType: ccType, ccDec: ccDec}
			prefix, typedef, startN, lens = _objectField2Expr(&st, startN, lens, 0)
			if _, ok := strings.CutPrefix(prefix, "C."); !ok {
				prefix = ""
			}
			typedef = prefix + typedef
			ident = CheckName(0, typedef)
			ident.Name = startN + ident.Name
		}
		if ptr.rst = ident.Name; startN != "" {
			ptr.rst = fmt.Sprintf("(%s)", ptr.rst)
		}
		field.Type, ptr.rskv.Name = _field2Expr(ident, lens), "___r0"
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
		ccTypeSpec := list.ParameterDeclaration.DeclarationSpecifiers.TypeSpecifier
		if ccTypeSpec == nil {
			slist := list.ParameterDeclaration.DeclarationSpecifiers
			for slist.Case != cc.DeclarationSpecifiersTypeSpec {
				slist = slist.DeclarationSpecifiers
			}
			ccTypeSpec = slist.TypeSpecifier
		}

		if ident.Name == "C" {
			ident.Name = fmt.Sprintf("C%d", k)
		}
		field = new(ast.Field)
		field.Names = append(field.Names, ident)

		var (
			oldstartN string
			oldlens   []int64
			startN    string
			lens      []int64
		)
		if list.ParameterDeclaration.Case == cc.ParameterDeclarationAbstract {
			oldstartN, oldlens = absSlicePtr(list.ParameterDeclaration.AbstractDeclarator)
		} else {
			oldstartN, oldlens = decSlicePtr(list.ParameterDeclaration.Declarator)
		}
		base, ccDec, _startN, _lens := baseSlicePtr(tptr)
		st := Declaration[cc.DeclarationSpecifiers]{ccType: list.ParameterDeclaration.DeclarationSpecifiers, ccDec: ccDec}
		var ident1 *ast.Ident
		var prefix, typedef string
		if base != nil {
			ident1 = &ast.Ident{Name: oldstartN + _startN + base.Name()}
			lens = append(oldlens, _lens...)
		} else {
			prefix, typedef, startN, lens = _objectField2Expr(&st, oldstartN, oldlens, k)
			if ccTypeSpec.Case == cc.TypeSpecifierTypeName {
				startN, lens = oldstartN, oldlens
			}
			if _, ok := strings.CutPrefix(prefix, "C."); !ok {
				prefix = ""
			}
			typedef = prefix + typedef
			ident1 = CheckName(k, typedef)
			ident1.Name = startN + ident1.Name
		}
		field.Type = _field2Expr(ident1, lens)

		{
			slice, ctype := "", ""
			prefix, typedef, startN, lens = _objectField2Expr(&st, oldstartN, oldlens, k)
			if _, ok := strings.CutPrefix(prefix, "C."); ccDec.Kind() != cc.Void && !ok {
				prefix = "C." + prefix
			}
			ctype = prefix + typedef
			if ccTypeSpec.Case == cc.TypeSpecifierTypeName {
				startN, lens, ctype = oldstartN, oldlens, ctype
			} else if base != nil {
				startN, lens, ctype = oldstartN, oldlens, aliasBasicMaps[ccDec.Kind()]
			}
			for _, v := range lens {
				slice = fmt.Sprintf("%s[%d]", slice, v)
			}
			cname := ident.Name
			if startN != "" || _startN != "" {
				ctype = fmt.Sprintf("(%s%s%s)", slice, startN, ctype)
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
		fmtstr := "%s(%s), "
		if ptr.rst[0] == '(' {
			fmtstr = "%s(unsafe.Pointer(%s)), "
		}
		ptr.rst = fmt.Sprintf(fmtstr, ptr.rst, ptr.rskv.Name)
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
