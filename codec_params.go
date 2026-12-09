package libav

/*
#include <libavcodec/packet.h>
#include <libavcodec/codec_par.h>
#include <libavcodec/avcodec.h>
#include <libavformat/avformat.h>
#include <libavutil/rational.h>
#include <libavutil/error.h>
#include <libavutil/mem.h>
#include <string.h>
*/
import "C"
import (
	"errors"
	"fmt"
	"unsafe"
)

type CodecParameters struct {
	inner *C.AVCodecParameters
}

func CodecParametersAlloc() (CodecParameters, error) {
	par := C.avcodec_parameters_alloc()
	if par == nil {
		return CodecParameters{}, nil
	}
	return CodecParameters{par}, nil
}
func NewCodecParamters(params unsafe.Pointer) CodecParameters {
	return CodecParameters{(*C.AVCodecParameters)(params)}
}
func CodecParametersCopy(dest CodecParameters, src CodecParameters) {
	C.avcodec_parameters_copy(dest.inner, src.inner)
}

func (p CodecParameters) IsCodecTypeVideo() bool {
	return p.inner.codec_type == C.AVMEDIA_TYPE_VIDEO
}

func (p CodecParameters) IsCodecTypeAudio() bool {
	return p.inner.codec_type == C.AVMEDIA_TYPE_AUDIO
}

func (p CodecParameters) Id() CodecID {
	return CodecID(p.inner.codec_id)
}

func (p CodecParameters) GetCodecType() MediaType {
	return GetCodecType(p.Id())
}

func (p CodecParameters) IdRaw() int {
	return int(p.inner.codec_id)
}

func (p CodecParameters) SetHeight(height int) {
	p.inner.height = C.int(height)
}
func (p CodecParameters) SetWidth(width int) {
	p.inner.width = C.int(width)
}
func (p CodecParameters) SetCodecType(codecType int32) {
	p.inner.codec_type = codecType
}
func (p CodecParameters) SetCodecID(codecId CodecID) {
	p.inner.codec_id = uint32(codecId)
}
func (p CodecParameters) CodecID() int {
	return int(p.inner.codec_id)
}

func (p CodecParameters) SetFormat(format int) {
	p.inner.format = C.int(format)
}

func (p CodecParameters) Height() int {
	return int(p.inner.height)
}
func (p CodecParameters) Width() int {
	return int(p.inner.width)
}

func (p CodecParameters) ToAudioInfo() AudioInfo {
	return AudioInfo{
		SampleFmt:  SampleFormat(p.inner.format),
		SampleRate: int(p.inner.sample_rate),
		Channels:   int(p.inner.ch_layout.nb_channels),
	}
}

func (p CodecParameters) SampleFormat() SampleFormat {
	return SampleFormat(p.inner.format)
}

func (p CodecParameters) SampleRate() int {
	return int(p.inner.sample_rate)
}
func (p CodecParameters) SetSampleRate(sampleRate int) {
	p.inner.sample_rate = C.int(sampleRate)
}

func (p *CodecParameters) SetChannelLayoutFromContext(ctx CodecContext) {
	if p.inner == nil || ctx.inner == nil {
		return
	}
	C.av_channel_layout_copy(&p.inner.ch_layout, &ctx.inner.ch_layout)
}

func (p CodecParameters) BitRate() int {
	return int(p.inner.bit_rate)
}

func (c CodecParameters) ExtradataSize() int {
	return int(c.inner.extradata_size)
}

func (c *CodecParameters) Extradata() []byte {
	p := c.inner
	return unsafe.Slice((*byte)(unsafe.Pointer(p.extradata)), p.extradata_size)
}
func (c *CodecParameters) SetExtradata(data []byte) {
	p := c.inner
	if p.extradata != nil {
		C.av_freep(unsafe.Pointer(&p.extradata))
		p.extradata_size = 0
	}
	if len(data) == 0 {
		return
	}

	// decoders read up to AV_INPUT_BUFFER_PADDING_SIZE bytes past extradata_size
	buffer := C.av_mallocz(C.size_t(len(data)) + C.AV_INPUT_BUFFER_PADDING_SIZE)
	if buffer == nil {
		return
	}
	C.memcpy(buffer, unsafe.Pointer(&data[0]), C.size_t(len(data)))

	p.extradata = (*C.uint8_t)(buffer)
	p.extradata_size = C.int(len(data))
}

