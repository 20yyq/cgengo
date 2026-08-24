// @@
// @ Author       : Eacher
// @ Date         : 2026-08-22 09:31:09
// @ LastEditTime : 2026-08-24 08:56:59
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package generate

import (
	"errors"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"os"
	"sync"
)

type _type struct {
	file *os.File
	fset *token.FileSet
	wg   sync.WaitGroup
	c    chan *ast.GenDecl

	Name string
}

func (ptr *_type) init(path string) error {
	file, err := os.OpenFile(fmt.Sprintf("%s%stype.go", path, string(os.PathSeparator)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0766)
	if err != nil && errors.Is(err, os.ErrExist) {
		return err
	}
	ptr.file, ptr.c = file, make(chan *ast.GenDecl)
	ptr.file.Truncate(0)
	ptr.wg.Add(1)
	return nil
}

func (ptr *_type) running() {
	for {
		gen, _ := <-ptr.c
		if gen == nil {
			break
		}
		err := printer.Fprint(ptr.file, ptr.fset, gen)
		if err != nil {
			fmt.Println(err)
		}
		ptr.file.WriteString("\n")
	}
	fmt.Println("_type close", ptr.file.Close())
}

func (ptr *_type) push(gen *ast.GenDecl) {
	ptr.wg.Go(func() {
		ptr.c <- gen
	})
}

func (ptr *_type) close() {
	ptr.wg.Done()
	ptr.wg.Wait()
	close(ptr.c)
}
