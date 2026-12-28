// SPDX-License-Identifier: GPL-2.0-only
/*
 * wifi IFACE KEYFILE [HOOK]   join a WPA2 network and stay joined
 * wifi IFACE scan [NAME]      count the networks in range, look for one by name
 * wifi selftest               check the calculations against published values
 *
 * KEYFILE holds two lines: the network's name, and its 64-digit master key
 * (PBKDF2 of the password). The password itself never has to be on the phone.
 * HOOK is run as "HOOK up" and "HOOK down".
 *
 * A small station for a system that runs from memory: WPA2-Personal with
 * AES-CCMP only. It refuses anything weaker, and networks that insist on WPA3.
 * The kernel does the cryptography (AF_ALG), the scanning and the encryption.
 */
#define _GNU_SOURCE
#include <arpa/inet.h>
#include <errno.h>
#include <net/if.h>
#include <poll.h>
#include <stdarg.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/random.h>
#include <sys/socket.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>
#include <linux/genetlink.h>
#include <linux/if_alg.h>
#include <linux/if_ether.h>
#include <linux/if_packet.h>
#include <linux/nl80211.h>

typedef uint8_t u8;
typedef uint16_t u16;
typedef uint32_t u32;
typedef uint64_t u64;

#define SUITE_CCMP	0x000fac04
#define SUITE_PSK	0x000fac02
#define EID_RSN		0x30
#define MAX_AP		32

static void say(const char *fmt, ...)
{
	va_list ap;

	va_start(ap, fmt);
	fputs("wifi: ", stdout);
	vprintf(fmt, ap);
	putchar('\n');
	fflush(stdout);
	va_end(ap);
}

/* For what a stranger can cause: one line a minute at most */
static void say_rarely(const char *what)
{
	static u32 count;
	static u64 next;
	struct timespec t;

	count++;
	clock_gettime(CLOCK_BOOTTIME, &t);
	if ((u64)t.tv_sec < next)
		return;
	say("%s (%u so far)", what, count);
	next = t.tv_sec + 60;
}

static void die(const char *what)
{
	say("%s: %s", what, strerror(errno));
	exit(1);
}

static u64 now_ms(void)
{
	struct timespec t;

	clock_gettime(CLOCK_BOOTTIME, &t);
	return (u64)t.tv_sec * 1000 + t.tv_nsec / 1000000;
}

/* ---------- calculations, done by the kernel ---------- */

static int alg_open(const char *type, const char *name, const u8 *key, int len)
{
	struct sockaddr_alg sa = { .salg_family = AF_ALG };
	int s = socket(AF_ALG, SOCK_SEQPACKET | SOCK_CLOEXEC, 0), op;

	strcpy((char *)sa.salg_type, type);
	strcpy((char *)sa.salg_name, name);
	if (s < 0 || bind(s, (struct sockaddr *)&sa, sizeof(sa)) ||
	    setsockopt(s, SOL_ALG, ALG_SET_KEY, key, len))
		die(name);
	op = accept4(s, NULL, NULL, SOCK_CLOEXEC);
	if (op < 0)
		die(name);
	close(s);
	return op;
}

static void hmac_sha1(const u8 *key, int klen, const u8 *data, int len, u8 out[20])
{
	int op = alg_open("hash", "hmac(sha1)", key, klen);

	if (write(op, data, len) != len || read(op, out, 20) != 20)
		die("hmac(sha1)");
	close(op);
}

/* The pseudo-random function of IEEE 802.11 */
static void prf(const u8 *key, int klen, const char *label, const u8 *data, int dlen,
		u8 *out, int olen)
{
	u8 buf[128], h[20];
	int l = strlen(label), n = l + 1 + dlen;

	if (n + 1 > (int)sizeof(buf))
		abort();
	memcpy(buf, label, l + 1);
	memcpy(buf + l + 1, data, dlen);
	for (u8 i = 0; olen > 0; i++, out += 20, olen -= 20) {
		buf[n] = i;
		hmac_sha1(key, klen, buf, n + 1, h);
		memcpy(out, h, olen < 20 ? olen : 20);
	}
}

/* AES key unwrap, RFC 3394. Returns the length of the result, or -1. */
static int unwrap(const u8 kek[16], const u8 *in, int len, u8 *out)
{
	union { char b[CMSG_SPACE(4)]; struct cmsghdr align; } cb;
	u8 a[8], b[16];
	int n = len / 8 - 1, op;

	if (len % 8 || n < 2)
		return -1;
	op = alg_open("skcipher", "ecb(aes)", kek, 16);
	memcpy(a, in, 8);
	memmove(out, in + 8, n * 8);
	for (int j = 5; j >= 0; j--)
		for (int i = n; i > 0; i--) {
			struct iovec iov = { b, 16 };
			struct msghdr m = { .msg_iov = &iov, .msg_iovlen = 1,
					    .msg_control = cb.b, .msg_controllen = sizeof(cb.b) };
			struct cmsghdr *c;
			u32 t = n * j + i;

			memset(&cb, 0, sizeof(cb));
			c = CMSG_FIRSTHDR(&m);
			c->cmsg_level = SOL_ALG;
			c->cmsg_type = ALG_SET_OP;
			c->cmsg_len = CMSG_LEN(4);
			*(u32 *)CMSG_DATA(c) = ALG_OP_DECRYPT;
			memcpy(b, a, 8);
			for (int k = 0; k < 4; k++)
				b[7 - k] ^= t >> (8 * k);
			memcpy(b + 8, out + (i - 1) * 8, 8);
			if (sendmsg(op, &m, 0) != 16 || read(op, b, 16) != 16)
				die("ecb(aes)");
			memcpy(a, b, 8);
			memcpy(out + (i - 1) * 8, b + 8, 8);
		}
	close(op);
	for (int k = 0; k < 8; k++)
		if (a[k] != 0xa6)
			return -1;
	return n * 8;
}

