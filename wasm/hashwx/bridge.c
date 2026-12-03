#include <stdint.h>
#include <hashwx.h>
#include "context.h"
#include "compiler.h"
#include "platform.h"

void hashwx_exec_begin(hashwx_ctx *ctx, uint64_t input);
uint64_t hashwx_exec_final(const hashwx_ctx *ctx);

#define EXPORT(name) __attribute__((export_name(#name)))

static hashwx_ctx *ctx;
static uint8_t seed[32];
static uint8_t result[8];

EXPORT(hwx_init) int hwx_init(uint32_t compiled) {
    if (ctx) hashwx_free(ctx);
    ctx = hashwx_alloc(compiled ? HASHWX_COMPILED : HASHWX_INTERPRETED);
    if (ctx == HASHWX_NOTSUPP) ctx = NULL;
    return ctx != NULL;
}

EXPORT(hwx_seed_ptr) uint8_t *hwx_seed_ptr(void) { return seed; }
EXPORT(hwx_result_ptr) uint8_t *hwx_result_ptr(void) { return result; }
EXPORT(hwx_make) void hwx_make(void) { hashwx_make(ctx, seed); }
EXPORT(hwx_code_ptr) const uint8_t *hwx_code_ptr(void) { return ctx->code; }
EXPORT(hwx_code_size) uint32_t hwx_code_size(void) { return HASHWX_CODE_SIZE; }
EXPORT(hwx_registers_ptr) uint64_t *hwx_registers_ptr(void) { return ctx->reg; }
EXPORT(hwx_memory_ptr) uint64_t *hwx_memory_ptr(void) { return ctx->mem; }

static int save_result(uint64_t hash, uint32_t bits) {
    platform_store64(result, hash);
    if (bits > 64) return 0;
    if (bits == 0) return 1;
    if (bits == 64) return hash == 0;
    return (hash >> (64 - bits)) == 0;
}

EXPORT(hwx_eval) int hwx_eval(uint32_t low, uint32_t high, uint32_t bits) {
    return save_result(hashwx_exec(ctx, ((uint64_t)high << 32) | low), bits);
}

EXPORT(hwx_begin) void hwx_begin(uint32_t low, uint32_t high) {
    hashwx_exec_begin(ctx, ((uint64_t)high << 32) | low);
}

EXPORT(hwx_finish) int hwx_finish(uint32_t bits) {
    return save_result(hashwx_exec_final(ctx), bits);
}
