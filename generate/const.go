// @@
// @ Author       : Eacher
// @ Date         : 2026-08-22 09:31:09
// @ LastEditTime : 2026-08-24 08:56:37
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

type _const struct {
	file *os.File
	fset *token.FileSet
	wg   sync.WaitGroup
	c    chan *ast.GenDecl

	Name string
}

func (ptr *_const) init(path string) error {
	file, err := os.OpenFile(fmt.Sprintf("%s%sconst.go", path, string(os.PathSeparator)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0766)
	if err != nil && errors.Is(err, os.ErrExist) {
		return err
	}
	ptr.file, ptr.c = file, make(chan *ast.GenDecl, 1)
	ptr.file.Truncate(0)
	ptr.wg.Add(1)
	return nil
}

func (ptr *_const) running() {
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
	fmt.Println("_const close", ptr.file.Close())
}

func (ptr *_const) push(t, c *ast.GenDecl) {
	go func(t, c *ast.GenDecl) {
		ptr.wg.Add(2)
		ptr.c <- t
		ptr.c <- c
		ptr.wg.Done()
		ptr.wg.Done()
	}(t, c)
}

func (ptr *_const) close() {
	ptr.wg.Done()
	ptr.wg.Wait()
	close(ptr.c)
}
