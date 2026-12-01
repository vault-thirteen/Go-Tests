//go:build goexperiment.simd

package main

import (
	"simd"
	"simd/archsimd"

	"github.com/vault-thirteen/auxie/cio"
)

func main() {
	cc := NewCpuCapabilities()
	cio.PrintMessage(cc)

	var v simd.Float32s
	cio.PrintMessage(v.Len())
}

func SumFloats_NoSIMD(a, b []float32) (sum []float32) {
	sum = make([]float32, 16)
	for i := 0; i < 16; i++ {
		sum[i] = a[i] + b[i]
	}
	return sum
}
func SumFloats_AVX(a, b []float32) (sum [4]float32) {
	va := archsimd.LoadFloat32x4(a)
	vb := archsimd.LoadFloat32x4(b)
	tmp := va.Add(vb)
	tmp.Store(sum[:])
	return sum
}
func SumFloats_AVX2(a, b []float32) (sum [8]float32) {
	va := archsimd.LoadFloat32x8(a)
	vb := archsimd.LoadFloat32x8(b)
	tmp := va.Add(vb)
	tmp.Store(sum[:])
	return sum
}
func SumFloats_AVX512(a, b []float32) (sum [16]float32) {
	va := archsimd.LoadFloat32x16(a)
	vb := archsimd.LoadFloat32x16(b)
	tmp := va.Add(vb)
	tmp.Store(sum[:])
	return sum
}
