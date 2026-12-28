package main

// The speech files: about 1.3 GB, fetched once from Hugging Face, checked, and kept on this PC.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type modelFile struct {
	set, name, from string
	size            int64
	sum             string
}

const (
	liveFrom  = "https://huggingface.co/csukuangfj2/sherpa-onnx-nemotron-speech-streaming-en-0.6b-560ms-int8-2026-04-25/resolve/52056fdc070914a48dcd68b31b44d6a6f5b85902/"
	segFrom   = "https://huggingface.co/csukuangfj/sherpa-onnx-pyannote-segmentation-3-0/resolve/9403a6902bb58e3d5ae8c7e77c3422de279db2e0/"
	voiceFrom = "https://huggingface.co/csukuangfj/speaker-embedding-models/resolve/7829dca2f727a909e19d85983779c16db91a8f98/"
	finalFrom = "https://huggingface.co/csukuangfj/sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8/resolve/c71fb9dd741f3f98f5149db796c59affd29341f3/"
)

var modelFiles = []modelFile{
	{"live", "tokens.txt", liveFrom, 8952, "dc0b4584ab2e4ddbf888425c076c61b736e7356a015250db7d307e6f1a8188ff"},
	{"live", "joiner.int8.onnx", liveFrom, 1735862, "a35eac38a22ebceb04d230ed7afe0d68f446ba6914a036b97f14fece95967e23"},
	{"live", "decoder.int8.onnx", liveFrom, 7257753, "0be9702c2f427a2b6bb241d298e0d3836a558de1f5b9fd3018f1cce6e2b3fa98"},
	{"live", "encoder.int8.onnx", liveFrom, 652916849, "7d932213491ad355c6e5576705dc3494731a52af87d7a1b954559340147909d8"},
	{"final", "tokens.txt", finalFrom, 9384, "ec182b70dd42113aff6c5372c75cac58c952443eb22322f57bbd7f53977d497d"},
	{"final", "bpe.vocab", finalFrom, 12441, "23286427234a08393da0a6511bbccaf8edab3dc77378279d8b129137a235dbbb"},
	{"who", "model.onnx", segFrom, 5992913, "220ad67ca923bef2fa91f2390c786097bf305bceb5e261d4af67b38e938e1079"},
	{"who", "nemo_en_titanet_small.onnx", voiceFrom, 40257283, "ad4a1802485d8b34c722d2a9d04249662f2ece5d28a7a039063ca22f515a789e"},
	{"final", "joiner.int8.onnx", finalFrom, 1739080, "77a29f3e5ac7d37074e0af465391b80f314015d5b97f0f90c6c7767f1d56f428"},
	{"final", "decoder.int8.onnx", finalFrom, 7257753, "4d097bae3bac5c96018d5293ba39f1b657296102b142affda40378f38b020f41"},
	{"final", "encoder.int8.onnx", finalFrom, 652282309, "928beda4b0aeebed5f577a60d7047a798228073fc3d32782ed3e7526f5760353"},
}

type models struct {
	dir   string
	files []modelFile

	mu      sync.Mutex
	busy    bool
	have    int64
	lastErr string
}

func (m *models) at(set, name string) string { return filepath.Join(m.dir, set, name) }

func (m *models) total() (n int64) {
	for _, f := range m.files {
		n += f.size
	}
	return
}

// ready: a file only gets its real name after it was checked, so its size is enough here.
func (m *models) ready() bool {
	for _, f := range m.files {
		if s, err := os.Stat(m.at(f.set, f.name)); err != nil || s.Size() != f.size {
			return false
		}
	}
	return true
}

func (m *models) state() (busy bool, have int64, err string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.busy, m.have, m.lastErr
}

// fetch gets what is missing. A download that was cut off goes on where it stopped.
func (m *models) fetch(tell func()) error {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return errors.New("already downloading")
	}
	m.busy, m.lastErr, m.have = true, "", 0
	m.mu.Unlock()
	tell()
	var err error
	var before int64
	for _, f := range m.files {
		for try := 0; try < 4; try++ {
			if err = m.one(f, before, tell); err == nil {
				break
			}
			time.Sleep(time.Duration(try+1) * time.Second)
		}
		if err != nil {
			break
		}
		before += f.size
	}
	m.mu.Lock()
	m.busy = false
	if err != nil {
		m.lastErr = err.Error()
	}
	m.mu.Unlock()
	tell()
	return err
}

func (m *models) one(f modelFile, before int64, tell func()) error {
	at := m.at(f.set, f.name)
	if s, err := os.Stat(at); err == nil && s.Size() == f.size {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	part := at + ".part"
	out, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	h := sha256.New()
	have, err := io.Copy(h, out)
	if err != nil {
		return err
	}
	if have > f.size {
		out.Truncate(0)
		out.Seek(0, 0)
		h.Reset()
		have = 0
	}
	if have < f.size {
		ctx, stop := context.WithCancel(context.Background())
		defer stop()
		stall := time.AfterFunc(45*time.Second, stop) // no bytes for this long: try again
		defer stall.Stop()
		req, _ := http.NewRequestWithContext(ctx, "GET", f.from+f.name, nil)
		if have > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			return errors.New("The download couldn't be reached. Is this PC online?")
		}
		defer r.Body.Close()
		if have > 0 && r.StatusCode == 200 {
			out.Truncate(0)
			out.Seek(0, 0)
			h.Reset()
			have = 0
		} else if r.StatusCode != 200 && r.StatusCode != 206 {
			return fmt.Errorf("The download site answered %s.", r.Status)
		}
		buf := make([]byte, 1<<18)
		last := time.Now()
		for {
			n, err := r.Body.Read(buf)
			if n > 0 {
				stall.Reset(45 * time.Second)
				if _, e := out.Write(buf[:n]); e != nil {
					return fmt.Errorf("Couldn't save the download. %w", e)
				}
				h.Write(buf[:n])
				have += int64(n)
				m.mu.Lock()
				m.have = before + have
				m.mu.Unlock()
				if time.Since(last) > 200*time.Millisecond {
					last = time.Now()
					tell()
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				return errors.New("The download was interrupted.")
			}
		}
	}
	if have != f.size || hex.EncodeToString(h.Sum(nil)) != f.sum {
		out.Close()
		os.Remove(part)
		return errors.New("The download arrived damaged.")
	}
	out.Close()
	return os.Rename(part, at)
}
