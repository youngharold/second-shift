// SPDX-License-Identifier: GPL-2.0-only
/*
 * Test of the key exchange in initramfs/wifi.c, with a made-up access point
 * and a made-up attacker. Nothing is sent and no key is set: tools/test-wifi.sh
 * renames the two functions that would do so, and the ones below take their
 * place. It needs the kernel's crypto, so it runs on the phone or in try-vm.
 */
#define _GNU_SOURCE
#include <sys/types.h>
#include <sys/socket.h>
static ssize_t catch_answer(int fd, const void *buf, size_t len, int flags, const struct sockaddr *to, socklen_t tolen);
#define sendto catch_answer
#define main wifi_main
#include "wifi-under-test.c"
#undef sendto
#undef main

static u8 sent[512], key_set[16], group_set[16];
static int n_sent, n_keys, n_groups, group_idx, n_auth, failures_seen;

static ssize_t catch_answer(int fd, const void *buf, size_t len, int flags, const struct sockaddr *to, socklen_t tolen)
{
	(void)fd; (void)flags; (void)to; (void)tolen;
	memcpy(sent, buf, len);
	n_sent++;
	return len;
}

/* Instead of the kernel: note which key it would have been given */
static int ask(struct msg *m, void (*fn)(int cmd, const u8 *d, int len))
{
	const u8 *d = (const u8 *)&m->g + GENL_HDRLEN, *key, *data, *idx;
	int len = m->n.nlmsg_len - NLMSG_LENGTH(GENL_HDRLEN), l, dl, il;

	(void)fn;
	if (m->g.cmd == NL80211_CMD_SET_STATION) {
		n_auth++;
		return 0;
	}
	key = find(d, len, NL80211_ATTR_KEY, &l);
	data = find(key, l, NL80211_KEY_DATA, &dl);
	idx = find(key, l, NL80211_KEY_IDX, &il);
	if (find(d, len, NL80211_ATTR_MAC, &il)) {
		n_keys++;
		memcpy(key_set, data, 16);
	} else {
		n_groups++;
		group_idx = *idx;
		memcpy(group_set, data, 16);
	}
	return 0;
}

static void check(int ok, const char *what)
{
	printf("%s: %s\n", ok ? "right" : "WRONG", what);
	failures_seen += !ok;
}

/* ---------- the access point's side ---------- */

static const u8 ap_mac[6] = { 2, 0, 0, 0, 0, 1 }, other_mac[6] = { 2, 0, 0, 0, 0, 9 };
static u8 anonce[32], ap_ptk[48], gtk[16];
static u64 counter;

static void wrap(const u8 kek[16], const u8 *in, int len, u8 *out)
{
	int n = len / 8, op = alg_open("skcipher", "ecb(aes)", kek, 16);
	u8 a[8], b[16];

	memset(a, 0xa6, 8);
	memcpy(out + 8, in, len);
	for (int j = 0; j < 6; j++)
		for (int i = 1; i <= n; i++) {
			union { char b[CMSG_SPACE(4)]; struct cmsghdr align; } cb = { { 0 } };
			struct iovec iov = { b, 16 };
			struct msghdr m = { .msg_iov = &iov, .msg_iovlen = 1,
					    .msg_control = cb.b, .msg_controllen = sizeof(cb.b) };
			struct cmsghdr *c = CMSG_FIRSTHDR(&m);
			u32 t = n * j + i;

			c->cmsg_level = SOL_ALG;
			c->cmsg_type = ALG_SET_OP;
			c->cmsg_len = CMSG_LEN(4);
			*(u32 *)CMSG_DATA(c) = ALG_OP_ENCRYPT;
			memcpy(b, a, 8);
			memcpy(b + 8, out + i * 8, 8);
			if (sendmsg(op, &m, 0) != 16 || read(op, b, 16) != 16)
				die("ecb(aes)");
			memcpy(a, b, 8);
			for (int q = 0; q < 4; q++)
				a[7 - q] ^= t >> (8 * q);
			memcpy(out + i * 8, b + 8, 8);
		}
	memcpy(out, a, 8);
	close(op);
}