static int same(const u8 *a, const u8 *b, int n)
{
	u8 d = 0;

	while (n--)
		d |= *a++ ^ *b++;
	return !d;
}

static int unhex(const char *s, u8 *out, int n)
{
	for (int i = 0; i < n; i++) {
		unsigned int v;

		if (sscanf(s + 2 * i, "%2x", &v) != 1)
			return -1;
		out[i] = v;
	}
	return 0;
}

static int selftest(void)
{
	u8 key[20], want[64], got[64], in[24];
	int ok = 1;

	memset(key, 0x0b, 20);
	unhex("bcd4c650b30b9684951829e0d75f9d54b862175ed9f00606e17d8da35402ffee"
	      "75df78c3d31e0f889f012120c0862beb67753e7439ae242edb8373698356cf5a", want, 64);
	prf(key, 20, "prefix", (const u8 *)"Hi There", 8, got, 64);
	ok &= same(got, want, 64);
	say("PRF of IEEE 802.11: %s", same(got, want, 64) ? "right" : "WRONG");

	unhex("000102030405060708090a0b0c0d0e0f", key, 16);
	unhex("1fa68b0a8112b447aef34bd8fb5a7b829d3e862371d2cfe5", in, 24);
	unhex("00112233445566778899aabbccddeeff", want, 16);
	int n = unwrap(key, in, 24, got), good = n == 16 && same(got, want, 16);
	ok &= good;
	say("key unwrap of RFC 3394: %s", good ? "right" : "WRONG");
	in[5] ^= 1;
	good = unwrap(key, in, 24, got) < 0;
	ok &= good;
	say("changed key is refused: %s", good ? "right" : "WRONG");
	return !ok;
}

/* ---------- netlink ---------- */

struct msg {
	struct nlmsghdr n;
	struct genlmsghdr g;
	u8 d[1200];
};

static int cmd_fd, evt_fd, family, ifindex;

static void put(struct msg *m, int type, const void *data, int len)
{
	struct nlattr *a = (struct nlattr *)((u8 *)m + NLMSG_ALIGN(m->n.nlmsg_len));

	if (NLMSG_ALIGN(m->n.nlmsg_len) + NLA_HDRLEN + NLA_ALIGN(len) > sizeof(*m))
		abort();
	a->nla_type = type;
	a->nla_len = NLA_HDRLEN + len;
	if (len)
		memcpy((u8 *)a + NLA_HDRLEN, data, len);
	m->n.nlmsg_len = NLMSG_ALIGN(m->n.nlmsg_len) + NLA_ALIGN(a->nla_len);
}

static void put32(struct msg *m, int type, u32 v) { put(m, type, &v, 4); }

static struct nlattr *nest(struct msg *m, int type)
{
	struct nlattr *a = (struct nlattr *)((u8 *)m + NLMSG_ALIGN(m->n.nlmsg_len));

	put(m, type | NLA_F_NESTED, NULL, 0);
	return a;
}

static void unnest(struct msg *m, struct nlattr *a)
{
	a->nla_len = (u8 *)m + m->n.nlmsg_len - (u8 *)a;
}

static void start(struct msg *m, int fam, int cmd, int flags)
{
	memset(m, 0, sizeof(*m));
	m->n.nlmsg_len = NLMSG_LENGTH(GENL_HDRLEN);
	m->n.nlmsg_type = fam;
	m->n.nlmsg_flags = NLM_F_REQUEST | flags;
	m->g.cmd = cmd;
	if (fam == family)
		put32(m, NL80211_ATTR_IFINDEX, ifindex);
}

/* Find an attribute. Returns its contents and sets *len. */
static const u8 *find(const void *data, int size, int type, int *len)
{
	const u8 *p = data;

	while (size >= NLA_HDRLEN) {
		const struct nlattr *a = (const void *)p;
		int step = NLA_ALIGN(a->nla_len);

		if (a->nla_len < NLA_HDRLEN || a->nla_len > size)
			break;
		if ((a->nla_type & NLA_TYPE_MASK) == type) {
			*len = a->nla_len - NLA_HDRLEN;
			return p + NLA_HDRLEN;
		}
		p += step;
		size -= step;
	}
	*len = 0;
	return NULL;
}

