// @@
// @ Author       : Eacher
// @ Date         : 2026-08-18 15:09:22
// @ LastEditTime : 2026-08-26 16:11:46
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
	"slices"
	"strconv"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"modernc.org/cc/v4"
)

func GetCmd(_ *pflag.FlagSet) *cobra.Command {
	parser.cmd = cobra.Command{
		Use:   "parser",
		Short: "parser c file",
		RunE:  parser.running,
	}
	return &parser.cmd
}

var parser self

type self struct {
	cmd cobra.Command
}

func (c *self) running(_ *cobra.Command, _ []string) error {
	ast, err := translate.Translate()
	if err != nil {
		return err
	}
	if err = generate.Init(); err != nil {
		return err
	}

	tl, wg, _t := ast.TranslationUnit, sync.WaitGroup{}, (*translate.Type)(nil)
	for tl != nil {
		obj := generate.GetType()
		_t = Generate(&obj.Type, tl)
		if tl = tl.TranslationUnit; _t == nil {
			obj.Delete()
			continue
		}
		wg.Go(func() {
			Parser(&obj.Type)
			obj.Close()
		})
	}
	wg.Wait()
	generate.Println()
	return nil
}

func Generate(o *translate.Type, tl *cc.TranslationUnit) *translate.Type {
	ccExt := tl.ExternalDeclaration
	if translate.FileIsParser(tl.Position().Filename) {
		switch ccExt.Case {
		default:
			fallthrough
		case cc.ExternalDeclarationFuncDef, cc.ExternalDeclarationAsmStmt, cc.ExternalDeclarationEmpty:
			fmt.Println("ExternalDeclarationFuncDef")
			fmt.Println("ExternalDeclarationEmpty")
		case cc.ExternalDeclarationDecl:
			o.CCDec = ccExt.Declaration.DeclarationSpecifiers
			return _init(o, ccExt.Declaration.InitDeclaratorList)
		}
	}
	return nil
}

var (
	typedefMaps = map[string]*translate.Type{}
	mutex       sync.RWMutex

	aliasBasicMaps = map[cc.Kind]string{
		cc.Long:              "C.long",
		cc.ULong:             "C.ulong",
		cc.UInt:              "C.uint",
		cc.UShort:            "C.ushort",
		cc.Short:             "C.short",
		cc.LongLong:          "C.longlong",
		cc.ULongLong:         "C.ulonglong",
		cc.SChar:             "C.schar",
		cc.UChar:             "C.uchar",
		cc.Double:            "C.double",
		cc.Float:             "C.float",
		cc.Int:               "C.int",
		cc.Bool:              "C._Bool",
		cc.Char:              "C.char",
		cc.BFloat16:          "C.__bf16",
		cc.ComplexChar:       "C._Complex char",
		cc.ComplexDouble:     "C._Complex double",
		cc.ComplexFloat:      "C._Complex float",
		cc.ComplexFloat16:    "C._Complex _Float16",
		cc.ComplexInt:        "C._Complex int",
		cc.ComplexLong:       "C._Complex long",
		cc.ComplexLongDouble: "C._Complex long double",
		cc.ComplexLongLong:   "C._Complex long long",
		cc.ComplexShort:      "C._Complex short",
		cc.ComplexUInt:       "C._Complex unsigned",
		cc.ComplexUShort:     "C._Complex unsigned short",
		cc.Decimal128:        "C._Decimal128",
		cc.Decimal32:         "C._Decimal32",
		cc.Decimal64:         "C._Decimal64",
		cc.Float128:          "C._Float128",
		cc.Float128x:         "C._Float128x",
		cc.Float16:           "C._Float16",
		cc.Float32:           "C._Float32",
		cc.Float32x:          "C._Float32x",
		cc.Float64:           "C._Float64",
		cc.Float64x:          "C._Float64x",
		cc.Int128:            "C.__int128",
		cc.LongDouble:        "C.long double",
		cc.UInt128:           "C.unsigned __int128",
	}
)

func CheckName(idx int, name string) *ast.Ident {
	ident := &ast.Ident{Name: name}
	if token.IsKeyword(name) {
		ident.Name = fmt.Sprintf("%s_%d", name, idx)
		// TODO IsKeyword
		slog.Error("IsKeyword ", "name", name)
	} else if name == "" {
		ident.Name = fmt.Sprintf("__arg%d", idx)
	}
	return ident
}

