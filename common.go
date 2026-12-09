package libav

/*
#include <libavcodec/packet.h>
#include <libavcodec/codec_par.h>
#include <libavcodec/avcodec.h>
#include <libavformat/avformat.h>
#include <libavutil/rational.h>
#include <libavutil/error.h>
#include <string.h>
*/
import "C"
import "unsafe"

const NoPTSValue = int64(C.AV_NOPTS_VALUE)

type CodecID int

const (
	CodecIdH264     CodecID = C.AV_CODEC_ID_H264
	CodecIdH265             = C.AV_CODEC_ID_HEVC
	CodecIdVP8              = C.AV_CODEC_ID_VP8
	CodecIdVP9              = C.AV_CODEC_ID_VP9
	CodecIdAV1              = C.AV_CODEC_ID_AV1
	CodecIdOpus             = C.AV_CODEC_ID_OPUS
	CodecIdAAC              = C.AV_CODEC_ID_AAC
	CodecIdFLAC             = C.AV_CODEC_ID_FLAC
	CodecIdMP3              = C.AV_CODEC_ID_MP3
	CodecIdAC3              = C.AV_CODEC_ID_AC3
	CodecIdPCMMulaw         = C.AV_CODEC_ID_PCM_MULAW
	CodecIdPCMAlaw          = C.AV_CODEC_ID_PCM_ALAW
	CodecIdPCMU8            = C.AV_CODEC_ID_PCM_U8
	CodecIdPCMS16LE         = C.AV_CODEC_ID_PCM_S16LE
	CodecIdPCMS16BE         = C.AV_CODEC_ID_PCM_S16BE
)

// AudioFormat is a Go-native alias for SampleFormat, retained for backward
// compatibility with the original SetAudio signature.
type AudioFormat = SampleFormat

const AudioFmtS16 AudioFormat = SampleFmtS16
const AudioFmtFltp AudioFormat = SampleFmtFLTP

func GetCodecName(codec_id CodecID) string {
	return C.GoString(C.avcodec_get_name(uint32(codec_id)))
}

func ErrorString(code int) string {
	if code >= 0 {
		return ""
	}
	var buf [128]C.char
	C.av_strerror(C.int(code), &buf[0], C.size_t(len(buf)))
	return C.GoString(&buf[0])
}

func OptionsToAVDict(options map[string]string) unsafe.Pointer {
	var dict *C.AVDictionary = nil
	for it_index, it := range options {
		C.av_dict_set(&dict, C.CString(it_index), C.CString(it), 0)
	}
	return unsafe.Pointer(dict)
}