/* Send a request. Hand every answer to fn. Returns 0 or a negative error. */
static int ask(struct msg *m, void (*fn)(int cmd, const u8 *d, int len))
{
	static u32 seq;
	static u8 buf[65536] __attribute__((aligned(8)));

	m->n.nlmsg_seq = ++seq;
	if (send(cmd_fd, m, m->n.nlmsg_len, 0) < 0)
		return -errno;
	for (;;) {
		struct pollfd p = { cmd_fd, POLLIN, 0 };
		int n;

		if (poll(&p, 1, 10000) <= 0)
			return -ETIMEDOUT;
		n = recv(cmd_fd, buf, sizeof(buf), 0);
		if (n < 0)
			return -errno;
		for (struct nlmsghdr *h = (void *)buf; n >= (int)sizeof(*h) && NLMSG_OK(h, (u32)n);
		     h = NLMSG_NEXT(h, n)) {
			if (h->nlmsg_seq != seq)
				continue;
			if (h->nlmsg_type == NLMSG_DONE)
				return 0;
			if (h->nlmsg_type == NLMSG_ERROR)
				return ((struct nlmsgerr *)NLMSG_DATA(h))->error;
			if (fn && h->nlmsg_len >= NLMSG_LENGTH(GENL_HDRLEN)) {
				struct genlmsghdr *g = NLMSG_DATA(h);

				fn(g->cmd, (u8 *)g + GENL_HDRLEN,
				   h->nlmsg_len - NLMSG_LENGTH(GENL_HDRLEN));
			}
		}
	}
}

static int groups[2];

static void on_family(int cmd, const u8 *d, int len)
{
	int l, gl;
	const u8 *v = find(d, len, CTRL_ATTR_FAMILY_ID, &l), *g;

	(void)cmd;
	if (v && l == 2)
		family = *(const u16 *)v;
	g = find(d, len, CTRL_ATTR_MCAST_GROUPS, &gl);
	for (int i = 1; g && i < 32; i++) {
		int el, nl, il;
		const u8 *e = find(g, gl, i, &el), *name, *id;

		if (!e)
			break;
		name = find(e, el, CTRL_ATTR_MCAST_GRP_NAME, &nl);
		id = find(e, el, CTRL_ATTR_MCAST_GRP_ID, &il);
		if (!name || !id || il != 4)
			continue;
		if (nl == 5 && !memcmp(name, "scan", 5))
			groups[0] = *(const u32 *)id;
		if (nl == 5 && !memcmp(name, "mlme", 5))
			groups[1] = *(const u32 *)id;
	}
}

static void nl_open(void)
{
	struct sockaddr_nl sa = { .nl_family = AF_NETLINK };
	struct msg m;

	cmd_fd = socket(AF_NETLINK, SOCK_RAW | SOCK_CLOEXEC, NETLINK_GENERIC);
	evt_fd = socket(AF_NETLINK, SOCK_RAW | SOCK_CLOEXEC, NETLINK_GENERIC);
	if (cmd_fd < 0 || evt_fd < 0 || bind(cmd_fd, (void *)&sa, sizeof(sa)) ||
	    bind(evt_fd, (void *)&sa, sizeof(sa)))
		die("netlink");
	start(&m, GENL_ID_CTRL, CTRL_CMD_GETFAMILY, NLM_F_ACK);
	put(&m, CTRL_ATTR_FAMILY_NAME, "nl80211", 8);
	if (ask(&m, on_family) || !family || !groups[0] || !groups[1]) {
		say("this kernel has no Wi-Fi support");
		exit(1);
	}
	for (int i = 0; i < 2; i++)
		if (setsockopt(evt_fd, SOL_NETLINK, NETLINK_ADD_MEMBERSHIP, &groups[i], 4))
			die("netlink group");
}

/* ---------- networks in range ---------- */

struct ap {
	u8 mac[6];
	u8 rsn[64];
	int rsn_len, dbm;
	u32 mhz;
};

/* Access points that let us down. Others are tried first. */
static struct { u8 mac[6]; int count; } failed[MAX_AP];

static char ssid[33], like[33];
static int ssid_len;
static u8 pmk[32];
static struct ap aps[MAX_AP];
static int n_ap, n_all, n_like, n_unfit;

static const u8 *element(const u8 *p, int len, int id, int *l)
{
	while (len >= 2 && p[1] + 2 <= len) {
		if (p[0] == id) {
			*l = p[1];
			return p + 2;
		}
		len -= p[1] + 2;
		p += p[1] + 2;
	}
	return NULL;
}

/* Does this security element allow WPA2-Personal with AES, and nothing weaker? */
static int fits(const u8 *p, int len)
{
	int ccmp = 0, psk = 0, n;

	if (len < 8 || p[0] != 1 || p[1] || memcmp(p + 2, "\x00\x0f\xac\x04", 4))
		return 0;
	n = p[6] | p[7] << 8;
	p += 8;
	len -= 8;
	for (; n; n--, p += 4, len -= 4) {
		if (len < 4)
			return 0;
		ccmp |= !memcmp(p, "\x00\x0f\xac\x04", 4);
	}
	if (len < 2)
		return 0;
	n = p[0] | p[1] << 8;
	p += 2;
	len -= 2;
	for (; n; n--, p += 4, len -= 4) {
		if (len < 4)
			return 0;
		psk |= !memcmp(p, "\x00\x0f\xac\x02", 4);
	}
	/* Bit 6: the network insists on protected management frames */
	return ccmp && psk && !(len >= 2 && p[0] & 0x40);
}

