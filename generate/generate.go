// @@
// @ Author       : Eacher
// @ Date         : 2026-08-17 15:14:28
// @ LastEditTime : 2026-09-04 16:20:32
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package generate

import (
	"cgengo/translate"
	"errors"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"os"
	"strings"
	"sync"
	"text/template"

	"github.com/spf13/viper"
)

func Init() error {
	return _self.init()
}

type Generate struct {
	Type   translate.Type
	delete bool
	close  bool
	mutex  sync.Mutex
	wg     *sync.WaitGroup
}

func (ptr *Generate) Delete() {
	ptr.mutex.Lock()
	defer ptr.mutex.Unlock()
	ptr.delete = true
	ptr._close()
}

func (ptr *Generate) _close() {
	if ptr.wg != nil && !ptr.close {
		if ptr.close = true; !ptr.delete {
			ptr.wg.Go(ptr.running)
		}
		ptr.wg.Done()
	}
}

func (ptr *Generate) Close() {
	ptr.mutex.Lock()
	defer ptr.mutex.Unlock()
	ptr._close()
}

func (ptr *Generate) running() {
	_self.running(ptr)
}

func GetType() *Generate {
	ptr := new(Generate)
	ptr.mutex.Lock()
	ptr.wg = &_self.wg
	ptr.mutex.Unlock()
	_self.wg.Add(1)
	return ptr
}

func Println() {
	_self.println()
}

type _generate struct {
	print  bool
	list   []ast.Decl
	mutex  sync.Mutex
	wg     sync.WaitGroup
	_type  _type
	_const _const
	_func  _func
	fset   *token.FileSet
}

var _self _generate

func (self *_generate) init() error {
	st := Struct{
		Name:     viper.GetString("generator.packagename"),
		CgoFlags: viper.GetStringSlice("generator.cgoflags"),
		Include:  viper.GetStringSlice("parser.sourcesfiles"),
	}

	self.fset = token.NewFileSet()
	self._type.fset, self._const.fset, self._func.fset = self.fset, self.fset, self.fset
	self._type.Name, self._const.Name, self._func.Name = st.Name, st.Name, st.Name
	self.print = viper.GetBool("generator.println")
	if self.print {
		return nil
	}
	pkpath, license := os.Getenv("PWD")+string(os.PathSeparator)+st.Name, viper.GetString("generator.packagelicense")

	_tpl, err := template.New("init").Funcs(funcMap).Parse(importC)
	if err != nil {
		return err
	}
	err = os.Mkdir(pkpath, 0766)
	if err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}

	self.wg.Go(func() {
		err := self._type.init(pkpath)
		if err != nil {
			self._type.close()
			return
		}
		self._type.file.WriteString(license)

		sts := st
		sts.Cgo = true
		tpl, _ := _tpl.Clone()
		if err = tpl.Execute(self._type.file, &sts); err != nil {
			self._type.close()
			return
		}
		go self._type.running()
	})
	self.wg.Go(func() {
		err := self._const.init(pkpath)
		if err != nil {
			self._const.close()
			return
		}

		tpl, _ := _tpl.Clone()
		self._const.file.WriteString(license)
		if err = tpl.Execute(self._const.file, &st); err != nil {
			self._const.close()
			return
		}
		go self._const.running()
	})
	self.wg.Go(func() {
		err := self._func.init(pkpath)
		if err != nil {
			self._func.close()
			return
		}
		self._func.file.WriteString(license)
		sts := st
		sts.Cgo = true
		tpl, _ := _tpl.Clone()
		if err = tpl.Execute(self._func.file, &sts); err != nil {
			self._func.close()
			return
		}
		go self._func.running()
	})

	return nil
}

func (self *_generate) push(ptr *Generate) {
	ptr.mutex.Lock()
	defer ptr.mutex.Unlock()
	v := ptr
	if v.delete || v.Type.Name == nil {
		return
	}
	l := make([]ast.Decl, 1)
	if v.Type.Const != nil {
		l = make([]ast.Decl, 2)
	}
	gen := &ast.GenDecl{Tok: v.Type.Tok, Specs: []ast.Spec{&ast.TypeSpec{Name: v.Type.Name, Type: v.Type.Type}}}
	if l[0] = gen; v.Type.Body != nil {
		l[0] = &ast.FuncDecl{Name: v.Type.Name, Type: v.Type.Type.(*ast.FuncType), Body: v.Type.Body}
	}
	if v.Type.Const != nil {
		l[1] = v.Type.Const
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.list = append(self.list, l...)
}

func (self *_generate) running(ptr *Generate) {
	if self.print {
		self.push(ptr)
		return
	}
	ptr.mutex.Lock()
	defer ptr.mutex.Unlock()
	v := ptr
	if v.delete || v.Type.Name == nil {
		return
	}
	gen := &ast.GenDecl{Tok: v.Type.Tok, Specs: []ast.Spec{&ast.TypeSpec{Name: v.Type.Name, Type: v.Type.Type}}}
	if v.Type.Const != nil {
		self._const.push(gen, v.Type.Const)
		return
	}
	if v.Type.Body != nil {
		self._func.push(&ast.FuncDecl{Name: v.Type.Name, Type: v.Type.Type.(*ast.FuncType), Body: v.Type.Body})
		return
	}
	self._type.push(gen)
}

func (self *_generate) println() {
	self.wg.Wait()
	if self.print {
		var buf strings.Builder
		buf.Reset()
		err := printer.Fprint(&buf, self.fset, self.list)
		fmt.Println(err, len(self.list))
		fmt.Println(buf.String())
		return
	}
	self._type.close()
	self._const.close()
	self._func.close()
}

var funcMap = template.FuncMap{
	"string": func(s string) string {
		switch s {
		case "license":
		}
		return ``
	},
}

type Struct struct {
	Name     string
	Cgo      bool
	CgoFlags []string
	Include  []string
}

const importC = `

// Code generated by cgengo; DO NOT EDIT.
package {{.Name}}

{{if .Cgo -}}
/*{{range .CgoFlags}}
{{ . }} {{- end}}

{{range .Include}}
#include "{{ . }}" {{- end}}
*/
import "C"
{{end -}}

import "unsafe"
var _ unsafe.Pointer
`
