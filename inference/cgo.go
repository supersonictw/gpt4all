package inference

/*
#cgo CFLAGS: -I${SRCDIR}/../third_party/llama.cpp/include -I${SRCDIR}/../third_party/llama.cpp/ggml/include
#cgo LDFLAGS: -L${SRCDIR}/../third_party/llama.cpp/build/src -L${SRCDIR}/../third_party/llama.cpp/build/ggml/src -lllama -lggml -lggml-base -lggml-cpu -lstdc++ -lm -lpthread -lgomp -ldl

#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "llama.h"

// poc_handle bundles everything needed for a single-sequence completion.
typedef struct {
    struct llama_model * model;
    struct llama_context * ctx;
    struct llama_sampler * smpl;
    struct llama_batch_ext * batch;
    const struct llama_vocab * vocab;
} poc_handle;

static void poc_free(poc_handle * h);

// poc_load loads a GGUF model and creates a context + extended batch.
// On failure returns NULL and writes a message into errbuf.
static poc_handle * poc_load(const char * path, int32_t n_ctx, int32_t n_batch, char * errbuf, int32_t errlen) {
    llama_backend_init();

    struct llama_model_params mparams = llama_model_default_params();
    struct llama_model * model = llama_model_load_from_file(path, mparams);
    if (model == NULL) {
        snprintf(errbuf, errlen, "llama_model_load_from_file failed");
        return NULL;
    }

    struct llama_context_params cparams = llama_context_default_params();
    cparams.n_ctx = (uint32_t) n_ctx;
    cparams.n_batch = (uint32_t) n_batch;
    struct llama_context * ctx = llama_init_from_model(model, cparams);
    if (ctx == NULL) {
        snprintf(errbuf, errlen, "llama_init_from_model failed");
        llama_model_free(model);
        return NULL;
    }

    poc_handle * h = (poc_handle *) calloc(1, sizeof(poc_handle));
    if (h == NULL) {
        snprintf(errbuf, errlen, "calloc failed");
        llama_free(ctx);
        llama_model_free(model);
        return NULL;
    }
    h->model = model;
    h->ctx = ctx;
    h->vocab = llama_model_get_vocab(model);
    h->batch = llama_batch_ext_init(ctx);
    if (h->batch == NULL) {
        snprintf(errbuf, errlen, "llama_batch_ext_init failed");
        poc_free(h);
        return NULL;
    }
    h->smpl = NULL;
    return h;
}

// poc_free releases all resources held by the handle.
static void poc_free(poc_handle * h) {
    if (h == NULL) {
        return;
    }
    if (h->smpl != NULL) {
        llama_sampler_free(h->smpl);
    }
    if (h->batch != NULL) {
        llama_batch_ext_free(h->batch);
    }
    if (h->ctx != NULL) {
        llama_free(h->ctx);
    }
    if (h->model != NULL) {
        llama_model_free(h->model);
    }
    free(h);
}

// poc_set_sampler (re)creates the sampler chain with the given parameters.
static int32_t poc_set_sampler(poc_handle * h, int32_t top_k, float top_p, float temp, uint32_t seed, char * errbuf, int32_t errlen) {
    if (h->smpl != NULL) {
        llama_sampler_free(h->smpl);
        h->smpl = NULL;
    }
    struct llama_sampler_chain_params sparams = llama_sampler_chain_default_params();
    struct llama_sampler * smpl = llama_sampler_chain_init(sparams);
    if (smpl == NULL) {
        snprintf(errbuf, errlen, "llama_sampler_chain_init failed");
        return -1;
    }
    llama_sampler_chain_add(smpl, llama_sampler_init_top_k(top_k));
    llama_sampler_chain_add(smpl, llama_sampler_init_top_p(top_p, 1));
    llama_sampler_chain_add(smpl, llama_sampler_init_temp(temp));
    llama_sampler_chain_add(smpl, llama_sampler_init_dist(seed));
    h->smpl = smpl;
    return 0;
}

// poc_tokenize tokenizes text. With out == NULL and max == 0 it returns
// the negative of the required token count (llama.cpp convention).
static int32_t poc_tokenize(poc_handle * h, const char * text, llama_token * out, int32_t max) {
    return llama_tokenize(h->vocab, text, (int32_t) strlen(text), out, max, true, true);
}

// poc_process_prompt loads the prompt tokens into the batch (positions
// 0..n-1, logits requested on the last token) and decodes them.
static int32_t poc_process_prompt(poc_handle * h, const llama_token * tokens, int32_t n, char * errbuf, int32_t errlen) {
    // Each completion rebuilds the full prompt from position 0, so the KV
    // cache must be cleared first to avoid position collisions with the
    // previous completion.
    llama_memory_clear(llama_get_memory(h->ctx), true);
    llama_batch_ext_clear(h->batch);
    for (int32_t i = 0; i < n; i++) {
        int32_t idx = llama_batch_ext_add_token(h->batch, 0, tokens[i]);
        if (idx < 0) {
            snprintf(errbuf, errlen, "llama_batch_ext_add_token failed: %d (prompt too long for batch)", idx);
            return -1;
        }
        llama_pos pos = i;
        if (!llama_batch_ext_set_pos(h->batch, idx, &pos)) {
            snprintf(errbuf, errlen, "llama_batch_ext_set_pos failed at %d", i);
            return -1;
        }
        if (i == n - 1) {
            if (!llama_batch_ext_set_output_logits(h->batch, idx, true)) {
                snprintf(errbuf, errlen, "llama_batch_ext_set_output_logits failed");
                return -1;
            }
        }
    }
    int32_t rc = llama_process(h->ctx, LLAMA_PROCESS_TYPE_DECODE, h->batch);
    if (rc != 0) {
        snprintf(errbuf, errlen, "llama_process (prompt) rc=%d", rc);
        return rc;
    }
    return 0;
}

// poc_sample samples the next token from the logits of the last processed token.
static llama_token poc_sample(poc_handle * h) {
    return llama_sampler_sample(h->smpl, h->ctx, -1);
}

// poc_process_token feeds one generated token back into the context at the
// given position, requesting logits for the next sampling step.
static int32_t poc_process_token(poc_handle * h, llama_token id, llama_pos pos, char * errbuf, int32_t errlen) {
    llama_batch_ext_clear(h->batch);
    int32_t idx = llama_batch_ext_add_token(h->batch, 0, id);
    if (idx < 0) {
        snprintf(errbuf, errlen, "llama_batch_ext_add_token failed: %d", idx);
        return -1;
    }
    if (!llama_batch_ext_set_pos(h->batch, idx, &pos)) {
        snprintf(errbuf, errlen, "llama_batch_ext_set_pos failed");
        return -1;
    }
    if (!llama_batch_ext_set_output_logits(h->batch, idx, true)) {
        snprintf(errbuf, errlen, "llama_batch_ext_set_output_logits failed");
        return -1;
    }
    int32_t rc = llama_process(h->ctx, LLAMA_PROCESS_TYPE_DECODE, h->batch);
    if (rc != 0) {
        snprintf(errbuf, errlen, "llama_process (token) rc=%d", rc);
        return rc;
    }
    return 0;
}

// poc_token_to_piece converts a token id to its text piece.
// Returns the piece length, or a negative value on failure.
static int32_t poc_token_to_piece(poc_handle * h, llama_token id, char * buf, int32_t len) {
    return llama_token_to_piece(h->vocab, id, buf, len, 0, true);
}

// poc_is_eog returns true if the token is an end-of-generation token.
static bool poc_is_eog(poc_handle * h, llama_token id) {
    return llama_vocab_is_eog(h->vocab, id);
}

// poc_apply_template formats chat messages with the model's built-in chat
// template (from GGUF metadata). Returns the formatted length, or a negative
// value on error. If the return value >= buflen, the buffer was too small
// and the caller must retry with a larger buffer.
static int32_t poc_apply_template(poc_handle * h, const char ** roles, const char ** contents, int32_t n, bool add_ass, char * buf, int32_t buflen) {
    (void) h;
    struct llama_chat_message * msgs = calloc((size_t) n, sizeof(struct llama_chat_message));
    if (msgs == NULL) return -1;
    for (int32_t i = 0; i < n; i++) {
        msgs[i].role = roles[i];
        msgs[i].content = contents[i];
    }
    int32_t rc = llama_chat_apply_template(NULL, msgs, (size_t) n, add_ass, buf, buflen);
    free(msgs);
    return rc;
}

// poc_set_embeddings enables or disables embedding output on the context.
static void poc_set_embeddings(poc_handle * h, bool enabled) {
    llama_set_embeddings(h->ctx, enabled);
}

// poc_n_embd returns the model's embedding dimension.
static int32_t poc_n_embd(poc_handle * h) {
    return llama_model_n_embd(h->model);
}

// poc_embed computes a mean-pooled embedding for text. The context memory is
// cleared first so repeated calls are independent. Returns the embedding
// dimension, or a negative value on error. The vector is written into out
// (caller provides at least llama_model_n_embd floats).
static int32_t poc_embed(poc_handle * h, const char * text, float * out, int32_t outlen) {
    llama_memory_clear(llama_get_memory(h->ctx), true);

    int32_t cap = 4096;
    llama_token * tokens = malloc(sizeof(llama_token) * cap);
    int32_t n = llama_tokenize(h->vocab, text, (int32_t) strlen(text), tokens, cap, true, true);
    if (n <= 0 || n >= cap) { free(tokens); return -1; }

    llama_batch_ext_clear(h->batch);
    for (int32_t i = 0; i < n; i++) {
        int32_t idx = llama_batch_ext_add_token(h->batch, 0, tokens[i]);
        if (idx < 0) { free(tokens); return -2; }
        llama_pos pos = i;
        if (!llama_batch_ext_set_pos(h->batch, idx, &pos)) { free(tokens); return -3; }
        if (!llama_batch_ext_set_output_embd(h->batch, idx, true)) { free(tokens); return -4; }
    }
    int32_t rc = llama_process(h->ctx, LLAMA_PROCESS_TYPE_DECODE, h->batch);
    free(tokens);
    if (rc != 0) return -5;

    int32_t n_embd = llama_model_n_embd(h->model);
    if (outlen < n_embd) return -6;
    memset(out, 0, (size_t) n_embd * sizeof(float));
    for (int32_t i = 0; i < n; i++) {
        float * emb = llama_get_embeddings_ith(h->ctx, i);
        if (emb == NULL) return -7;
        for (int32_t j = 0; j < n_embd; j++) out[j] += emb[j];
    }
    for (int32_t j = 0; j < n_embd; j++) out[j] /= (float) n;
    return n_embd;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

type pocHandle C.poc_handle

const errBufSize = 256

func cErr(buf *[errBufSize]C.char) error {
	msg := C.GoString(&buf[0])
	if msg == "" {
		return errors.New("unknown cgo error")
	}
	return errors.New(msg)
}

func pocLoad(path string, nCtx, nBatch int32) (*pocHandle, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var errbuf [errBufSize]C.char
	h := C.poc_load(cpath, C.int32_t(nCtx), C.int32_t(nBatch), &errbuf[0], errBufSize)
	if h == nil {
		return nil, cErr(&errbuf)
	}
	return (*pocHandle)(h), nil
}

func pocFree(h *pocHandle) {
	C.poc_free((*C.poc_handle)(h))
}

func pocSetSampler(h *pocHandle, params SamplerParams) error {
	var errbuf [errBufSize]C.char
	rc := C.poc_set_sampler(
		(*C.poc_handle)(h),
		C.int32_t(params.TopK),
		C.float(params.TopP),
		C.float(params.Temp),
		C.uint32_t(params.Seed),
		&errbuf[0], errBufSize,
	)
	if rc != 0 {
		return cErr(&errbuf)
	}
	return nil
}

func pocTokenize(h *pocHandle, text string) ([]C.llama_token, error) {
	ctext := C.CString(text)
	defer C.free(unsafe.Pointer(ctext))

	// First pass: query the required token count (negative return convention).
	need := C.poc_tokenize((*C.poc_handle)(h), ctext, nil, 0)
	if need >= 0 {
		return nil, errors.New("unexpected tokenize result on count query")
	}
	n := -need
	if n <= 0 {
		return nil, errors.New("empty tokenization")
	}
	buf := make([]C.llama_token, n)
	got := C.poc_tokenize((*C.poc_handle)(h), ctext, &buf[0], C.int32_t(n))
	if got != C.int32_t(n) {
		return nil, errors.New("tokenize count mismatch between passes")
	}
	return buf, nil
}

func pocProcessPrompt(h *pocHandle, tokens []C.llama_token) error {
	var errbuf [errBufSize]C.char
	rc := C.poc_process_prompt(
		(*C.poc_handle)(h),
		&tokens[0],
		C.int32_t(len(tokens)),
		&errbuf[0], errBufSize,
	)
	if rc != 0 {
		return cErr(&errbuf)
	}
	return nil
}

func pocSample(h *pocHandle) C.llama_token {
	return C.poc_sample((*C.poc_handle)(h))
}

func pocProcessToken(h *pocHandle, id C.llama_token, pos int32) error {
	var errbuf [errBufSize]C.char
	rc := C.poc_process_token(
		(*C.poc_handle)(h),
		id,
		C.llama_pos(pos),
		&errbuf[0], errBufSize,
	)
	if rc != 0 {
		return cErr(&errbuf)
	}
	return nil
}

func pocTokenToPiece(h *pocHandle, id C.llama_token) (string, error) {
	buf := make([]C.char, 1024)
	n := C.poc_token_to_piece((*C.poc_handle)(h), id, &buf[0], C.int32_t(len(buf)))
	if n < 0 {
		return "", errors.New("llama_token_to_piece failed")
	}
	return C.GoStringN(&buf[0], n), nil
}

func pocIsEOG(h *pocHandle, id C.llama_token) bool {
	return bool(C.poc_is_eog((*C.poc_handle)(h), id))
}

// ChatMessage is a single role/content pair for chat template application.
type ChatMessage struct {
	Role    string
	Content string
}

// pocApplyTemplate formats messages with the model's built-in chat template,
// retrying with a larger buffer when the first attempt is too small.
func pocApplyTemplate(h *pocHandle, msgs []ChatMessage, addAssistant bool) (string, error) {
	n := len(msgs)
	if n == 0 {
		return "", errors.New("no messages to apply template to")
	}
	roles := make([]*C.char, n)
	contents := make([]*C.char, n)
	for i, m := range msgs {
		roles[i] = C.CString(m.Role)
		contents[i] = C.CString(m.Content)
	}
	defer func() {
		for i := 0; i < n; i++ {
			C.free(unsafe.Pointer(roles[i]))
			C.free(unsafe.Pointer(contents[i]))
		}
	}()

	buflen := C.int32_t(8192)
	for {
		buf := make([]C.char, int(buflen))
		rc := C.poc_apply_template(
			(*C.poc_handle)(h),
			&roles[0], &contents[0],
			C.int32_t(n),
			C.bool(addAssistant),
			&buf[0], buflen,
		)
		if rc < 0 {
			return "", errors.New("llama_chat_apply_template failed (unsupported template?)")
		}
		if rc < buflen {
			return C.GoStringN(&buf[0], rc), nil
		}
		buflen = rc + 1
	}
}

func pocSetEmbeddings(h *pocHandle, enabled bool) {
	C.poc_set_embeddings((*C.poc_handle)(h), C.bool(enabled))
}

// pocEmbed computes the mean-pooled embedding vector for text.
func pocEmbed(h *pocHandle, text string) ([]float32, error) {
	ctext := C.CString(text)
	defer C.free(unsafe.Pointer(ctext))

	nEmbd := int(C.poc_n_embd((*C.poc_handle)(h)))
	if nEmbd <= 0 {
		return nil, errors.New("invalid embedding dimension")
	}
	out := make([]float32, nEmbd)
	rc := C.poc_embed(
		(*C.poc_handle)(h),
		ctext,
		(*C.float)(unsafe.Pointer(&out[0])),
		C.int32_t(nEmbd),
	)
	if rc < 0 {
		return nil, fmt.Errorf("poc_embed failed: %d", rc)
	}
	return out[:int(rc)], nil
}
