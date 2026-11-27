#ifndef JTalk_wrapper_h
#define JTalk_wrapper_h

#include <stddef.h>
#include <stdint.h>

typedef struct jt_t jt_t;

jt_t *jt_new(const char *dic_dir, const char *voice_path);
int jt_rate(jt_t *jt);
int jt_synth(jt_t *jt, const char *text, int16_t **pcm, size_t *samples);
void jt_close(jt_t *jt);

#endif
