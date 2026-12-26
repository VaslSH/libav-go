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
	"iter"
	"runtime/cgo"
	"unsafe"
	"vasl/utils"
)

type FormatContext struct {
	inner           *C.AVFormatContext
	interruptHandle cgo.Handle
}

func NewFormatContext() (FormatContext, error) {
	ctx := C.avformat_alloc_context()

	if ctx == nil {
		return FormatContext{}, ErrOOM
	}

	return FormatContext{ctx, 0}, nil

}

func FormatAllocOutputContext(formatName, filename string) (FormatContext, error) {
	cfmt := C.CString(formatName)
	curl := C.CString(filename)
	defer C.free(unsafe.Pointer(cfmt))
	defer C.free(unsafe.Pointer(curl))

	var inner *C.AVFormatContext
	ret := C.avformat_alloc_output_context2(&inner, nil, cfmt, curl)
	if ret < 0 || inner == nil {
		if ret >= 0 {
			return FormatContext{}, ErrOOM
		}
		return FormatContext{}, errors.New(ErrorString(int(ret)))
	}
	return FormatContext{inner, 0}, nil
}

func (ctx FormatContext) Inner() *C.AVFormatContext {
	return ctx.inner
}
func (ctx FormatContext) SetPB(ioctx IOContext) {
	ctx.inner.pb = ioctx.inner

}
func (ctx FormatContext) GetFlags() int {
	return int(ctx.inner.flags)
}

func (ctx FormatContext) SetFlags(flag int) {
	ctx.inner.flags = C.int(flag)
}

func (ctx *FormatContext) OpenInput(url string, fmt unsafe.Pointer, options *Dictionary) error {
	var cURL *C.char
	if url != "" {
		cURL = C.CString(url)
		defer C.free(unsafe.Pointer(cURL))
	}
	var opts **C.AVDictionary = nil
	if options != nil {
		opts = &options.inner
	}
	if ret := int(C.avformat_open_input(&ctx.inner, cURL, (*C.AVInputFormat)(fmt), opts)); ret < 0 {
		return errors.New(AvErrorString(ret))
	}
	return nil
}
func (ctx FormatContext) FindStreamInfo(options *Dictionary) error {
	var opts **C.AVDictionary = nil
	if options != nil {
		opts = &options.inner
	}
	if ret := int(C.avformat_find_stream_info(ctx.inner, opts)); ret < 0 {
		return errors.New(AvErrorString(ret))
	}
	return nil
}

func (ctx FormatContext) Valid() bool {
	return ctx.inner != nil
}

func (ctx FormatContext) NewStream() (Stream, error) {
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
func (ctx FormatContext) OpenOutput(path string) error {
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

func (ctx FormatContext) WriteHeader(options map[string]string) error {
	if ctx.inner == nil {
		return errors.New("nil format context")
	}
	dict := NewDictionary().SetFromMap(options)
	defer dict.Free()
	if ret := C.avformat_write_header(ctx.inner, &dict.inner); ret < 0 {
		return errors.New(ErrorString(int(ret)))
	}
	return nil
}

func (ctx FormatContext) WriteFrame(pkt Packet) error {
	if ctx.inner == nil || pkt.inner == nil {
		return errors.New("nil format context")
	}

	if ret := C.av_write_frame(ctx.inner, pkt.inner); ret < 0 {
		return errors.New(ErrorString(int(ret)))
	}
	return nil
}

func (ctx FormatContext) WriteTrailer() error {
	if ctx.inner == nil {
		return nil
	}
	if ret := C.av_write_trailer(ctx.inner); ret < 0 {
		return errors.New(ErrorString(int(ret)))
	}
	return nil
}

func (ctx *FormatContext) Close() {
	ctx.ClearInterruptContext()

	c := ctx.inner
	if c.oformat != nil && c.oformat.flags&C.AVFMT_NOFILE == 0 && c.pb != nil && c.flags&C.AVFMT_FLAG_CUSTOM_IO == 0 {
		C.avio_closep(&c.pb)
	}
	C.avformat_free_context(c)
	ctx.inner = nil
}

func (ctx FormatContext) NB_Streams() int {
	return int(ctx.inner.nb_streams)
}

func (ctx FormatContext) Streams() iter.Seq2[int, Stream] {
	return func(yield func(int, Stream) bool) {
		for index := range ctx.NB_Streams() {
			if !yield(index, ctx.Stream(index)) {
				return
			}
		}
	}
}

func (ctx FormatContext) Stream(index int) Stream {
	if index < 0 || index >= ctx.NB_Streams() {
		return Stream{}
	}

	stream := utils.Deref(unsafe.Add(unsafe.Pointer(ctx.inner.streams), uintptr(index)*unsafe.Sizeof(uintptr(0))))

	return WrapAVStream(unsafe.Pointer(stream))
}
