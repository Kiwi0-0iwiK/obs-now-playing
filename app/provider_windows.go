package main

import (
	"errors"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 直接呼叫 Windows 的 GlobalSystemMediaTransportControls（按音量鍵時跳出的媒體資訊）。
// 方法編號取自 Windows.Media.winmd 的宣告順序，IInspectable 之後從 6 開始。

type comObj struct{ vt *[32]uintptr }

var (
	combase  = windows.NewLazySystemDLL("combase.dll")
	shcore   = windows.NewLazySystemDLL("shcore.dll")
	roInit   = combase.NewProc("RoInitialize")
	roGetFac = combase.NewProc("RoGetActivationFactory")
	hsNew    = combase.NewProc("WindowsCreateString")
	hsDel    = combase.NewProc("WindowsDeleteString")
	hsBuf    = combase.NewProc("WindowsGetStringRawBuffer")
	mkStream = shcore.NewProc("CreateStreamOverRandomAccessStream")

	iidStatics   = windows.GUID{Data1: 0x2050c4ee, Data2: 0x11a0, Data3: 0x57de, Data4: [8]byte{0xae, 0xd7, 0xc9, 0x7c, 0x70, 0x33, 0x82, 0x45}}
	iidAsyncInfo = windows.GUID{Data1: 0x36, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIStream   = windows.GUID{Data1: 0x0c, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// call 的指標參數必須留在堆積上，否則 goroutine 堆疊搬移時位址會失效。
//
//go:uintptrescapes
func (o *comObj) call(slot int, args ...uintptr) error {
	var a [6]uintptr
	a[0] = uintptr(unsafe.Pointer(o))
	n := copy(a[1:], args)
	r, _, _ := syscall.SyscallN(o.vt[slot], a[:n+1]...)
	if int32(r) < 0 {
		return syscall.Errno(uint32(r))
	}
	return nil
}

func (o *comObj) release() {
	if o != nil {
		syscall.SyscallN(o.vt[2], uintptr(unsafe.Pointer(o)))
	}
}

func (o *comObj) obj(slot int) (*comObj, error) {
	p := new(*comObj)
	if err := o.call(slot, uintptr(unsafe.Pointer(p))); err != nil {
		return nil, err
	}
	if *p == nil {
		return nil, errors.New("null")
	}
	return *p, nil
}

func (o *comObj) str(slot int) string {
	h := new(uintptr)
	if o.call(slot, uintptr(unsafe.Pointer(h))) != nil || *h == 0 {
		return ""
	}
	defer hsDel.Call(*h)
	n := new(uint32)
	p, _, _ := hsBuf.Call(*h, uintptr(unsafe.Pointer(n)))
	if p == 0 {
		return ""
	}
	return windows.UTF16ToString(unsafe.Slice(*(**uint16)(unsafe.Pointer(&p)), *n))
}

func (o *comObj) i64(slot int) int64 {
	v := new(int64)
	o.call(slot, uintptr(unsafe.Pointer(v)))
	return *v
}

func (o *comObj) i32(slot int) int32 {
	v := new(int32)
	o.call(slot, uintptr(unsafe.Pointer(v)))
	return *v
}

// await 等非同步操作完成並取回結果，同時釋放 op。
func await(op *comObj) (*comObj, error) {
	defer op.release()
	ip := new(*comObj)
	if err := op.call(0, uintptr(unsafe.Pointer(&iidAsyncInfo)), uintptr(unsafe.Pointer(ip))); err != nil {
		return nil, err
	}
	info := *ip
	defer info.release()
	for end := time.Now().Add(2 * time.Second); info.i32(7) == 0; {
		if time.Now().After(end) {
			info.call(9)
			return nil, errors.New(tr("timeout"))
		}
		time.Sleep(time.Millisecond)
	}
	return op.obj(8)
}

type winProvider struct {
	ready bool
	mgr   *comObj
	refs  []*comObj // 上次輪詢拿到的縮圖參照
}

func newProvider() provider { return &winProvider{} }

func (p *winProvider) Interval() time.Duration { return 500 * time.Millisecond }

func (p *winProvider) manager() (*comObj, error) {
	if p.mgr != nil {
		return p.mgr, nil
	}
	name, _ := windows.UTF16FromString("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager")
	h := new(uintptr)
	hsNew.Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)-1), uintptr(unsafe.Pointer(h)))
	defer hsDel.Call(*h)
	f := new(*comObj)
	if r, _, _ := roGetFac.Call(*h, uintptr(unsafe.Pointer(&iidStatics)), uintptr(unsafe.Pointer(f))); int32(r) < 0 {
		return nil, errors.New(tr("this version of Windows does not share media info (Windows 10 1809 or later is required): {0}", syscall.Errno(uint32(r))))
	}
	defer (*f).release()
	op, err := (*f).obj(6)
	if err != nil {
		return nil, err
	}
	m, err := await(op)
	if err != nil {
		return nil, err
	}
	p.mgr = m
	return m, nil
}

func (p *winProvider) Poll() ([]Track, error) {
	if !p.ready {
		runtime.LockOSThread() // COM 初始化綁在執行緒上
		roInit.Call(1)
		p.ready = true
	}
	for _, r := range p.refs {
		r.release()
	}
	p.refs = p.refs[:0]
	m, err := p.manager()
	if err != nil {
		return nil, err
	}
	list, err := m.obj(7)
	if err != nil {
		p.mgr.release()
		p.mgr = nil // 下次重新取得
		return nil, err
	}
	defer list.release()
	n := list.i32(7)
	var out []Track
	for i := int32(0); i < n; i++ {
		s := new(*comObj)
		if list.call(6, uintptr(i), uintptr(unsafe.Pointer(s))) != nil || *s == nil {
			continue
		}
		if t, ok := p.readSession(*s); ok {
			out = append(out, t)
		}
		(*s).release()
	}
	return out, nil
}

type dateTimeOffset struct {
	ticks  int64 // 1601 年起算，100 奈秒
	offset int32
}

func (p *winProvider) readSession(s *comObj) (Track, bool) {
	t := Track{RawApp: s.str(6)}
	rate := 1.0
	if pb, err := s.obj(9); err == nil {
		st := pb.i32(7)
		t.Playing, t.Changing = st == 4, st == 2
		if r, err := pb.obj(10); err == nil {
			v := new(float64)
			if r.call(6, uintptr(unsafe.Pointer(v))) == nil && *v > 0 {
				rate = *v
			}
			r.release()
		}
		pb.release()
	}
	if tl, err := s.obj(8); err == nil {
		start, end := tl.i64(6), tl.i64(7)
		t.Dur = float64(end-start) / 1e7
		t.Pos = float64(tl.i64(10)-start) / 1e7
		d := new(dateTimeOffset)
		if t.Playing && tl.call(11, uintptr(unsafe.Pointer(d))) == nil {
			age := time.Since(time.Unix(0, (d.ticks-116444736000000000)*100)).Seconds()
			if age > 0 && age < 24*3600 {
				t.Pos += age * rate
			}
		}
		tl.release()
	}
	if t.Dur < 1 || t.Dur > 7*24*3600 { // 直播或沒提供長度
		t.Dur, t.Pos = 0, 0
	}
	op, err := s.obj(7)
	if err != nil {
		return t, false
	}
	mp, err := await(op)
	if err != nil {
		return t, false
	}
	defer mp.release()
	t.Title, t.Artist, t.Album = mp.str(6), mp.str(9), mp.str(10)
	if t.Artist == "" {
		t.Artist = mp.str(8)
	}
	// 縮圖只在換歌時讀，參照保留到下次輪詢才釋放。
	if ref, err := mp.obj(15); err == nil {
		p.refs = append(p.refs, ref)
		t.Art = func() []byte { return readThumb(ref) }
	}
	return t, true
}

func readThumb(ref *comObj) []byte {
	op, err := ref.obj(6)
	if err != nil {
		return nil
	}
	ras, err := await(op)
	if err != nil {
		return nil
	}
	defer ras.release()
	sp := new(*comObj)
	r, _, _ := mkStream.Call(uintptr(unsafe.Pointer(ras)), uintptr(unsafe.Pointer(&iidIStream)), uintptr(unsafe.Pointer(sp)))
	if int32(r) < 0 || *sp == nil {
		return nil
	}
	defer (*sp).release()
	var out []byte
	buf := make([]byte, 64<<10)
	for len(out) < 8<<20 {
		n := new(uint32)
		if (*sp).call(3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(n))) != nil || *n == 0 {
			break
		}
		out = append(out, buf[:*n]...)
	}
	return out
}