static void on_bss(int cmd, const u8 *d, int len)
{
	int bl, ml, il, sl, fl, l, dbm;
	const u8 *b = find(d, len, NL80211_ATTR_BSS, &bl), *mac, *ie, *sig, *freq, *s, *rsn;
	struct ap *a;

	(void)cmd;
	if (!b)
		return;
	mac = find(b, bl, NL80211_BSS_BSSID, &ml);
	ie = find(b, bl, NL80211_BSS_INFORMATION_ELEMENTS, &il);
	sig = find(b, bl, NL80211_BSS_SIGNAL_MBM, &sl);
	freq = find(b, bl, NL80211_BSS_FREQUENCY, &fl);
	if (!mac || ml != 6 || !ie)
		return;
	n_all++;
	s = element(ie, il, 0, &l);
	if (!s || !ssid_len || l != ssid_len)
		return;
	if (memcmp(s, ssid, l)) {
		if (!strncasecmp((const char *)s, ssid, l)) {
			memcpy(like, s, l);
			n_like++;
		}
		return;
	}
	rsn = element(ie, il, EID_RSN, &l);
	if (!rsn || l > (int)sizeof(a->rsn) || !fits(rsn, l)) {
		n_unfit++;
		return;
	}
	dbm = sig && sl == 4 ? *(const int32_t *)sig / 100 : -100;
	if (n_ap < MAX_AP) {
		a = &aps[n_ap++];
	} else {
		/* Full: the weakest one makes room */
		a = aps;
		for (int i = 1; i < MAX_AP; i++)
			if (aps[i].dbm < a->dbm)
				a = &aps[i];
		if (a->dbm >= dbm)
			return;
	}
	memcpy(a->mac, mac, 6);
	memcpy(a->rsn, rsn, l);
	a->rsn_len = l;
	a->dbm = dbm;
	a->mhz = freq && fl == 4 ? *(const u32 *)freq : 0;
}

/* Wait for one of our events. Returns its command, 0 when the time is up, -1 when some were lost. */
static int event(int ms, u8 *buf, int size, const u8 **d, int *len)
{
	u64 end = now_ms() + ms;

	for (;;) {
		struct pollfd p = { evt_fd, POLLIN, 0 };
		int left = end - now_ms(), n, l;
		struct nlmsghdr *h = (void *)buf;
		struct genlmsghdr *g;
		const u8 *i;

		if ((ms && left <= 0) || poll(&p, 1, ms ? left : 0) <= 0)
			return 0;
		n = recv(evt_fd, buf, size, 0);
		if (n < 0 && errno == ENOBUFS)
			return -1;
		if (n < (int)NLMSG_LENGTH(GENL_HDRLEN) || !NLMSG_OK(h, (u32)n) || h->nlmsg_type != family)
			continue;
		g = NLMSG_DATA(h);
		*d = (u8 *)g + GENL_HDRLEN;
		*len = h->nlmsg_len - NLMSG_LENGTH(GENL_HDRLEN);
		i = find(*d, *len, NL80211_ATTR_IFINDEX, &l);
		if (i && l == 4 && *(const int *)i == ifindex)
			return g->cmd;
	}
}

static int scan(void)
{
	static u8 buf[16384] __attribute__((aligned(8)));
	struct nlattr *n;
	struct msg m;
	const u8 *d;
	int len, r, c = 0;
	u64 end;

	start(&m, family, NL80211_CMD_TRIGGER_SCAN, NLM_F_ACK);
	n = nest(&m, NL80211_ATTR_SCAN_SSIDS);
	put(&m, 1, NULL, 0);			/* everything */
	if (ssid_len)
		put(&m, 2, ssid, ssid_len);	/* also a network that hides its name */
	unnest(&m, n);
	r = ask(&m, NULL);
	if (r == -ENODEV) {
		say("the Wi-Fi chip was started anew");
		exit(1);
	}
	if (r && r != -EBUSY) {
		say("scan: %s", strerror(-r));
		return r;
	}
	for (end = now_ms() + 20000; now_ms() < end; ) {
		c = event(end - now_ms(), buf, sizeof(buf), &d, &len);
		if (c == NL80211_CMD_NEW_SCAN_RESULTS || c == NL80211_CMD_SCAN_ABORTED || c <= 0)
			break;
	}
	if (c != NL80211_CMD_NEW_SCAN_RESULTS) {
		say("scan did not finish");
		return -ETIMEDOUT;
	}
	n_ap = n_all = n_like = n_unfit = 0;
	start(&m, family, NL80211_CMD_GET_SCAN, NLM_F_DUMP);
	return ask(&m, on_bss);
}

/* ---------- joining ---------- */

struct eapol {
	u8 version, type, len[2];
	u8 desc, info[2], keylen[2], replay[8], nonce[32], iv[16], rsc[8], id[8], mic[16], dlen[2];
	u8 data[];
} __attribute__((packed));

