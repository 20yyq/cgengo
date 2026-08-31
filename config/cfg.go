// @@
// @ Author       : Eacher
// @ Date         : 2026-08-17 09:22:38
// @ LastEditTime : 2026-08-29 09:17:36
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package config

import (
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func init() {
	viper.SetConfigType("yaml")
	viper.SetConfigFile("/etc/cgengo.yaml")
}

func GetCmd(root *pflag.FlagSet) *cobra.Command {
	config.init(root)
	return &config.cmd
}

var config cfg

type cfg struct {
	file string
	cmd  cobra.Command
}

func (c *cfg) init(root *pflag.FlagSet) {
	root.StringVar(&c.file, "cfg", "", "")
	c.cmd = cobra.Command{
		Use:   "cfg",
		Short: "cfg parse",
		RunE:  c.parse,
	}
}

func (c *cfg) parse(_ *cobra.Command, _ []string) error {
	if c.file != "" {
		ext, name := "yaml", filepath.Base(c.file)
		if name != "" {
			if i := strings.LastIndex(name, "."); i >= 0 {
				ext = name[i+1:]
			}
		}
		viper.SetConfigType(ext)
		viper.SetConfigFile(c.file)
	}
	return viper.ReadInConfig()
}
