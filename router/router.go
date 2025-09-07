package router

import (
    "errors"
    "expvar"
    "fmt"
)

// Packet — minimal packet model (IPv4 demo).
type Packet struct {
    Src   uint32 // IPv4 (network order demo)
    Dst   uint32
    Port  uint16
    Proto uint8
    Len   uint32
}

// Result — processing outcome.
type Result struct {
    Action Action
}

var (
    statProcessed = expvar.NewInt("router_processed")
    statDropped   = expvar.NewInt("router_dropped")
    statErrors    = expvar.NewInt("router_errors")
)

// Router — ties classification and simple traffic policy.
type Router struct{}

func New() *Router { return &Router{} }

func (r *Router) Process(pkt Packet) (Result, error) {
    if pkt.Len == 0 {
        statErrors.Add(1)
        return Result{}, errors.New("invalid packet: len=0")
    }

    act, err := classifier.Classify(pkt)
    if err != nil {
        statErrors.Add(1)
        return Result{}, fmt.Errorf("classify failed: %w", err)
    }

    statProcessed.Add(1)
    if act == ActionDrop {
        statDropped.Add(1)
    }
    return Result{Action: act}, nil
}