#define INFO_PAIR	0x0008
#define INFO_INSTALL	0x0040
#define INFO_ACK	0x0080
#define INFO_MIC	0x0100
#define INFO_SECURE	0x0200
#define INFO_ERROR	0x0400
#define INFO_REQUEST	0x0800
#define INFO_CRYPT	0x1000

/* What we ask for: AES for everything, WPA2-Personal */
static const u8 my_rsn[] = { EID_RSN, 20, 1, 0, 0, 0x0f, 0xac, 4, 1, 0, 0, 0x0f, 0xac, 4,
			     1, 0, 0, 0x0f, 0xac, 2, 0, 0 };

static int eap_fd;
static u8 me[6];

static struct {
	u8 ap[6], snonce[32], ptk[48], replay[8];
	u8 gtk[4][16];
	int have_snonce, have_ptk, have_replay, have_gtk[4];
	u64 second;		/* limit on answers to message 1 */
	int answers;
} k;

static int add_key(const u8 *mac, int idx, const u8 *key, const u8 *seq)
{
	struct nlattr *n;
	struct msg m;
	u8 i = idx;

	start(&m, family, NL80211_CMD_NEW_KEY, NLM_F_ACK);
	if (mac)
		put(&m, NL80211_ATTR_MAC, mac, 6);
	n = nest(&m, NL80211_ATTR_KEY);
	put(&m, NL80211_KEY_DATA, key, 16);
	put32(&m, NL80211_KEY_CIPHER, SUITE_CCMP);
	put(&m, NL80211_KEY_IDX, &i, 1);
	if (seq)
		put(&m, NL80211_KEY_SEQ, seq, 6);
	unnest(&m, n);
	return ask(&m, NULL);
}

static int reply(int info, const u8 *replay, const u8 *nonce, const u8 *kck, const u8 *data, int dlen)
{
	struct sockaddr_ll to = { .sll_family = AF_PACKET, .sll_protocol = htons(ETH_P_PAE),
				  .sll_ifindex = ifindex, .sll_halen = 6 };
	u8 buf[sizeof(struct eapol) + 64] = { 0 }, h[20];
	struct eapol *e = (void *)buf;
	int len = sizeof(*e) + dlen;

	e->version = 1;
	e->type = 3;
	e->len[1] = len - 4;
	e->desc = 2;
	info |= 2 | INFO_MIC;
	e->info[0] = info >> 8;
	e->info[1] = info;
	memcpy(e->replay, replay, 8);
	if (nonce)
		memcpy(e->nonce, nonce, 32);
	e->dlen[1] = dlen;
	if (dlen)
		memcpy(e->data, data, dlen);
	hmac_sha1(kck, 16, buf, len, h);
	memcpy(e->mic, h, 16);
	memcpy(to.sll_addr, k.ap, 6);
	return sendto(eap_fd, buf, len, 0, (void *)&to, sizeof(to)) == len ? 0 : -errno;
}

static void make_ptk(const u8 *anonce, u8 ptk[48])
{
	u8 d[76];
	int c = memcmp(k.ap, me, 6) < 0;

	memcpy(d, c ? k.ap : me, 6);
	memcpy(d + 6, c ? me : k.ap, 6);
	c = memcmp(anonce, k.snonce, 32) < 0;
	memcpy(d + 12, c ? anonce : k.snonce, 32);
	memcpy(d + 44, c ? k.snonce : anonce, 32);
	prf(pmk, 32, "Pairwise key expansion", d, 76, ptk, 48);
}

/* Check the network's checksum. e->mic must be zero, got is what was there. */
static int genuine(const u8 *kck, const u8 *buf, int len, const u8 got[16])
{
	u8 mic[20];

	hmac_sha1(kck, 16, buf, len, mic);
	return same(mic, got, 16);
}

/* Take the group key out of the decrypted key data and install it */
static int group_key(const u8 *p, int len, const u8 *rsc)
{
	while (len >= 2 && p[1] + 2 <= len) {
		if (p[0] == 0xdd && p[1] == 22 && !memcmp(p + 2, "\x00\x0f\xac\x01", 4)) {
			int idx = p[6] & 3, r;

			if (!idx)
				return -EINVAL;
			/* Never install the same key again: that would reset its counter */
			for (int i = 1; i < 4; i++)
				if (k.have_gtk[i] && same(k.gtk[i], p + 8, 16))
					return 0;
			r = add_key(NULL, idx, p + 8, rsc);
			if (!r) {
				memcpy(k.gtk[idx], p + 8, 16);
				k.have_gtk[idx] = 1;
			}
			return r;
		}
		len -= p[1] + 2;
		p += p[1] + 2;
	}
	return -ENOKEY;
}

static int authorize(void)
{
	struct nl80211_sta_flag_update f = { .mask = 1 << NL80211_STA_FLAG_AUTHORIZED,
					     .set = 1 << NL80211_STA_FLAG_AUTHORIZED };
	struct msg m;

	start(&m, family, NL80211_CMD_SET_STATION, NLM_F_ACK);
	put(&m, NL80211_ATTR_MAC, k.ap, 6);
	put(&m, NL80211_ATTR_STA_FLAGS2, &f, sizeof(f));
	return ask(&m, NULL);
}

