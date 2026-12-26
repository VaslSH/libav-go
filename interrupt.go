package libav

/*
#include <stdint.h>
#include <libavformat/avformat.h>

extern int avgoInterruptCallback(void *opaque);

static inline int avgo_interrupt_callback(void *opaque) {
    return avgoInterruptCallback(opaque);
}

static inline void avgo_set_interrupt_callback(
    AVFormatContext *ctx,
    void *opaque
) {
    ctx->interrupt_callback.callback = avgo_interrupt_callback;
    ctx->interrupt_callback.opaque = opaque;
}

static inline void avgo_clear_interrupt_callback(AVFormatContext *ctx) {
    ctx->interrupt_callback.callback = NULL;
    ctx->interrupt_callback.opaque = NULL;
}
*/
import "C"

import (
	"context"
	"runtime/cgo"
	"unsafe"
)

//export avgoInterruptCallback
func avgoInterruptCallback(opaque unsafe.Pointer) C.int {
	handle := cgo.Handle(uintptr(opaque))
	ctx := handle.Value().(context.Context)

	if ctx.Err() != nil {
		return 1
	}

	return 0
}

func (ctx *FormatContext) SetInterruptContext(goCtx context.Context) error {
	ctx.ClearInterruptContext()

	handle := cgo.NewHandle(goCtx)

	C.avgo_set_interrupt_callback(
		ctx.inner,
		unsafe.Pointer(uintptr(handle)),
	)

	ctx.interruptHandle = handle

	return nil
}

func (ctx *FormatContext) ClearInterruptContext() {
	C.avgo_clear_interrupt_callback(ctx.inner)

	if ctx.interruptHandle != 0 {
		ctx.interruptHandle.Delete()
		ctx.interruptHandle = 0
	}
}
