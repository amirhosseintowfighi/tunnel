// udpgen: tiny UDP traffic generator / sink for measuring a datagram relay (loopback).
//   udpgen send <dst_ip:port> <payload_bytes> <seconds> <rate_mbit|0>
//   udpgen sink <bind_ip:port> <seconds>
// The sender stamps a 8-byte sequence number so the sink can count loss and reordering.
#define _GNU_SOURCE
#include <arpa/inet.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <time.h>
#include <unistd.h>

static double now(void) { struct timespec t; clock_gettime(CLOCK_MONOTONIC, &t); return t.tv_sec + t.tv_nsec / 1e9; }
static void parse(const char *s, struct sockaddr_in *a) {
  char ip[64]; int port; sscanf(s, "%63[^:]:%d", ip, &port);
  memset(a, 0, sizeof *a); a->sin_family = AF_INET; a->sin_port = htons(port); inet_pton(AF_INET, ip, &a->sin_addr);
}

int main(int argc, char **argv) {
  if (argc >= 6 && !strcmp(argv[1], "send")) {
    struct sockaddr_in dst; parse(argv[2], &dst);
    int len = atoi(argv[3]); double secs = atof(argv[4]); double rate = atof(argv[5]);
    int s = socket(AF_INET, SOCK_DGRAM, 0);
    int big = 8 << 20; setsockopt(s, SOL_SOCKET, SO_SNDBUF, &big, sizeof big);
    if (connect(s, (struct sockaddr *)&dst, sizeof dst)) { perror("connect"); return 1; }
    uint8_t *buf = calloc(1, len); for (int i = 9; i < len; i++) buf[i] = (uint8_t)(i * 31); buf[0] = 0x45;
    uint64_t seq = 0; double t0 = now(), end = t0 + secs;
    double pps = rate > 0 ? rate * 1e6 / 8.0 / len : 0;
    while (now() < end) {
      memcpy(buf + 1, &seq, 8);
      if (send(s, buf, len, 0) >= 0) seq++;
      if (pps > 0) { double due = t0 + seq / pps; double n; while ((n = now()) < due) { if (due - n > 0.0005) usleep(100); } }
    }
    double el = now() - t0;
    printf("SENT packets=%llu bytes=%llu in %.2fs = %.1f Mbit/s\n", (unsigned long long)seq, (unsigned long long)seq * len, el, seq * len * 8.0 / el / 1e6);
    return 0;
  }
  if (argc >= 4 && !strcmp(argv[1], "sink")) {
    struct sockaddr_in me; parse(argv[2], &me); double secs = atof(argv[3]);
    int s = socket(AF_INET, SOCK_DGRAM, 0);
    int big = 8 << 20; setsockopt(s, SOL_SOCKET, SO_RCVBUF, &big, sizeof big);
    if (bind(s, (struct sockaddr *)&me, sizeof me)) { perror("bind"); return 1; }
    struct timeval tv = {1, 0}; setsockopt(s, SOL_SOCKET, SO_RCVTIMEO, &tv, sizeof tv);
    uint8_t buf[4096]; uint64_t n = 0, bytes = 0, maxseq = 0, reorder = 0, last = 0; int started = 0; double t0 = 0, tl = 0;
    double deadline = now() + secs;
    while (now() < deadline) {
      ssize_t r = recv(s, buf, sizeof buf, 0);
      if (r < 9) { if (started && now() - tl > 1.5) break; continue; }
      if (!started) { started = 1; t0 = now(); }
      tl = now(); uint64_t q; memcpy(&q, buf + 1, 8);
      if (n && q < last) { reorder++; }
      last = q;
      if (q > maxseq) { maxseq = q; }
      n++; bytes += r;
    }
    double el = (tl > t0 ? tl - t0 : 1e-9);
    printf("RECV packets=%llu highest_seq=%llu lost=%.2f%% reordered=%.2f%% goodput=%.1f Mbit/s\n",
           (unsigned long long)n, (unsigned long long)maxseq,
           maxseq ? 100.0 * (1.0 - (double)n / (double)(maxseq + 1)) : 0.0, n ? 100.0 * reorder / n : 0.0, bytes * 8.0 / el / 1e6);
    return 0;
  }
  fprintf(stderr, "usage: send|sink ...\n"); return 2;
}
