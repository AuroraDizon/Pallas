#define MA_NO_ENCODING
#define MA_NO_GENERATION
#define MA_NO_RESOURCE_MANAGER
#define MA_NO_NODE_GRAPH
#define MA_NO_ENGINE
#define MINIAUDIO_IMPLEMENTATION
#include "miniaudio/miniaudio.h"
#include "audio.h"
#include <stdlib.h>
#include <string.h>
#ifdef _WIN32
#include <windows.h>
#endif

#define RATE 16000

struct pallas_mic {
	ma_context ctx;
	ma_device dev;
	ma_pcm_rb rb;
	volatile int closing, lost;
};

int pallas_mics(char *names, int each, int max, int *standard) {
	ma_context ctx;
	ma_device_info *cap;
	ma_uint32 n = 0;
	*standard = -1;
	if (ma_context_init(NULL, 0, NULL, &ctx) != MA_SUCCESS) return 0;
	int out = 0;
	if (ma_context_get_devices(&ctx, NULL, NULL, &cap, &n) == MA_SUCCESS)
		for (ma_uint32 i = 0; i < n && out < max; i++, out++) {
			strncpy(names + out * each, cap[i].name, each - 1);
			names[out * each + each - 1] = 0;
			if (cap[i].isDefault) *standard = out;
		}
	ma_context_uninit(&ctx);
	return out;
}

static void heard(ma_device *d, void *o, const void *in, ma_uint32 n) {
	pallas_mic *m = d->pUserData;
	const float *p = in;
	(void)o;
	while (n > 0) {
		ma_uint32 k = n;
		void *w;
		if (ma_pcm_rb_acquire_write(&m->rb, &k, &w) != MA_SUCCESS || k == 0) return;
		memcpy(w, p, k * sizeof(float));
		ma_pcm_rb_commit_write(&m->rb, k);
		p += k; n -= k;
	}
}

static void noted(const ma_device_notification *n) {
	pallas_mic *m = n->pDevice->pUserData;
	if (n->type == ma_device_notification_type_stopped && !m->closing) m->lost = 1;
}

pallas_mic *pallas_mic_open(const char *name, int *err) {
	pallas_mic *m = calloc(1, sizeof *m);
	ma_result r = ma_context_init(NULL, 0, NULL, &m->ctx);
	if (r != MA_SUCCESS) { *err = r; free(m); return NULL; }
	ma_device_config c = ma_device_config_init(ma_device_type_capture);
	c.capture.format = ma_format_f32;
	c.capture.channels = 1;
	c.sampleRate = RATE;
	c.periodSizeInMilliseconds = 20;
	c.dataCallback = heard;
	c.notificationCallback = noted;
	c.pUserData = m;
	ma_device_info *cap;
	ma_uint32 n = 0;
	if (name[0] && ma_context_get_devices(&m->ctx, NULL, NULL, &cap, &n) == MA_SUCCESS)
		for (ma_uint32 i = 0; i < n; i++)
			if (strcmp(cap[i].name, name) == 0) { c.capture.pDeviceID = &cap[i].id; break; }
	if ((r = ma_pcm_rb_init(ma_format_f32, 1, RATE * 30, NULL, NULL, &m->rb)) != MA_SUCCESS) {
		*err = r; ma_context_uninit(&m->ctx); free(m); return NULL;
	}
	if ((r = ma_device_init(&m->ctx, &c, &m->dev)) == MA_SUCCESS && (r = ma_device_start(&m->dev)) != MA_SUCCESS)
		{ m->closing = 1; ma_device_uninit(&m->dev); }
	if (r != MA_SUCCESS) {
		*err = r; ma_pcm_rb_uninit(&m->rb); ma_context_uninit(&m->ctx); free(m); return NULL;
	}
	return m;
}

int pallas_mic_read(pallas_mic *m, float *out, int max) {
	int got = 0;
	while (got < max) {
		ma_uint32 k = max - got;
		void *r;
		if (ma_pcm_rb_acquire_read(&m->rb, &k, &r) != MA_SUCCESS || k == 0) break;
		memcpy(out + got, r, k * sizeof(float));
		ma_pcm_rb_commit_read(&m->rb, k);
		got += k;
	}
	return got;
}

int pallas_mic_lost(pallas_mic *m) { return m->lost; }

void pallas_mic_close(pallas_mic *m) {
	m->closing = 1;
	ma_device_uninit(&m->dev);
	ma_pcm_rb_uninit(&m->rb);
	ma_context_uninit(&m->ctx);
	free(m);
}

struct pallas_file { ma_decoder d; };

pallas_file *pallas_file_open(const char *path, long long *frames) {
	pallas_file *f = calloc(1, sizeof *f);
	ma_decoder_config c = ma_decoder_config_init(ma_format_f32, 1, RATE);
	ma_result r;
#ifdef _WIN32
	wchar_t w[2048];
	if (!MultiByteToWideChar(CP_UTF8, 0, path, -1, w, 2048)) { free(f); return NULL; }
	r = ma_decoder_init_file_w(w, &c, &f->d);
#else
	r = ma_decoder_init_file(path, &c, &f->d);
#endif
	if (r != MA_SUCCESS) { free(f); return NULL; }
	ma_uint64 n = 0;
	ma_decoder_get_length_in_pcm_frames(&f->d, &n);
	*frames = (long long)n;
	return f;
}

int pallas_file_read(pallas_file *f, float *out, int max) {
	ma_uint64 got = 0;
	ma_decoder_read_pcm_frames(&f->d, out, max, &got);
	return (int)got;
}

void pallas_file_close(pallas_file *f) { ma_decoder_uninit(&f->d); free(f); }
