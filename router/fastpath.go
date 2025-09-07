package router

/*
#cgo CFLAGS: -Werror
#include <stdlib.h>
#include "fastpath.h"
*/
import "C"
import (
	"fmt"
	"unsafe"
)

// Action represents the decision from the C fast-path.
type Action int

const (
	ActionDrop    Action = 0
	ActionForward Action = 1
)

// Classifier allows injecting implementations (e.g., fake in tests).
type Classifier interface {
	Classify(pkt Packet) (Action, error)
}

// cgoClassifier uses the C fast-path.
type cgoClassifier struct{}

func (c cgoClassifier) Classify(pkt Packet) (Action, error) {
	cpkt := C.packet_t{
		src:   C.uint32_t(pkt.Src),
		dst:   C.uint32_t(pkt.Dst),
		port:  C.uint16_t(pkt.Port),
		proto: C.uint8_t(pkt.Proto),
		len:   C.uint32_t(pkt.Len),
	}

	var cact C.action_t
	const n = 256
	ebuf := C.malloc(n)
	defer C.free(ebuf)

	rc := C.classify_packet(&cpkt, &cact, (*C.char)(ebuf), n)
	if rc != 0 {
		msg := C.GoString((*C.char)(ebuf))
		if msg == "" {
			msg = "unknown fastpath error"
		}
		return ActionDrop, fmt.Errorf("fastpath(classify): rc=%d: %s", int(rc), msg)
	}
	return Action(int(cact)), nil
}

var classifier Classifier = cgoClassifier{}

// SetClassifier allows swapping implementation (e.g., mock in tests).
func SetClassifier(c Classifier) { classifier = c }

// Prevent unused import error if unsafe seems unused in some environments.
var _ = unsafe.Pointer(nil)
