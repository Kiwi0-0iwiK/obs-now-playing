package main

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func privateBytes() uint64 {
	var m struct {
		cb, faults                                                      uint32
		peakWS, ws, qpp, qp, qpnp, qnp, pagefile, peakPagefile, private uintptr
	}
	m.cb = uint32(unsafe.Sizeof(m))
	windows.NewLazySystemDLL("psapi.dll").NewProc("GetProcessMemoryInfo").Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&m)), uintptr(m.cb))
	return uint64(m.private)
}

// 連續輪詢並讀封面，COM 物件沒釋放的話記憶體會明顯成長。
func TestNoLeak(t *testing.T) {
	p := newProvider()
	run := func(n int) {
		for range n {
			ts, err := p.Poll()
			if err != nil {
				t.Skip("這台沒有媒體資訊服務：", err)
			}
			for _, x := range ts {
				if x.Art != nil {
					x.Art()
				}
			}
		}
	}
	run(200)
	a := privateBytes()
	run(1500)
	b := privateBytes()
	t.Logf("%.1f MB -> %.1f MB", float64(a)/1e6, float64(b)/1e6)
	if b > a+8e6 {
		t.Fatal("記憶體持續成長，可能有東西沒釋放")
	}
}
