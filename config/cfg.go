// @@
// @ Author       : Eacher
// @ Date         : 2026-08-17 09:22:38
// @ LastEditTime : 2026-08-19 10:44:56
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package config

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func init() {
	viper.SetConfigType("yaml")
	viper.SetConfigFile("test/cgengo.yaml")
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
		viper.SetConfigType("yaml")
		viper.SetConfigFile(c.file)
	}
	return viper.ReadInConfig()
}