func (p *CodecParameters) Free() {
	if p.inner == nil {
		return
	}
	C.avcodec_parameters_free(&p.inner)
}

func (p *CodecParameters) Inner() unsafe.Pointer {
	return unsafe.Pointer(p.inner)
}

func (p CodecParameters) FrameSize() int {
	return int(p.inner.frame_size)
}
func (p CodecParameters) FrameRate() Rational {
	return Rational{p.inner.framerate}
}

func (p *CodecParameters) SetVideo(codec CodecID, width, height, bitrate int) {
	p.inner.codec_type = C.AVMEDIA_TYPE_VIDEO
	p.inner.codec_id = C.enum_AVCodecID(codec)
	p.inner.format = C.AV_PIX_FMT_YUV420P
	p.inner.width = C.int(width)
	p.inner.height = C.int(height)
	p.inner.bit_rate = C.int64_t(bitrate)
}

// change this to take audio info structure or smth idk
func (p *CodecParameters) SetAudio(codec CodecID, sampleRate, channels, frameSize, bitrate int, format AudioFormat) {
	p.inner.codec_type = C.AVMEDIA_TYPE_AUDIO
	p.inner.codec_id = C.enum_AVCodecID(codec)
	p.inner.sample_rate = C.int(sampleRate)
	p.inner.frame_size = C.int(frameSize)
	p.inner.format = C.int(format)

	C.av_channel_layout_default(
		&p.inner.ch_layout,
		C.int(channels),
	)
}

// this is external function which is additional to libav api
// but who cares
// profile-level-id derivation follows ffmpeg libavformat/whip.c
func (p CodecParameters) H264SDPFmtpLine() string {
	codecpar := (*C.AVCodecParameters)(p.inner)

	profileIOP := 0
	if codecpar.profile&C.AV_PROFILE_H264_CONSTRAINED != 0 {
		profileIOP |= 1 << 6
	}
	if codecpar.profile&C.AV_PROFILE_H264_INTRA != 0 {
		profileIOP |= 1 << 4
	}
	profileIDC := int(codecpar.profile) & 0xff
	level := codecpar.level
	return fmt.Sprintf("profile-level-id=%02x%02x%02x", profileIDC, profileIOP, level)
}

type BSFFormat int

const (
	BSFNA BSFFormat = iota
	BSFAnnexB
	BSFDumpExtra
	BSFExtractExtraData
	BSFAVCC
)

func (p CodecParameters) GetBitStreamFormat() (BSFFormat, error) {
	if p.inner == nil {
		return BSFNA, errors.New("nil codec parameters")
	}

	id := p.CodecID()
	if id != int(CodecIdH264) && id != int(CodecIdH265) {
		return BSFNA, nil
	}

	if p.inner.extradata == nil || p.inner.extradata_size < 3 {
		return BSFNA, nil
	}

	extra := unsafe.Slice((*byte)(unsafe.Pointer(p.inner.extradata)), p.inner.extradata_size)
	// Annex-B parameter sets are prefixed with a 3- or 4-byte start code.
	// AVCDecoderConfigurationRecord / HEVCDecoderConfigurationRecord start with version 1.
	if extra[0] == 0 && extra[1] == 0 && (extra[2] == 1 || (len(extra) >= 4 && extra[2] == 0 && extra[3] == 1)) {
		return BSFAnnexB, nil
	}
	if extra[0] == 1 {
		return BSFAVCC, nil
	}
	return BSFNA, nil
}
