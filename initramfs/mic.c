// SPDX-License-Identifier: GPL-2.0-only
/*
 * mic   what the phone's microphone hears
 *
 *   mic             the sound itself: 16000 numbers a second, 16 bits each, one channel,
 *                   until somebody stops it
 *   mic -l          only how loud it is, one line four times a second. No sound is kept
 *
 *   -i 1|3|4        which microphone: the main one (1), the one at the camera (3), the third
 *   -g 0..19        how much the chip strengthens it, in steps of 1.5 dB
 *   -r RATE         8000, 16000 or 48000 numbers a second
 *   -s SECONDS      ends by itself
 *
 * The microphone gets current only while this runs. Nobody else may switch it on.
 */
#include <errno.h>
#include <fcntl.h>
#include <math.h>
#include <signal.h>
#include <sound/asound.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/prctl.h>
#include <unistd.h>

static int card = -1;
static volatile sig_atomic_t over;

static void stop(int sig) { over = sig; }

/* One switch of the sound chip, by its name. The answer of a list is given as a word. */
static int put(const char *name, long value, const char *word)
{
	struct snd_ctl_elem_info i = { .id.iface = SNDRV_CTL_ELEM_IFACE_MIXER };
	struct snd_ctl_elem_value v = { .id.iface = SNDRV_CTL_ELEM_IFACE_MIXER };

	strncpy((char *)i.id.name, name, sizeof(i.id.name) - 1);
	strncpy((char *)v.id.name, name, sizeof(v.id.name) - 1);
	if (ioctl(card, SNDRV_CTL_IOCTL_ELEM_INFO, &i) < 0)
		goto bad;
	if (word) {
		unsigned int n = i.value.enumerated.items;

		for (value = 0; value < n; value++) {
			i.value.enumerated.item = value;
			if (ioctl(card, SNDRV_CTL_IOCTL_ELEM_INFO, &i) < 0)
				goto bad;
			if (!strcmp(i.value.enumerated.name, word))
				break;
		}
		if (value == n) {
			errno = ENOENT;
			goto bad;
		}
		v.value.enumerated.item[0] = value;
	} else {
		v.value.integer.value[0] = value;
	}
	if (ioctl(card, SNDRV_CTL_IOCTL_ELEM_WRITE, &v) < 0)
		goto bad;
	return 0;
bad:
	fprintf(stderr, "mic: %s: %s\n", name, strerror(errno));
	return -1;
}

/* The way from the microphone to us, or no way at all */
static int way(int input, int gain)
{
	static const struct { const char *dec, *mux, *adc, *gain; } in[] = {
		[1] = { "DEC6", "DEC6 MUX", "ADC1", "ADC1 Volume" },
		[3] = { "DEC4", "DEC4 MUX", "ADC3", "ADC3 Volume" },
		[4] = { "DEC3", "DEC3 MUX", "ADC4", "ADC4 Volume" },
	};
	int on = gain >= 0, bad = 0;

	if (on)
		bad |= put(in[input].gain, gain, NULL);
	bad |= put(in[input].mux, 0, on ? in[input].adc : "ZERO");
	bad |= put("SLIM TX7 MUX", 0, on ? in[input].dec : "ZERO");
	bad |= put("AIF1_CAP Mixer SLIM TX7", on, NULL);
	bad |= put("MultiMedia2 Mixer SLIMBUS_0_TX", on, NULL);
	return bad;
}

static void one(struct snd_pcm_hw_params *p, int what, unsigned int value)
{
	struct snd_interval *i = &p->intervals[what - SNDRV_PCM_HW_PARAM_FIRST_INTERVAL];

	i->min = i->max = value;
	i->integer = 1;
}

static void only(struct snd_pcm_hw_params *p, int what, unsigned int bit)
{
	struct snd_mask *m = &p->masks[what - SNDRV_PCM_HW_PARAM_FIRST_MASK];

	memset(m, 0, sizeof(*m));
	m->bits[bit / 32] = 1u << (bit % 32);
}

