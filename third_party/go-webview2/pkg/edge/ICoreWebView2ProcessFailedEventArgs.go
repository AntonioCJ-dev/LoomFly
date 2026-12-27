package edge

import "unsafe"

// Loomfly: which process has failed (COREWEBVIEW2_PROCESS_FAILED_KIND).

type _ICoreWebView2ProcessFailedEventArgsVtbl struct {
	_IUnknownVtbl
	GetProcessFailedKind ComProc
}

type ICoreWebView2ProcessFailedEventArgs struct {
	vtbl *_ICoreWebView2ProcessFailedEventArgsVtbl
}

func (i *ICoreWebView2ProcessFailedEventArgs) Kind() int {
	var k int32
	_, _, _ = i.vtbl.GetProcessFailedKind.Call(uintptr(unsafe.Pointer(i)), uintptr(unsafe.Pointer(&k)))
	return int(k)
}
