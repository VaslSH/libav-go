package libav

/*
#cgo pkg-config: libavcodec libavformat libavutil
#include <libavcodec/avcodec.h>
#include <libavcodec/bsf.h>
*/
import "C"
import "errors"

type BitStreamFilter struct {
	inner *C.AVBitStreamFilter
}

type BSFContext struct {
	inner *C.AVBSFContext
}

func (bsf BSFContext) Inner() *C.AVBSFContext {
	return bsf.inner
}

func (bsf BSFContext) SetParIn(par CodecParameters) {
	bsf.inner.par_in = par.inner
}
func (bsf BSFContext) ParIn() CodecParameters {
	return CodecParameters{bsf.inner.par_in}
}
func (bsf BSFContext) ParOut() CodecParameters {
	return CodecParameters{bsf.inner.par_out}
}

func (bsf BSFContext) SetTimeBase(r Rational) {
	bsf.inner.time_base_in = r.inner
}
func (bsf BSFContext) TimeBase() Rational {
	return Rational{bsf.inner.time_base_in}
}

func BsfGetByName(name string) (BitStreamFilter, error) {
	filter := C.av_bsf_get_by_name(C.CString(name))

	if filter == nil {
		return BitStreamFilter{}, errors.New("AVERROR_BSF_NOT_FOUND")
	}

	return BitStreamFilter{filter}, nil
}

func (bsf BitStreamFilter) BSFAlloc() (*BSFContext, int) {
	var inner *C.AVBSFContext
	ret := int(C.av_bsf_alloc(bsf.inner, &inner))
	if ret < 0 {
		return nil, ret
	}
	return &BSFContext{inner: inner}, ret
}

func (bsf BSFContext) BSFInit() int {
	return int(C.av_bsf_init(bsf.inner))
}
func (bsf BSFContext) BSFFree() {
	C.av_bsf_free(&bsf.inner)
}

func (bsf BSFContext) BSFSendPacket(pkt Packet) int {
	return int(C.av_bsf_send_packet(bsf.inner, pkt.inner))
}

func (bsf BSFContext) BSFReceivePacket(pkt Packet) int {
	return int(C.av_bsf_receive_packet(bsf.inner, pkt.inner))
}
