package main

import (
    "gachh/config"
    "github.com/leodido/structcli"
)


func main() {
    structcli.ExecuteOrExit(config.CLI)
}