static int start(int rate, unsigned int *piece)
{
	struct snd_pcm_hw_params p = { .rmask = ~0u };
	int fd = open("/dev/snd/pcmC0D1c", O_RDONLY | O_CLOEXEC);

	if (fd < 0)
		return -1;
	memset(p.masks, 0xff, sizeof(p.masks));
	for (size_t i = 0; i < sizeof(p.intervals) / sizeof(p.intervals[0]); i++)
		p.intervals[i].max = ~0u;
	only(&p, SNDRV_PCM_HW_PARAM_ACCESS, (int)SNDRV_PCM_ACCESS_RW_INTERLEAVED);
	only(&p, SNDRV_PCM_HW_PARAM_FORMAT, (int)SNDRV_PCM_FORMAT_S16_LE);
	one(&p, SNDRV_PCM_HW_PARAM_CHANNELS, 1);
	one(&p, SNDRV_PCM_HW_PARAM_RATE, rate);
	one(&p, SNDRV_PCM_HW_PARAM_PERIOD_BYTES, *piece * 2);
	if (ioctl(fd, SNDRV_PCM_IOCTL_HW_PARAMS, &p) < 0 || ioctl(fd, SNDRV_PCM_IOCTL_PREPARE) < 0) {
		int e = errno;

		close(fd);
		errno = e;
		return -1;
	}
	return fd;
}

static int all(const char *b, size_t n)
{
	while (n) {
		ssize_t w = write(1, b, n);

		if (w < 0 && errno == EINTR && !over)
			continue;
		if (w <= 0)
			return -1;
		b += w;
		n -= w;
	}
	return 0;
}

int main(int argc, char **argv)
{
	int input = 1, gain = 12, rate = 16000, loud = 0, c, pcm, bad = 0;
	double seconds = 0;
	struct sigaction a = { .sa_handler = stop };

	while ((c = getopt(argc, argv, "i:g:r:s:l")) != -1)
		switch (c) {
		case 'i': input = atoi(optarg); break;
		case 'g': gain = atoi(optarg); break;
		case 'r': rate = atoi(optarg); break;
		case 's': seconds = atof(optarg); break;
		case 'l': loud = 1; break;
		default: return 2;
		}
	if ((input != 1 && input != 3 && input != 4) || gain < 0 || gain > 19 ||
	    (rate != 8000 && rate != 16000 && rate != 48000) || seconds < 0) {
		fprintf(stderr, "mic [-l] [-i 1|3|4] [-g 0..19] [-r 8000|16000|48000] [-s SECONDS]\n");
		return 2;
	}
	card = open("/dev/snd/controlC0", O_RDWR | O_CLOEXEC);
	if (card < 0) {
		fprintf(stderr, "mic: no sound chip: %s\n", strerror(errno));
		return 1;
	}
	sigaction(SIGINT, &a, NULL);
	sigaction(SIGTERM, &a, NULL);
	sigaction(SIGHUP, &a, NULL);
	signal(SIGPIPE, SIG_IGN);
	/* Whoever started this and is gone, however that came, listens no more */
	prctl(PR_SET_PDEATHSIG, SIGTERM);
	if (getppid() == 1)
		return 1;

	unsigned int piece = 480;		/* 30 ms. The sound processor takes only steps of 480 */
	static short b[480];
	long want = seconds > 0 ? seconds * rate : -1, got = 0;
	double sum = 0, square = 0, peak = 0;
	long n = 0;

	bad = way(input, gain);
	pcm = bad || over ? -1 : start(rate, &piece);
	if (!bad && !over && pcm < 0)
		fprintf(stderr, "mic: it does not start: %s\n", strerror(errno)), bad = 1;
	while (!bad && !over && (want < 0 || got < want)) {
		struct snd_xferi x = { .buf = b, .frames = piece };

		if (ioctl(pcm, SNDRV_PCM_IOCTL_READI_FRAMES, &x) < 0) {
			if (errno == EINTR)
				continue;
			if (errno == EPIPE && !ioctl(pcm, SNDRV_PCM_IOCTL_PREPARE)) {
				fprintf(stderr, "mic: something was lost\n");
				continue;
			}
			fprintf(stderr, "mic: %s\n", strerror(errno));
			bad = 1;
			break;
		}
		got += x.result;
		if (!loud) {
			if (all((char *)b, x.result * 2))
				break;
			continue;
		}
		for (int i = 0; i < x.result; i++) {
			sum += b[i];
			square += (double)b[i] * b[i];
			if (abs(b[i]) > peak)
				peak = abs(b[i]);
			if (++n < rate / 4)
				continue;
			double middle = sum / n, power = square / n - middle * middle;

			/* 0 dB is the loudest that fits into 16 bits */
			printf("%6.2f s  %6.1f dB  peak %5.0f  middle %5.0f\n", (double)got / rate,
			       10 * log10((power > 1e-9 ? power : 1e-9) / (32768.0 * 32768.0)), peak, middle);
			if (fflush(stdout))
				over = 1;
			sum = square = peak = n = 0;
		}
	}
	if (pcm >= 0)
		close(pcm);
	way(input, -1);
	return bad ? 1 : 0;
}
