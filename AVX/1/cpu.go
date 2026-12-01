package main

import (
	"golang.org/x/sys/cpu"
)

type CpuCapabilities struct {
	AVX    bool
	AVX2   bool
	AVX512 bool
}

func NewCpuCapabilities() (cc *CpuCapabilities) {
	cc = &CpuCapabilities{
		AVX:    cpu.X86.HasAVX,
		AVX2:   cpu.X86.HasAVX2,
		AVX512: cpu.X86.HasAVX512 && cpu.X86.HasAVX512F,
	}

	return cc
}
