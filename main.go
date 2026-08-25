package main

import "gachh/cmd"

func init() { cmd.RootCmd.AddCommand(cmd.TreeCmd) }
func main() { cmd.RootCmd.Execute() }
  
