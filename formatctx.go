package libav

/*
#cgo pkg-config: libavcodec libavformat libavutil
#include <libavcodec/packet.h>
#include <libavcodec/codec_par.h>
#include <libavcodec/avcodec.h>
#include <libavformat/avformat.h>
#include <libavutil/dict.h>
#include <libavutil/rational.h>
#include <stdlib.h>
#include <string.h>
*/
import "C"

import (
	"errors"
	"unsafe"
)

type AVFormatContext struct {
	inner *C.AVFormatContext
}

func NewAVFormatContext() (AVFormatContext, error) {
	ctx := C.avformat_alloc_context()

	if ctx == nil {
		return AVFormatContext{}, ErrOOM
	}

	return AVFormatContext{ctx}, nil

}
func (ctx AVFormatContext) Inner() *C.AVFormatContext {
	return ctx.inner
}
func (ctx AVFormatContext) SetPB(ioctx AVIOContext) {
	ctx.inner.pb = ioctx.inner

}
func (ctx AVFormatContext) GetFlags() int {
	return int(ctx.inner.flags)
}

func (ctx AVFormatContext) SetFlags(flag int) {
	ctx.inner.flags = C.int(flag)
}
func (ctx AVFormatContext) NB_Streams() int {
	return int(ctx.inner.nb_streams)
}

func (ctx AVFormatContext) AVFormatOpenInput(url unsafe.Pointer, fmt unsafe.Pointer, options unsafe.Pointer) int {
	return int(C.avformat_open_input(&ctx.inner, nil, (*C.AVInputFormat)(fmt), (**C.AVDictionary)(options)))
}

func (ctx AVFormatContext) FindStreamInfo(options unsafe.Pointer) int {
	return (int)(C.avformat_find_stream_info(ctx.inner, (**C.AVDictionary)(options)))
}

func (ctx AVFormatContext) Valid() bool {
	return ctx.inner != nil
}

func AllocOutputContext(formatName, filename string) (AVFormatContext, error) {
	cfmt := C.CString(formatName)
	curl := C.CString(filename)
	defer C.free(unsafe.Pointer(cfmt))
	defer C.free(unsafe.Pointer(curl))

	var inner *C.AVFormatContext
	ret := C.avformat_alloc_output_context2(&inner, nil, cfmt, curl)
	if ret < 0 || inner == nil {
		if ret >= 0 {
			return AVFormatContext{}, ErrOOM
		}
		return AVFormatContext{}, errors.New(ErrorString(int(ret)))
	}
	return AVFormatContext{inner}, nil
}

func (ctx AVFormatContext) NewStream() (Stream, error) {
	if ctx.inner == nil {
		return Stream{}, errors.New("nil format context")
	}
	st := C.avformat_new_stream(ctx.inner, nil)
	if st == nil {
		return Stream{}, ErrOOM
	}
	return Stream{st}, nil
}

// OpenOutput opens the output file for muxers that write a file (mp4, matroska, webm).
func (ctx AVFormatContext) OpenOutput(path string) error {
	if ctx.inner == nil {
		return errors.New("nil format context")
	}
	if ctx.inner.oformat != nil && ctx.inner.oformat.flags&C.AVFMT_NOFILE != 0 {
		return nil
	}
	if ctx.inner.pb != nil {
		return nil
	}
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	if ret := C.avio_open(&ctx.inner.pb, cpath, C.AVIO_FLAG_WRITE); ret < 0 {
		return errors.New(ErrorString(int(ret)))
	}
	return nil
}

func (ctx AVFormatContext) WriteHeader(options map[string]string) error {
	if ctx.inner == nil {
		return errors.New("nil format context")
	}
	dict := dictFromMap(options)
	defer C.av_dict_free(&dict)
	if ret := C.avformat_write_header(ctx.inner, &dict); ret < 0 {
		return errors.New(ErrorString(int(ret)))
	}
	return nil
}

func (ctx AVFormatContext) WriteFrame(pkt Packet) error {
	if ctx.inner == nil || pkt.inner == nil {
		return errors.New("nil format context")
	}

	if ret := C.av_write_frame(ctx.inner, pkt.inner); ret < 0 {
		return errors.New(ErrorString(int(ret)))
	}
	return nil
}

func (ctx AVFormatContext) WriteTrailer() error {
	if ctx.inner == nil {
		return nil
	}
	if ret := C.av_write_trailer(ctx.inner); ret < 0 {
		return errors.New(ErrorString(int(ret)))
	}
	return nil
}

func (ctx *AVFormatContext) Close() {
	if ctx == nil || ctx.inner == nil {
		return
	}
	c := ctx.inner
	if c.oformat != nil && c.oformat.flags&C.AVFMT_NOFILE == 0 && c.pb != nil && c.flags&C.AVFMT_FLAG_CUSTOM_IO == 0 {
		C.avio_closep(&c.pb)
	}
	C.avformat_free_context(c)
	ctx.inner = nil
}

func dictFromMap(options map[string]string) *C.AVDictionary {
	var dict *C.AVDictionary
	for key, value := range options {
		ck := C.CString(key)
		cv := C.CString(value)
		C.av_dict_set(&dict, ck, cv, 0)
		C.free(unsafe.Pointer(ck))
		C.free(unsafe.Pointer(cv))
	}
	return dict
}

func (ctx AVFormatContext) Streams(index int) Stream {
	if index < 0 || index >= ctx.NB_Streams() {
		return Stream{}
	}

	stream := *(**C.AVStream)(unsafe.Pointer(
		uintptr(unsafe.Pointer(ctx.inner.streams)) +
			uintptr(index)*unsafe.Sizeof(uintptr(0)),
	))

	return WrapAVStream(unsafe.Pointer(stream))
}