static int message(int info, const u8 *nonce, const u8 *ptk, const u8 *data, int dlen, u8 *buf)
{
	struct eapol *e = (void *)buf;
	int len;

	memset(buf, 0, 512);
	if (dlen) {
		u8 plain[256] = { 0 };
		int n = dlen;

		memcpy(plain, data, dlen);
		if (n % 8 || n < 16) {
			plain[n++] = 0xdd;
			while (n % 8 || n < 16)
				n++;
		}
		wrap(ptk + 16, plain, n, e->data);
		dlen = n + 8;
	}
	len = sizeof(*e) + dlen;
	e->version = 2;
	e->type = 3;
	e->len[0] = (len - 4) >> 8;
	e->len[1] = len - 4;
	e->desc = 2;
	e->info[0] = (info | 2) >> 8;
	e->info[1] = info | 2;
	counter++;
	for (int i = 0; i < 8; i++)
		e->replay[7 - i] = counter >> (8 * i);
	if (nonce)
		memcpy(e->nonce, nonce, 32);
	e->dlen[0] = dlen >> 8;
	e->dlen[1] = dlen;
	if (ptk) {
		u8 h[20];

		hmac_sha1(ptk, 16, buf, len, h);
		memcpy(e->mic, h, 16);
	}
	return len;
}

#define M1	(INFO_PAIR | INFO_ACK)
#define M3	(INFO_PAIR | INFO_INSTALL | INFO_ACK | INFO_MIC | INFO_SECURE | INFO_CRYPT)
#define G1	(INFO_ACK | INFO_MIC | INFO_SECURE | INFO_CRYPT)

static int key_data(const u8 *rsn, int idx, const u8 *group, u8 *out)
{
	int n = 0;

	if (rsn) {
		memcpy(out, rsn, rsn[1] + 2);
		n = rsn[1] + 2;
	}
	memcpy(out + n, "\xdd\x16\x00\x0f\xac\x01", 6);
	out[n + 6] = idx;
	out[n + 7] = 0;
	memcpy(out + n + 8, group, 16);
	return n + 24;
}

static int give(u8 *buf, int len, const u8 *from)
{
	u8 copy[512];

	n_sent = n_keys = n_groups = 0;
	memcpy(copy, buf, sizeof(copy));	/* on_eapol changes it */
	return on_eapol(copy, len, from);
}

/* What the access point does with answer 2 */
static int answer2_right(void)
{
	struct eapol *e = (void *)sent;
	int len = (e->len[0] << 8 | e->len[1]) + 4;
	u8 d[76], mic[16], h[20];
	int c = memcmp(ap_mac, me, 6) < 0;

	memcpy(d, c ? ap_mac : me, 6);
	memcpy(d + 6, c ? me : ap_mac, 6);
	c = memcmp(anonce, e->nonce, 32) < 0;
	memcpy(d + 12, c ? anonce : e->nonce, 32);
	memcpy(d + 44, c ? e->nonce : anonce, 32);
	prf(pmk, 32, "Pairwise key expansion", d, 76, ap_ptk, 48);
	memcpy(mic, e->mic, 16);
	memset(e->mic, 0, 16);
	hmac_sha1(ap_ptk, 16, sent, len, h);
	return !memcmp(mic, h, 16) && e->dlen[1] == sizeof(my_rsn) && !memcmp(e->data, my_rsn, sizeof(my_rsn));
}

static void fresh_start(void)
{
	memset(&k, 0, sizeof(k));
	memcpy(k.ap, ap_mac, 6);
	counter = 0;
	getrandom(anonce, 32, 0);
	getrandom(gtk, 16, 0);
}