func findBaseType(ccDec cc.Type) *types.Basic {
	base := types.Typ[types.Invalid]
	switch ccDec.Kind() {
	case cc.Struct, cc.Union, cc.Enum, cc.Array, cc.Function, cc.Void, cc.Ptr:
		return nil
	case cc.BFloat16: // __bf16
	case cc.Bool: // _Bool
		base = types.Typ[types.Bool]
	case cc.Char: // char
		base = types.Typ[types.Int8]
	case cc.ComplexChar: // _Complex char
		base = types.Typ[types.Int16]
	case cc.ComplexDouble: // _Complex double
		base = types.Typ[types.Complex64]
	case cc.ComplexFloat: // _Complex float
		base = types.Typ[types.Float64]
	case cc.ComplexFloat16: // _Complex _Float16
	case cc.ComplexInt: // _Complex int
	case cc.ComplexLong: // _Complex long
		base = types.Typ[types.Complex64]
	case cc.ComplexLongDouble: // _Complex long double
	case cc.ComplexLongLong: // _Complex long long
	case cc.ComplexShort: // _Complex short
		base = types.Typ[types.Int32]
	case cc.ComplexUInt: // _Complex unsigned
	case cc.ComplexUShort: // _Complex unsigned short
		base = types.Typ[types.Uint32]
	case cc.Decimal128: // _Decimal128
	case cc.Decimal32: // _Decimal32
	case cc.Decimal64: // _Decimal64
	case cc.Double: // double
		base = types.Typ[types.Float64]
	case cc.Float: // float
		base = types.Typ[types.Float32]
	case cc.Float128: // _Float128
		base = types.Typ[types.Complex64]
	case cc.Float128x: // _Float128x
	case cc.Float16: // _Float16
		base = types.Typ[types.Float32]
	case cc.Float32: // _Float32
		base = types.Typ[types.Float32]
	case cc.Float32x: // _Float32x
		base = types.Typ[types.Float64]
	case cc.Float64: // _Float64
		base = types.Typ[types.Float64]
	case cc.Float64x: // _Float64x
		base = types.Typ[types.Complex64]
	case cc.Int: // int
		base = types.Typ[types.Int]
	case cc.Int128: // __int128
		base = types.Typ[types.Complex64]
	case cc.Long: // long
		base = types.Typ[types.Int64]
	case cc.LongDouble: // long double
		base = types.Typ[types.Float64]
	case cc.LongLong: // long long
		base = types.Typ[types.Int64]
	case cc.SChar: // signed char
		base = types.Typ[types.Int8]
	case cc.Short: // short
		base = types.Typ[types.Int16]
	case cc.UChar: // unsigned char
		base = types.Typ[types.Uint8]
	case cc.UInt: // unsigned
		base = types.Typ[types.Uint]
	case cc.UInt128: // unsigned __int128
		base = types.Typ[types.Complex64]
	case cc.ULong: // unsigned long
		base = types.Typ[types.Uint64]
	case cc.ULongLong: // unsigned long long
		base = types.Typ[types.Uint64]
	case cc.UShort: // unsigned short
		base = types.Typ[types.Uint16]
	}
	return base
}

func absSlicePtr(ccDec *cc.AbstractDeclarator) (string, []int64) {
	ptr, lens := "", []int64{}
	ccptr := ccDec.Pointer
	for ccptr != nil {
		ptr += "*"
		ccptr = ccptr.Pointer
	}
	if ccDec.Case == cc.AbstractDeclaratorDecl {
		ccptr := ccDec.DirectAbstractDeclarator
		var v int64
		for ccptr != nil {
			switch val := ccptr.AssignmentExpression.Value().(type) {
			case cc.StringValue:
				v1, _ := strconv.Atoi(string(val))
				v = int64(v1)
			case cc.Int64Value:
				v = int64(val)
			case cc.UInt64Value:
				v = int64(val)
			}
			lens = append(lens, v)
			ccptr = ccptr.DirectAbstractDeclarator
		}
		slices.Reverse(lens)
	}
	return ptr, lens
}

func decSlicePtr(ccDec *cc.Declarator) (string, []int64) {
	ptr, lens := "", []int64{}
	Ptr := ccDec.Pointer
	for Ptr != nil {
		ptr += "*"
		Ptr = Ptr.Pointer
	}
	ccptr := ccDec.DirectDeclarator
	var v int64
	for ccptr.Case == cc.DirectDeclaratorArr {
		switch val := ccptr.AssignmentExpression.Value().(type) {
		case cc.StringValue:
			v1, _ := strconv.Atoi(string(val))
			v = int64(v1)
		case cc.Int64Value:
			v = int64(val)
		case cc.UInt64Value:
			v = int64(val)
		}
		lens = append(lens, v)
		ccptr = ccptr.DirectDeclarator
	}
	slices.Reverse(lens)
	return ptr, lens
}

func typedefInfo(ccDec cc.Type) (cc.Type, *cc.Declarator, string, []int64) {
	ptr, lens, typedef := "", []int64{}, ccDec.Typedef()
	name := typedef.Name()
	if ccDec.Kind() == cc.Array {
		ccptr := ccDec.(*cc.ArrayType)
		for ccptr != nil {
			lens = append(lens, ccptr.Len())
			ccDec = ccptr.Elem()
			if ccptr.Elem().Typedef() != nil && ccptr.Elem().Typedef().Name() != name {
				typedef = ccptr.Elem().Typedef()
				break
			}
			ccptr, _ = ccDec.(*cc.ArrayType)
		}
	}
	if ccDec.Kind() == cc.Ptr {
		ccptr := ccDec.(*cc.PointerType)
		for ccptr != nil {
			ptr += "*"
			ccDec = ccptr.Elem()
			if ccptr.Elem().Typedef() != nil && ccptr.Elem().Typedef().Name() != name {
				typedef = ccptr.Elem().Typedef()
				break
			}
			ccptr, _ = ccDec.(*cc.PointerType)
		}
	}
	return ccDec, typedef, ptr, lens
}

func toBaseType(ccDec cc.Type) (string, bool) {
	base, name, is := findBaseType(ccDec), "", false
	if base != nil {
		name, is = base.Name(), true
	}
	switch ccDec.Kind() {
	case cc.Struct:
		tag := ccDec.(*cc.StructType).Tag()
		name = tag.SrcStr()
	case cc.Union:
		tag := ccDec.(*cc.UnionType).Tag()
		name = tag.SrcStr()
	case cc.Enum:
		tag := ccDec.(*cc.EnumType).Tag()
		name = tag.SrcStr()
	case cc.Void:
		name = "unsafe.Pointer"
	}
	return name, is
}

func checkTypeName(name string) bool {
	mutex.RLock()
	defer mutex.RUnlock()
	_, ok := typedefMaps[name]
	return ok
}
