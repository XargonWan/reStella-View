/* libreStella C API - DRAFT, not implemented. MIT. Subject to change until 1.0. */
#ifndef LIBRESTELLA_H
#define LIBRESTELLA_H
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif

#define RSV_API_VERSION 0

typedef struct rsv_ctx rsv_ctx;

typedef enum {
  RSV_OK = 0, RSV_ERR_NETWORK, RSV_ERR_PARSE, RSV_ERR_HASH, RSV_ERR_IO, RSV_ERR_UNSUPPORTED, RSV_ERR_ARGS
} rsv_status;

typedef enum {
  RSV_READY, RSV_DOWNLOAD_REQUIRED, RSV_MISSING_ROM, RSV_MISSING_BIOS, RSV_MISSING_MEMORY_PACK,
  RSV_INCORRECT_REVISION, RSV_UNSUPPORTED_CONTENT, RSV_PREPARING, RSV_RECEIVING, RSV_BROADCAST_ENDED
} rsv_state;

typedef struct { const char *cache_dir, *data_dir, *base_url; } rsv_config;
typedef void (*rsv_event_cb)(int event, const char *json, void *user);

rsv_status rsv_open(const rsv_config *cfg, rsv_ctx **out);
void       rsv_close(rsv_ctx *ctx);
rsv_status rsv_set_event_callback(rsv_ctx *ctx, rsv_event_cb cb, void *user);
rsv_status rsv_update_schedule(rsv_ctx *ctx);
rsv_status rsv_scan_directory(rsv_ctx *ctx, const char *path);              /* local only */
rsv_status rsv_current(rsv_ctx *ctx, char **json_out);                       /* free with rsv_free */
rsv_status rsv_upcoming(rsv_ctx *ctx, int count, char **json_out);
rsv_status rsv_check_requirements(rsv_ctx *ctx, const char *entry_id, rsv_state *state, char **missing_json);
rsv_status rsv_prepare(rsv_ctx *ctx, const char *entry_id, char **launch_json); /* paths for the Libretro core */
int64_t    rsv_utc_now_ms(rsv_ctx *ctx);                                     /* synchronised clock */
const char *rsv_last_error(rsv_ctx *ctx);
void       rsv_free(void *p);

#ifdef __cplusplus
}
#endif
#endif