/*
 * One message of the key exchange. Returns 1 when the link is ready to use,
 * 0 to go on waiting, negative when the network must be left.
 */
static int on_eapol(u8 *buf, int size, const u8 *from)
{
	struct eapol *e = (void *)buf;
	const u8 *key, *rsn;
	u8 got[16], fresh[48], plain[512];
	int len, info, dlen, n, l = 0, r, i;

	if (size < (int)sizeof(*e) || e->type != 3 || e->desc != 2 || memcmp(k.ap, from, 6))
		return 0;
	len = (e->len[0] << 8 | e->len[1]) + 4;
	dlen = e->dlen[0] << 8 | e->dlen[1];
	if (len > size || len < (int)sizeof(*e) || dlen > len - (int)sizeof(*e))
		return 0;
	info = e->info[0] << 8 | e->info[1];
	if ((info & 7) != 2 || !(info & INFO_ACK) || info & (INFO_ERROR | INFO_REQUEST))
		return 0;
	/* Every message carries a number higher than any genuine one before it */
	if (k.have_replay && memcmp(e->replay, k.replay, 8) <= 0)
		return 0;

	if (info & INFO_PAIR && !(info & INFO_MIC)) {
		/*
		 * Message 1. Anybody can forge it, so it changes nothing but our
		 * own random number, and that only once per exchange.
		 */
		u64 sec = now_ms() / 1000;

		if (sec != k.second) {
			k.second = sec;
			k.answers = 0;
		}
		if (k.answers++ >= (k.have_ptk ? 2 : 10))
			return 0;
		if (!k.have_snonce) {
			if (getrandom(k.snonce, 32, 0) != 32)
				die("random numbers");
			k.have_snonce = 1;
		}
		make_ptk(e->nonce, fresh);
		r = reply(INFO_PAIR, e->replay, k.snonce, fresh, my_rsn, sizeof(my_rsn));
		if (r)
			say("answer 2: %s", strerror(-r));
		return 0;
	}

	/* Everything else must carry a checksum that only the network can make */
	if (!(info & INFO_MIC))
		return 0;
	memcpy(got, e->mic, 16);
	memset(e->mic, 0, 16);
	key = NULL;
	if (info & INFO_PAIR && k.have_snonce) {
		make_ptk(e->nonce, fresh);
		if (genuine(fresh, buf, len, got))
			key = fresh;
	}
	if (!key && k.have_ptk && genuine(k.ptk, buf, len, got))
		key = k.ptk;
	if (!key) {
		say_rarely("a message with a wrong checksum was ignored");
		return 0;
	}
	memcpy(k.replay, e->replay, 8);
	k.have_replay = 1;
	if (!(info & INFO_CRYPT) || dlen > (int)sizeof(plain))
		return 0;
	n = unwrap(key + 16, e->data, dlen, plain);
	if (n < 0)
		return 0;

	if (!(info & INFO_PAIR)) {					/* new group key */
		r = group_key(plain, n, e->rsc);
		if (r)
			return r;
		reply(INFO_SECURE, e->replay, NULL, key, NULL, 0);
		return 0;
	}

	/* Message 3 */
	if (!(info & INFO_INSTALL))
		return 0;
	/* The network must offer the same security as in its announcement */
	rsn = element(plain, n, EID_RSN, &l);
	for (i = 0; i < n_ap && memcmp(aps[i].mac, k.ap, 6); i++)
		;
	if (i == n_ap || !rsn || l != aps[i].rsn_len || memcmp(rsn, aps[i].rsn, l)) {
		say("the network's security does not match its announcement");
		return -EPROTO;
	}
	r = reply(INFO_PAIR | INFO_SECURE, e->replay, NULL, key, NULL, 0);
	if (r)
		return r;
	/* A repeated message 3 gets its answer, but the key is not set again */
	if (key == k.ptk || (k.have_ptk && same(k.ptk, fresh, 48)))
		return 1;
	r = add_key(k.ap, 0, fresh + 32, NULL);
	if (r) {
		say("key: %s", strerror(-r));
		return r;
	}
	memcpy(k.ptk, fresh, 48);
	k.have_ptk = 1;
	k.have_snonce = 0;	/* the next exchange gets a new random number */
	r = group_key(plain, n, e->rsc);
	if (r) {
		say("group key: %s", strerror(-r));
		return r;
	}
	r = authorize();
	if (r && r != -EOPNOTSUPP)
		say("note: authorize: %s", strerror(-r));
	return 1;
}

/* Is the link still there? Asked now and then, in case an event got lost. */
static int alive(const char *name)
{
	struct ifreq ifr = { 0 };

	strcpy(ifr.ifr_name, name);
	return (int)if_nametoindex(name) == ifindex && !ioctl(eap_fd, SIOCGIFFLAGS, &ifr) &&
	       ifr.ifr_flags & IFF_RUNNING;
}

