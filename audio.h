// Sound in and out of files, through miniaudio. Everything is mono, 16,000 samples a second.
#ifndef PALLAS_AUDIO_H
#define PALLAS_AUDIO_H
typedef struct pallas_mic pallas_mic;
typedef struct pallas_file pallas_file;

int  pallas_mics(char *names, int each, int max, int *standard);      // how many; names are UTF-8, one per slot
pallas_mic *pallas_mic_open(const char *name, int *err);                // name "" is Windows' own choice
int  pallas_mic_read(pallas_mic *m, float *out, int max);
int  pallas_mic_lost(pallas_mic *m);                                    // 1 when it was unplugged
void pallas_mic_close(pallas_mic *m);

pallas_file *pallas_file_open(const char *path, long long *frames);     // NULL when the format isn't known
int  pallas_file_read(pallas_file *f, float *out, int max);
void pallas_file_close(pallas_file *f);
#endif
