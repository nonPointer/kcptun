package sys

import (
	"runtime"

	"golang.org/x/sys/cpu"
)

var (
	hasAESGCMAsmAMD64 = cpu.X86.HasAES && cpu.X86.HasPCLMULQDQ && cpu.X86.HasSSE41 && cpu.X86.HasSSSE3
	hasAESGCMAsmARM64 = cpu.ARM64.HasAES && cpu.ARM64.HasPMULL
	hasAESGCMAsmS390X = cpu.S390X.HasAES && cpu.S390X.HasAESCTR && cpu.S390X.HasGHASH
	hasAESGCMAsmPPC64 = runtime.GOARCH == "ppc64" || runtime.GOARCH == "ppc64le"

	hasAESGCMHardwareSupport = hasAESGCMAsmAMD64 || hasAESGCMAsmARM64 || hasAESGCMAsmS390X || hasAESGCMAsmPPC64 || hasAESGCMAsmLOONG64 || hasAESGCMAsmRISCV64
)

func HasAESGCMHardwareSupport() bool {
	return hasAESGCMHardwareSupport
}