int main(void)
{
	u8 b[512], first[512], data[256], evil[32], bad[48], gtk2[16];
	int len, flen, r, n, answers;

	getrandom(pmk, 32, 0);
	getrandom(evil, 32, 0);
	getrandom(gtk2, 16, 0);
	memcpy(me, "\x02\x00\x00\x00\x00\x05", 6);
	memcpy(aps[0].mac, ap_mac, 6);
	/* The scan keeps what the network announced, without the two bytes in front */
	memcpy(aps[0].rsn, my_rsn + 2, sizeof(my_rsn) - 2);
	aps[0].rsn_len = sizeof(my_rsn) - 2;
	n_ap = 1;

	fresh_start();
	len = message(M1, anonce, NULL, NULL, 0, b);
	r = give(b, len, other_mac);
	check(!r && !n_sent, "message 1 from a stranger's address gets no answer");
	r = give(b, len, ap_mac);
	check(!r && n_sent == 1 && answer2_right(), "message 1 gets a valid answer 2");
	flen = message(M1, evil, NULL, NULL, 0, first);
	give(first, flen, ap_mac);
	len = message(M3, anonce, ap_ptk, data, key_data(my_rsn, 1, gtk, data), first);
	memcpy(b, first, sizeof(b));
	b[sizeof(struct eapol) + 3] ^= 1;
	r = give(b, len, ap_mac);
	check(!r && !n_sent && !n_keys && !k.have_ptk, "a changed message 3 is ignored");
	r = give(first, len, ap_mac);
	check(r == 1 && n_sent == 1 && n_keys == 1 && !memcmp(key_set, ap_ptk + 32, 16) && n_auth == 1,
	      "message 3 sets the right key, even after a forged message 1 in between");
	check(n_groups == 1 && group_idx == 1 && !memcmp(group_set, gtk, 16), "and the right group key");
	r = give(first, len, ap_mac);
	check(!r && !n_sent && !n_keys, "the same message 3 again is ignored");
	len = message(M3, anonce, ap_ptk, data, key_data(my_rsn, 1, gtk, data), b);
	r = give(b, len, ap_mac);
	check(r == 1 && n_sent == 1 && !n_keys && !n_groups, "a repeated message 3 is answered, but sets no key again");
	len = message(G1, NULL, ap_ptk, data, key_data(NULL, 2, gtk2, data), b);
	r = give(b, len, ap_mac);
	check(!r && n_sent == 1 && n_groups == 1 && group_idx == 2 && !memcmp(group_set, gtk2, 16), "a new group key is set");
	len = message(G1, NULL, ap_ptk, data, key_data(NULL, 3, gtk2, data), b);
	r = give(b, len, ap_mac);
	check(!r && !n_groups, "the same group key under another number is not set again");
	for (n = answers = 0; n < 100; n++) {
		len = message(M1, evil, NULL, NULL, 0, b);
		give(b, len, ap_mac);
		answers += n_sent;
	}
	check(answers <= 4 && k.have_ptk, "100 forged messages get a few answers at most");
	counter = 5;
	len = message(G1, NULL, ap_ptk, data, key_data(NULL, 1, gtk, data), b);
	((struct eapol *)b)->replay[7] = 1;
	r = give(b, len, ap_mac);
	check(!r && !n_groups, "an old number is ignored");

	/* The access point asks for new keys while connected */
	counter = 1000;
	getrandom(anonce, 32, 0);
	sleep(1);
	len = message(M1, anonce, NULL, NULL, 0, b);
	give(b, len, ap_mac);
	memcpy(bad, ap_ptk, 48);
	check(n_sent == 1 && answer2_right() && memcmp(bad, ap_ptk, 48), "new keys on request: answer 2");
	len = message(M3, anonce, ap_ptk, data, key_data(my_rsn, 1, gtk, data), b);
	r = give(b, len, ap_mac);
	check(r == 1 && n_keys == 1 && !memcmp(key_set, ap_ptk + 32, 16), "new keys on request: key set");

	fresh_start();
	len = message(M1, anonce, NULL, NULL, 0, b);
	give(b, len, ap_mac);
	answer2_right();
	memcpy(data, my_rsn, sizeof(my_rsn));
	data[sizeof(my_rsn) - 1] = 0x40;
	len = message(M3, anonce, ap_ptk, data, key_data(data, 1, gtk, data), b);
	r = give(b, len, ap_mac);
	check(r < 0 && !n_keys, "other security than announced: the network is left");

	fresh_start();
	len = message(M1, anonce, NULL, NULL, 0, b);
	give(b, len, ap_mac);
	getrandom(bad, 48, 0);
	len = message(M3, anonce, bad, data, key_data(my_rsn, 1, gtk, data), b);
	r = give(b, len, ap_mac);
	check(!r && !n_keys && !k.have_ptk, "message 3 from somebody without the password is ignored");

	/* Noise: anything may arrive, nothing may crash or set a key */
	fresh_start();
	for (n = r = 0; n < 20000; n++) {
		len = message(n & 1 ? M1 : M3 & ~INFO_CRYPT, anonce, NULL, NULL, 0, b);
		for (int i = 0; i < 4; i++) {
			u8 x[3];

			getrandom(x, 3, 0);
			b[(x[0] | x[1] << 8) % 200] = x[2];
		}
		give(b, len + (n % 100), ap_mac);
		r += n_keys + n_groups;
	}
	check(!r, "20000 damaged messages set no key");
	printf(failures_seen ? "%d WRONG\n" : "key exchange: everything right\n", failures_seen);
	return !!failures_seen;
}
