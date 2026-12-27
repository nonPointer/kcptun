package sys

import (
	"runtime"

	"golang.org/x/sys/cpu"
)

var (
	hasAESAsmAMD64 = cpu.X86.HasAES && cpu.X86.HasSSE41 && cpu.X86.HasSSSE3
	hasAESAsmARM64 = cpu.ARM64.HasAES
	hasAESAsmS390X = cpu.S390X.HasAES && cpu.S390X.HasAESCBC
	hasAESAsmPPC64 = runtime.GOARCH == "ppc64" || runtime.GOARCH == "ppc64le"

	hasAESHardwareSupport = hasAESAsmAMD64 || hasAESAsmARM64 || hasAESAsmS390X || hasAESAsmPPC64 || hasAESAsmLOONG64 || hasAESAsmRISCV64
)

func HasAESHardwareSupport() bool {
	return hasAESHardwareSupport
}