static int switch_on(const char *name)
{
	struct ifreq ifr = { 0 };

	strcpy(ifr.ifr_name, name);
	if (ioctl(eap_fd, SIOCGIFFLAGS, &ifr))
		return -errno;
	if (ifr.ifr_flags & IFF_UP)
		return 0;
	ifr.ifr_flags |= IFF_UP;
	return ioctl(eap_fd, SIOCSIFFLAGS, &ifr) ? -errno : 0;
}

static void hook(const char *prog, const char *arg)
{
	pid_t p;

	if (!prog)
		return;
	p = fork();
	if (!p) {
		execl(prog, prog, arg, (char *)NULL);
		_exit(127);
	}
	if (p > 0)
		waitpid(p, NULL, 0);
}

static void leave(void)
{
	struct msg m;

	start(&m, family, NL80211_CMD_DISCONNECT, NLM_F_ACK);
	ask(&m, NULL);
}

static int failures(const u8 *mac)
{
	for (int i = 0; i < MAX_AP; i++)
		if (failed[i].count && !memcmp(failed[i].mac, mac, 6))
			return failed[i].count;
	return 0;
}

static void let_down(const u8 *mac)
{
	int i, least = 0;

	for (i = 0; i < MAX_AP; i++) {
		if (failed[i].count && !memcmp(failed[i].mac, mac, 6)) {
			failed[i].count++;
			return;
		}
		if (failed[i].count < failed[least].count)
			least = i;
	}
	memcpy(failed[least].mac, mac, 6);
	failed[least].count = 1;
}

/* A good connection for ten minutes: old failures of this one no longer count,
 * and those of the others count half.
 */
static void worked(const u8 *mac)
{
	for (int i = 0; i < MAX_AP; i++)
		failed[i].count = memcmp(failed[i].mac, mac, 6) ? failed[i].count / 2 : 0;
}

static int join(const struct ap *a, const char *name, const char *prog, const char *note)
{
	static u8 buf[16384] __attribute__((aligned(8)));
	u32 v = NL80211_WPA_VERSION_2, suite = SUITE_CCMP, akm = SUITE_PSK;
	int r, len, up = 0, connected = 0;
	u64 since = 0;	/* when it came up, until that has been noted as a success */
	u64 end = now_ms() + 15000;
	const u8 *d;
	struct msg m;

	/* Forget everything about the last connection, old messages included */
	memset(&k, 0, sizeof(k));
	memcpy(k.ap, a->mac, 6);
	while (recv(eap_fd, buf, sizeof(buf), MSG_DONTWAIT) >= 0)
		;
	while (event(0, buf, sizeof(buf), &d, &len))
		;
	start(&m, family, NL80211_CMD_CONNECT, NLM_F_ACK);
	put(&m, NL80211_ATTR_SSID, ssid, ssid_len);
	put(&m, NL80211_ATTR_MAC, a->mac, 6);
	if (a->mhz)
		put32(&m, NL80211_ATTR_WIPHY_FREQ, a->mhz);
	put32(&m, NL80211_ATTR_AUTH_TYPE, NL80211_AUTHTYPE_OPEN_SYSTEM);
	put(&m, NL80211_ATTR_PRIVACY, NULL, 0);
	put32(&m, NL80211_ATTR_WPA_VERSIONS, v);
	put(&m, NL80211_ATTR_CIPHER_SUITES_PAIRWISE, &suite, 4);
	put(&m, NL80211_ATTR_CIPHER_SUITE_GROUP, &suite, 4);
	put(&m, NL80211_ATTR_AKM_SUITES, &akm, 4);
	put(&m, NL80211_ATTR_IE, my_rsn, sizeof(my_rsn));
	put(&m, NL80211_ATTR_SOCKET_OWNER, NULL, 0);
	r = ask(&m, NULL);
	if (r) {
		say("connect: %s", strerror(-r));
		leave();
		return r;
	}
	for (;;) {
		/* The kernel takes no keys before it says "connected". Until then
		 * the messages wait in their socket.
		 */
		struct pollfd p[2] = { { evt_fd, POLLIN, 0 }, { connected ? eap_fd : -1, POLLIN, 0 } };
		int left = up ? 30000 : (int)(end - now_ms()), c, l, n;
		const u8 *s;

		if (!up && left <= 0) {
			say("no answer in time");
			r = -ETIMEDOUT;
			break;
		}
		n = poll(p, 2, left);
		if (n < 0 && errno != EINTR)
			die("poll");
		if (n <= 0) {
			if (!up)
				continue;
			if (!alive(name)) {
				say("the link is gone");
				r = -ENOLINK;
				break;
			}
			/* Somebody who uses the network says that nothing comes through */
			if (note && !unlink(note)) {
				say("no data comes through, joining again");
				r = -ENODATA;
				break;
			}
			if (since && now_ms() - since > 600000) {
				since = 0;
				worked(a->mac);
			}
		}
		if (p[1].revents) {
			struct sockaddr_ll from;
			socklen_t fl = sizeof(from);
			n = recvfrom(eap_fd, buf, sizeof(buf), 0, (void *)&from, &fl);

			if (n > 0 && from.sll_halen == 6 && from.sll_pkttype == PACKET_HOST) {
				r = on_eapol(buf, n, from.sll_addr);
				if (r < 0)
					break;
				if (r == 1 && !up) {
					up = 1;
					since = now_ms();
					if (note)
						unlink(note);	/* an old one */
					say("joined, signal %d dBm at the scan", a->dbm);
					hook(prog, "up");
				}
			}
			r = 0;
		}
		if (!p[0].revents)
			continue;
		c = event(0, buf, sizeof(buf), &d, &len);
		if (c == NL80211_CMD_CONNECT) {
			s = find(d, len, NL80211_ATTR_STATUS_CODE, &l);
			if (s && l == 2 && *(const u16 *)s) {
				say("the access point refused, code %d", *(const u16 *)s);
				r = -ECONNREFUSED;
				break;
			}
			connected = 1;
		} else if (c < 0) {
			say("events were lost, starting over");
			r = -ENOBUFS;
			break;
		} else if (c == NL80211_CMD_ROAM) {
			/* Start over at the new access point, with a fresh scan */
			say("moved to another access point");
			r = -EAGAIN;
			break;
		} else if (c == NL80211_CMD_DISCONNECT) {
			s = find(d, len, NL80211_ATTR_REASON_CODE, &l);
			say("disconnected, reason %d", s && l == 2 ? *(const u16 *)s : 0);
			r = -ECONNRESET;
			break;
		}
	}
	if (!up && k.have_snonce)
		say("the network did not accept our key, the password may be wrong");
	leave();
	if (up)
		hook(prog, "down");
	if (r == -ENODATA || (up && since))	/* up, but not for long, or of no use */
		let_down(a->mac);
	return up ? 1 : r;
}

