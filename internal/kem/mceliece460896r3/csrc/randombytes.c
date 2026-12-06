#include "randombytes.h"
#include <stdio.h>
#include <stdlib.h>

void randombytes(uint8_t *out, size_t outlen) {
	FILE *f = fopen("/dev/urandom", "rb");
	if (f == NULL) {
		abort();
	}
	if (fread(out, 1, outlen, f) != outlen) {
		fclose(f);
		abort();
	}
	fclose(f);
}
