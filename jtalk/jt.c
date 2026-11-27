#include "jt.h"

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include "HTS_engine.h"
#include "jpcommon.h"
#include "mecab.h"
#include "njd.h"
#include "mecab2njd.h"
#include "njd2jpcommon.h"
#include "njd_set_accent_phrase.h"
#include "njd_set_accent_type.h"
#include "njd_set_digit.h"
#include "njd_set_long_vowel.h"
#include "njd_set_pronunciation.h"
#include "njd_set_unvoiced_vowel.h"
#include "text2mecab.h"

struct jt_t {
   Mecab mecab;
   NJD njd;
   JPCommon jpcommon;
   HTS_Engine engine;
   int16_t *pcm;
};

static void jt_refresh(jt_t *jt)
{
   HTS_Engine_refresh(&jt->engine);
   JPCommon_refresh(&jt->jpcommon);
   NJD_refresh(&jt->njd);
   Mecab_refresh(&jt->mecab);
}

jt_t *jt_new(const char *dic_dir, const char *voice_path)
{
   jt_t *jt;
   char *voice_file;

   if (dic_dir == NULL || voice_path == NULL)
      return NULL;
   jt = calloc(1, sizeof(*jt));
   if (jt == NULL)
      return NULL;

   if (Mecab_initialize(&jt->mecab) != TRUE) {
      free(jt);
      return NULL;
   }
   NJD_initialize(&jt->njd);
   JPCommon_initialize(&jt->jpcommon);
   HTS_Engine_initialize(&jt->engine);

   voice_file = (char *)voice_path;
   if (Mecab_load(&jt->mecab, dic_dir) != TRUE ||
       HTS_Engine_load(&jt->engine, &voice_file, 1) != TRUE ||
       strcmp(HTS_Engine_get_fullcontext_label_format(&jt->engine), "HTS_TTS_JPN") != 0) {
      jt_close(jt);
      return NULL;
   }
   return jt;
}

int jt_rate(jt_t *jt)
{
   if (jt == NULL)
      return 0;
   return (int)HTS_Engine_get_sampling_frequency(&jt->engine);
}

int jt_synth(jt_t *jt, const char *text, int16_t **pcm, size_t *samples)
{
   size_t text_len, i, count;
   char *mecab_text;
   int result = -1;

   if (jt == NULL || text == NULL || pcm == NULL || samples == NULL)
      return -1;
   *pcm = NULL;
   *samples = 0;
   free(jt->pcm);
   jt->pcm = NULL;

   text_len = strlen(text);
   if (text_len > (SIZE_MAX - 1) / 4)
      return -1;
   mecab_text = malloc(text_len * 4 + 1);
   if (mecab_text == NULL)
      return -1;

   text2mecab(mecab_text, text);
   if (Mecab_analysis(&jt->mecab, mecab_text) != TRUE)
      goto done;
   mecab2njd(&jt->njd, Mecab_get_feature(&jt->mecab), Mecab_get_size(&jt->mecab));
   njd_set_pronunciation(&jt->njd);
   njd_set_digit(&jt->njd);
   njd_set_accent_phrase(&jt->njd);
   njd_set_accent_type(&jt->njd);
   njd_set_unvoiced_vowel(&jt->njd);
   njd_set_long_vowel(&jt->njd);
   njd2jpcommon(&jt->jpcommon, &jt->njd);
   JPCommon_make_label(&jt->jpcommon);

   if (JPCommon_get_label_size(&jt->jpcommon) <= 2) {
      result = 0;
      goto done;
   }
   if (HTS_Engine_synthesize_from_strings(
           &jt->engine, JPCommon_get_label_feature(&jt->jpcommon),
           (size_t)JPCommon_get_label_size(&jt->jpcommon)) != TRUE)
      goto done;

   count = HTS_Engine_get_nsamples(&jt->engine);
   if (count > SIZE_MAX / sizeof(*jt->pcm))
      goto done;
   if (count != 0) {
      jt->pcm = malloc(count * sizeof(*jt->pcm));
      if (jt->pcm == NULL)
         goto done;
      for (i = 0; i < count; i++) {
         double sample = HTS_Engine_get_generated_speech(&jt->engine, i);
         if (sample > 32767.0)
            jt->pcm[i] = 32767;
         else if (sample < -32768.0)
            jt->pcm[i] = -32768;
         else
            jt->pcm[i] = (int16_t)sample;
      }
   }
   *pcm = jt->pcm;
   *samples = count;
   result = 0;

done:
   free(mecab_text);
   jt_refresh(jt);
   return result;
}

void jt_close(jt_t *jt)
{
   if (jt == NULL)
      return;
   free(jt->pcm);
   Mecab_clear(&jt->mecab);
   NJD_clear(&jt->njd);
   JPCommon_clear(&jt->jpcommon);
   HTS_Engine_clear(&jt->engine);
   free(jt);
}