static int read_key(const char *file)
{
	char line[160];
	FILE *f = fopen(file, "r");
	int ok;

	if (!f)
		die(file);
	ok = fgets(line, sizeof(line), f) != NULL;
	line[strcspn(line, "\n")] = 0;
	ssid_len = strlen(line);
	if (!ok || !ssid_len || ssid_len > 32) {
		say("the first line must be a network name");
		exit(1);
	}
	memcpy(ssid, line, ssid_len);
	ok = fgets(line, sizeof(line), f) && strcspn(line, "\n") == 64 && !unhex(line, pmk, 32);
	memset(line, 0, sizeof(line));
	fclose(f);
	if (!ok) {
		say("the second line must be the 64-digit master key");
		exit(1);
	}
	return 0;
}

int main(int argc, char **argv)
{
	struct sockaddr_ll sa = { .sll_family = AF_PACKET, .sll_protocol = htons(ETH_P_PAE) };
	struct ifreq ifr = { 0 };
	int wait = 5, best;

	if (argc == 2 && !strcmp(argv[1], "selftest"))
		return selftest();
	if (argc < 3 || strlen(argv[1]) >= IFNAMSIZ) {
		fprintf(stderr, "wifi IFACE KEYFILE [HOOK [NOTE]] | wifi IFACE scan [NAME] | wifi selftest\n");
		return 2;
	}
	ifindex = if_nametoindex(argv[1]);
	if (!ifindex)
		die(argv[1]);
	sa.sll_ifindex = ifindex;
	eap_fd = socket(AF_PACKET, SOCK_DGRAM | SOCK_CLOEXEC, htons(ETH_P_PAE));
	if (eap_fd < 0 || bind(eap_fd, (void *)&sa, sizeof(sa)))
		die("packet socket");
	strcpy(ifr.ifr_name, argv[1]);
	if (ioctl(eap_fd, SIOCGIFHWADDR, &ifr))
		die("address");
	memcpy(me, ifr.ifr_hwaddr.sa_data, 6);
	if (switch_on(argv[1]))
		die("switching on");
	nl_open();
	if (!strcmp(argv[2], "scan")) {
		if (argc > 3) {
			ssid_len = strnlen(argv[3], 32);
			memcpy(ssid, argv[3], ssid_len);
		}
		if (scan())
			return 1;
		say("%d access points in range", n_all);
		if (ssid_len)
			say("%d with this name fit, %d have other security, %d write it as \"%s\"",
			    n_ap, n_unfit, n_like, like);
		return 0;
	}
	read_key(argv[2]);
	for (;;) {
		switch_on(argv[1]);	/* somebody may have switched it off */
		if (!scan()) {
			best = -1;
			for (int i = 0; i < n_ap; i++) {
				int f = failures(aps[i].mac), g = best < 0 ? 0 : failures(aps[best].mac);

				if (best < 0 || f < g || (f == g && aps[i].dbm > aps[best].dbm))
					best = i;
			}
			if (best < 0)
				say("not found: %d access points in range, %d with this name but other security, "
				    "%d with the name in other letters", n_all, n_unfit, n_like);
			else if (join(&aps[best], argv[1], argc > 3 ? argv[3] : NULL, argc > 4 ? argv[4] : NULL) == 1)
				wait = 1;
			else
				let_down(aps[best].mac);
		}
		if ((int)if_nametoindex(argv[1]) != ifindex) {
			say("the Wi-Fi chip was started anew");
			return 1;
		}
		sleep(wait);
		wait = wait < 5 ? 5 : wait < 60 ? wait * 2 : wait;
	}
}
