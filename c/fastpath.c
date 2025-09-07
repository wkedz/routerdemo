#include "fastpath.h"
#include <string.h>

static void set_err(char* errbuf, int n, const char* msg) {
    if (errbuf && n > 0) {
        // Avoid overflow; ensure NUL-terminated
        strncpy(errbuf, msg, (size_t)(n - 1));
        errbuf[n - 1] = '\0';
    }
}

int classify_packet(const packet_t* pkt, action_t* out_action, char* errbuf, int errbuf_len) {
    if (!pkt || !out_action) {
        set_err(errbuf, errbuf_len, "nil pointer");
        return -1;
    }
    if (pkt->len == 0) {
        set_err(errbuf, errbuf_len, "empty packet");
        return -2;
    }

    // Demo rule: if port == 0 -> DROP, else FORWARD.
    if (pkt->port == 0) {
        *out_action = ACTION_DROP;
    } else {
        *out_action = ACTION_FORWARD;
    }
    return 0;
}
