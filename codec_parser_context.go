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

type CodecParserContext struct {
	inner *C.AVCodecParserContext
}

func (ctx CodecParserContext) Inner() *C.AVCodecParserContext {
	return ctx.inner
}
func AVCodecParserInit(id CodecID) CodecParserContext {
	return CodecParserContext{C.av_parser_init(uint32(id))}
}

func (ctx CodecParserContext) Close() {
	if !ctx.IsValid() {
		return
	}
	C.av_parser_close(ctx.inner)
}
func (ctx CodecParserContext) IsValid() bool {
	return ctx.inner != nil
}

func (ctx CodecParserContext) CodecParserParse2(avCodecCtx CodecContext, pkt Packet) int {
	var buffer *C.uint8_t = nil
	var buffer_size C.int = 0

	return int(C.av_parser_parse2(ctx.inner, avCodecCtx.inner, &buffer, &buffer_size, pkt.inner.data, pkt.inner.size, pkt.inner.pts, pkt.inner.dts, 0))
}
func (ctx CodecParserContext) Height() int {
	return int(ctx.inner.height)
}

func (ctx CodecParserContext) Width() int {
	return int(ctx.inner.width)
}

func (ctx CodecParserContext) PictType() int {
	return int(ctx.inner.pict_type)
}

func (ctx CodecParserContext) Format() int {
	return int(ctx.inner.format)
}
func (ctx CodecParserContext) KeyFrame() int {
	return int(ctx.inner.key_frame)
}
func (ctx CodecParserContext) FrameRate() int {
	return int(ctx.inner.key_frame)
}
