//go:build goexperiment.simd

package main

import (
	"testing"

	"github.com/vault-thirteen/auxie/cio"
	"github.com/vault-thirteen/auxie/tester"
)

func Test_SumFloats_NoSIMD(t *testing.T) {
	aTest := tester.New(t)
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	sumExpected := []float32{101, 202, 303, 404, 505, 606, 707, 808, 909, 1010, 1111, 1212, 1313, 1414, 1515, 1616}
	var sum = make([]float32, 0, 16)
	var buf []float32

	{
		buf = SumFloats_NoSIMD(da, db)
		sum = append(sum, buf[:]...)
	}

	aTest.MustBeEqual(sum, sumExpected)
	cio.PrintMessage(sum)
}
func Benchmark_SumFloats_NoSIMD(b *testing.B) {
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	var sum = make([]float32, 0, 16)
	var buf []float32

	for b.Loop() {
		buf = SumFloats_NoSIMD(da, db)
		sum = append(sum, buf[:]...)
	}
}

func Test_SumFloats_AVX(t *testing.T) {
	aTest := tester.New(t)
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	sumExpected := []float32{101, 202, 303, 404, 505, 606, 707, 808, 909, 1010, 1111, 1212, 1313, 1414, 1515, 1616}
	var sum = make([]float32, 0, 16)
	var buf [4]float32

	{
		buf = SumFloats_AVX(da[:4], db[:4]) // 1.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX(da[4:8], db[4:8]) // 2.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX(da[8:12], db[8:12]) // 3.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX(da[12:16], db[12:16]) // 4.
		sum = append(sum, buf[:]...)
	}

	aTest.MustBeEqual(sum, sumExpected)
	cio.PrintMessage(sum)
}
func Benchmark_SumFloats_AVX(b *testing.B) {
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	var sum = make([]float32, 0, 16)
	var buf [4]float32

	for b.Loop() {
		buf = SumFloats_AVX(da[:4], db[:4]) // 1.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX(da[4:8], db[4:8]) // 2.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX(da[8:12], db[8:12]) // 3.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX(da[12:16], db[12:16]) // 4.
		sum = append(sum, buf[:]...)
	}
}

func Test_SumFloats_AVX2(t *testing.T) {
	aTest := tester.New(t)
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	sumExpected := []float32{101, 202, 303, 404, 505, 606, 707, 808, 909, 1010, 1111, 1212, 1313, 1414, 1515, 1616}
	var sum = make([]float32, 0, 16)
	var buf [8]float32

	{
		buf = SumFloats_AVX2(da[:8], db[:8]) // 1.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX2(da[8:16], db[8:16]) // 2.
		sum = append(sum, buf[:]...)
	}

	aTest.MustBeEqual(sum, sumExpected)
	cio.PrintMessage(sum)
}
func Benchmark_SumFloats_AVX2(b *testing.B) {
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	var sum = make([]float32, 0, 16)
	var buf [8]float32

	for b.Loop() {
		buf = SumFloats_AVX2(da[:8], db[:8]) // 1.
		sum = append(sum, buf[:]...)
		buf = SumFloats_AVX2(da[8:16], db[8:16]) // 2.
		sum = append(sum, buf[:]...)
	}
}

func Test_SumFloats_AVX512(t *testing.T) {
	aTest := tester.New(t)
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	sumExpected := []float32{101, 202, 303, 404, 505, 606, 707, 808, 909, 1010, 1111, 1212, 1313, 1414, 1515, 1616}
	var sum = make([]float32, 0, 16)
	var buf [16]float32

	{
		buf = SumFloats_AVX512(da[:16], db[:16]) // 1.
		sum = append(sum, buf[:]...)
	}

	aTest.MustBeEqual(sum, sumExpected)
	cio.PrintMessage(sum)
}
func Benchmark_SumFloats_AVX512(b *testing.B) {
	da := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	db := []float32{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000, 1100, 1200, 1300, 1400, 1500, 1600}
	var sum = make([]float32, 0, 16)
	var buf [16]float32

	for b.Loop() {
		buf = SumFloats_AVX512(da[:16], db[:16]) // 1.
		sum = append(sum, buf[:]...)
	}
}
