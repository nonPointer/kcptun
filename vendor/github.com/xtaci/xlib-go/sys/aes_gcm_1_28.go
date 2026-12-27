//go:build go1.28

package sys

import "golang.org/x/sys/cpu"

var (
	hasAESGCMAsmLOONG64 = cpu.Loong64.HasLSX
	hasAESGCMAsmRISCV64 = cpu.RISCV64.HasV && cpu.RISCV64.HasZbb && cpu.RISCV64.HasZvkn && cpu.RISCV64.HasZvkg && cpu.RISCV64.VLENB >= 16
)
