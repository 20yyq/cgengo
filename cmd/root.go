// @@
// @ Author       : Eacher
// @ Date         : 2026-08-18 11:18:02
// @ LastEditTime : 2026-08-18 15:35:22
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package cmd

import (
	"cgengo/config"
	"cgengo/parser"
	"cgengo/shutdown"

	// "cgengo/translate"
	"errors"
	"log/slog"

	"github.com/spf13/cobra"
)

func Execute() {
	var r root
	r.sub, r.cmd = map[string]*subcmd{}, cobra.Command{
		Use:   "cgengo",
		Short: `A tool that converts sampling data from a C language header file to a Go language API.`,
		Run:   r.Execute,
	}
	r.GetSubCmd()
	if err := r.cmd.Execute(); err != nil {
		shutdown.Panic(err)
	}
}

type root struct {
	cmd cobra.Command
	sub map[string]*subcmd
}

func (r *root) Execute(cmd *cobra.Command, args []string) {
	if len(args) < 1 {
		shutdown.Panic(errors.New("not sub cmmand"))
		return
	}
	for _, sub := range r.GetSubArgs(args) {
		go sub.Execute()
	}
	<-shutdown.Done()
}

func (r *root) GetSubCmd() {
	pf := r.cmd.PersistentFlags()
	sub := parser.GetCmd(pf)
	r.sub[sub.Name()] = &subcmd{cmd: sub}
	sub = config.GetCmd(pf)
	r.sub[sub.Name()] = &subcmd{cmd: sub}
	// sub = translate.GetCmd(pf)
	// r.sub[sub.Name()] = &subcmd{cmd: sub}
}

func (r *root) GetSubArgs(args []string) []*subcmd {
	cfg, list, idx := (*subcmd)(nil), []*subcmd{}, -1
	for i := 0; i < len(args); i++ {
		sub, ok := r.sub[args[i]]
		if ok {
			if args[i] != "cfg" && len(sub.args) == 0 {
				idx++
				list = append(list, sub)
			}
			cfg = sub
		}
		if cfg == r.sub["cfg"] {
			cfg.args = append(cfg.args, args[i])
			continue
		}
		if cfg != nil {
			list[idx].args = append(list[idx].args, args[i])
		}
	}
	if cfg = r.sub["cfg"]; len(cfg.args) < 1 {
		cfg.args = append(cfg.args, "cfg")
	}
	cfg.Execute()
	return list
}

type subcmd struct {
	cmd  *cobra.Command
	args []string
}

func (s *subcmd) Execute() {
	root := cobra.Command{
		Use:   "cgengo",
		Short: `A tool that converts sampling data from a C language header file to a Go language API.`,
		Run: func(cmd *cobra.Command, args []string) {
			slog.Error("r.cmd.Execute()", "name", cmd.Name(), "args", args)
		},
	}
	root.SetArgs(s.args)
	root.AddCommand(s.cmd)
	if err := root.Execute(); err != nil {
		slog.Info(s.cmd.UsageString())
	}
}
