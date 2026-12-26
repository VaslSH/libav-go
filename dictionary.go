package libav

/*
#cgo pkg-config: libavutil
#include <libavutil/dict.h>
#include <stdlib.h>
*/
import "C"

import (
	"unsafe"
)

type Dictionary struct {
	inner *C.AVDictionary
}

func NewDictionary() Dictionary {
	return Dictionary{}
}

func (d Dictionary) Set(k string, v string) Dictionary {
	ck := C.CString(k)
	cv := C.CString(v)
	C.av_dict_set(&d.inner, ck, cv, 0)
	C.free(unsafe.Pointer(ck))
	C.free(unsafe.Pointer(cv))
	return d
}

func (d Dictionary) SetFromMap(options map[string]string) Dictionary {
	for key, value := range options {
		ck := C.CString(key)
		cv := C.CString(value)
		C.av_dict_set(&d.inner, ck, cv, 0)
		C.free(unsafe.Pointer(ck))
		C.free(unsafe.Pointer(cv))
	}
	return d
}

func (d Dictionary) Inner() unsafe.Pointer {
	return unsafe.Pointer(d.inner)
}

func (d *Dictionary) Free() {
	C.free(d.Inner())
	d.inner = nil
}
