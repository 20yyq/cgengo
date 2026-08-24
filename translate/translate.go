// @@
// @ Author       : Eacher
// @ Date         : 2026-08-18 11:42:52
// @ LastEditTime : 2026-08-21 16:47:43
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package translate

import (
	"cgengo/shutdown"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"runtime"
	"slices"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"modernc.org/cc/v4"
)

func GetCmd(_ *pflag.FlagSet) *cobra.Command {
	translate.cmd = cobra.Command{
		Use:   "trans",
		Short: "cc translate",
		RunE:  translate.running,
	}
	return &translate.cmd
}

func Translate() (*cc.AST, error) {
	translate.init()
	return cc.Translate(translate.cccfg, translate.sources)
}

func FileIsParser(name string) bool {
	return slices.Contains(translate.parserFile, name)
}

var translate self

type self struct {
	cmd        cobra.Command
	cccfg      *cc.Config
	once       sync.Once
	sources    []cc.Source
	parserFile []string
}

func (c *self) init() error {
	ok := false
	c.once.Do(func() { ok = true })
	if ok {
		var err error
		if c.cccfg, err = cc.NewConfig(runtime.GOOS, ""); err != nil {
			shutdown.Panic(errors.New("cc config err:" + err.Error()))
			return err
		}
		c.cccfg.SysIncludePaths = viper.GetStringSlice("parser.sysincludepaths")
		c.cccfg.IncludePaths = viper.GetStringSlice("parser.includepaths")
		c.parserFile = viper.GetStringSlice("parser.sourcesfiles")
		fmt.Println("translate", viper.AllKeys(), c.cccfg.SysIncludePaths, c.cccfg.IncludePaths)

		// TODO 源码目录
		// spl := viper.GetStringSlice("parser.sourcespaths")
		count, idx := len(c.parserFile)+2, 2

		c.sources = make([]cc.Source, count)
		c.sources[0], c.sources[1] = cc.Source{Name: "<predefined>", Value: c.cccfg.Predefined}, cc.Source{Name: "<builtin>", Value: cc.Builtin}
		for _, f := range c.parserFile {
			c.sources[idx] = cc.Source{Name: f}
			idx++
		}
	}
	return nil
}

func (c *self) running(_ *cobra.Command, _ []string) error {
	return c.init()
}

type Type struct {
	CCDec      *cc.DeclarationSpecifiers
	CCInit     *cc.Declarator
	CCTypeSpec *cc.TypeSpecifier
	Name       *ast.Ident
	Tok        token.Token
	Type       ast.Expr
	Const      *ast.GenDecl
	Body       *ast.BlockStmt
}
