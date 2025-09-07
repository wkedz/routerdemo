package router

import "testing"

type fakeClassifier struct{ rc Action; err error }
func (f fakeClassifier) Classify(pkt Packet) (Action, error) { return f.rc, f.err }

func TestProcess_Basic(t *testing.T) {
    r := New()
    SetClassifier(fakeClassifier{rc: ActionForward})

    got, err := r.Process(Packet{Src: 1, Dst: 2, Port: 80, Proto: 6, Len: 100})
    if err != nil { t.Fatalf("unexpected error: %v", err) }
    if got.Action != ActionForward { t.Fatalf("want FORWARD, got %v", got.Action) }
}

func TestProcess_DropOnClassifier(t *testing.T) {
    r := New()
    SetClassifier(fakeClassifier{rc: ActionDrop})

    got, err := r.Process(Packet{Src: 1, Dst: 2, Port: 0, Proto: 17, Len: 50})
    if err != nil { t.Fatalf("unexpected error: %v", err) }
    if got.Action != ActionDrop { t.Fatalf("want DROP, got %v", got.Action) }
}

func TestProcess_InvalidLen(t *testing.T) {
    r := New()
    SetClassifier(fakeClassifier{rc: ActionForward})

    if _, err := r.Process(Packet{}); err == nil {
        t.Fatalf("expected error on len=0")
    }
}
