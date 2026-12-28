package main

// The microphone and sound files, as numbers between -1 and 1, 16,000 of them a second.

// #cgo CFLAGS: -O2 -w
// #cgo windows LDFLAGS: -lole32 -lwinmm
// #cgo linux LDFLAGS: -ldl -lpthread -lm
// #include <stdlib.h>
// #include "audio.h"
import "C"

import (
	"errors"
	"io"
	"time"
	"unsafe"
)

const rate = 16000

// source is something to listen to: read gives what has come in since the last time.
type source interface {
	read(buf []float32) (int, error)
	close()
}

type mic struct{ p *C.pallas_mic }

func mics() (names []string, standard string) {
	const each, max = 256, 32
	b := (*C.char)(C.calloc(each, max))
	defer C.free(unsafe.Pointer(b))
	var std C.int
	n := int(C.pallas_mics(b, each, max, &std))
	for i := 0; i < n; i++ {
		s := C.GoString((*C.char)(unsafe.Add(unsafe.Pointer(b), i*each)))
		names = append(names, s)
		if i == int(std) {
			standard = s
		}
	}
	return
}

func openMic(name string) (*mic, error) {
	s := C.CString(name)
	defer C.free(unsafe.Pointer(s))
	var e C.int
	p := C.pallas_mic_open(s, &e)
	if p == nil {
		switch e {
		case -6: // access denied
			return nil, errors.New("blocked")
		case -203, -204:
			return nil, errors.New("none")
		}
		return nil, errors.New("busy")
	}
	return &mic{p}, nil
}

func (m *mic) read(b []float32) (int, error) {
	n := int(C.pallas_mic_read(m.p, (*C.float)(unsafe.Pointer(&b[0])), C.int(len(b))))
	if n == 0 && C.pallas_mic_lost(m.p) != 0 {
		return 0, io.EOF
	}
	return n, nil
}
func (m *mic) close() { C.pallas_mic_close(m.p) }

type soundFile struct {
	p      *C.pallas_file
	frames int64 // 0 when it isn't known
}

func openSound(path string) (*soundFile, error) {
	s := C.CString(path)
	defer C.free(unsafe.Pointer(s))
	var n C.longlong
	p := C.pallas_file_open(s, &n)
	if p == nil {
		return nil, errors.New("unknown format")
	}
	return &soundFile{p, int64(n)}, nil
}

func (f *soundFile) read(b []float32) (int, error) {
	n := int(C.pallas_file_read(f.p, (*C.float)(unsafe.Pointer(&b[0])), C.int(len(b))))
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}
func (f *soundFile) close() { C.pallas_file_close(f.p) }

// paced plays a file as if it were being said into a microphone, for testing.
type paced struct {
	f     *soundFile
	begun time.Time
	given int
}

func (p *paced) read(b []float32) (int, error) {
	if p.begun.IsZero() {
		p.begun = time.Now()
	}
	due := int(time.Since(p.begun).Seconds()*rate) - p.given
	if due <= 0 {
		return 0, nil
	}
	n, err := p.f.read(b[:min(due, len(b))])
	if err != nil { // then silence
		n = min(due, len(b))
		clear(b[:n])
	}
	p.given += n
	return n, nil
}
func (p *paced) close() { p.f.close() }
