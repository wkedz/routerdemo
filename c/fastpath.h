#ifndef FASTPATH_H
#define FASTPATH_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
    uint32_t src;   // IPv4 (demo)
    uint32_t dst;   // IPv4
    uint16_t port;  // L4 dst port
    uint8_t  proto; // 6 TCP, 17 UDP
    uint32_t len;   // byte length
} packet_t;

typedef enum { ACTION_DROP = 0, ACTION_FORWARD = 1 } action_t;

// Returns 0 on success; !=0 on error. Error message is written into errbuf.
int classify_packet(const packet_t* pkt, action_t* out_action, char* errbuf, int errbuf_len);

#ifdef __cplusplus
}
#endif

#endif // FASTPATH_H
