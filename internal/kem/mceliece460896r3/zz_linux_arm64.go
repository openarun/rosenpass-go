// Code generated for linux/arm64 by 'ccgo --package-name=mceliece460896r3 -o ../zz_linux_arm64.go aes.c aes256ctr.c benes.c bm.c controlbits.c decrypt.c encrypt.c fft.c fft_tr.c fips202.c gf.c operations.c pk_gen.c randombytes.c sk_gen.c transpose.c util.c vec.c', DO NOT EDIT.

//go:build linux && arm64

package mceliece460896r3

import (
	"math"
	"reflect"
	"unsafe"

	"modernc.org/libc"
)

var _ = math.Pi
var _ reflect.Type
var _ unsafe.Pointer

const AES128_KEYBYTES = 16
const AES192_KEYBYTES = 24
const AES256_KEYBYTES = 32
const AESCTR_NONCEBYTES = 12
const AES_BLOCKBYTES = 16
const EXIT_FAILURE = 1
const EXIT_SUCCESS = 0
const INT16_MAX = 0x7fff
const INT32_MAX = 0x7fffffff
const INT64_MAX = 0x7fffffffffffffff
const INT8_MAX = 0x7f
const INTMAX_MAX = "INT64_MAX"
const INTMAX_MIN = "INT64_MIN"
const INTPTR_MAX = "INT64_MAX"
const INTPTR_MIN = "INT64_MIN"
const INT_FAST16_MAX = "INT32_MAX"
const INT_FAST16_MIN = "INT32_MIN"
const INT_FAST32_MAX = "INT32_MAX"
const INT_FAST32_MIN = "INT32_MIN"
const INT_FAST64_MAX = "INT64_MAX"
const INT_FAST64_MIN = "INT64_MIN"
const INT_FAST8_MAX = "INT8_MAX"
const INT_FAST8_MIN = "INT8_MIN"
const INT_LEAST16_MAX = "INT16_MAX"
const INT_LEAST16_MIN = "INT16_MIN"
const INT_LEAST32_MAX = "INT32_MAX"
const INT_LEAST32_MIN = "INT32_MIN"
const INT_LEAST64_MAX = "INT64_MAX"
const INT_LEAST64_MIN = "INT64_MIN"
const INT_LEAST8_MAX = "INT8_MAX"
const INT_LEAST8_MIN = "INT8_MIN"
const PQC_AES128_STATESIZE = 88
const PQC_AES192_STATESIZE = 104
const PQC_AES256_STATESIZE = 120
const PTRDIFF_MAX = "INT64_MAX"
const PTRDIFF_MIN = "INT64_MIN"
const RAND_MAX = 0x7fffffff
const SIG_ATOMIC_MAX = "INT32_MAX"
const SIG_ATOMIC_MIN = "INT32_MIN"
const SIZE_MAX = "UINT64_MAX"
const TARGET_IPHONE_SIMULATOR = 0
const TARGET_OS_ARROW = 1
const TARGET_OS_BRIDGE = 0
const TARGET_OS_DRIVERKIT = 0
const TARGET_OS_EMBEDDED = 0
const TARGET_OS_FIRMWARE = 0
const TARGET_OS_IOS = 0
const TARGET_OS_IOSMAC = 0
const TARGET_OS_IPHONE = 0
const TARGET_OS_KERNELKIT = 0
const TARGET_OS_LINUX = 0
const TARGET_OS_MAC = 1
const TARGET_OS_MACCATALYST = 0
const TARGET_OS_NANO = 0
const TARGET_OS_OSX = 1
const TARGET_OS_SIMULATOR = 0
const TARGET_OS_TV = 0
const TARGET_OS_UEFI = 0
const TARGET_OS_UIKITFORMAC = 0
const TARGET_OS_UNIX = 0
const TARGET_OS_VISION = 0
const TARGET_OS_WATCH = 0
const TARGET_OS_WIN32 = 0
const TARGET_OS_WINDOWS = 0
const TARGET_OS_XR = 0
const UINT16_MAX = 0xffff
const UINT32_MAX = "0xffffffffu"
const UINT64_MAX = "0xffffffffffffffffu"
const UINT8_MAX = 0xff
const UINTMAX_MAX = "UINT64_MAX"
const UINTPTR_MAX = "UINT64_MAX"
const UINT_FAST16_MAX = "UINT32_MAX"
const UINT_FAST32_MAX = "UINT32_MAX"
const UINT_FAST64_MAX = "UINT64_MAX"
const UINT_FAST8_MAX = "UINT8_MAX"
const UINT_LEAST16_MAX = "UINT16_MAX"
const UINT_LEAST32_MAX = "UINT32_MAX"
const UINT_LEAST64_MAX = "UINT64_MAX"
const UINT_LEAST8_MAX = "UINT8_MAX"
const WINT_MAX = "UINT32_MAX"
const WINT_MIN = 0
const WNOHANG = 1
const WUNTRACED = 2
const _GNU_SOURCE = 1
const _HAS_BUILTIN_AVAILABLE_FEATS = 1
const _LP64 = 1
const __AARCH64EL__ = 1
const __AARCH64_CMODEL_SMALL__ = 1
const __AARCH64_SIMD__ = 1
const __APPLE_CC__ = 6000
const __APPLE__ = 1
const __ARM64_ARCH_8__ = 1
const __ARM_64BIT_STATE = 1
const __ARM_ACLE = 202420
const __ARM_ALIGN_MAX_STACK_PWR = 4
const __ARM_ARCH = 8
const __ARM_ARCH_8_2__ = 1
const __ARM_ARCH_8_3__ = 1
const __ARM_ARCH_8_4__ = 1
const __ARM_ARCH_8_5__ = 1
const __ARM_ARCH_ISA_A64 = 1
const __ARM_ARCH_PROFILE = 'A'
const __ARM_FEATURE_AES = 1
const __ARM_FEATURE_ATOMICS = 1
const __ARM_FEATURE_BTI = 1
const __ARM_FEATURE_CLZ = 1
const __ARM_FEATURE_COMPLEX = 1
const __ARM_FEATURE_CRC32 = 1
const __ARM_FEATURE_CRYPTO = 1
const __ARM_FEATURE_DIRECTED_ROUNDING = 1
const __ARM_FEATURE_DIV = 1
const __ARM_FEATURE_DOTPROD = 1
const __ARM_FEATURE_FMA = 1
const __ARM_FEATURE_FP16_FML = 1
const __ARM_FEATURE_FP16_SCALAR_ARITHMETIC = 1
const __ARM_FEATURE_FP16_VECTOR_ARITHMETIC = 1
const __ARM_FEATURE_FRINT = 1
const __ARM_FEATURE_IDIV = 1
const __ARM_FEATURE_JCVT = 1
const __ARM_FEATURE_LDREX = 0xF
const __ARM_FEATURE_NUMERIC_MAXMIN = 1
const __ARM_FEATURE_PAUTH = 1
const __ARM_FEATURE_QRDMX = 1
const __ARM_FEATURE_RCPC = 1
const __ARM_FEATURE_SHA2 = 1
const __ARM_FEATURE_SHA3 = 1
const __ARM_FEATURE_SHA512 = 1
const __ARM_FEATURE_UNALIGNED = 1
const __ARM_FP = 0xE
const __ARM_FP16_ARGS = 1
const __ARM_FP16_FORMAT_IEEE = 1
const __ARM_NEON = 1
const __ARM_NEON_FP = 0xE
const __ARM_NEON_SVE_BRIDGE = 1
const __ARM_NEON__ = 1
const __ARM_PCS_AAPCS64 = 1
const __ARM_SIZEOF_MINIMAL_ENUM = 4
const __ARM_SIZEOF_WCHAR_T = 4
const __ARM_STATE_ZA = 1
const __ARM_STATE_ZT0 = 1
const __ATOMIC_ACQUIRE = 2
const __ATOMIC_ACQ_REL = 4
const __ATOMIC_CONSUME = 1
const __ATOMIC_RELAXED = 0
const __ATOMIC_RELEASE = 3
const __ATOMIC_SEQ_CST = 5
const __BIGGEST_ALIGNMENT__ = 8
const __BIG_ENDIAN = 4321
const __BITINT_MAXWIDTH__ = 128
const __BLOCKS__ = 1
const __BOOL_WIDTH__ = 1
const __BYTE_ORDER = 1234
const __BYTE_ORDER__ = "__ORDER_LITTLE_ENDIAN__"
const __CCGO__ = 1
const __CHAR_BIT__ = 8
const __CLANG_ATOMIC_BOOL_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR_LOCK_FREE = 2
const __CLANG_ATOMIC_INT_LOCK_FREE = 2
const __CLANG_ATOMIC_LLONG_LOCK_FREE = 2
const __CLANG_ATOMIC_LONG_LOCK_FREE = 2
const __CLANG_ATOMIC_POINTER_LOCK_FREE = 2
const __CLANG_ATOMIC_SHORT_LOCK_FREE = 2
const __CLANG_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __CONSTANT_CFSTRINGS__ = 1
const __DBL_DECIMAL_DIG__ = 17
const __DBL_DENORM_MIN__ = 4.9406564584124654e-324
const __DBL_DIG__ = 15
const __DBL_EPSILON__ = 2.2204460492503131e-16
const __DBL_HAS_DENORM__ = 1
const __DBL_HAS_INFINITY__ = 1
const __DBL_HAS_QUIET_NAN__ = 1
const __DBL_MANT_DIG__ = 53
const __DBL_MAX_10_EXP__ = 308
const __DBL_MAX_EXP__ = 1024
const __DBL_MAX__ = 1.7976931348623157e+308
const __DBL_MIN__ = 2.2250738585072014e-308
const __DBL_NORM_MAX__ = 1.7976931348623157e+308
const __DECIMAL_DIG__ = "__LDBL_DECIMAL_DIG__"
const __DYNAMIC__ = 1
const __ENVIRONMENT_MAC_OS_X_VERSION_MIN_REQUIRED__ = 270200
const __ENVIRONMENT_OS_VERSION_MIN_REQUIRED__ = 270200
const __FINITE_MATH_ONLY__ = 0
const __FLT16_DECIMAL_DIG__ = 5
const __FLT16_DENORM_MIN__ = 5.9604644775390625e-8
const __FLT16_DIG__ = 3
const __FLT16_EPSILON__ = 9.765625e-4
const __FLT16_HAS_DENORM__ = 1
const __FLT16_HAS_INFINITY__ = 1
const __FLT16_HAS_QUIET_NAN__ = 1
const __FLT16_MANT_DIG__ = 11
const __FLT16_MAX_10_EXP__ = 4
const __FLT16_MAX_EXP__ = 16
const __FLT16_MAX__ = 6.5504e+4
const __FLT16_MIN__ = 6.103515625e-5
const __FLT16_NORM_MAX__ = 6.5504e+4
const __FLT_DECIMAL_DIG__ = 9
const __FLT_DENORM_MIN__ = 1.40129846e-45
const __FLT_DIG__ = 6
const __FLT_EPSILON__ = 1.19209290e-7
const __FLT_HAS_DENORM__ = 1
const __FLT_HAS_INFINITY__ = 1
const __FLT_HAS_QUIET_NAN__ = 1
const __FLT_MANT_DIG__ = 24
const __FLT_MAX_10_EXP__ = 38
const __FLT_MAX_EXP__ = 128
const __FLT_MAX__ = 3.40282347e+38
const __FLT_MIN__ = 1.17549435e-38
const __FLT_NORM_MAX__ = 3.40282347e+38
const __FLT_RADIX__ = 2
const __FPCLASS_NEGINF = 0x0004
const __FPCLASS_NEGNORMAL = 0x0008
const __FPCLASS_NEGSUBNORMAL = 0x0010
const __FPCLASS_NEGZERO = 0x0020
const __FPCLASS_POSINF = 0x0200
const __FPCLASS_POSNORMAL = 0x0100
const __FPCLASS_POSSUBNORMAL = 0x0080
const __FPCLASS_POSZERO = 0x0040
const __FPCLASS_QNAN = 0x0002
const __FPCLASS_SNAN = 0x0001
const __FP_FAST_FMA = 1
const __FP_FAST_FMAF = 1
const __FUNCTION_MULTI_VERSIONING_SUPPORT_LEVEL = 202430
const __FUNCTION__ = "__func__"
const __GCC_ASM_FLAG_OUTPUTS__ = 1
const __GCC_ATOMIC_BOOL_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR_LOCK_FREE = 2
const __GCC_ATOMIC_INT_LOCK_FREE = 2
const __GCC_ATOMIC_LLONG_LOCK_FREE = 2
const __GCC_ATOMIC_LONG_LOCK_FREE = 2
const __GCC_ATOMIC_POINTER_LOCK_FREE = 2
const __GCC_ATOMIC_SHORT_LOCK_FREE = 2
const __GCC_ATOMIC_TEST_AND_SET_TRUEVAL = 1
const __GCC_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __GCC_CONSTRUCTIVE_SIZE = 64
const __GCC_DESTRUCTIVE_SIZE = 256
const __GCC_HAVE_DWARF2_CFI_ASM = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_1 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_16 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_2 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_4 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_8 = 1
const __GNUC_MINOR__ = 2
const __GNUC_PATCHLEVEL__ = 1
const __GNUC_STDC_INLINE__ = 1
const __GNUC__ = 4
const __GXX_ABI_VERSION = 1002
const __HAVE_FUNCTION_MULTI_VERSIONING = 1
const __INT16_FMTd__ = "hd"
const __INT16_FMTi__ = "hi"
const __INT16_MAX__ = 32767
const __INT16_TYPE__ = "short"
const __INT32_FMTd__ = "d"
const __INT32_FMTi__ = "i"
const __INT32_MAX__ = 2147483647
const __INT32_TYPE__ = "int"
const __INT64_C_SUFFIX__ = "LL"
const __INT64_FMTd__ = "lld"
const __INT64_FMTi__ = "lli"
const __INT64_MAX__ = 9223372036854775807
const __INT8_FMTd__ = "hhd"
const __INT8_FMTi__ = "hhi"
const __INT8_MAX__ = 127
const __INTMAX_C_SUFFIX__ = "L"
const __INTMAX_FMTd__ = "ld"
const __INTMAX_FMTi__ = "li"
const __INTMAX_MAX__ = 9223372036854775807
const __INTMAX_WIDTH__ = 64
const __INTPTR_FMTd__ = "ld"
const __INTPTR_FMTi__ = "li"
const __INTPTR_MAX__ = 9223372036854775807
const __INTPTR_WIDTH__ = 64
const __INT_FAST16_FMTd__ = "hd"
const __INT_FAST16_FMTi__ = "hi"
const __INT_FAST16_MAX__ = 32767
const __INT_FAST16_TYPE__ = "short"
const __INT_FAST16_WIDTH__ = 16
const __INT_FAST32_FMTd__ = "d"
const __INT_FAST32_FMTi__ = "i"
const __INT_FAST32_MAX__ = 2147483647
const __INT_FAST32_TYPE__ = "int"
const __INT_FAST32_WIDTH__ = 32
const __INT_FAST64_FMTd__ = "lld"
const __INT_FAST64_FMTi__ = "lli"
const __INT_FAST64_MAX__ = 9223372036854775807
const __INT_FAST64_WIDTH__ = 64
const __INT_FAST8_FMTd__ = "hhd"
const __INT_FAST8_FMTi__ = "hhi"
const __INT_FAST8_MAX__ = 127
const __INT_FAST8_WIDTH__ = 8
const __INT_LEAST16_FMTd__ = "hd"
const __INT_LEAST16_FMTi__ = "hi"
const __INT_LEAST16_MAX__ = 32767
const __INT_LEAST16_TYPE__ = "short"
const __INT_LEAST16_WIDTH__ = 16
const __INT_LEAST32_FMTd__ = "d"
const __INT_LEAST32_FMTi__ = "i"
const __INT_LEAST32_MAX__ = 2147483647
const __INT_LEAST32_TYPE__ = "int"
const __INT_LEAST32_WIDTH__ = 32
const __INT_LEAST64_FMTd__ = "lld"
const __INT_LEAST64_FMTi__ = "lli"
const __INT_LEAST64_MAX__ = 9223372036854775807
const __INT_LEAST64_WIDTH__ = 64
const __INT_LEAST8_FMTd__ = "hhd"
const __INT_LEAST8_FMTi__ = "hhi"
const __INT_LEAST8_MAX__ = 127
const __INT_LEAST8_WIDTH__ = 8
const __INT_MAX__ = 2147483647
const __INT_WIDTH__ = 32
const __LDBL_DECIMAL_DIG__ = 17
const __LDBL_DENORM_MIN__ = 4.9406564584124654e-324
const __LDBL_DIG__ = 15
const __LDBL_EPSILON__ = 2.2204460492503131e-16
const __LDBL_HAS_DENORM__ = 1
const __LDBL_HAS_INFINITY__ = 1
const __LDBL_HAS_QUIET_NAN__ = 1
const __LDBL_MANT_DIG__ = 53
const __LDBL_MAX_10_EXP__ = 308
const __LDBL_MAX_EXP__ = 1024
const __LDBL_MAX__ = 1.7976931348623157e+308
const __LDBL_MIN__ = 2.2250738585072014e-308
const __LDBL_NORM_MAX__ = 1.7976931348623157e+308
const __LITTLE_ENDIAN = 1234
const __LITTLE_ENDIAN__ = 1
const __LLONG_WIDTH__ = 64
const __LONG_LONG_MAX__ = 9223372036854775807
const __LONG_MAX = 0x7fffffffffffffff
const __LONG_MAX__ = 9223372036854775807
const __LONG_WIDTH__ = 64
const __LP64__ = 1
const __MACH__ = 1
const __MEMORY_SCOPE_DEVICE = 1
const __MEMORY_SCOPE_SINGLE = 4
const __MEMORY_SCOPE_SYSTEM = 0
const __MEMORY_SCOPE_WRKGRP = 2
const __MEMORY_SCOPE_WVFRNT = 3
const __NO_INLINE__ = 1
const __NO_MATH_ERRNO__ = 1
const __OBJC_BOOL_IS_BOOL = 1
const __OPENCL_MEMORY_SCOPE_ALL_SVM_DEVICES = 3
const __OPENCL_MEMORY_SCOPE_DEVICE = 2
const __OPENCL_MEMORY_SCOPE_SUB_GROUP = 4
const __OPENCL_MEMORY_SCOPE_WORK_GROUP = 1
const __OPENCL_MEMORY_SCOPE_WORK_ITEM = 0
const __ORDER_BIG_ENDIAN__ = 4321
const __ORDER_LITTLE_ENDIAN__ = 1234
const __ORDER_PDP_ENDIAN__ = 3412
const __PIC__ = 2
const __POINTER_WIDTH__ = 64
const __PRAGMA_REDEFINE_EXTNAME = 1
const __PRETTY_FUNCTION__ = "__func__"
const __PTRDIFF_FMTd__ = "ld"
const __PTRDIFF_FMTi__ = "li"
const __PTRDIFF_MAX__ = 9223372036854775807
const __PTRDIFF_WIDTH__ = 64
const __SCHAR_MAX__ = 127
const __SHRT_MAX__ = 32767
const __SHRT_WIDTH__ = 16
const __SIG_ATOMIC_MAX__ = 2147483647
const __SIG_ATOMIC_WIDTH__ = 32
const __SIZEOF_DOUBLE__ = 8
const __SIZEOF_FLOAT__ = 4
const __SIZEOF_INT128__ = 16
const __SIZEOF_INT__ = 4
const __SIZEOF_LONG_DOUBLE__ = 8
const __SIZEOF_LONG_LONG__ = 8
const __SIZEOF_LONG__ = 8
const __SIZEOF_POINTER__ = 8
const __SIZEOF_PTRDIFF_T__ = 8
const __SIZEOF_SHORT__ = 2
const __SIZEOF_SIZE_T__ = 8
const __SIZEOF_WCHAR_T__ = 4
const __SIZEOF_WINT_T__ = 4
const __SIZE_FMTX__ = "lX"
const __SIZE_FMTo__ = "lo"
const __SIZE_FMTu__ = "lu"
const __SIZE_FMTx__ = "lx"
const __SIZE_MAX__ = 18446744073709551615
const __SIZE_WIDTH__ = 64
const __SSP__ = 1
const __STDC_EMBED_EMPTY__ = 2
const __STDC_EMBED_FOUND__ = 1
const __STDC_EMBED_NOT_FOUND__ = 0
const __STDC_HOSTED__ = 1
const __STDC_NO_THREADS__ = 1
const __STDC_UTF_16__ = 1
const __STDC_UTF_32__ = 1
const __STDC_VERSION__ = 201710
const __STDC__ = 1
const __UINT16_FMTX__ = "hX"
const __UINT16_FMTo__ = "ho"
const __UINT16_FMTu__ = "hu"
const __UINT16_FMTx__ = "hx"
const __UINT16_MAX__ = 65535
const __UINT32_C_SUFFIX__ = "U"
const __UINT32_FMTX__ = "X"
const __UINT32_FMTo__ = "o"
const __UINT32_FMTu__ = "u"
const __UINT32_FMTx__ = "x"
const __UINT32_MAX__ = 4294967295
const __UINT64_C_SUFFIX__ = "ULL"
const __UINT64_FMTX__ = "llX"
const __UINT64_FMTo__ = "llo"
const __UINT64_FMTu__ = "llu"
const __UINT64_FMTx__ = "llx"
const __UINT64_MAX__ = "18446744073709551615U"
const __UINT8_FMTX__ = "hhX"
const __UINT8_FMTo__ = "hho"
const __UINT8_FMTu__ = "hhu"
const __UINT8_FMTx__ = "hhx"
const __UINT8_MAX__ = 255
const __UINTMAX_C_SUFFIX__ = "UL"
const __UINTMAX_FMTX__ = "lX"
const __UINTMAX_FMTo__ = "lo"
const __UINTMAX_FMTu__ = "lu"
const __UINTMAX_FMTx__ = "lx"
const __UINTMAX_MAX__ = 18446744073709551615
const __UINTMAX_WIDTH__ = 64
const __UINTPTR_FMTX__ = "lX"
const __UINTPTR_FMTo__ = "lo"
const __UINTPTR_FMTu__ = "lu"
const __UINTPTR_FMTx__ = "lx"
const __UINTPTR_MAX__ = 18446744073709551615
const __UINTPTR_WIDTH__ = 64
const __UINT_FAST16_FMTX__ = "hX"
const __UINT_FAST16_FMTo__ = "ho"
const __UINT_FAST16_FMTu__ = "hu"
const __UINT_FAST16_FMTx__ = "hx"
const __UINT_FAST16_MAX__ = 65535
const __UINT_FAST32_FMTX__ = "X"
const __UINT_FAST32_FMTo__ = "o"
const __UINT_FAST32_FMTu__ = "u"
const __UINT_FAST32_FMTx__ = "x"
const __UINT_FAST32_MAX__ = 4294967295
const __UINT_FAST64_FMTX__ = "llX"
const __UINT_FAST64_FMTo__ = "llo"
const __UINT_FAST64_FMTu__ = "llu"
const __UINT_FAST64_FMTx__ = "llx"
const __UINT_FAST64_MAX__ = "18446744073709551615U"
const __UINT_FAST8_FMTX__ = "hhX"
const __UINT_FAST8_FMTo__ = "hho"
const __UINT_FAST8_FMTu__ = "hhu"
const __UINT_FAST8_FMTx__ = "hhx"
const __UINT_FAST8_MAX__ = 255
const __UINT_LEAST16_FMTX__ = "hX"
const __UINT_LEAST16_FMTo__ = "ho"
const __UINT_LEAST16_FMTu__ = "hu"
const __UINT_LEAST16_FMTx__ = "hx"
const __UINT_LEAST16_MAX__ = 65535
const __UINT_LEAST32_FMTX__ = "X"
const __UINT_LEAST32_FMTo__ = "o"
const __UINT_LEAST32_FMTu__ = "u"
const __UINT_LEAST32_FMTx__ = "x"
const __UINT_LEAST32_MAX__ = 4294967295
const __UINT_LEAST64_FMTX__ = "llX"
const __UINT_LEAST64_FMTo__ = "llo"
const __UINT_LEAST64_FMTu__ = "llu"
const __UINT_LEAST64_FMTx__ = "llx"
const __UINT_LEAST64_MAX__ = "18446744073709551615U"
const __UINT_LEAST8_FMTX__ = "hhX"
const __UINT_LEAST8_FMTo__ = "hho"
const __UINT_LEAST8_FMTu__ = "hhu"
const __UINT_LEAST8_FMTx__ = "hhx"
const __UINT_LEAST8_MAX__ = 255
const __USER_LABEL_PREFIX__ = "_"
const __USE_TIME_BITS64 = 1
const __VERSION__ = "Apple LLVM 21.0.0 (clang-2100.4.1.1)"
const __WCHAR_MAX__ = 2147483647
const __WCHAR_TYPE__ = "int"
const __WCHAR_WIDTH__ = 32
const __WINT_MAX__ = 2147483647
const __WINT_TYPE__ = "int"
const __WINT_WIDTH__ = 32
const __aarch64__ = 1
const __apple_build_version__ = 21000401
const __arm64 = 1
const __arm64__ = 1
const __clang__ = 1
const __clang_literal_encoding__ = "UTF-8"
const __clang_major__ = 21
const __clang_minor__ = 0
const __clang_patchlevel__ = 0
const __clang_version__ = "21.0.0 (clang-2100.4.1.1)"
const __clang_wide_literal_encoding__ = "UTF-32"
const __inline = "inline"
const __llvm__ = 1
const __nonnull = "_Nonnull"
const __null_unspecified = "_Null_unspecified"
const __nullable = "_Nullable"
const __pic__ = 2
const __restrict = "restrict"
const __restrict_arr = "restrict"
const alloca1 = "__builtin_alloca"

type __builtin_va_list = uintptr

type __predefined_size_t = uint64

type __predefined_wchar_t = int32

type __predefined_ptrdiff_t = int64

type uintptr_t = uint64

type intptr_t = int64

type int8_t = int8

type int16_t = int16

type int32_t = int32

type int64_t = int64

type intmax_t = int64

type uint8_t = uint8

type uint16_t = uint16

type uint32_t = uint32

type uint64_t = uint64

type uintmax_t = uint64

type int_fast8_t = int8

type int_fast64_t = int64

type int_least8_t = int8

type int_least16_t = int16

type int_least32_t = int32

type int_least64_t = int64

type uint_fast8_t = uint8

type uint_fast64_t = uint64

type uint_least8_t = uint8

type uint_least16_t = uint16

type uint_least32_t = uint32

type uint_least64_t = uint64

type int_fast16_t = int32

type int_fast32_t = int32

type uint_fast16_t = uint32

type uint_fast32_t = uint32

type size_t = uint64

type locale_t = uintptr

type wchar_t = uint32

type div_t = struct {
	Fquot int32
	Frem  int32
}

type ldiv_t = struct {
	Fquot int64
	Frem  int64
}

type lldiv_t = struct {
	Fquot int64
	Frem  int64
}

type aes128ctx = struct {
	Fsk_exp uintptr
}

type aes192ctx = struct {
	Fsk_exp uintptr
}

type aes256ctx = struct {
	Fsk_exp uintptr
}

func br_dec32le(tls *libc.TLS, src uintptr) (r uint32_t) {
	return uint32(*(*uint8)(__ccgo_ptr(src))) | uint32(*(*uint8)(__ccgo_ptr(src + 1)))<<libc.Int32FromInt32(8) | uint32(*(*uint8)(__ccgo_ptr(src + 2)))<<libc.Int32FromInt32(16) | uint32(*(*uint8)(__ccgo_ptr(src + 3)))<<libc.Int32FromInt32(24)
}

func br_range_dec32le(tls *libc.TLS, v uintptr, num size_t, src uintptr) {
	var v1 size_t
	var v2 uintptr
	_, _ = v1, v2
	for {
		v1 = num
		num = num - 1
		if !(v1 > uint64(0)) {
			break
		}
		v2 = v
		v += 4
		*(*uint32_t)(__ccgo_ptr(v2)) = br_dec32le(tls, src)
		src = src + uintptr(4)
	}
}

func br_swap32(tls *libc.TLS, x uint32_t) (r uint32_t) {
	x = x&libc.Uint32FromInt32(0x00FF00FF)<<int32(8) | x>>libc.Int32FromInt32(8)&libc.Uint32FromInt32(0x00FF00FF)
	return x<<libc.Int32FromInt32(16) | x>>libc.Int32FromInt32(16)
}

func br_enc32le(tls *libc.TLS, dst unsafe.Pointer, x uint32_t) {
	*(*uint8)(dst) = uint8(x)
	*(*uint8)(unsafe.Add(dst, 1)) = uint8(x >> libc.Int32FromInt32(8))
	*(*uint8)(unsafe.Add(dst, 2)) = uint8(x >> libc.Int32FromInt32(16))
	*(*uint8)(unsafe.Add(dst, 3)) = uint8(x >> libc.Int32FromInt32(24))
}

func br_range_enc32le(tls *libc.TLS, dst unsafe.Pointer, v uintptr, num size_t) {
	var v1 size_t
	var v2 uintptr
	_, _ = v1, v2
	for {
		v1 = num
		num = num - 1
		if !(v1 > uint64(0)) {
			break
		}
		v2 = v
		v += 4
		br_enc32le(tls, dst, *(*uint32_t)(__ccgo_ptr(v2)))
		dst = unsafe.Add(dst, 4)
	}
}

func br_aes_ct64_bitslice_Sbox(tls *libc.TLS, q unsafe.Pointer) {
	var s0, s1, s2, s3, s4, s5, s6, s7, t0, t1, t10, t11, t12, t13, t14, t15, t16, t17, t18, t19, t2, t20, t21, t22, t23, t24, t25, t26, t27, t28, t29, t3, t30, t31, t32, t33, t34, t35, t36, t37, t38, t39, t4, t40, t41, t42, t43, t44, t45, t46, t47, t48, t49, t5, t50, t51, t52, t53, t54, t55, t56, t57, t58, t59, t6, t60, t61, t62, t63, t64, t65, t66, t67, t7, t8, t9, x0, x1, x2, x3, x4, x5, x6, x7, y1, y10, y11, y12, y13, y14, y15, y16, y17, y18, y19, y2, y20, y21, y3, y4, y5, y6, y7, y8, y9, z0, z1, z10, z11, z12, z13, z14, z15, z16, z17, z2, z3, z4, z5, z6, z7, z8, z9 uint64_t
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s0, s1, s2, s3, s4, s5, s6, s7, t0, t1, t10, t11, t12, t13, t14, t15, t16, t17, t18, t19, t2, t20, t21, t22, t23, t24, t25, t26, t27, t28, t29, t3, t30, t31, t32, t33, t34, t35, t36, t37, t38, t39, t4, t40, t41, t42, t43, t44, t45, t46, t47, t48, t49, t5, t50, t51, t52, t53, t54, t55, t56, t57, t58, t59, t6, t60, t61, t62, t63, t64, t65, t66, t67, t7, t8, t9, x0, x1, x2, x3, x4, x5, x6, x7, y1, y10, y11, y12, y13, y14, y15, y16, y17, y18, y19, y2, y20, y21, y3, y4, y5, y6, y7, y8, y9, z0, z1, z10, z11, z12, z13, z14, z15, z16, z17, z2, z3, z4, z5, z6, z7, z8, z9
	x0 = *(*uint64_t)(unsafe.Add(q, 56))
	x1 = *(*uint64_t)(unsafe.Add(q, 48))
	x2 = *(*uint64_t)(unsafe.Add(q, 40))
	x3 = *(*uint64_t)(unsafe.Add(q, 32))
	x4 = *(*uint64_t)(unsafe.Add(q, 24))
	x5 = *(*uint64_t)(unsafe.Add(q, 16))
	x6 = *(*uint64_t)(unsafe.Add(q, 8))
	x7 = *(*uint64_t)(q)
	/*
	 * Top linear transformation.
	 */
	y14 = x3 ^ x5
	y13 = x0 ^ x6
	y9 = x0 ^ x3
	y8 = x0 ^ x5
	t0 = x1 ^ x2
	y1 = t0 ^ x7
	y4 = y1 ^ x3
	y12 = y13 ^ y14
	y2 = y1 ^ x0
	y5 = y1 ^ x6
	y3 = y5 ^ y8
	t1 = x4 ^ y12
	y15 = t1 ^ x5
	y20 = t1 ^ x1
	y6 = y15 ^ x7
	y10 = y15 ^ t0
	y11 = y20 ^ y9
	y7 = x7 ^ y11
	y17 = y10 ^ y11
	y19 = y10 ^ y8
	y16 = t0 ^ y11
	y21 = y13 ^ y16
	y18 = x0 ^ y16
	/*
	 * Non-linear section.
	 */
	t2 = y12 & y15
	t3 = y3 & y6
	t4 = t3 ^ t2
	t5 = y4 & x7
	t6 = t5 ^ t2
	t7 = y13 & y16
	t8 = y5 & y1
	t9 = t8 ^ t7
	t10 = y2 & y7
	t11 = t10 ^ t7
	t12 = y9 & y11
	t13 = y14 & y17
	t14 = t13 ^ t12
	t15 = y8 & y10
	t16 = t15 ^ t12
	t17 = t4 ^ t14
	t18 = t6 ^ t16
	t19 = t9 ^ t14
	t20 = t11 ^ t16
	t21 = t17 ^ y20
	t22 = t18 ^ y19
	t23 = t19 ^ y21
	t24 = t20 ^ y18
	t25 = t21 ^ t22
	t26 = t21 & t23
	t27 = t24 ^ t26
	t28 = t25 & t27
	t29 = t28 ^ t22
	t30 = t23 ^ t24
	t31 = t22 ^ t26
	t32 = t31 & t30
	t33 = t32 ^ t24
	t34 = t23 ^ t33
	t35 = t27 ^ t33
	t36 = t24 & t35
	t37 = t36 ^ t34
	t38 = t27 ^ t36
	t39 = t29 & t38
	t40 = t25 ^ t39
	t41 = t40 ^ t37
	t42 = t29 ^ t33
	t43 = t29 ^ t40
	t44 = t33 ^ t37
	t45 = t42 ^ t41
	z0 = t44 & y15
	z1 = t37 & y6
	z2 = t33 & x7
	z3 = t43 & y16
	z4 = t40 & y1
	z5 = t29 & y7
	z6 = t42 & y11
	z7 = t45 & y17
	z8 = t41 & y10
	z9 = t44 & y12
	z10 = t37 & y3
	z11 = t33 & y4
	z12 = t43 & y13
	z13 = t40 & y5
	z14 = t29 & y2
	z15 = t42 & y9
	z16 = t45 & y14
	z17 = t41 & y8
	/*
	 * Bottom linear transformation.
	 */
	t46 = z15 ^ z16
	t47 = z10 ^ z11
	t48 = z5 ^ z13
	t49 = z9 ^ z10
	t50 = z2 ^ z12
	t51 = z2 ^ z5
	t52 = z7 ^ z8
	t53 = z0 ^ z3
	t54 = z6 ^ z7
	t55 = z16 ^ z17
	t56 = z12 ^ t48
	t57 = t50 ^ t53
	t58 = z4 ^ t46
	t59 = z3 ^ t54
	t60 = t46 ^ t57
	t61 = z14 ^ t57
	t62 = t52 ^ t58
	t63 = t49 ^ t58
	t64 = z4 ^ t59
	t65 = t61 ^ t62
	t66 = z1 ^ t63
	s0 = t59 ^ t63
	s6 = t56 ^ ^t62
	s7 = t48 ^ ^t60
	t67 = t64 ^ t65
	s3 = t53 ^ t66
	s4 = t51 ^ t66
	s5 = t47 ^ t65
	s1 = t64 ^ ^s3
	s2 = t55 ^ ^t67
	*(*uint64_t)(unsafe.Add(q, 56)) = s0
	*(*uint64_t)(unsafe.Add(q, 48)) = s1
	*(*uint64_t)(unsafe.Add(q, 40)) = s2
	*(*uint64_t)(unsafe.Add(q, 32)) = s3
	*(*uint64_t)(unsafe.Add(q, 24)) = s4
	*(*uint64_t)(unsafe.Add(q, 16)) = s5
	*(*uint64_t)(unsafe.Add(q, 8)) = s6
	*(*uint64_t)(q) = s7
}

func br_aes_ct64_ortho(tls *libc.TLS, q unsafe.Pointer) {
	var a, a1, a10, a11, a2, a3, a4, a5, a6, a7, a8, a9, b, b1, b10, b11, b2, b3, b4, b5, b6, b7, b8, b9 uint64_t
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, a1, a10, a11, a2, a3, a4, a5, a6, a7, a8, a9, b, b1, b10, b11, b2, b3, b4, b5, b6, b7, b8, b9
	a = *(*uint64_t)(q)
	b = *(*uint64_t)(unsafe.Add(q, 8))
	*(*uint64_t)(q) = a&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555)) | b&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555))<<int32(1)
	*(*uint64_t)(unsafe.Add(q, 8)) = a&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)>>int32(1) | b&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)
	a1 = *(*uint64_t)(unsafe.Add(q, 16))
	b1 = *(*uint64_t)(unsafe.Add(q, 24))
	*(*uint64_t)(unsafe.Add(q, 16)) = a1&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555)) | b1&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555))<<int32(1)
	*(*uint64_t)(unsafe.Add(q, 24)) = a1&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)>>int32(1) | b1&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)
	a2 = *(*uint64_t)(unsafe.Add(q, 32))
	b2 = *(*uint64_t)(unsafe.Add(q, 40))
	*(*uint64_t)(unsafe.Add(q, 32)) = a2&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555)) | b2&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555))<<int32(1)
	*(*uint64_t)(unsafe.Add(q, 40)) = a2&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)>>int32(1) | b2&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)
	a3 = *(*uint64_t)(unsafe.Add(q, 48))
	b3 = *(*uint64_t)(unsafe.Add(q, 56))
	*(*uint64_t)(unsafe.Add(q, 48)) = a3&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555)) | b3&libc.Uint64FromInt64(libc.Int64FromInt64(0x5555555555555555))<<int32(1)
	*(*uint64_t)(unsafe.Add(q, 56)) = a3&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)>>int32(1) | b3&libc.Uint64FromUint64(0xAAAAAAAAAAAAAAAA)
	a4 = *(*uint64_t)(q)
	b4 = *(*uint64_t)(unsafe.Add(q, 16))
	*(*uint64_t)(q) = a4&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333)) | b4&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333))<<int32(2)
	*(*uint64_t)(unsafe.Add(q, 16)) = a4&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)>>int32(2) | b4&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)
	a5 = *(*uint64_t)(unsafe.Add(q, 8))
	b5 = *(*uint64_t)(unsafe.Add(q, 24))
	*(*uint64_t)(unsafe.Add(q, 8)) = a5&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333)) | b5&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333))<<int32(2)
	*(*uint64_t)(unsafe.Add(q, 24)) = a5&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)>>int32(2) | b5&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)
	a6 = *(*uint64_t)(unsafe.Add(q, 32))
	b6 = *(*uint64_t)(unsafe.Add(q, 48))
	*(*uint64_t)(unsafe.Add(q, 32)) = a6&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333)) | b6&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333))<<int32(2)
	*(*uint64_t)(unsafe.Add(q, 48)) = a6&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)>>int32(2) | b6&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)
	a7 = *(*uint64_t)(unsafe.Add(q, 40))
	b7 = *(*uint64_t)(unsafe.Add(q, 56))
	*(*uint64_t)(unsafe.Add(q, 40)) = a7&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333)) | b7&libc.Uint64FromInt64(libc.Int64FromInt64(0x3333333333333333))<<int32(2)
	*(*uint64_t)(unsafe.Add(q, 56)) = a7&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)>>int32(2) | b7&libc.Uint64FromUint64(0xCCCCCCCCCCCCCCCC)
	a8 = *(*uint64_t)(q)
	b8 = *(*uint64_t)(unsafe.Add(q, 32))
	*(*uint64_t)(q) = a8&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F)) | b8&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F))<<int32(4)
	*(*uint64_t)(unsafe.Add(q, 32)) = a8&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)>>int32(4) | b8&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)
	a9 = *(*uint64_t)(unsafe.Add(q, 8))
	b9 = *(*uint64_t)(unsafe.Add(q, 40))
	*(*uint64_t)(unsafe.Add(q, 8)) = a9&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F)) | b9&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F))<<int32(4)
	*(*uint64_t)(unsafe.Add(q, 40)) = a9&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)>>int32(4) | b9&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)
	a10 = *(*uint64_t)(unsafe.Add(q, 16))
	b10 = *(*uint64_t)(unsafe.Add(q, 48))
	*(*uint64_t)(unsafe.Add(q, 16)) = a10&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F)) | b10&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F))<<int32(4)
	*(*uint64_t)(unsafe.Add(q, 48)) = a10&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)>>int32(4) | b10&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)
	a11 = *(*uint64_t)(unsafe.Add(q, 24))
	b11 = *(*uint64_t)(unsafe.Add(q, 56))
	*(*uint64_t)(unsafe.Add(q, 24)) = a11&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F)) | b11&libc.Uint64FromInt64(libc.Int64FromInt64(0x0F0F0F0F0F0F0F0F))<<int32(4)
	*(*uint64_t)(unsafe.Add(q, 56)) = a11&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)>>int32(4) | b11&libc.Uint64FromUint64(0xF0F0F0F0F0F0F0F0)
}

func br_aes_ct64_interleave_in(tls *libc.TLS, q0 unsafe.Pointer, q1 unsafe.Pointer, w uintptr) {
	var x0, x1, x2, x3 uint64_t
	_, _, _, _ = x0, x1, x2, x3
	x0 = uint64(*(*uint32_t)(__ccgo_ptr(w)))
	x1 = uint64(*(*uint32_t)(__ccgo_ptr(w + 1*4)))
	x2 = uint64(*(*uint32_t)(__ccgo_ptr(w + 2*4)))
	x3 = uint64(*(*uint32_t)(__ccgo_ptr(w + 3*4)))
	x0 = x0 | x0<<libc.Int32FromInt32(16)
	x1 = x1 | x1<<libc.Int32FromInt32(16)
	x2 = x2 | x2<<libc.Int32FromInt32(16)
	x3 = x3 | x3<<libc.Int32FromInt32(16)
	x0 = x0 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	x1 = x1 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	x2 = x2 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	x3 = x3 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	x0 = x0 | x0<<libc.Int32FromInt32(8)
	x1 = x1 | x1<<libc.Int32FromInt32(8)
	x2 = x2 | x2<<libc.Int32FromInt32(8)
	x3 = x3 | x3<<libc.Int32FromInt32(8)
	x0 = x0 & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	x1 = x1 & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	x2 = x2 & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	x3 = x3 & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	*(*uint64_t)(q0) = x0 | x2<<libc.Int32FromInt32(8)
	*(*uint64_t)(q1) = x1 | x3<<libc.Int32FromInt32(8)
}

func br_aes_ct64_interleave_out(tls *libc.TLS, w uintptr, q0 uint64_t, q1 uint64_t) {
	var x0, x1, x2, x3 uint64_t
	_, _, _, _ = x0, x1, x2, x3
	x0 = q0 & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	x1 = q1 & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	x2 = q0 >> libc.Int32FromInt32(8) & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	x3 = q1 >> libc.Int32FromInt32(8) & libc.Uint64FromInt64(0x00FF00FF00FF00FF)
	x0 = x0 | x0>>libc.Int32FromInt32(8)
	x1 = x1 | x1>>libc.Int32FromInt32(8)
	x2 = x2 | x2>>libc.Int32FromInt32(8)
	x3 = x3 | x3>>libc.Int32FromInt32(8)
	x0 = x0 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	x1 = x1 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	x2 = x2 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	x3 = x3 & libc.Uint64FromInt64(0x0000FFFF0000FFFF)
	*(*uint32_t)(__ccgo_ptr(w)) = uint32(x0) | uint32(x0>>libc.Int32FromInt32(16))
	*(*uint32_t)(__ccgo_ptr(w + 1*4)) = uint32(x1) | uint32(x1>>libc.Int32FromInt32(16))
	*(*uint32_t)(__ccgo_ptr(w + 2*4)) = uint32(x2) | uint32(x2>>libc.Int32FromInt32(16))
	*(*uint32_t)(__ccgo_ptr(w + 3*4)) = uint32(x3) | uint32(x3>>libc.Int32FromInt32(16))
}

var Rcon = [10]uint8{
	0: uint8(0x01),
	1: uint8(0x02),
	2: uint8(0x04),
	3: uint8(0x08),
	4: uint8(0x10),
	5: uint8(0x20),
	6: uint8(0x40),
	7: uint8(0x80),
	8: uint8(0x1B),
	9: uint8(0x36),
}

func sub_word(tls *libc.TLS, x uint32_t) (r uint32_t) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var _ /* q at bp+0 */ [8]uint64_t
	libc.Xmemset(tls, bp, 0, uint64(64))
	(*(*[8]uint64_t)(__ccgo_ptr(bp)))[0] = uint64(x)
	br_aes_ct64_ortho(tls, __ccgo_ptr(bp))
	br_aes_ct64_bitslice_Sbox(tls, __ccgo_ptr(bp))
	br_aes_ct64_ortho(tls, __ccgo_ptr(bp))
	return uint32((*(*[8]uint64_t)(__ccgo_ptr(bp)))[0])
}

func br_aes_ct64_keysched(tls *libc.TLS, comp_skey unsafe.Pointer, key uintptr, key_len uint32) {
	bp := tls.Alloc(240)
	defer tls.Free(240)
	var i, j, k, nk, nkf, nrounds, v2 uint32
	var q [8]uint64_t
	var tmp uint32_t
	var _ /* skey at bp+0 */ [60]uint32_t
	_, _, _, _, _, _, _, _, _ = i, j, k, nk, nkf, nrounds, q, tmp, v2
	nrounds = uint32(10) + (key_len-uint32(16))>>int32(2)
	nk = key_len >> int32(2)
	nkf = (nrounds + uint32(1)) << int32(2)
	br_range_dec32le(tls, bp, uint64(key_len>>libc.Int32FromInt32(2)), key)
	tmp = (*(*[60]uint32_t)(__ccgo_ptr(bp)))[key_len>>int32(2)-uint32(1)]
	i = nk
	j = uint32(0)
	k = libc.Uint32FromInt32(0)
	for {
		if !(i < nkf) {
			break
		}
		if j == uint32(0) {
			tmp = tmp<<libc.Int32FromInt32(24) | tmp>>libc.Int32FromInt32(8)
			tmp = sub_word(tls, tmp) ^ uint32(Rcon[k])
		} else {
			if nk > uint32(6) && j == uint32(4) {
				tmp = sub_word(tls, tmp)
			}
		}
		tmp = tmp ^ (*(*[60]uint32_t)(__ccgo_ptr(bp)))[i-nk]
		(*(*[60]uint32_t)(__ccgo_ptr(bp)))[i] = tmp
		j = j + 1
		v2 = j
		if v2 == nk {
			j = uint32(0)
			k = k + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	i = uint32(0)
	j = libc.Uint32FromInt32(0)
	for {
		if !(i < nkf) {
			break
		}
		br_aes_ct64_interleave_in(tls, unsafe.Pointer(&q), unsafe.Add(unsafe.Pointer(&q), 32), bp+uintptr(i)*4)
		q[int32(1)] = q[0]
		q[int32(2)] = q[0]
		q[int32(3)] = q[0]
		q[int32(5)] = q[int32(4)]
		q[int32(6)] = q[int32(4)]
		q[int32(7)] = q[int32(4)]
		br_aes_ct64_ortho(tls, unsafe.Pointer(&q))
		*(*uint64_t)(unsafe.Add(comp_skey, uintptr(j+uint32(0))*8)) = q[0]&libc.Uint64FromInt64(0x1111111111111111) | q[int32(1)]&libc.Uint64FromInt64(0x2222222222222222) | q[int32(2)]&libc.Uint64FromInt64(0x4444444444444444) | q[int32(3)]&libc.Uint64FromUint64(0x8888888888888888)
		*(*uint64_t)(unsafe.Add(comp_skey, uintptr(j+uint32(1))*8)) = q[int32(4)]&libc.Uint64FromInt64(0x1111111111111111) | q[int32(5)]&libc.Uint64FromInt64(0x2222222222222222) | q[int32(6)]&libc.Uint64FromInt64(0x4444444444444444) | q[int32(7)]&libc.Uint64FromUint64(0x8888888888888888)
		goto _3
	_3:
		;
		i = i + uint32(4)
		j = j + uint32(2)
	}
}

func br_aes_ct64_skey_expand(tls *libc.TLS, skey uintptr, comp_skey unsafe.Pointer, nrounds uint32) {
	var n, u, v uint32
	var x0, x1, x2, x3, v2, v3, v4 uint64_t
	_, _, _, _, _, _, _, _, _, _ = n, u, v, x0, x1, x2, x3, v2, v3, v4
	n = (nrounds + uint32(1)) << int32(1)
	u = uint32(0)
	v = libc.Uint32FromInt32(0)
	for {
		if !(u < n) {
			break
		}
		v4 = *(*uint64_t)(unsafe.Add(comp_skey, uintptr(u)*8))
		x3 = v4
		v3 = v4
		x2 = v3
		v2 = v3
		x1 = v2
		x0 = v2
		x0 = x0 & libc.Uint64FromInt64(0x1111111111111111)
		x1 = x1 & libc.Uint64FromInt64(0x2222222222222222)
		x2 = x2 & libc.Uint64FromInt64(0x4444444444444444)
		x3 = x3 & libc.Uint64FromUint64(0x8888888888888888)
		x1 = x1 >> uint64(1)
		x2 = x2 >> uint64(2)
		x3 = x3 >> uint64(3)
		*(*uint64_t)(__ccgo_ptr(skey + uintptr(v+uint32(0))*8)) = x0<<libc.Int32FromInt32(4) - x0
		*(*uint64_t)(__ccgo_ptr(skey + uintptr(v+uint32(1))*8)) = x1<<libc.Int32FromInt32(4) - x1
		*(*uint64_t)(__ccgo_ptr(skey + uintptr(v+uint32(2))*8)) = x2<<libc.Int32FromInt32(4) - x2
		*(*uint64_t)(__ccgo_ptr(skey + uintptr(v+uint32(3))*8)) = x3<<libc.Int32FromInt32(4) - x3
		goto _1
	_1:
		;
		u = u + 1
		v = v + uint32(4)
	}
}

func add_round_key(tls *libc.TLS, q unsafe.Pointer, sk uintptr) {
	*(*uint64_t)(q) ^= *(*uint64_t)(__ccgo_ptr(sk))
	*(*uint64_t)(unsafe.Add(q, 8)) ^= *(*uint64_t)(__ccgo_ptr(sk + 1*8))
	*(*uint64_t)(unsafe.Add(q, 16)) ^= *(*uint64_t)(__ccgo_ptr(sk + 2*8))
	*(*uint64_t)(unsafe.Add(q, 24)) ^= *(*uint64_t)(__ccgo_ptr(sk + 3*8))
	*(*uint64_t)(unsafe.Add(q, 32)) ^= *(*uint64_t)(__ccgo_ptr(sk + 4*8))
	*(*uint64_t)(unsafe.Add(q, 40)) ^= *(*uint64_t)(__ccgo_ptr(sk + 5*8))
	*(*uint64_t)(unsafe.Add(q, 48)) ^= *(*uint64_t)(__ccgo_ptr(sk + 6*8))
	*(*uint64_t)(unsafe.Add(q, 56)) ^= *(*uint64_t)(__ccgo_ptr(sk + 7*8))
}

func shift_rows(tls *libc.TLS, q unsafe.Pointer) {
	var i int32
	var x uint64_t
	_, _ = i, x
	i = 0
	for {
		if !(i < int32(8)) {
			break
		}
		x = *(*uint64_t)(unsafe.Add(q, uintptr(i)*8))
		*(*uint64_t)(unsafe.Add(q, uintptr(i)*8)) = x&libc.Uint64FromInt32(0x000000000000FFFF) | x&libc.Uint64FromUint32(0x00000000FFF00000)>>int32(4) | x&libc.Uint64FromInt32(0x00000000000F0000)<<int32(12) | x&libc.Uint64FromInt64(0x0000FF0000000000)>>int32(8) | x&libc.Uint64FromInt64(0x000000FF00000000)<<int32(8) | x&libc.Uint64FromUint64(0xF000000000000000)>>int32(12) | x&libc.Uint64FromInt64(0x0FFF000000000000)<<int32(4)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func rotr32(tls *libc.TLS, x uint64_t) (r uint64_t) {
	return x<<libc.Int32FromInt32(32) | x>>libc.Int32FromInt32(32)
}

func mix_columns(tls *libc.TLS, q unsafe.Pointer) {
	var q0, q1, q2, q3, q4, q5, q6, q7, r0, r1, r2, r3, r4, r5, r6, r7 uint64_t
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = q0, q1, q2, q3, q4, q5, q6, q7, r0, r1, r2, r3, r4, r5, r6, r7
	q0 = *(*uint64_t)(q)
	q1 = *(*uint64_t)(unsafe.Add(q, 8))
	q2 = *(*uint64_t)(unsafe.Add(q, 16))
	q3 = *(*uint64_t)(unsafe.Add(q, 24))
	q4 = *(*uint64_t)(unsafe.Add(q, 32))
	q5 = *(*uint64_t)(unsafe.Add(q, 40))
	q6 = *(*uint64_t)(unsafe.Add(q, 48))
	q7 = *(*uint64_t)(unsafe.Add(q, 56))
	r0 = q0>>libc.Int32FromInt32(16) | q0<<libc.Int32FromInt32(48)
	r1 = q1>>libc.Int32FromInt32(16) | q1<<libc.Int32FromInt32(48)
	r2 = q2>>libc.Int32FromInt32(16) | q2<<libc.Int32FromInt32(48)
	r3 = q3>>libc.Int32FromInt32(16) | q3<<libc.Int32FromInt32(48)
	r4 = q4>>libc.Int32FromInt32(16) | q4<<libc.Int32FromInt32(48)
	r5 = q5>>libc.Int32FromInt32(16) | q5<<libc.Int32FromInt32(48)
	r6 = q6>>libc.Int32FromInt32(16) | q6<<libc.Int32FromInt32(48)
	r7 = q7>>libc.Int32FromInt32(16) | q7<<libc.Int32FromInt32(48)
	*(*uint64_t)(q) = q7 ^ r7 ^ r0 ^ rotr32(tls, q0^r0)
	*(*uint64_t)(unsafe.Add(q, 8)) = q0 ^ r0 ^ q7 ^ r7 ^ r1 ^ rotr32(tls, q1^r1)
	*(*uint64_t)(unsafe.Add(q, 16)) = q1 ^ r1 ^ r2 ^ rotr32(tls, q2^r2)
	*(*uint64_t)(unsafe.Add(q, 24)) = q2 ^ r2 ^ q7 ^ r7 ^ r3 ^ rotr32(tls, q3^r3)
	*(*uint64_t)(unsafe.Add(q, 32)) = q3 ^ r3 ^ q7 ^ r7 ^ r4 ^ rotr32(tls, q4^r4)
	*(*uint64_t)(unsafe.Add(q, 40)) = q4 ^ r4 ^ r5 ^ rotr32(tls, q5^r5)
	*(*uint64_t)(unsafe.Add(q, 48)) = q5 ^ r5 ^ r6 ^ rotr32(tls, q6^r6)
	*(*uint64_t)(unsafe.Add(q, 56)) = q6 ^ r6 ^ r7 ^ rotr32(tls, q7^r7)
}

func inc4_be(tls *libc.TLS, x uintptr) {
	var t uint32_t
	_ = t
	t = br_swap32(tls, *(*uint32_t)(__ccgo_ptr(x))) + uint32(4)
	*(*uint32_t)(__ccgo_ptr(x)) = br_swap32(tls, t)
}

func aes_ecb4x(tls *libc.TLS, out unsafe.Pointer, ivw uintptr, sk_exp uintptr, nrounds uint32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var i uint32
	var _ /* q at bp+64 */ [8]uint64_t
	var _ /* w at bp+0 */ [16]uint32_t
	_ = i
	libc.Xmemcpy(tls, bp, ivw, uint64(64))
	i = uint32(0)
	for {
		if !(i < uint32(4)) {
			break
		}
		br_aes_ct64_interleave_in(tls, unsafe.Pointer(bp+64+uintptr(i)*8), unsafe.Pointer(bp+64+uintptr(i+uint32(4))*8), bp+uintptr(i<<libc.Int32FromInt32(2))*4)
		goto _1
	_1:
		;
		i = i + 1
	}
	br_aes_ct64_ortho(tls, __ccgo_ptr(bp+64))
	add_round_key(tls, __ccgo_ptr(bp+64), sk_exp)
	i = uint32(1)
	for {
		if !(i < nrounds) {
			break
		}
		br_aes_ct64_bitslice_Sbox(tls, __ccgo_ptr(bp+64))
		shift_rows(tls, __ccgo_ptr(bp+64))
		mix_columns(tls, __ccgo_ptr(bp+64))
		add_round_key(tls, __ccgo_ptr(bp+64), sk_exp+uintptr(i<<libc.Int32FromInt32(3))*8)
		goto _2
	_2:
		;
		i = i + 1
	}
	br_aes_ct64_bitslice_Sbox(tls, __ccgo_ptr(bp+64))
	shift_rows(tls, __ccgo_ptr(bp+64))
	add_round_key(tls, __ccgo_ptr(bp+64), sk_exp+uintptr(uint32(8)*nrounds)*8)
	br_aes_ct64_ortho(tls, __ccgo_ptr(bp+64))
	i = uint32(0)
	for {
		if !(i < uint32(4)) {
			break
		}
		br_aes_ct64_interleave_out(tls, bp+uintptr(i<<libc.Int32FromInt32(2))*4, (*(*[8]uint64_t)(__ccgo_ptr(bp + 64)))[i], (*(*[8]uint64_t)(__ccgo_ptr(bp + 64)))[i+uint32(4)])
		goto _3
	_3:
		;
		i = i + 1
	}
	br_range_enc32le(tls, out, bp, uint64(16))
}

func aes_ctr4x(tls *libc.TLS, out unsafe.Pointer, ivw uintptr, sk_exp uintptr, nrounds uint32) {
	aes_ecb4x(tls, out, ivw, sk_exp, nrounds)
	/* Increase counter for next 4 blocks */
	inc4_be(tls, ivw+uintptr(3)*4)
	inc4_be(tls, ivw+uintptr(7)*4)
	inc4_be(tls, ivw+uintptr(11)*4)
	inc4_be(tls, ivw+uintptr(15)*4)
}

func aes_ecb(tls *libc.TLS, out uintptr, in uintptr, nblocks size_t, rkeys uintptr, nrounds uint32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var _ /* blocks at bp+0 */ [16]uint32_t
	var _ /* t at bp+64 */ [64]uint8
	for nblocks >= uint64(4) {
		br_range_dec32le(tls, bp, uint64(16), in)
		aes_ecb4x(tls, unsafe.Pointer(out), bp, rkeys, nrounds)
		nblocks = nblocks - uint64(4)
		in = in + uintptr(64)
		out = out + uintptr(64)
	}
	if nblocks != 0 {
		br_range_dec32le(tls, bp, nblocks*uint64(4), in)
		aes_ecb4x(tls, __ccgo_ptr(bp+64), bp, rkeys, nrounds)
		libc.Xmemcpy(tls, out, bp+64, nblocks*uint64(16))
	}
}

func aes_ctr(tls *libc.TLS, out uintptr, outlen size_t, iv uintptr, rkeys uintptr, nrounds uint32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var cc uint32_t
	var i size_t
	var tmp [64]uint8
	var _ /* ivw at bp+0 */ [16]uint32_t
	_, _, _ = cc, i, tmp
	cc = uint32(0)
	br_range_dec32le(tls, bp, uint64(3), iv)
	libc.Xmemcpy(tls, bp+uintptr(4)*4, bp, libc.Uint64FromInt32(3)*libc.Uint64FromInt64(4))
	libc.Xmemcpy(tls, bp+uintptr(8)*4, bp, libc.Uint64FromInt32(3)*libc.Uint64FromInt64(4))
	libc.Xmemcpy(tls, bp+uintptr(12)*4, bp, libc.Uint64FromInt32(3)*libc.Uint64FromInt64(4))
	(*(*[16]uint32_t)(__ccgo_ptr(bp)))[int32(3)] = br_swap32(tls, cc)
	(*(*[16]uint32_t)(__ccgo_ptr(bp)))[int32(7)] = br_swap32(tls, cc+uint32(1))
	(*(*[16]uint32_t)(__ccgo_ptr(bp)))[int32(11)] = br_swap32(tls, cc+uint32(2))
	(*(*[16]uint32_t)(__ccgo_ptr(bp)))[int32(15)] = br_swap32(tls, cc+uint32(3))
	for outlen > uint64(64) {
		aes_ctr4x(tls, unsafe.Pointer(out), bp, rkeys, nrounds)
		out = out + uintptr(64)
		outlen = outlen - uint64(64)
	}
	if outlen > uint64(0) {
		aes_ctr4x(tls, unsafe.Pointer(&tmp), bp, rkeys, nrounds)
		i = uint64(0)
		for {
			if !(i < outlen) {
				break
			}
			*(*uint8)(__ccgo_ptr(out + uintptr(i))) = tmp[i]
			goto _1
		_1:
			;
			i = i + 1
		}
	}
}

func aes128_ecb_keyexp(tls *libc.TLS, r uintptr, key uintptr) {
	var skey [22]uint64_t
	_ = skey
	(*aes128ctx)(unsafe.Pointer(r)).Fsk_exp = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(PQC_AES128_STATESIZE))
	if (*aes128ctx)(unsafe.Pointer(r)).Fsk_exp == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	br_aes_ct64_keysched(tls, unsafe.Pointer(&skey), key, uint32(16))
	br_aes_ct64_skey_expand(tls, (*aes128ctx)(unsafe.Pointer(r)).Fsk_exp, unsafe.Pointer(&skey), uint32(10))
}

func aes128_ctr_keyexp(tls *libc.TLS, r uintptr, key uintptr) {
	aes128_ecb_keyexp(tls, r, key)
}

func aes192_ecb_keyexp(tls *libc.TLS, r uintptr, key uintptr) {
	var skey [26]uint64_t
	_ = skey
	(*aes192ctx)(unsafe.Pointer(r)).Fsk_exp = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(PQC_AES192_STATESIZE))
	if (*aes192ctx)(unsafe.Pointer(r)).Fsk_exp == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	br_aes_ct64_keysched(tls, unsafe.Pointer(&skey), key, uint32(24))
	br_aes_ct64_skey_expand(tls, (*aes192ctx)(unsafe.Pointer(r)).Fsk_exp, unsafe.Pointer(&skey), uint32(12))
}

func aes192_ctr_keyexp(tls *libc.TLS, r uintptr, key uintptr) {
	aes192_ecb_keyexp(tls, r, key)
}

func aes256_ecb_keyexp(tls *libc.TLS, r uintptr, key uintptr) {
	var skey [30]uint64_t
	_ = skey
	(*aes256ctx)(unsafe.Pointer(r)).Fsk_exp = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(PQC_AES256_STATESIZE))
	if (*aes256ctx)(unsafe.Pointer(r)).Fsk_exp == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	br_aes_ct64_keysched(tls, unsafe.Pointer(&skey), key, uint32(32))
	br_aes_ct64_skey_expand(tls, (*aes256ctx)(unsafe.Pointer(r)).Fsk_exp, unsafe.Pointer(&skey), uint32(14))
}

func aes256_ctr_keyexp(tls *libc.TLS, r uintptr, key uintptr) {
	aes256_ecb_keyexp(tls, r, key)
}

func aes128_ecb(tls *libc.TLS, out uintptr, in uintptr, nblocks size_t, ctx uintptr) {
	aes_ecb(tls, out, in, nblocks, (*aes128ctx)(unsafe.Pointer(ctx)).Fsk_exp, uint32(10))
}

func aes128_ctr(tls *libc.TLS, out uintptr, outlen size_t, iv uintptr, ctx uintptr) {
	aes_ctr(tls, out, outlen, iv, (*aes128ctx)(unsafe.Pointer(ctx)).Fsk_exp, uint32(10))
}

func aes192_ecb(tls *libc.TLS, out uintptr, in uintptr, nblocks size_t, ctx uintptr) {
	aes_ecb(tls, out, in, nblocks, (*aes192ctx)(unsafe.Pointer(ctx)).Fsk_exp, uint32(12))
}

func aes192_ctr(tls *libc.TLS, out uintptr, outlen size_t, iv uintptr, ctx uintptr) {
	aes_ctr(tls, out, outlen, iv, (*aes192ctx)(unsafe.Pointer(ctx)).Fsk_exp, uint32(12))
}

func aes256_ecb(tls *libc.TLS, out uintptr, in uintptr, nblocks size_t, ctx uintptr) {
	aes_ecb(tls, out, in, nblocks, (*aes256ctx)(unsafe.Pointer(ctx)).Fsk_exp, uint32(14))
}

func aes256_ctr(tls *libc.TLS, out uintptr, outlen size_t, iv uintptr, ctx uintptr) {
	aes_ctr(tls, out, outlen, iv, (*aes256ctx)(unsafe.Pointer(ctx)).Fsk_exp, uint32(14))
}

func aes128_ctx_release(tls *libc.TLS, r uintptr) {
	libc.Xfree(tls, (*aes128ctx)(unsafe.Pointer(r)).Fsk_exp)
}

func aes192_ctx_release(tls *libc.TLS, r uintptr) {
	libc.Xfree(tls, (*aes192ctx)(unsafe.Pointer(r)).Fsk_exp)
}

func aes256_ctx_release(tls *libc.TLS, r uintptr) {
	libc.Xfree(tls, (*aes256ctx)(unsafe.Pointer(r)).Fsk_exp)
}

type max_align_t = struct {
	F__ll int64
	F__ld float64
}

type ptrdiff_t = int64

func PQCLEAN_MCELIECE460896_VEC_aes256ctr(tls *libc.TLS, out uintptr, outlen size_t, nonce uintptr, key uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* state at bp+0 */ aes256ctx
	aes256_ctr_keyexp(tls, bp, key)
	aes256_ctr(tls, out, outlen, nonce, bp)
	aes256_ctx_release(tls, bp)
}

const GFBITS = 13
const SYS_N = 4608
const SYS_T = 96

type vec = uint64

// C documentation
//
//	/* middle layers of the benes network */
func layer_in(tls *libc.TLS, data unsafe.Pointer, bits uintptr, lgs int32) {
	var d uint64_t
	var i, j, s int32
	var v3 uintptr
	_, _, _, _, _ = d, i, j, s, v3
	s = int32(1) << lgs
	i = 0
	for {
		if !(i < int32(64)) {
			break
		}
		j = i
		for {
			if !(j < i+s) {
				break
			}
			d = *(*uint64_t)(unsafe.Add(data, uintptr(j+0)*8)) ^ *(*uint64_t)(unsafe.Add(data, uintptr(j+s)*8))
			v3 = bits
			bits += 8
			d = d & *(*uint64_t)(__ccgo_ptr(v3))
			*(*uint64_t)(unsafe.Add(data, uintptr(j+0)*8)) ^= d
			*(*uint64_t)(unsafe.Add(data, uintptr(j+s)*8)) ^= d
			d = *(*uint64_t)(unsafe.Add(unsafe.Add(data, 512), uintptr(j+0)*8)) ^ *(*uint64_t)(unsafe.Add(unsafe.Add(data, 512), uintptr(j+s)*8))
			v3 = bits
			bits += 8
			d = d & *(*uint64_t)(__ccgo_ptr(v3))
			*(*uint64_t)(unsafe.Add(unsafe.Add(data, 512), uintptr(j+0)*8)) ^= d
			*(*uint64_t)(unsafe.Add(unsafe.Add(data, 512), uintptr(j+s)*8)) ^= d
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + s*int32(2)
	}
}

// C documentation
//
//	/* first and last layers of the benes network */
func layer_ex(tls *libc.TLS, data unsafe.Pointer, bits uintptr, lgs int32) {
	var d uint64_t
	var i, j, s int32
	var v3 uintptr
	_, _, _, _, _ = d, i, j, s, v3
	s = int32(1) << lgs
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		j = i
		for {
			if !(j < i+s) {
				break
			}
			d = *(*uint64_t)(unsafe.Add(data, uintptr(j+0)*8)) ^ *(*uint64_t)(unsafe.Add(data, uintptr(j+s)*8))
			v3 = bits
			bits += 8
			d = d & *(*uint64_t)(__ccgo_ptr(v3))
			*(*uint64_t)(unsafe.Add(data, uintptr(j+0)*8)) ^= d
			*(*uint64_t)(unsafe.Add(data, uintptr(j+s)*8)) ^= d
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + s*int32(2)
	}
}

// C documentation
//
//	/* input: r, sequence of bits to be permuted */
//	/*        bits, condition bits of the Benes network */
//	/*        rev, 0 for normal application; !0 for inverse */
//	/* output: r, permuted bits */
func PQCLEAN_MCELIECE460896_VEC_benes(tls *libc.TLS, r uintptr, bits uintptr, rev int32) {
	bp := tls.Alloc(3072)
	defer tls.Free(3072)
	var bits_ptr uintptr
	var i, inc, iter int32
	var _ /* b_int_h at bp+2560 */ [64]uint64_t
	var _ /* b_int_v at bp+2048 */ [64]uint64_t
	var _ /* r_int_h at bp+1024 */ [2][64]uint64_t
	var _ /* r_int_v at bp+0 */ [2][64]uint64_t
	_, _, _, _ = bits_ptr, i, inc, iter
	//
	if rev != 0 {
		bits_ptr = bits + uintptr(12288)
		inc = -int32(1024)
	} else {
		bits_ptr = bits
		inc = 0
	}
	i = 0
	for {
		if !(i < int32(64)) {
			break
		}
		*(*uint64_t)(__ccgo_ptr(bp + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(r + uintptr(i*int32(2)+0)*8))
		*(*uint64_t)(__ccgo_ptr(bp + 1*512 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(r + uintptr(i*int32(2)+int32(1))*8))
		goto _1
	_1:
		;
		i = i + 1
	}
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1024, bp)
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1024+1*512, bp+1*512)
	iter = 0
	for {
		if !(iter <= int32(6)) {
			break
		}
		i = 0
		for {
			if !(i < int32(64)) {
				break
			}
			(*(*[64]uint64_t)(__ccgo_ptr(bp + 2048)))[i] = PQCLEAN_MCELIECE460896_VEC_load8(tls, bits_ptr)
			bits_ptr = bits_ptr + uintptr(8)
			goto _3
		_3:
			;
			i = i + 1
		}
		bits_ptr = bits_ptr + uintptr(inc)
		PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+2560, bp+2048)
		layer_ex(tls, __ccgo_ptr(bp+1024), bp+2560, iter)
		goto _2
	_2:
		;
		iter = iter + 1
	}
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp, bp+1024)
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1*512, bp+1024+1*512)
	iter = 0
	for {
		if !(iter <= int32(5)) {
			break
		}
		i = 0
		for {
			if !(i < int32(64)) {
				break
			}
			(*(*[64]uint64_t)(__ccgo_ptr(bp + 2048)))[i] = PQCLEAN_MCELIECE460896_VEC_load8(tls, bits_ptr)
			bits_ptr = bits_ptr + uintptr(8)
			goto _5
		_5:
			;
			i = i + 1
		}
		bits_ptr = bits_ptr + uintptr(inc)
		layer_in(tls, __ccgo_ptr(bp), bp+2048, iter)
		goto _4
	_4:
		;
		iter = iter + 1
	}
	iter = int32(4)
	for {
		if !(iter >= 0) {
			break
		}
		i = 0
		for {
			if !(i < int32(64)) {
				break
			}
			(*(*[64]uint64_t)(__ccgo_ptr(bp + 2048)))[i] = PQCLEAN_MCELIECE460896_VEC_load8(tls, bits_ptr)
			bits_ptr = bits_ptr + uintptr(8)
			goto _7
		_7:
			;
			i = i + 1
		}
		bits_ptr = bits_ptr + uintptr(inc)
		layer_in(tls, __ccgo_ptr(bp), bp+2048, iter)
		goto _6
	_6:
		;
		iter = iter - 1
	}
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1024, bp)
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1024+1*512, bp+1*512)
	iter = int32(6)
	for {
		if !(iter >= 0) {
			break
		}
		i = 0
		for {
			if !(i < int32(64)) {
				break
			}
			(*(*[64]uint64_t)(__ccgo_ptr(bp + 2048)))[i] = PQCLEAN_MCELIECE460896_VEC_load8(tls, bits_ptr)
			bits_ptr = bits_ptr + uintptr(8)
			goto _9
		_9:
			;
			i = i + 1
		}
		bits_ptr = bits_ptr + uintptr(inc)
		PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+2560, bp+2048)
		layer_ex(tls, __ccgo_ptr(bp+1024), bp+2560, iter)
		goto _8
	_8:
		;
		iter = iter - 1
	}
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp, bp+1024)
	PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1*512, bp+1024+1*512)
	i = 0
	for {
		if !(i < int32(64)) {
			break
		}
		*(*vec)(__ccgo_ptr(r + uintptr(i*int32(2)+0)*8)) = *(*uint64_t)(__ccgo_ptr(bp + uintptr(i)*8))
		*(*vec)(__ccgo_ptr(r + uintptr(i*int32(2)+int32(1))*8)) = *(*uint64_t)(__ccgo_ptr(bp + 1*512 + uintptr(i)*8))
		goto _10
	_10:
		;
		i = i + 1
	}
}

type gf = uint16

func mask_nonzero(tls *libc.TLS, a gf) (r uint16_t) {
	var ret uint32_t
	_ = ret
	ret = uint32(a)
	ret = ret - uint32(1)
	ret = ret >> uint32(31)
	ret = ret - uint32(1)
	return uint16(ret)
}

func mask_leq(tls *libc.TLS, a uint16_t, b uint16_t) (r uint16_t) {
	var a_tmp, b_tmp, ret uint32_t
	_, _, _ = a_tmp, b_tmp, ret
	a_tmp = uint32(a)
	b_tmp = uint32(b)
	ret = b_tmp - a_tmp
	ret = ret >> uint32(31)
	ret = ret - uint32(1)
	return uint16(ret)
}

func vec_cmov(tls *libc.TLS, out unsafe.Pointer, in unsafe.Pointer, mask uint16_t) {
	var i int32
	var m0, m1 vec
	_, _, _ = i, m0, m1
	m0 = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, mask)
	m1 = ^m0
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		*(*vec)(unsafe.Add(out, uintptr(i)*8)) = *(*vec)(unsafe.Add(in, uintptr(i)*8))&m0 | *(*vec)(unsafe.Add(out, uintptr(i)*8))&m1
		*(*vec)(unsafe.Add(out, uintptr(i)*8)) = *(*vec)(unsafe.Add(in, uintptr(i)*8))&m0 | *(*vec)(unsafe.Add(out, uintptr(i)*8))&m1
		goto _1
	_1:
		;
		i = i + 1
	}
}

func interleave(tls *libc.TLS, in unsafe.Pointer, idx0 int32, idx1 int32, mask unsafe.Pointer, b int32) {
	var s int32
	var x, y vec
	_, _, _ = s, x, y
	s = int32(1) << b
	x = *(*vec)(unsafe.Add(in, uintptr(idx0)*8))&*(*vec)(mask) | *(*vec)(unsafe.Add(in, uintptr(idx1)*8))&*(*vec)(mask)<<s
	y = *(*vec)(unsafe.Add(in, uintptr(idx0)*8))&*(*vec)(unsafe.Add(mask, 8))>>s | *(*vec)(unsafe.Add(in, uintptr(idx1)*8))&*(*vec)(unsafe.Add(mask, 8))
	*(*vec)(unsafe.Add(in, uintptr(idx0)*8)) = x
	*(*vec)(unsafe.Add(in, uintptr(idx1)*8)) = y
}

// C documentation
//
//	/* input: in, field elements in bitsliced form */
//	/* output: out, field elements in non-bitsliced form */
func get_coefs(tls *libc.TLS, out unsafe.Pointer, in uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var buf [16]vec
	var i, k int32
	var _ /* mask at bp+0 */ [4][2]vec
	_, _, _ = buf, i, k
	i = 0
	for {
		if !(i < int32(13)) {
			break
		}
		buf[i] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8))
		goto _1
	_1:
		;
		i = i + 1
	}
	i = int32(13)
	for {
		if !(i < int32(16)) {
			break
		}
		buf[i] = uint64(0)
		goto _2
	_2:
		;
		i = i + 1
	}
	*(*vec)(__ccgo_ptr(bp)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0x5555))
	*(*vec)(__ccgo_ptr(bp + 1*8)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0xAAAA))
	*(*vec)(__ccgo_ptr(bp + 1*16)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0x3333))
	*(*vec)(__ccgo_ptr(bp + 1*16 + 1*8)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0xCCCC))
	*(*vec)(__ccgo_ptr(bp + 2*16)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0x0F0F))
	*(*vec)(__ccgo_ptr(bp + 2*16 + 1*8)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0xF0F0))
	*(*vec)(__ccgo_ptr(bp + 3*16)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0x00FF))
	*(*vec)(__ccgo_ptr(bp + 3*16 + 1*8)) = PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls, uint16(0xFF00))
	interleave(tls, unsafe.Pointer(&buf), 0, int32(8), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), int32(1), int32(9), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), int32(2), int32(10), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), int32(3), int32(11), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), int32(4), int32(12), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), int32(5), int32(13), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), int32(6), int32(14), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), int32(7), int32(15), __ccgo_ptr(bp+48), int32(3))
	interleave(tls, unsafe.Pointer(&buf), 0, int32(4), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), int32(1), int32(5), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), int32(2), int32(6), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), int32(3), int32(7), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), int32(8), int32(12), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), int32(9), int32(13), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), int32(10), int32(14), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), int32(11), int32(15), __ccgo_ptr(bp+32), int32(2))
	interleave(tls, unsafe.Pointer(&buf), 0, int32(2), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), int32(1), int32(3), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), int32(4), int32(6), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), int32(5), int32(7), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), int32(8), int32(10), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), int32(9), int32(11), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), int32(12), int32(14), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), int32(13), int32(15), __ccgo_ptr(bp+16), int32(1))
	interleave(tls, unsafe.Pointer(&buf), 0, int32(1), __ccgo_ptr(bp), 0)
	interleave(tls, unsafe.Pointer(&buf), int32(2), int32(3), __ccgo_ptr(bp), 0)
	interleave(tls, unsafe.Pointer(&buf), int32(4), int32(5), __ccgo_ptr(bp), 0)
	interleave(tls, unsafe.Pointer(&buf), int32(6), int32(7), __ccgo_ptr(bp), 0)
	interleave(tls, unsafe.Pointer(&buf), int32(8), int32(9), __ccgo_ptr(bp), 0)
	interleave(tls, unsafe.Pointer(&buf), int32(10), int32(11), __ccgo_ptr(bp), 0)
	interleave(tls, unsafe.Pointer(&buf), int32(12), int32(13), __ccgo_ptr(bp), 0)
	interleave(tls, unsafe.Pointer(&buf), int32(14), int32(15), __ccgo_ptr(bp), 0)
	i = 0
	for {
		if !(i < int32(16)) {
			break
		}
		k = 0
		for {
			if !(k < int32(4)) {
				break
			}
			*(*gf)(unsafe.Add(out, uintptr(k*int32(16)+i)*2)) = uint16(buf[i] >> (k * libc.Int32FromInt32(16)) & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)))
			goto _4
		_4:
			;
			k = k + 1
		}
		goto _3
	_3:
		;
		i = i + 1
	}
}

func update(tls *libc.TLS, in unsafe.Pointer, e gf) {
	var i int32
	var tmp vec
	_, _ = i, tmp
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		tmp = libc.Uint64FromInt32(libc.Int32FromUint16(e) >> i & int32(1))
		*(*vec)(unsafe.Add(in, uintptr(i)*8)) = *(*vec)(unsafe.Add(in, uintptr(i)*8))>>libc.Int32FromInt32(1) | *(*vec)(unsafe.Add(unsafe.Add(in, 104), uintptr(i)*8))<<libc.Int32FromInt32(63)
		*(*vec)(unsafe.Add(unsafe.Add(in, 104), uintptr(i)*8)) = *(*vec)(unsafe.Add(unsafe.Add(in, 104), uintptr(i)*8))>>libc.Int32FromInt32(1) | tmp<<libc.Int32FromInt32(63)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func vec_reduce(tls *libc.TLS, in unsafe.Pointer) (r gf) {
	var i int32
	var ret gf
	var tmp vec
	_, _, _ = i, ret, tmp
	ret = uint16(0)
	i = libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)
	for {
		if !(i >= 0) {
			break
		}
		tmp = *(*vec)(unsafe.Add(in, uintptr(i)*8)) ^ *(*vec)(unsafe.Add(unsafe.Add(in, 104), uintptr(i)*8))
		tmp = tmp ^ tmp>>int32(32)
		tmp = tmp ^ tmp>>int32(16)
		tmp = tmp ^ tmp>>int32(8)
		tmp = tmp ^ tmp>>int32(4)
		tmp = tmp ^ tmp>>int32(2)
		tmp = tmp ^ tmp>>int32(1)
		ret = libc.Uint16FromInt32(int32(ret) << libc.Int32FromInt32(1))
		ret = uint16(uint64(ret) | tmp&libc.Uint64FromInt32(1))
		goto _1
	_1:
		;
		i = i - 1
	}
	return ret
}

// C documentation
//
//	/* input: in, sequence of field elements */
//	/* output: out, minimal polynomial of in */
func PQCLEAN_MCELIECE460896_VEC_bm(tls *libc.TLS, out uintptr, in uintptr) {
	bp := tls.Alloc(1664)
	defer tls.Free(1664)
	var L, N, mask uint16_t
	var b, d gf
	var coefs [256]gf
	var i int32
	var one uint64_t
	var v2, v3, v4 vec
	var _ /* B at bp+832 */ [2][13]vec
	var _ /* B_tmp at bp+1248 */ [2][13]vec
	var _ /* C at bp+1040 */ [2][13]vec
	var _ /* C_tmp at bp+1456 */ [2][13]vec
	var _ /* bb at bp+624 */ [2][13]vec
	var _ /* dd at bp+416 */ [2][13]vec
	var _ /* interval at bp+208 */ [2][13]vec
	var _ /* prod at bp+0 */ [2][13]vec
	_, _, _, _, _, _, _, _, _, _, _ = L, N, b, coefs, d, i, mask, one, v2, v3, v4
	one = uint64(1)
	// initialization
	get_coefs(tls, unsafe.Pointer(&coefs), in)
	get_coefs(tls, unsafe.Add(unsafe.Pointer(&coefs), 128), in+1*104)
	get_coefs(tls, unsafe.Add(unsafe.Pointer(&coefs), 256), in+2*104)
	get_coefs(tls, unsafe.Add(unsafe.Pointer(&coefs), 384), in+3*104)
	*(*vec)(__ccgo_ptr(bp + 1040)) = uint64(0)
	*(*vec)(__ccgo_ptr(bp + 1040 + 1*104)) = one << int32(63)
	*(*vec)(__ccgo_ptr(bp + 832)) = uint64(0)
	*(*vec)(__ccgo_ptr(bp + 832 + 1*104)) = one << int32(62)
	i = int32(1)
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		v4 = libc.Uint64FromInt32(0)
		*(*vec)(__ccgo_ptr(bp + 832 + 1*104 + uintptr(i)*8)) = v4
		v3 = v4
		*(*vec)(__ccgo_ptr(bp + 832 + uintptr(i)*8)) = v3
		v2 = v3
		*(*vec)(__ccgo_ptr(bp + 1040 + 1*104 + uintptr(i)*8)) = v2
		*(*vec)(__ccgo_ptr(bp + 1040 + uintptr(i)*8)) = v2
		goto _1
	_1:
		;
		i = i + 1
	}
	b = uint16(1)
	L = uint16(0)
	//
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		v2 = libc.Uint64FromInt32(0)
		*(*vec)(__ccgo_ptr(bp + 208 + 1*104 + uintptr(i)*8)) = v2
		*(*vec)(__ccgo_ptr(bp + 208 + uintptr(i)*8)) = v2
		goto _5
	_5:
		;
		i = i + 1
	}
	N = uint16(0)
	for {
		if !(libc.Int32FromUint16(N) < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(2)) {
			break
		}
		update(tls, __ccgo_ptr(bp+208), coefs[N])
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp, bp+1040, bp+208)
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+1*104, bp+1040+1*104, bp+208+1*104)
		d = vec_reduce(tls, __ccgo_ptr(bp))
		mask = libc.Uint16FromInt32(libc.Int32FromUint16(mask_nonzero(tls, d)) & libc.Int32FromUint16(mask_leq(tls, libc.Uint16FromInt32(libc.Int32FromUint16(L)*int32(2)), N)))
		i = 0
		for {
			if !(i < int32(GFBITS)) {
				break
			}
			v2 = PQCLEAN_MCELIECE460896_VEC_vec_setbits(tls, libc.Uint64FromInt32(libc.Int32FromUint16(d)>>i&int32(1)))
			*(*vec)(__ccgo_ptr(bp + 416 + 1*104 + uintptr(i)*8)) = v2
			*(*vec)(__ccgo_ptr(bp + 416 + uintptr(i)*8)) = v2
			v2 = PQCLEAN_MCELIECE460896_VEC_vec_setbits(tls, libc.Uint64FromInt32(libc.Int32FromUint16(b)>>i&int32(1)))
			*(*vec)(__ccgo_ptr(bp + 624 + 1*104 + uintptr(i)*8)) = v2
			*(*vec)(__ccgo_ptr(bp + 624 + uintptr(i)*8)) = v2
			goto _8
		_8:
			;
			i = i + 1
		}
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+1248, bp+416, bp+832)
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+1248+1*104, bp+416+1*104, bp+832+1*104)
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+1456, bp+624, bp+1040)
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+1456+1*104, bp+624+1*104, bp+1040+1*104)
		vec_cmov(tls, __ccgo_ptr(bp+832), __ccgo_ptr(bp+1040), mask)
		vec_cmov(tls, __ccgo_ptr(bp+936), __ccgo_ptr(bp+1144), mask)
		update(tls, __ccgo_ptr(bp+832), uint16(0))
		i = 0
		for {
			if !(i < int32(GFBITS)) {
				break
			}
			*(*vec)(__ccgo_ptr(bp + 1040 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1248 + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 1456 + uintptr(i)*8))
			*(*vec)(__ccgo_ptr(bp + 1040 + 1*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1248 + 1*104 + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 1456 + 1*104 + uintptr(i)*8))
			goto _11
		_11:
			;
			i = i + 1
		}
		b = libc.Uint16FromInt32(libc.Int32FromUint16(d)&libc.Int32FromUint16(mask) | libc.Int32FromUint16(b) & ^libc.Int32FromUint16(mask))
		L = libc.Uint16FromInt32((libc.Int32FromUint16(N)+int32(1)-libc.Int32FromUint16(L))&libc.Int32FromUint16(mask) | libc.Int32FromUint16(L) & ^libc.Int32FromUint16(mask))
		goto _7
	_7:
		;
		N = N + 1
	}
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		*(*vec)(__ccgo_ptr(out + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1040 + uintptr(i)*8))>>libc.Int32FromInt32(31) | *(*vec)(__ccgo_ptr(bp + 1040 + 1*104 + uintptr(i)*8))<<libc.Int32FromInt32(33)
		*(*vec)(__ccgo_ptr(out + 1*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1040 + 1*104 + uintptr(i)*8)) >> int32(31)
		goto _12
	_12:
		;
		i = i + 1
	}
}

type bit = uint8

func is_smaller(tls *libc.TLS, a uint32_t, b uint32_t) (r bit) {
	var ret uint32_t
	_ = ret
	ret = uint32(0)
	ret = a - b
	ret = ret >> uint32(31)
	return uint8(ret)
}

func is_smaller_63b(tls *libc.TLS, a uint64_t, b uint64_t) (r bit) {
	var ret uint64_t
	_ = ret
	ret = uint64(0)
	ret = a - b
	ret = ret >> uint64(63)
	return uint8(ret)
}

func cswap(tls *libc.TLS, x unsafe.Pointer, y unsafe.Pointer, swap bit) {
	var d, m uint32_t
	_, _ = d, m
	m = uint32(swap)
	m = uint32(0) - m
	d = *(*uint32_t)(x) ^ *(*uint32_t)(y)
	d = d & m
	*(*uint32_t)(x) ^= d
	*(*uint32_t)(y) ^= d
}

func cswap_63b(tls *libc.TLS, x uintptr, y uintptr, swap bit) {
	var d, m uint64_t
	_, _ = d, m
	m = uint64(swap)
	m = uint64(0) - m
	d = *(*uint64_t)(__ccgo_ptr(x)) ^ *(*uint64_t)(__ccgo_ptr(y))
	d = d & m
	*(*uint64_t)(__ccgo_ptr(x)) ^= d
	*(*uint64_t)(__ccgo_ptr(y)) ^= d
}

/* output x = min(input x,input y) */
/* output y = max(input x,input y) */

func minmax(tls *libc.TLS, x unsafe.Pointer, y unsafe.Pointer) {
	var m bit
	_ = m
	m = is_smaller(tls, *(*uint32_t)(y), *(*uint32_t)(x))
	cswap(tls, x, y, m)
}

func minmax_63b(tls *libc.TLS, x uintptr, y uintptr) {
	var m bit
	_ = m
	m = is_smaller_63b(tls, *(*uint64_t)(__ccgo_ptr(y)), *(*uint64_t)(__ccgo_ptr(x)))
	cswap_63b(tls, x, y, m)
}

/* merge first half of x[0],x[step],...,x[(2*n-1)*step] with second half */
/* requires n to be a power of 2 */

func merge(tls *libc.TLS, n int32, x unsafe.Pointer, step int32) {
	var i int32
	_ = i
	if n == int32(1) {
		minmax(tls, x, unsafe.Add(x, uintptr(step)*4))
	} else {
		merge(tls, n/int32(2), x, step*int32(2))
		merge(tls, n/int32(2), unsafe.Add(x, uintptr(step)*4), step*int32(2))
		i = int32(1)
		for {
			if !(i < int32(2)*n-int32(1)) {
				break
			}
			minmax(tls, unsafe.Add(x, uintptr(i*step)*4), unsafe.Add(x, uintptr((i+int32(1))*step)*4))
			goto _1
		_1:
			;
			i = i + int32(2)
		}
	}
}

func merge_63b(tls *libc.TLS, n int32, x uintptr, step int32) {
	var i int32
	_ = i
	if n == int32(1) {
		minmax_63b(tls, x, x+uintptr(step)*8)
	} else {
		merge_63b(tls, n/int32(2), x, step*int32(2))
		merge_63b(tls, n/int32(2), x+uintptr(step)*8, step*int32(2))
		i = int32(1)
		for {
			if !(i < int32(2)*n-int32(1)) {
				break
			}
			minmax_63b(tls, x+uintptr(i*step)*8, x+uintptr((i+int32(1))*step)*8)
			goto _1
		_1:
			;
			i = i + int32(2)
		}
	}
}

/* sort x[0],x[1],...,x[n-1] in place */
/* requires n to be a power of 2 */

func sort(tls *libc.TLS, n int32, x unsafe.Pointer) {
	if n <= int32(1) {
		return
	}
	sort(tls, n/int32(2), x)
	sort(tls, n/int32(2), unsafe.Add(x, uintptr(n/int32(2))*4))
	merge(tls, n/int32(2), x, int32(1))
}

func PQCLEAN_MCELIECE460896_VEC_sort_63b(tls *libc.TLS, n int32, x uintptr) {
	if n <= int32(1) {
		return
	}
	PQCLEAN_MCELIECE460896_VEC_sort_63b(tls, n/int32(2), x)
	PQCLEAN_MCELIECE460896_VEC_sort_63b(tls, n/int32(2), x+uintptr(n/int32(2))*8)
	merge_63b(tls, n/int32(2), x, int32(1))
}

// C documentation
//
//	/* y[pi[i]] = x[i] */
//	/* requires n = 2^w */
//	/* requires pi to be a permutation */
func composeinv(tls *libc.TLS, n int32, y unsafe.Pointer, x unsafe.Pointer, pi unsafe.Pointer) {
	var i int32
	var t [16384]uint32_t
	_, _ = i, t
	i = 0
	for {
		if !(i < n) {
			break
		}
		t[i] = *(*uint32_t)(unsafe.Add(x, uintptr(i)*4)) | *(*uint32_t)(unsafe.Add(pi, uintptr(i)*4))<<libc.Int32FromInt32(16)
		goto _1
	_1:
		;
		i = i + 1
	}
	sort(tls, n, unsafe.Pointer(&t))
	i = 0
	for {
		if !(i < n) {
			break
		}
		*(*uint32_t)(unsafe.Add(y, uintptr(i)*4)) = t[i] & uint32(0xFFFF)
		goto _2
	_2:
		;
		i = i + 1
	}
}

// C documentation
//
//	/* ip[i] = j iff pi[i] = j */
//	/* requires n = 2^w */
//	/* requires pi to be a permutation */
func invert(tls *libc.TLS, n int32, ip unsafe.Pointer, pi uintptr) {
	var i int32
	_ = i
	i = 0
	for {
		if !(i < n) {
			break
		}
		*(*uint32_t)(unsafe.Add(ip, uintptr(i)*4)) = libc.Uint32FromInt32(i)
		goto _1
	_1:
		;
		i = i + 1
	}
	composeinv(tls, n, ip, ip, unsafe.Pointer(pi))
}

func flow(tls *libc.TLS, w int32, x uintptr, y uintptr, t int32) {
	var b, y_copy uint32_t
	var m0, m1 bit
	_, _, _, _ = b, m0, m1, y_copy
	y_copy = *(*uint32_t)(__ccgo_ptr(y))
	m0 = is_smaller(tls, *(*uint32_t)(__ccgo_ptr(y))&libc.Uint32FromInt32(libc.Int32FromInt32(1)<<w-libc.Int32FromInt32(1)), *(*uint32_t)(__ccgo_ptr(x))&libc.Uint32FromInt32(libc.Int32FromInt32(1)<<w-libc.Int32FromInt32(1)))
	m1 = is_smaller(tls, uint32(0), libc.Uint32FromInt32(t))
	cswap(tls, unsafe.Pointer(x), unsafe.Pointer(&y_copy), m0)
	b = libc.Uint32FromInt32(libc.Int32FromUint8(m0) & libc.Int32FromUint8(m1))
	*(*uint32_t)(__ccgo_ptr(x)) ^= b << w
}

// C documentation
//
//	/* input: permutation pi */
//	/* output: (2w-1)n/2 (or 0 if n==1) control bits c[0],c[step],c[2*step],... */
//	/* requires n = 2^w */
func controlbitsfrompermutation(tls *libc.TLS, w int32, n int32, step int32, off int32, c unsafe.Pointer, pi uintptr) {
	bp := tls.Alloc(262144)
	defer tls.Free(262144)
	var I [16384]uint32_t
	var i, j, k, t int32
	var ip [8192]uint32_t
	var v1 unsafe.Pointer
	var _ /* P at bp+0 */ [16384]uint32_t
	var _ /* PI at bp+65536 */ [16384]uint32_t
	var _ /* T at bp+131072 */ [16384]uint32_t
	var _ /* piflip at bp+196608 */ [8192]uint32_t
	var _ /* subpi at bp+229376 */ [2][4096]uint32_t
	_, _, _, _, _, _, _ = I, i, ip, j, k, t, v1
	ip = [8192]uint32_t{}
	I = [16384]uint32_t{}
	*(*[16384]uint32_t)(__ccgo_ptr(bp)) = [16384]uint32_t{}
	*(*[16384]uint32_t)(__ccgo_ptr(bp + 65536)) = [16384]uint32_t{}
	*(*[16384]uint32_t)(__ccgo_ptr(bp + 131072)) = [16384]uint32_t{}
	*(*[8192]uint32_t)(__ccgo_ptr(bp + 196608)) = [8192]uint32_t{}
	*(*[2][4096]uint32_t)(__ccgo_ptr(bp + 229376)) = [2][4096]uint32_t{}
	if w == int32(1) {
		v1 = unsafe.Add(c, uintptr(off/int32(8)))
		*(*uint8)(v1) = uint8(uint32(*(*uint8)(v1)) | *(*uint32_t)(__ccgo_ptr(pi))&libc.Uint32FromInt32(1)<<(off%libc.Int32FromInt32(8)))
	}
	if w <= int32(1) {
		return
	}
	invert(tls, n, unsafe.Pointer(&ip), pi)
	i = 0
	for {
		if !(i < n) {
			break
		}
		I[i] = ip[i] | libc.Uint32FromInt32(libc.Int32FromInt32(1)<<w)
		I[n+i] = *(*uint32_t)(__ccgo_ptr(pi + uintptr(i)*4))
		goto _2
	_2:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(2)*n) {
			break
		}
		(*(*[16384]uint32_t)(__ccgo_ptr(bp)))[i] = libc.Uint32FromInt32(i>>w + i&(int32(1)<<w-int32(2)) + i&int32(1)<<w)
		goto _3
	_3:
		;
		i = i + 1
	}
	t = 0
	for {
		if !(t < w) {
			break
		}
		composeinv(tls, int32(2)*n, __ccgo_ptr(bp+65536), __ccgo_ptr(bp), unsafe.Pointer(&I))
		i = 0
		for {
			if !(i < int32(2)*n) {
				break
			}
			flow(tls, w, bp+uintptr(i)*4, bp+65536+uintptr(i)*4, t)
			goto _5
		_5:
			;
			i = i + 1
		}
		i = 0
		for {
			if !(i < int32(2)*n) {
				break
			}
			(*(*[16384]uint32_t)(__ccgo_ptr(bp + 131072)))[i] = I[i^int32(1)]
			goto _6
		_6:
			;
			i = i + 1
		}
		composeinv(tls, int32(2)*n, unsafe.Pointer(&I), unsafe.Pointer(&I), __ccgo_ptr(bp+131072))
		i = 0
		for {
			if !(i < int32(2)*n) {
				break
			}
			(*(*[16384]uint32_t)(__ccgo_ptr(bp + 131072)))[i] = (*(*[16384]uint32_t)(__ccgo_ptr(bp)))[i^int32(1)]
			goto _7
		_7:
			;
			i = i + 1
		}
		i = 0
		for {
			if !(i < int32(2)*n) {
				break
			}
			flow(tls, w, bp+uintptr(i)*4, bp+131072+uintptr(i)*4, int32(1))
			goto _8
		_8:
			;
			i = i + 1
		}
		goto _4
	_4:
		;
		t = t + 1
	}
	i = 0
	for {
		if !(i < n) {
			break
		}
		j = 0
		for {
			if !(j < w) {
				break
			}
			(*(*[8192]uint32_t)(__ccgo_ptr(bp + 196608)))[i] = *(*uint32_t)(__ccgo_ptr(pi + uintptr(i)*4))
			goto _10
		_10:
			;
			j = j + 1
		}
		goto _9
	_9:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < n/int32(2)) {
			break
		}
		v1 = unsafe.Add(c, uintptr((off+i*step)/int32(8)))
		*(*uint8)(v1) = uint8(uint32(*(*uint8)(v1)) | (*(*[16384]uint32_t)(__ccgo_ptr(bp)))[i*int32(2)]>>w&libc.Uint32FromInt32(1)<<((off+i*step)%libc.Int32FromInt32(8)))
		goto _11
	_11:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < n/int32(2)) {
			break
		}
		v1 = unsafe.Add(c, uintptr((off+((w-int32(1))*n+i)*step)/int32(8)))
		*(*uint8)(v1) = uint8(uint32(*(*uint8)(v1)) | (*(*[16384]uint32_t)(__ccgo_ptr(bp)))[n+i*int32(2)]>>w&libc.Uint32FromInt32(1)<<((off+((w-libc.Int32FromInt32(1))*n+i)*step)%libc.Int32FromInt32(8)))
		goto _13
	_13:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < n/int32(2)) {
			break
		}
		cswap(tls, unsafe.Pointer(bp+196608+uintptr(i*int32(2))*4), unsafe.Pointer(bp+196608+uintptr(i*int32(2)+int32(1))*4), uint8((*(*[16384]uint32_t)(__ccgo_ptr(bp)))[n+i*int32(2)]>>w&uint32(1)))
		goto _15
	_15:
		;
		i = i + 1
	}
	k = 0
	for {
		if !(k < int32(2)) {
			break
		}
		i = 0
		for {
			if !(i < n/int32(2)) {
				break
			}
			*(*uint32_t)(__ccgo_ptr(bp + 229376 + uintptr(k)*16384 + uintptr(i)*4)) = (*(*[8192]uint32_t)(__ccgo_ptr(bp + 196608)))[i*int32(2)+k] >> int32(1)
			goto _17
		_17:
			;
			i = i + 1
		}
		goto _16
	_16:
		;
		k = k + 1
	}
	k = 0
	for {
		if !(k < int32(2)) {
			break
		}
		controlbitsfrompermutation(tls, w-int32(1), n/int32(2), step*int32(2), off+step*(n/int32(2)+k), c, bp+229376+uintptr(k)*16384)
		goto _18
	_18:
		;
		k = k + 1
	}
}

// C documentation
//
//	/* input: pi, a permutation*/
//	/* output: out, control bits w.r.t. pi */
func PQCLEAN_MCELIECE460896_VEC_controlbits(tls *libc.TLS, out uintptr, pi uintptr) {
	var c [12800]uint8
	var i uint32
	_, _ = c, i
	i = uint32(0)
	for {
		if !(uint64(i) < uint64(12800)) {
			break
		}
		c[i] = uint8(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	controlbitsfrompermutation(tls, int32(GFBITS), libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS), int32(1), 0, unsafe.Pointer(&c), pi)
	i = uint32(0)
	for {
		if !(uint64(i) < uint64(12800)) {
			break
		}
		*(*uint8)(__ccgo_ptr(out + uintptr(i))) = c[i]
		goto _2
	_2:
		;
		i = i + 1
	}
}

const BUFSIZ = 1024
const FILENAME_MAX = 4096
const FOPEN_MAX = 1000
const L_ctermid = 20
const L_cuserid = 20
const L_tmpnam = 20
const P_tmpdir = "/tmp"
const TMP_MAX = 10000
const _IOFBF = 0
const _IOLBF = 1
const _IONBF = 2

type ssize_t = int64

type off_t = int64

type va_list = uintptr

type __isoc_va_list = uintptr

type fpos_t = struct {
	F__lldata [0]int64
	F__align  [0]float64
	F__opaque [16]uint8
}

type _G_fpos64_t = fpos_t

type cookie_io_functions_t = struct {
	Fread   uintptr
	Fwrite  uintptr
	Fseek   uintptr
	Fclose1 uintptr
}

type _IO_cookie_io_functions_t = cookie_io_functions_t

func scaling(tls *libc.TLS, out unsafe.Pointer, inv uintptr, sk uintptr, recv unsafe.Pointer) {
	bp := tls.Alloc(13632)
	defer tls.Free(13632)
	var i, j int32
	var _ /* eval at bp+208 */ [128][13]vec
	var _ /* irr_int at bp+0 */ [2][13]vec
	var _ /* tmp at bp+13520 */ [13]vec
	_, _ = i, j
	//
	PQCLEAN_MCELIECE460896_VEC_irr_load(tls, bp, sk)
	PQCLEAN_MCELIECE460896_VEC_fft(tls, bp+208, bp)
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_vec_sq(tls, bp+208+uintptr(i)*104, bp+208+uintptr(i)*104)
		goto _1
	_1:
		;
		i = i + 1
	}
	PQCLEAN_MCELIECE460896_VEC_vec_copy(tls, inv, bp+208)
	i = int32(1)
	for {
		if !(i < int32(128)) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, inv+uintptr(i)*104, inv+uintptr(i-int32(1))*104, bp+208+uintptr(i)*104)
		goto _2
	_2:
		;
		i = i + 1
	}
	PQCLEAN_MCELIECE460896_VEC_vec_inv(tls, bp+13520, inv+127*104)
	i = int32(126)
	for {
		if !(i >= 0) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, inv+uintptr(i+int32(1))*104, bp+13520, inv+uintptr(i)*104)
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+13520, bp+13520, bp+208+uintptr(i+int32(1))*104)
		goto _3
	_3:
		;
		i = i - 1
	}
	PQCLEAN_MCELIECE460896_VEC_vec_copy(tls, inv, bp+13520)
	//
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		j = 0
		for {
			if !(j < int32(GFBITS)) {
				break
			}
			*(*vec)(unsafe.Add(unsafe.Add(out, uintptr(i)*104), uintptr(j)*8)) = *(*vec)(__ccgo_ptr(inv + uintptr(i)*104 + uintptr(j)*8)) & *(*vec)(unsafe.Add(recv, uintptr(i)*8))
			goto _5
		_5:
			;
			j = j + 1
		}
		goto _4
	_4:
		;
		i = i + 1
	}
}

func preprocess(tls *libc.TLS, recv unsafe.Pointer, s uintptr) {
	bp := tls.Alloc(1024)
	defer tls.Free(1024)
	var i int32
	var _ /* r at bp+0 */ [1024]uint8
	_ = i
	i = 0
	for {
		if !(i < (libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)) {
			break
		}
		(*(*[1024]uint8)(__ccgo_ptr(bp)))[i] = *(*uint8)(__ccgo_ptr(s + uintptr(i)))
		goto _1
	_1:
		;
		i = i + 1
	}
	i = (libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS) + libc.Int32FromInt32(7)) / libc.Int32FromInt32(8)
	for {
		if !(i < int32(1024)) {
			break
		}
		(*(*[1024]uint8)(__ccgo_ptr(bp)))[i] = uint8(0)
		goto _2
	_2:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		*(*vec)(unsafe.Add(recv, uintptr(i)*8)) = PQCLEAN_MCELIECE460896_VEC_load8(tls, bp+uintptr(i*int32(8)))
		goto _3
	_3:
		;
		i = i + 1
	}
}

func postprocess(tls *libc.TLS, e uintptr, err unsafe.Pointer) {
	bp := tls.Alloc(1024)
	defer tls.Free(1024)
	var i int32
	var _ /* error8 at bp+0 */ [1024]uint8
	_ = i
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_store8(tls, bp+uintptr(i*int32(8)), *(*vec)(unsafe.Add(err, uintptr(i)*8)))
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8)) {
			break
		}
		*(*uint8)(__ccgo_ptr(e + uintptr(i))) = (*(*[1024]uint8)(__ccgo_ptr(bp)))[i]
		goto _2
	_2:
		;
		i = i + 1
	}
}

func scaling_inv(tls *libc.TLS, out unsafe.Pointer, inv unsafe.Pointer, recv unsafe.Pointer) {
	var i, j int32
	_, _ = i, j
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		j = 0
		for {
			if !(j < int32(GFBITS)) {
				break
			}
			*(*vec)(unsafe.Add(unsafe.Add(out, uintptr(i)*104), uintptr(j)*8)) = *(*vec)(unsafe.Add(unsafe.Add(inv, uintptr(i)*104), uintptr(j)*8)) & *(*vec)(unsafe.Add(recv, uintptr(i)*8))
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func weight_check(tls *libc.TLS, e uintptr, error1 unsafe.Pointer) (r int32) {
	var check, w0, w1 uint16_t
	var i int32
	_, _, _, _ = check, i, w0, w1
	w0 = uint16(0)
	w1 = uint16(0)
	i = 0
	for {
		if !(i < libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)) {
			break
		}
		w0 = uint16(uint64(w0) + *(*vec)(unsafe.Add(error1, uintptr(i/int32(64))*8))>>(i%libc.Int32FromInt32(64))&libc.Uint64FromInt32(1))
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(SYS_N)) {
			break
		}
		w1 = libc.Uint16FromInt32(int32(w1) + libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e + uintptr(i/int32(8)))))>>(i%libc.Int32FromInt32(8))&libc.Int32FromInt32(1))
		goto _2
	_2:
		;
		i = i + 1
	}
	check = libc.Uint16FromInt32(libc.Int32FromUint16(w0) ^ int32(SYS_T) | (libc.Int32FromUint16(w1) ^ int32(SYS_T)))
	check = libc.Uint16FromInt32(int32(check) - libc.Int32FromInt32(1))
	check = libc.Uint16FromInt32(int32(check) >> libc.Int32FromInt32(15))
	return libc.Int32FromUint16(check)
}

func synd_cmp(tls *libc.TLS, s0 unsafe.Pointer, s1 unsafe.Pointer) (r uint16_t) {
	var diff vec
	var i, j int32
	_, _, _ = diff, i, j
	diff = uint64(0)
	i = 0
	for {
		if !(i < int32(4)) {
			break
		}
		j = 0
		for {
			if !(j < int32(GFBITS)) {
				break
			}
			diff = diff | (*(*vec)(unsafe.Add(unsafe.Add(s0, uintptr(i)*104), uintptr(j)*8)) ^ *(*vec)(unsafe.Add(unsafe.Add(s1, uintptr(i)*104), uintptr(j)*8)))
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return libc.Uint16FromInt32(PQCLEAN_MCELIECE460896_VEC_vec_testz(tls, diff))
}

// C documentation
//
//	/* Niederreiter decryption with the Berlekamp decoder */
//	/* intput: sk, secret key */
//	/*         c, ciphertext (syndrome) */
//	/* output: e, error vector */
//	/* return: 0 for success; 1 for failure */
func PQCLEAN_MCELIECE460896_VEC_decrypt(tls *libc.TLS, e uintptr, sk uintptr, c uintptr) (r int32) {
	bp := tls.Alloc(43024)
	defer tls.Free(43024)
	var allone vec
	var check_synd, check_weight uint16_t
	var i int32
	var _ /* error at bp+39936 */ [128]vec
	var _ /* eval at bp+26624 */ [128][13]vec
	var _ /* inv at bp+0 */ [128][13]vec
	var _ /* locator at bp+41792 */ [2][13]vec
	var _ /* recv at bp+42000 */ [128]vec
	var _ /* s_priv at bp+40960 */ [4][13]vec
	var _ /* s_priv_cmp at bp+41376 */ [4][13]vec
	var _ /* scaled at bp+13312 */ [128][13]vec
	_, _, _, _ = allone, check_synd, check_weight, i
	// Berlekamp decoder
	preprocess(tls, __ccgo_ptr(bp+42000), c)
	PQCLEAN_MCELIECE460896_VEC_benes(tls, bp+42000, sk+uintptr(libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(2)), int32(1))
	scaling(tls, __ccgo_ptr(bp+13312), bp, sk, __ccgo_ptr(bp+42000))
	PQCLEAN_MCELIECE460896_VEC_fft_tr(tls, bp+40960, bp+13312)
	PQCLEAN_MCELIECE460896_VEC_bm(tls, bp+41792, bp+40960)
	PQCLEAN_MCELIECE460896_VEC_fft(tls, bp+26624, bp+41792)
	// reencryption and weight check
	allone = PQCLEAN_MCELIECE460896_VEC_vec_setbits(tls, uint64(1))
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		(*(*[128]vec)(__ccgo_ptr(bp + 39936)))[i] = PQCLEAN_MCELIECE460896_VEC_vec_or_reduce(tls, bp+26624+uintptr(i)*104)
		*(*vec)(__ccgo_ptr(bp + 39936 + uintptr(i)*8)) ^= allone
		goto _1
	_1:
		;
		i = i + 1
	}
	scaling_inv(tls, __ccgo_ptr(bp+13312), __ccgo_ptr(bp), __ccgo_ptr(bp+39936))
	PQCLEAN_MCELIECE460896_VEC_fft_tr(tls, bp+41376, bp+13312)
	check_synd = synd_cmp(tls, __ccgo_ptr(bp+40960), __ccgo_ptr(bp+41376))
	//
	PQCLEAN_MCELIECE460896_VEC_benes(tls, bp+39936, sk+uintptr(libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(2)), 0)
	postprocess(tls, e, __ccgo_ptr(bp+39936))
	check_weight = libc.Uint16FromInt32(weight_check(tls, e, __ccgo_ptr(bp+39936)))
	return int32(1) - libc.Int32FromUint16(check_synd)&libc.Int32FromUint16(check_weight)
}

const static_assert = "_Static_assert"

// C documentation
//
//	/* output: e, an error vector of weight t */
func gen_e(tls *libc.TLS, e uintptr) {
	bp := tls.Alloc(960)
	defer tls.Free(960)
	var count, eq, v5 int32
	var i, j size_t
	var ind32 [192]uint32_t
	var ind8, v3 uintptr
	var mask, one uint64_t
	var val [96]uint64_t
	var _ /* e_int at bp+384 */ [72]uint64_t
	var _ /* ind at bp+0 */ [192]uint16_t
	_, _, _, _, _, _, _, _, _, _, _ = count, eq, i, ind32, ind8, j, mask, one, val, v3, v5
	ind8 = bp
	one = uint64(1)
	for int32(1) != 0 {
		randombytes(tls, ind8, uint64(384))
		i = uint64(0)
		for {
			if !(i < uint64(384)) {
				break
			}
			(*(*[192]uint16_t)(__ccgo_ptr(bp)))[i/uint64(2)] = libc.Uint16FromInt32(libc.Int32FromUint16(uint16(*(*uint8_t)(__ccgo_ptr(ind8 + uintptr(i+uint64(1))))))<<int32(8) | libc.Int32FromUint8(*(*uint8_t)(__ccgo_ptr(ind8 + uintptr(i)))))
			goto _1
		_1:
			;
			i = i + uint64(2)
		}
		i = uint64(0)
		for {
			if !(i < libc.Uint64FromInt32(libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(2))) {
				break
			}
			v3 = bp + uintptr(i)*2
			*(*uint16_t)(unsafe.Pointer(v3)) = uint16_t(int32(*(*uint16_t)(unsafe.Pointer(v3))) & (libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)))
			goto _2
		_2:
			;
			i = i + 1
		}
		// moving and counting indices in the correct range
		count = 0
		i = uint64(0)
		for {
			if !(i < libc.Uint64FromInt32(libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(2))) {
				break
			}
			if libc.Int32FromUint16((*(*[192]uint16_t)(__ccgo_ptr(bp)))[i]) < int32(SYS_N) {
				v5 = count
				count = count + 1
				ind32[v5] = uint32((*(*[192]uint16_t)(__ccgo_ptr(bp)))[i])
			}
			goto _4
		_4:
			;
			i = i + 1
		}
		if count < int32(SYS_T) {
			continue
		}
		// check for repetition
		eq = 0
		i = uint64(1)
		for {
			if !(i < uint64(SYS_T)) {
				break
			}
			j = uint64(0)
			for {
				if !(j < i) {
					break
				}
				if ind32[i] == ind32[j] {
					eq = int32(1)
				}
				goto _7
			_7:
				;
				j = j + 1
			}
			goto _6
		_6:
			;
			i = i + 1
		}
		if eq == 0 {
			break
		}
	}
	j = uint64(0)
	for {
		if !(j < uint64(SYS_T)) {
			break
		}
		val[j] = one << (ind32[j] & uint32(63))
		goto _8
	_8:
		;
		j = j + 1
	}
	i = uint64(0)
	for {
		if !(i < libc.Uint64FromInt32((libc.Int32FromInt32(SYS_N)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64))) {
			break
		}
		(*(*[72]uint64_t)(__ccgo_ptr(bp + 384)))[i] = uint64(0)
		j = uint64(0)
		for {
			if !(j < uint64(SYS_T)) {
				break
			}
			mask = i ^ uint64(ind32[j]>>libc.Int32FromInt32(6))
			mask = mask - uint64(1)
			mask = mask >> uint64(63)
			mask = -mask
			*(*uint64_t)(__ccgo_ptr(bp + 384 + uintptr(i)*8)) |= val[j] & mask
			goto _10
		_10:
			;
			j = j + 1
		}
		goto _9
	_9:
		;
		i = i + 1
	}
	i = uint64(0)
	for {
		if !(i < libc.Uint64FromInt32((libc.Int32FromInt32(SYS_N)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64))) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_store8(tls, e, (*(*[72]uint64_t)(__ccgo_ptr(bp + 384)))[i])
		e = e + uintptr(8)
		goto _11
	_11:
		;
		i = i + 1
	}
}

// C documentation
//
//	/* input: public key pk, error vector e */
//	/* output: syndrome s */
func syndrome(tls *libc.TLS, s uintptr, pk uintptr, e uintptr) {
	var b uint64_t
	var e_ptr8, pk_ptr8, v4 uintptr
	var i, j int32
	_, _, _, _, _, _ = b, e_ptr8, i, j, pk_ptr8, v4
	e_ptr8 = e + uintptr((libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8))
	//
	i = 0
	for {
		if !(i < (libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)) {
			break
		}
		*(*uint8)(__ccgo_ptr(s + uintptr(i))) = *(*uint8)(__ccgo_ptr(e + uintptr(i)))
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
			break
		}
		pk_ptr8 = pk + uintptr((libc.Int32FromInt32(SYS_N)-libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)*i)
		b = uint64(0)
		j = 0
		for {
			if !(j < (libc.Int32FromInt32(SYS_N)-libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS))/libc.Int32FromInt32(64)) {
				break
			}
			b = b ^ PQCLEAN_MCELIECE460896_VEC_load8(tls, pk_ptr8+uintptr(int32(8)*j))&PQCLEAN_MCELIECE460896_VEC_load8(tls, e_ptr8+uintptr(int32(8)*j))
			goto _3
		_3:
			;
			j = j + 1
		}
		b = b ^ uint64(PQCLEAN_MCELIECE460896_VEC_load4(tls, pk_ptr8+uintptr(int32(8)*j))&PQCLEAN_MCELIECE460896_VEC_load4(tls, e_ptr8+uintptr(int32(8)*j)))
		b = b ^ b>>int32(32)
		b = b ^ b>>int32(16)
		b = b ^ b>>int32(8)
		b = b ^ b>>int32(4)
		b = b ^ b>>int32(2)
		b = b ^ b>>int32(1)
		b = b & uint64(1)
		v4 = s + uintptr(i/int32(8))
		*(*uint8)(unsafe.Pointer(v4)) = uint8(uint64(*(*uint8)(unsafe.Pointer(v4))) ^ b<<(i%libc.Int32FromInt32(8)))
		goto _2
	_2:
		;
		i = i + 1
	}
}

// C documentation
//
//	/* input: public key pk */
//	/* output: error vector e, syndrome s */
func PQCLEAN_MCELIECE460896_VEC_encrypt(tls *libc.TLS, s uintptr, e uintptr, pk uintptr) {
	gen_e(tls, e)
	syndrome(tls, s, pk, e)
}

// C documentation
//
//	/* input: in, polynomial in bitsliced form */
//	/* output: in, result of applying the radix conversions on in */
func radix_conversions(tls *libc.TLS, in uintptr) {
	bp := tls.Alloc(1120)
	defer tls.Free(1120)
	var i, j, k int32
	var _ /* mask at bp+0 */ [5][2]vec
	var _ /* s at bp+80 */ [5][2][13]vec
	_, _, _ = i, j, k
	*(*[5][2]vec)(__ccgo_ptr(bp)) = [5][2]vec{
		0: {
			0: uint64(0x8888888888888888),
			1: uint64(0x4444444444444444),
		},
		1: {
			0: uint64(0xC0C0C0C0C0C0C0C0),
			1: uint64(0x3030303030303030),
		},
		2: {
			0: uint64(0xF000F000F000F000),
			1: uint64(0x0F000F000F000F00),
		},
		3: {
			0: uint64(0xFF000000FF000000),
			1: uint64(0x00FF000000FF0000),
		},
		4: {
			0: uint64(0xFFFF000000000000),
			1: uint64(0x0000FFFF00000000),
		},
	}
	*(*[5][2][13]vec)(__ccgo_ptr(bp + 80)) = [5][2][13]vec{
		0: {
			0: {
				0:  uint64(0x3C3CF30C0000C003),
				1:  uint64(0x0CCCC3F333C0000C),
				2:  uint64(0x03C33F33FCC0C03C),
				3:  uint64(0x0003000F3C03C0C0),
				4:  uint64(0xF33FF33030CF03F0),
				5:  uint64(0x0CF0303300F0CCC0),
				6:  uint64(0xFF3F0C0CC0FF3CC0),
				7:  uint64(0xCF3CF0FF003FC000),
				8:  uint64(0xC00FF3CF0303F300),
				9:  uint64(0x3CCC0CC00CF0CC00),
				10: uint64(0xF30FFC3C3FCCFC00),
				11: uint64(0x3F0FC3F0CCF0C000),
				12: uint64(0x3000FF33CCF0F000),
			},
			1: {
				0:  uint64(0x0C0F0FCF0F0CF330),
				1:  uint64(0xF0000FC33C3CCF3C),
				2:  uint64(0x3C0F3F00C3C300FC),
				3:  uint64(0x3C33CCC0F0F3CC30),
				4:  uint64(0xC0CFFFFFCCCC30CC),
				5:  uint64(0x3FC3F3CCFFFC033F),
				6:  uint64(0xFC3030CCCCC0CFCF),
				7:  uint64(0x0FCF0C00CCF333C3),
				8:  uint64(0xCFFCF33000CFF030),
				9:  uint64(0x00CFFCC330F30FCC),
				10: uint64(0x3CCC3FCCC0F3FFF3),
				11: uint64(0xF00F0C3FC003C0FF),
				12: uint64(0x330CCFCC03C0FC33),
			},
		},
		1: {
			0: {
				0:  uint64(0x0F0F0FF0F000000F),
				1:  uint64(0x00FFFFFFFF0000F0),
				2:  uint64(0xFFFF00FF00000F00),
				3:  uint64(0xFFF000F00F0FF000),
				4:  uint64(0xFFF0000F0FF000F0),
				5:  uint64(0x00FF000FFF000000),
				6:  uint64(0xFF0F0FFF0F0FF000),
				7:  uint64(0x0FFF0000000F0000),
				8:  uint64(0x00F000F0FFF00F00),
				9:  uint64(0x00F00FF00F00F000),
				10: uint64(0xFFF000F000F00000),
				11: uint64(0x00F00F000FF00000),
				12: uint64(0x0000FF0F0000F000),
			},
			1: {
				0:  uint64(0xF0FFFFFFF0F00F00),
				1:  uint64(0x00FFF0FFFF0000FF),
				2:  uint64(0x00FF00000F0F0FFF),
				3:  uint64(0xF000F0000F00FF0F),
				4:  uint64(0xFF000000FFF00000),
				5:  uint64(0xF0FF000FF00F0FF0),
				6:  uint64(0x0F0F0F00FF000F0F),
				7:  uint64(0x0F0F00F0F0F0F000),
				8:  uint64(0x00F00F00F00F000F),
				9:  uint64(0x00F0F0F00000FFF0),
				10: uint64(0xFFFFFF0FF00F0FFF),
				11: uint64(0x0F0FFFF00FFFFFFF),
				12: uint64(0xFFFF0F0FFF0FFF00),
			},
		},
		2: {
			0: {
				0:  uint64(0x00FF0000000000FF),
				1:  uint64(0xFFFFFFFFFF00FF00),
				2:  uint64(0xFF0000FF00FF0000),
				3:  uint64(0xFFFF000000FF0000),
				4:  uint64(0xFF00000000FF0000),
				5:  uint64(0x00FFFFFFFF000000),
				6:  uint64(0xFF0000FFFFFF0000),
				7:  uint64(0xFF00FF00FFFF0000),
				8:  uint64(0x00FFFFFFFF00FF00),
				9:  uint64(0xFFFF000000000000),
				10: uint64(0x00FF0000FF000000),
				11: uint64(0xFF00FF00FF000000),
				12: uint64(0x00FF00FFFF000000),
			},
			1: {
				0:  uint64(0x00FF00FF00FF0000),
				1:  uint64(0xFF00FFFF000000FF),
				2:  uint64(0x0000FFFF000000FF),
				3:  uint64(0x00FFFF00FF000000),
				4:  uint64(0xFFFFFF0000FF00FF),
				5:  uint64(0x0000FFFF00FFFF00),
				6:  uint64(0xFF00FF0000FFFF00),
				7:  uint64(0x00000000FFFFFFFF),
				8:  uint64(0x0000FF0000000000),
				9:  uint64(0xFF00FFFF00FFFF00),
				10: uint64(0x00FFFF00000000FF),
				11: uint64(0x0000FF00FF00FFFF),
				12: uint64(0xFF0000FFFFFF0000),
			},
		},
		3: {
			0: {
				0:  uint64(0x000000000000FFFF),
				1:  uint64(0xFFFFFFFFFFFF0000),
				3:  uint64(0xFFFF0000FFFF0000),
				4:  uint64(0xFFFFFFFFFFFF0000),
				5:  uint64(0x0000FFFF00000000),
				6:  uint64(0x0000FFFFFFFF0000),
				7:  uint64(0xFFFF0000FFFF0000),
				8:  uint64(0x0000FFFF00000000),
				9:  uint64(0xFFFF000000000000),
				10: uint64(0xFFFF000000000000),
				11: uint64(0xFFFF000000000000),
				12: uint64(0xFFFFFFFF00000000),
			},
			1: {
				0:  uint64(0x0000FFFF00000000),
				1:  uint64(0xFFFFFFFF0000FFFF),
				2:  uint64(0x00000000FFFFFFFF),
				4:  uint64(0x0000FFFF00000000),
				5:  uint64(0xFFFF0000FFFF0000),
				6:  uint64(0x0000FFFFFFFF0000),
				7:  uint64(0x0000FFFF0000FFFF),
				8:  uint64(0xFFFFFFFF0000FFFF),
				9:  uint64(0x00000000FFFF0000),
				10: uint64(0xFFFF0000FFFFFFFF),
				11: uint64(0xFFFF0000FFFFFFFF),
			},
		},
		4: {
			0: {
				0:  uint64(0x00000000FFFFFFFF),
				2:  uint64(0xFFFFFFFF00000000),
				4:  uint64(0xFFFFFFFF00000000),
				5:  uint64(0xFFFFFFFF00000000),
				6:  uint64(0xFFFFFFFF00000000),
				8:  uint64(0xFFFFFFFF00000000),
				12: uint64(0xFFFFFFFF00000000),
			},
			1: {
				1:  uint64(0xFFFFFFFFFFFFFFFF),
				4:  uint64(0x00000000FFFFFFFF),
				5:  uint64(0xFFFFFFFF00000000),
				7:  uint64(0xFFFFFFFFFFFFFFFF),
				8:  uint64(0x00000000FFFFFFFF),
				9:  uint64(0xFFFFFFFF00000000),
				10: uint64(0xFFFFFFFFFFFFFFFF),
				11: uint64(0xFFFFFFFFFFFFFFFF),
				12: uint64(0xFFFFFFFF00000000),
			},
		},
	}
	j = 0
	for {
		if !(j <= int32(5)) {
			break
		}
		i = 0
		for {
			if !(i < int32(GFBITS)) {
				break
			}
			*(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) >> int32(32)
			*(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) << int32(32)
			goto _2
		_2:
			;
			i = i + 1
		}
		i = 0
		for {
			if !(i < int32(GFBITS)) {
				break
			}
			k = int32(4)
			for {
				if !(k >= j) {
					break
				}
				*(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16)) >> (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16 + 1*8)) >> (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16)) >> (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16 + 1*8)) >> (int32(1) << k)
				goto _4
			_4:
				;
				k = k - 1
			}
			goto _3
		_3:
			;
			i = i + 1
		}
		if j < int32(5) {
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, in, in, bp+80+uintptr(j)*208)
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, in+1*104, in+1*104, bp+80+uintptr(j)*208+1*104)
		}
		goto _1
	_1:
		;
		j = j + 1
	}
}

// C documentation
//
//	/* input: in, result of applying the radix conversions to the input polynomial */
//	/* output: out, evaluation results (by applying the FFT butterflies) */
func butterflies(tls *libc.TLS, out uintptr, in uintptr) {
	bp := tls.Alloc(15280)
	defer tls.Free(15280)
	var b, i, j, k, s int32
	var beta [7]uint16_t
	var consts_ptr uint64_t
	var reversal [128]uint8
	var _ /* buf at bp+936 */ [128]vec
	var _ /* consts at bp+1960 */ [128][13]vec
	var _ /* pre at bp+104 */ [8][13]vec
	var _ /* tmp at bp+0 */ [13]vec
	_, _, _, _, _, _, _, _ = b, beta, consts_ptr, i, j, k, reversal, s
	consts_ptr = uint64(2)
	*(*[128][13]vec)(__ccgo_ptr(bp + 1960)) = [128][13]vec{
		0: {
			0:  uint64(0x6969969669699696),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966669966999966),
			3:  uint64(0xFF0000FF00FFFF00),
			4:  uint64(0xCC3333CCCC3333CC),
			5:  uint64(0x9966669966999966),
			6:  uint64(0x6666666666666666),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xCCCC33333333CCCC),
			9:  uint64(0x5A5A5A5A5A5A5A5A),
			10: uint64(0x55AAAA55AA5555AA),
			11: uint64(0x0FF0F00FF00F0FF0),
			12: uint64(0x5AA55AA5A55AA55A),
		},
		1: {
			0:  uint64(0x6969969669699696),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966669966999966),
			3:  uint64(0xFF0000FF00FFFF00),
			4:  uint64(0xCC3333CCCC3333CC),
			5:  uint64(0x9966669966999966),
			6:  uint64(0x6666666666666666),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xCCCC33333333CCCC),
			9:  uint64(0x5A5A5A5A5A5A5A5A),
			10: uint64(0x55AAAA55AA5555AA),
			11: uint64(0x0FF0F00FF00F0FF0),
			12: uint64(0x5AA55AA5A55AA55A),
		},
		2: {
			0:  uint64(0xA55A5AA55AA5A55A),
			1:  uint64(0x6969696996969696),
			2:  uint64(0x5AA55AA5A55AA55A),
			3:  uint64(0x9999999966666666),
			4:  uint64(0x3C3CC3C3C3C33C3C),
			5:  uint64(0xFFFF0000FFFF0000),
			7:  uint64(0xCC33CC3333CC33CC),
			9:  uint64(0x3C3C3C3C3C3C3C3C),
			10: uint64(0xAA5555AAAA5555AA),
			11: uint64(0xC33C3CC33CC3C33C),
			12: uint64(0x00FFFF0000FFFF00),
		},
		3: {
			0:  uint64(0xA55A5AA55AA5A55A),
			1:  uint64(0x6969696996969696),
			2:  uint64(0x5AA55AA5A55AA55A),
			3:  uint64(0x6666666699999999),
			4:  uint64(0xC3C33C3C3C3CC3C3),
			5:  uint64(0x0000FFFF0000FFFF),
			7:  uint64(0x33CC33CCCC33CC33),
			9:  uint64(0x3C3C3C3C3C3C3C3C),
			10: uint64(0xAA5555AAAA5555AA),
			11: uint64(0xC33C3CC33CC3C33C),
			12: uint64(0xFF0000FFFF0000FF),
		},
		4: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0xA5A5A5A55A5A5A5A),
			2:  uint64(0x0FF0F00FF00F0FF0),
			3:  uint64(0x9669966969966996),
			4:  uint64(0x0000FFFFFFFF0000),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0xA55A5AA55AA5A55A),
			7:  uint64(0x00FFFF0000FFFF00),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAA55555555AAAA),
		},
		5: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0xA5A5A5A55A5A5A5A),
			2:  uint64(0x0FF0F00FF00F0FF0),
			3:  uint64(0x6996699696699669),
			4:  uint64(0xFFFF00000000FFFF),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0x5AA5A55AA55A5AA5),
			7:  uint64(0xFF0000FFFF0000FF),
			8:  uint64(0xFFFFFFFFFFFFFFFF),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0x5555AAAAAAAA5555),
		},
		6: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0x5A5A5A5AA5A5A5A5),
			2:  uint64(0xF00F0FF00FF0F00F),
			3:  uint64(0x6996699696699669),
			4:  uint64(0x0000FFFFFFFF0000),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0x5AA5A55AA55A5AA5),
			7:  uint64(0xFF0000FFFF0000FF),
			8:  uint64(0xFFFFFFFFFFFFFFFF),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAA55555555AAAA),
		},
		7: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0x5A5A5A5AA5A5A5A5),
			2:  uint64(0xF00F0FF00FF0F00F),
			3:  uint64(0x9669966969966996),
			4:  uint64(0xFFFF00000000FFFF),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0xA55A5AA55AA5A55A),
			7:  uint64(0x00FFFF0000FFFF00),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0x5555AAAAAAAA5555),
		},
		8: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x9966996699669966),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x9999999966666666),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x6666999999996666),
		},
		9: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x9966996699669966),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x6666666699999999),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x9999666666669999),
		},
		10: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x6699669966996699),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x6666666699999999),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x9999666666669999),
		},
		11: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x6699669966996699),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x9999999966666666),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x6666999999996666),
		},
		12: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x9966996699669966),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x9999999966666666),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x6666999999996666),
		},
		13: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x9966996699669966),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x6666666699999999),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x9999666666669999),
		},
		14: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x6699669966996699),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x6666666699999999),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x9999666666669999),
		},
		15: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x6699669966996699),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x9999999966666666),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x6666999999996666),
		},
		16: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		17: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		18: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		19: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		20: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		21: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		22: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		23: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		24: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		25: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		26: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		27: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		28: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		29: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		30: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		31: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		32: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		33: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		34: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		35: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		36: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		37: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		38: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		39: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		40: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		41: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		42: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		43: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		44: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		45: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		46: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		47: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		48: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		49: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		50: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		51: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		52: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		53: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		54: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		55: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		56: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		57: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		58: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		59: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		60: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		61: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		62: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		63: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		64: {
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		65: {
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		66: {
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		67: {
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		68: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		69: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		70: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		71: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		72: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		73: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		74: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		75: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		76: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		77: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		78: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		79: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		80: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		81: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		82: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		83: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		84: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		85: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		86: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		87: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		88: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		89: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		90: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		91: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		92: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		93: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		94: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		95: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		96: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		97: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		98: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		99: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		100: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		101: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		102: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		103: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		104: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		105: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		106: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		107: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		108: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		109: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		110: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		111: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		112: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		113: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		114: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		115: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		116: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		117: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		118: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		119: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		120: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		121: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		122: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		123: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		124: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		125: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		126: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		127: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
	}
	reversal = [128]uint8{
		1:   uint8(64),
		2:   uint8(32),
		3:   uint8(96),
		4:   uint8(16),
		5:   uint8(80),
		6:   uint8(48),
		7:   uint8(112),
		8:   uint8(8),
		9:   uint8(72),
		10:  uint8(40),
		11:  uint8(104),
		12:  uint8(24),
		13:  uint8(88),
		14:  uint8(56),
		15:  uint8(120),
		16:  uint8(4),
		17:  uint8(68),
		18:  uint8(36),
		19:  uint8(100),
		20:  uint8(20),
		21:  uint8(84),
		22:  uint8(52),
		23:  uint8(116),
		24:  uint8(12),
		25:  uint8(76),
		26:  uint8(44),
		27:  uint8(108),
		28:  uint8(28),
		29:  uint8(92),
		30:  uint8(60),
		31:  uint8(124),
		32:  uint8(2),
		33:  uint8(66),
		34:  uint8(34),
		35:  uint8(98),
		36:  uint8(18),
		37:  uint8(82),
		38:  uint8(50),
		39:  uint8(114),
		40:  uint8(10),
		41:  uint8(74),
		42:  uint8(42),
		43:  uint8(106),
		44:  uint8(26),
		45:  uint8(90),
		46:  uint8(58),
		47:  uint8(122),
		48:  uint8(6),
		49:  uint8(70),
		50:  uint8(38),
		51:  uint8(102),
		52:  uint8(22),
		53:  uint8(86),
		54:  uint8(54),
		55:  uint8(118),
		56:  uint8(14),
		57:  uint8(78),
		58:  uint8(46),
		59:  uint8(110),
		60:  uint8(30),
		61:  uint8(94),
		62:  uint8(62),
		63:  uint8(126),
		64:  uint8(1),
		65:  uint8(65),
		66:  uint8(33),
		67:  uint8(97),
		68:  uint8(17),
		69:  uint8(81),
		70:  uint8(49),
		71:  uint8(113),
		72:  uint8(9),
		73:  uint8(73),
		74:  uint8(41),
		75:  uint8(105),
		76:  uint8(25),
		77:  uint8(89),
		78:  uint8(57),
		79:  uint8(121),
		80:  uint8(5),
		81:  uint8(69),
		82:  uint8(37),
		83:  uint8(101),
		84:  uint8(21),
		85:  uint8(85),
		86:  uint8(53),
		87:  uint8(117),
		88:  uint8(13),
		89:  uint8(77),
		90:  uint8(45),
		91:  uint8(109),
		92:  uint8(29),
		93:  uint8(93),
		94:  uint8(61),
		95:  uint8(125),
		96:  uint8(3),
		97:  uint8(67),
		98:  uint8(35),
		99:  uint8(99),
		100: uint8(19),
		101: uint8(83),
		102: uint8(51),
		103: uint8(115),
		104: uint8(11),
		105: uint8(75),
		106: uint8(43),
		107: uint8(107),
		108: uint8(27),
		109: uint8(91),
		110: uint8(59),
		111: uint8(123),
		112: uint8(7),
		113: uint8(71),
		114: uint8(39),
		115: uint8(103),
		116: uint8(23),
		117: uint8(87),
		118: uint8(55),
		119: uint8(119),
		120: uint8(15),
		121: uint8(79),
		122: uint8(47),
		123: uint8(111),
		124: uint8(31),
		125: uint8(95),
		126: uint8(63),
		127: uint8(127),
	}
	beta = [7]uint16_t{
		0: uint16(2522),
		1: uint16(7827),
		2: uint16(7801),
		3: uint16(8035),
		4: uint16(6897),
		5: uint16(8167),
		6: uint16(3476),
	}
	//
	i = 0
	for {
		if !(i < int32(7)) {
			break
		}
		j = 0
		for {
			if !(j < int32(GFBITS)) {
				break
			}
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*104 + uintptr(j)*8)) = libc.Uint64FromInt32(libc.Int32FromUint16(beta[i]) >> j & int32(1))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*104 + uintptr(j)*8)) = -*(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*104 + uintptr(j)*8))
			goto _2
		_2:
			;
			j = j + 1
		}
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+104+uintptr(i)*104, in+1*104, bp+104+uintptr(i)*104)
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[0] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(1)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[0] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(32)] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 104 + 5*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(3)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(1)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(96)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(32)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 6*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(97)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(96)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(2)] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(99)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(97)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(6)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(2)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(98)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(99)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(7)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(6)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(102)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(98)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(5)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(7)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(103)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(102)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(101)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(103)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(4)] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(100)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(101)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(12)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(4)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(108)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(100)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(13)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(12)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(109)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(108)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(15)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(13)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(111)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(109)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(14)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(15)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(110)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(111)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(10)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(14)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(106)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(110)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(11)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(10)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(107)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(106)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(9)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(11)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(105)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(107)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(104)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(105)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(8)] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(120)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(104)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 4*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(24)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(8)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 4*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(121)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(120)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(25)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(24)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(123)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(121)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(27)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(25)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(122)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(123)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(26)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(27)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(126)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(122)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(30)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(26)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(127)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(126)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(31)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(30)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(125)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(127)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(29)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(31)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(124)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(125)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(28)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(29)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(116)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(124)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(20)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(28)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(117)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(116)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(21)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(20)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(119)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(117)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(23)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(21)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(118)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(119)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(22)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(23)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(114)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(118)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(18)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(22)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(115)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(114)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(19)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(18)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(113)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(115)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(17)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(19)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(112)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(113)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(80)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(112)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 5*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(16)] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 104 + 4*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(81)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(80)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(48)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(16)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 5*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(83)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(81)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(49)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(48)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(82)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(83)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(51)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(49)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(86)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(82)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(50)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(51)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(87)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(86)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(54)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(50)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(85)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(87)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(55)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(54)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(84)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(85)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(53)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(55)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(92)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(84)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(52)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(53)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(93)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(92)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(60)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(52)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(95)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(93)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(61)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(60)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(94)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(95)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(63)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(61)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(90)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(94)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(62)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(63)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(91)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(90)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(58)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(62)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(89)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(91)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(59)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(58)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(88)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(89)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(57)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(59)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(72)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(88)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 4*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(56)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(57)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(73)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(72)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(40)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(56)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 4*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(75)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(73)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(41)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(40)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(74)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(75)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(43)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(41)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(78)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(74)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(42)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(43)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(79)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(78)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(46)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(42)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(77)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(79)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(47)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(46)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(76)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(77)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(45)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(47)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(68)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(76)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(44)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(45)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(69)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(68)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(36)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(44)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 3*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(71)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(69)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(37)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(36)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(70)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(71)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(39)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(37)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(66)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(70)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(38)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(39)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(67)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(66)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(34)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(38)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 2*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(65)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(67)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(35)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(34)] ^ *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(33)] = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(35)] ^ *(*vec)(__ccgo_ptr(bp + 104 + 1*104 + uintptr(i)*8))
		(*(*[128]vec)(__ccgo_ptr(bp + 936)))[int32(64)] = *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^ *(*vec)(__ccgo_ptr(bp + 104 + 6*104 + uintptr(i)*8))
		PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+936+uintptr(0)*8, bp+936+uintptr(0)*8)
		PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+936+uintptr(64)*8, bp+936+uintptr(64)*8)
		j = 0
		for {
			if !(j < int32(128)) {
				break
			}
			*(*vec)(__ccgo_ptr(out + uintptr(reversal[j])*104 + uintptr(i)*8)) = (*(*[128]vec)(__ccgo_ptr(bp + 936)))[j]
			goto _4
		_4:
			;
			j = j + 1
		}
		goto _3
	_3:
		;
		i = i + 1
	}
	i = int32(1)
	for {
		if !(i <= int32(6)) {
			break
		}
		s = int32(1) << i
		j = 0
		for {
			if !(j < int32(128)) {
				break
			}
			k = j
			for {
				if !(k < j+s) {
					break
				}
				PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp, out+uintptr(k+s)*104, bp+1960+uintptr(consts_ptr+libc.Uint64FromInt32(k-j))*104)
				b = 0
				for {
					if !(b < int32(GFBITS)) {
						break
					}
					*(*vec)(__ccgo_ptr(out + uintptr(k)*104 + uintptr(b)*8)) ^= (*(*[13]vec)(__ccgo_ptr(bp)))[b]
					goto _8
				_8:
					;
					b = b + 1
				}
				b = 0
				for {
					if !(b < int32(GFBITS)) {
						break
					}
					*(*vec)(__ccgo_ptr(out + uintptr(k+s)*104 + uintptr(b)*8)) ^= *(*vec)(__ccgo_ptr(out + uintptr(k)*104 + uintptr(b)*8))
					goto _9
				_9:
					;
					b = b + 1
				}
				goto _7
			_7:
				;
				k = k + 1
			}
			goto _6
		_6:
			;
			j = j + int32(2)*s
		}
		consts_ptr = consts_ptr + libc.Uint64FromInt32(1)<<i
		goto _5
	_5:
		;
		i = i + 1
	}
	// adding the part contributed by x^128
	// for (i = 0; i < 128; i++)
	// for (b = 0; b < GFBITS; b++)
	//
	//	out[i][b] ^= powers[i][b];
}

// C documentation
//
//	/* input: in, polynomial in bitsliced form */
//	/* output: out, bitsliced results of evaluating in all the field elements */
func PQCLEAN_MCELIECE460896_VEC_fft(tls *libc.TLS, out uintptr, in uintptr) {
	radix_conversions(tls, in)
	butterflies(tls, out, in)
}

func radix_conversions_tr(tls *libc.TLS, in uintptr) {
	bp := tls.Alloc(2592)
	defer tls.Free(2592)
	var i, j, k int32
	var v6 uintptr
	var _ /* mask at bp+0 */ [6][2]vec
	var _ /* s at bp+96 */ [6][4][13]vec
	_, _, _, _ = i, j, k, v6
	*(*[6][2]vec)(__ccgo_ptr(bp)) = [6][2]vec{
		0: {
			0: uint64(0x2222222222222222),
			1: uint64(0x4444444444444444),
		},
		1: {
			0: uint64(0x0C0C0C0C0C0C0C0C),
			1: uint64(0x3030303030303030),
		},
		2: {
			0: uint64(0x00F000F000F000F0),
			1: uint64(0x0F000F000F000F00),
		},
		3: {
			0: uint64(0x0000FF000000FF00),
			1: uint64(0x00FF000000FF0000),
		},
		4: {
			0: uint64(0x00000000FFFF0000),
			1: uint64(0x0000FFFF00000000),
		},
		5: {
			0: uint64(0xFFFFFFFF00000000),
			1: uint64(0x00000000FFFFFFFF),
		},
	}
	*(*[6][4][13]vec)(__ccgo_ptr(bp + 96)) = [6][4][13]vec{
		0: {
			0: {
				0:  uint64(0x3C3CF30C0000C003),
				1:  uint64(0x0CCCC3F333C0000C),
				2:  uint64(0x03C33F33FCC0C03C),
				3:  uint64(0x0003000F3C03C0C0),
				4:  uint64(0xF33FF33030CF03F0),
				5:  uint64(0x0CF0303300F0CCC0),
				6:  uint64(0xFF3F0C0CC0FF3CC0),
				7:  uint64(0xCF3CF0FF003FC000),
				8:  uint64(0xC00FF3CF0303F300),
				9:  uint64(0x3CCC0CC00CF0CC00),
				10: uint64(0xF30FFC3C3FCCFC00),
				11: uint64(0x3F0FC3F0CCF0C000),
				12: uint64(0x3000FF33CCF0F000),
			},
			1: {
				0:  uint64(0x0C0F0FCF0F0CF330),
				1:  uint64(0xF0000FC33C3CCF3C),
				2:  uint64(0x3C0F3F00C3C300FC),
				3:  uint64(0x3C33CCC0F0F3CC30),
				4:  uint64(0xC0CFFFFFCCCC30CC),
				5:  uint64(0x3FC3F3CCFFFC033F),
				6:  uint64(0xFC3030CCCCC0CFCF),
				7:  uint64(0x0FCF0C00CCF333C3),
				8:  uint64(0xCFFCF33000CFF030),
				9:  uint64(0x00CFFCC330F30FCC),
				10: uint64(0x3CCC3FCCC0F3FFF3),
				11: uint64(0xF00F0C3FC003C0FF),
				12: uint64(0x330CCFCC03C0FC33),
			},
			2: {
				0:  uint64(0xF0F30C33CF03F03F),
				1:  uint64(0x00F30FC00C3300FF),
				2:  uint64(0xF3CC3CF3F3FCF33F),
				3:  uint64(0x3C0FC0FC303C3F3C),
				4:  uint64(0xFC30CF303F3FF00F),
				5:  uint64(0x33300C0CC3300CF3),
				6:  uint64(0x3C030CF3F03FF3F3),
				7:  uint64(0x3CCC03FCCC3FFC03),
				8:  uint64(0x033C3C3CF0003FC3),
				9:  uint64(0xFFC0FF00F0FF0F03),
				10: uint64(0xF3F30CF003FCC303),
				11: uint64(0x30CFCFC3CC0F3000),
				12: uint64(0x0CF30CCF3FCFCC0F),
			},
			3: {
				0:  uint64(0x3F30CC0C000F3FCC),
				1:  uint64(0xFC3CF030FC3FFF03),
				2:  uint64(0x33FFFCFF0CCF3CC3),
				3:  uint64(0x003CFF33C3CC30CF),
				4:  uint64(0xCFF3CF33C00F3003),
				5:  uint64(0x00F3CC0CF3003CCF),
				6:  uint64(0x3C000CFCCC3C3333),
				7:  uint64(0xF3CF03C0FCF03FF0),
				8:  uint64(0x3F3C3CF0C330330C),
				9:  uint64(0x33CCFCC0FF0033F0),
				10: uint64(0x33C300C0F0C003F3),
				11: uint64(0x003FF0003F00C00C),
				12: uint64(0xCFF3C3033F030FFF),
			},
		},
		1: {
			0: {
				0:  uint64(0x0F0F0FF0F000000F),
				1:  uint64(0x00FFFFFFFF0000F0),
				2:  uint64(0xFFFF00FF00000F00),
				3:  uint64(0xFFF000F00F0FF000),
				4:  uint64(0xFFF0000F0FF000F0),
				5:  uint64(0x00FF000FFF000000),
				6:  uint64(0xFF0F0FFF0F0FF000),
				7:  uint64(0x0FFF0000000F0000),
				8:  uint64(0x00F000F0FFF00F00),
				9:  uint64(0x00F00FF00F00F000),
				10: uint64(0xFFF000F000F00000),
				11: uint64(0x00F00F000FF00000),
				12: uint64(0x0000FF0F0000F000),
			},
			1: {
				0:  uint64(0xF0FFFFFFF0F00F00),
				1:  uint64(0x00FFF0FFFF0000FF),
				2:  uint64(0x00FF00000F0F0FFF),
				3:  uint64(0xF000F0000F00FF0F),
				4:  uint64(0xFF000000FFF00000),
				5:  uint64(0xF0FF000FF00F0FF0),
				6:  uint64(0x0F0F0F00FF000F0F),
				7:  uint64(0x0F0F00F0F0F0F000),
				8:  uint64(0x00F00F00F00F000F),
				9:  uint64(0x00F0F0F00000FFF0),
				10: uint64(0xFFFFFF0FF00F0FFF),
				11: uint64(0x0F0FFFF00FFFFFFF),
				12: uint64(0xFFFF0F0FFF0FFF00),
			},
			2: {
				0:  uint64(0x0F0F00FF0FF0FFFF),
				1:  uint64(0xF000F0F00F00FF0F),
				2:  uint64(0x000FFFF0FFF0FF0F),
				3:  uint64(0x00F00FFF00000FF0),
				4:  uint64(0xFFFFF0000FFFF00F),
				5:  uint64(0xFFF0FFF0000FFFF0),
				6:  uint64(0xF0F0F0000F0F0F00),
				7:  uint64(0x00F000F0F00FFF00),
				8:  uint64(0xF0FF0F0FFF00F0FF),
				9:  uint64(0xF0FF0FFFF0F0F0FF),
				10: uint64(0x00FFFFFFFFFFFFF0),
				11: uint64(0x00FFF0F0FF000F0F),
				12: uint64(0x000FFFF0000FFF00),
			},
			3: {
				0:  uint64(0xFF0F0F00F000F0FF),
				1:  uint64(0x0FFFFFFFFF00000F),
				2:  uint64(0xF0FFFF000F00F0FF),
				3:  uint64(0x0F0000F00FFF0FFF),
				4:  uint64(0x0F0F0F00FF0F000F),
				5:  uint64(0x000F0F0FFFF0F000),
				6:  uint64(0xF0FFFF0F00F0FF0F),
				7:  uint64(0x0F0F000F0F00F0FF),
				8:  uint64(0x0000F0FF00FF0F0F),
				9:  uint64(0x00FFFF0FF0FFF0F0),
				10: uint64(0x0000000F00F0FFF0),
				11: uint64(0xF0F00000FF00F0F0),
				12: uint64(0x0F0F0FFFFFFFFFFF),
			},
		},
		2: {
			0: {
				0:  uint64(0x00FF0000000000FF),
				1:  uint64(0xFFFFFFFFFF00FF00),
				2:  uint64(0xFF0000FF00FF0000),
				3:  uint64(0xFFFF000000FF0000),
				4:  uint64(0xFF00000000FF0000),
				5:  uint64(0x00FFFFFFFF000000),
				6:  uint64(0xFF0000FFFFFF0000),
				7:  uint64(0xFF00FF00FFFF0000),
				8:  uint64(0x00FFFFFFFF00FF00),
				9:  uint64(0xFFFF000000000000),
				10: uint64(0x00FF0000FF000000),
				11: uint64(0xFF00FF00FF000000),
				12: uint64(0x00FF00FFFF000000),
			},
			1: {
				0:  uint64(0x00FF00FF00FF0000),
				1:  uint64(0xFF00FFFF000000FF),
				2:  uint64(0x0000FFFF000000FF),
				3:  uint64(0x00FFFF00FF000000),
				4:  uint64(0xFFFFFF0000FF00FF),
				5:  uint64(0x0000FFFF00FFFF00),
				6:  uint64(0xFF00FF0000FFFF00),
				7:  uint64(0x00000000FFFFFFFF),
				8:  uint64(0x0000FF0000000000),
				9:  uint64(0xFF00FFFF00FFFF00),
				10: uint64(0x00FFFF00000000FF),
				11: uint64(0x0000FF00FF00FFFF),
				12: uint64(0xFF0000FFFFFF0000),
			},
			2: {
				0:  uint64(0xFFFF00FF00FF00FF),
				1:  uint64(0x00FFFF000000FF00),
				2:  uint64(0xFFFF00FFFFFFFF00),
				3:  uint64(0x0000FFFF00FFFFFF),
				4:  uint64(0x00FF0000FF0000FF),
				5:  uint64(0xFFFF0000FF00FFFF),
				6:  uint64(0xFF000000FFFFFF00),
				7:  uint64(0x000000000000FFFF),
				8:  uint64(0xFF00FF00FFFF0000),
				9:  uint64(0xFFFF00FFFF00FFFF),
				10: uint64(0xFFFFFFFFFF00FF00),
				11: uint64(0xFFFF00FFFF0000FF),
				12: uint64(0x0000FF00000000FF),
			},
			3: {
				0:  uint64(0xFF0000FFFFFF00FF),
				1:  uint64(0xFFFF0000FFFFFFFF),
				2:  uint64(0xFFFF000000FFFFFF),
				3:  uint64(0x00FFFF00FF0000FF),
				4:  uint64(0xFFFFFF00FFFFFF00),
				5:  uint64(0x00FFFF00FFFF00FF),
				6:  uint64(0x0000FFFF00FF0000),
				7:  uint64(0x000000FFFF000000),
				8:  uint64(0xFF00FF0000FF00FF),
				9:  uint64(0x00FF0000000000FF),
				10: uint64(0xFF00FFFF00FF00FF),
				11: uint64(0xFFFFFFFFFFFFFFFF),
				12: uint64(0x0000FF000000FFFF),
			},
		},
		3: {
			0: {
				0:  uint64(0x000000000000FFFF),
				1:  uint64(0xFFFFFFFFFFFF0000),
				3:  uint64(0xFFFF0000FFFF0000),
				4:  uint64(0xFFFFFFFFFFFF0000),
				5:  uint64(0x0000FFFF00000000),
				6:  uint64(0x0000FFFFFFFF0000),
				7:  uint64(0xFFFF0000FFFF0000),
				8:  uint64(0x0000FFFF00000000),
				9:  uint64(0xFFFF000000000000),
				10: uint64(0xFFFF000000000000),
				11: uint64(0xFFFF000000000000),
				12: uint64(0xFFFFFFFF00000000),
			},
			1: {
				0:  uint64(0x0000FFFF00000000),
				1:  uint64(0xFFFFFFFF0000FFFF),
				2:  uint64(0x00000000FFFFFFFF),
				4:  uint64(0x0000FFFF00000000),
				5:  uint64(0xFFFF0000FFFF0000),
				6:  uint64(0x0000FFFFFFFF0000),
				7:  uint64(0x0000FFFF0000FFFF),
				8:  uint64(0xFFFFFFFF0000FFFF),
				9:  uint64(0x00000000FFFF0000),
				10: uint64(0xFFFF0000FFFFFFFF),
				11: uint64(0xFFFF0000FFFFFFFF),
			},
			2: {
				0:  uint64(0xFFFFFFFFFFFFFFFF),
				1:  uint64(0xFFFFFFFF00000000),
				2:  uint64(0xFFFF000000000000),
				3:  uint64(0x0000FFFF00000000),
				4:  uint64(0x00000000FFFF0000),
				5:  uint64(0x0000FFFFFFFFFFFF),
				6:  uint64(0x0000FFFFFFFFFFFF),
				7:  uint64(0xFFFFFFFF00000000),
				8:  uint64(0x000000000000FFFF),
				9:  uint64(0x000000000000FFFF),
				10: uint64(0xFFFFFFFFFFFF0000),
				11: uint64(0xFFFFFFFF0000FFFF),
				12: uint64(0xFFFF0000FFFFFFFF),
			},
			3: {
				0:  uint64(0x0000FFFFFFFFFFFF),
				1:  uint64(0x0000FFFF0000FFFF),
				2:  uint64(0x0000FFFFFFFF0000),
				3:  uint64(0xFFFF0000FFFFFFFF),
				4:  uint64(0x00000000FFFF0000),
				5:  uint64(0xFFFF00000000FFFF),
				6:  uint64(0x0000FFFF0000FFFF),
				7:  uint64(0xFFFF00000000FFFF),
				8:  uint64(0x0000FFFF0000FFFF),
				9:  uint64(0x0000FFFF00000000),
				10: uint64(0xFFFFFFFF00000000),
				11: uint64(0x0000FFFFFFFF0000),
				12: uint64(0x0000FFFFFFFFFFFF),
			},
		},
		4: {
			0: {
				0:  uint64(0x00000000FFFFFFFF),
				2:  uint64(0xFFFFFFFF00000000),
				4:  uint64(0xFFFFFFFF00000000),
				5:  uint64(0xFFFFFFFF00000000),
				6:  uint64(0xFFFFFFFF00000000),
				8:  uint64(0xFFFFFFFF00000000),
				12: uint64(0xFFFFFFFF00000000),
			},
			1: {
				1:  uint64(0xFFFFFFFFFFFFFFFF),
				4:  uint64(0x00000000FFFFFFFF),
				5:  uint64(0xFFFFFFFF00000000),
				7:  uint64(0xFFFFFFFFFFFFFFFF),
				8:  uint64(0x00000000FFFFFFFF),
				9:  uint64(0xFFFFFFFF00000000),
				10: uint64(0xFFFFFFFFFFFFFFFF),
				11: uint64(0xFFFFFFFFFFFFFFFF),
				12: uint64(0xFFFFFFFF00000000),
			},
			2: {
				0:  uint64(0x00000000FFFFFFFF),
				1:  uint64(0xFFFFFFFF00000000),
				2:  uint64(0xFFFFFFFF00000000),
				4:  uint64(0xFFFFFFFFFFFFFFFF),
				5:  uint64(0xFFFFFFFFFFFFFFFF),
				6:  uint64(0xFFFFFFFFFFFFFFFF),
				8:  uint64(0xFFFFFFFF00000000),
				9:  uint64(0x00000000FFFFFFFF),
				11: uint64(0xFFFFFFFFFFFFFFFF),
				12: uint64(0xFFFFFFFFFFFFFFFF),
			},
			3: {
				0:  uint64(0xFFFFFFFFFFFFFFFF),
				1:  uint64(0x00000000FFFFFFFF),
				4:  uint64(0xFFFFFFFFFFFFFFFF),
				6:  uint64(0xFFFFFFFF00000000),
				7:  uint64(0x00000000FFFFFFFF),
				8:  uint64(0xFFFFFFFF00000000),
				10: uint64(0xFFFFFFFFFFFFFFFF),
				11: uint64(0xFFFFFFFF00000000),
				12: uint64(0xFFFFFFFF00000000),
			},
		},
		5: {
			0: {
				0: uint64(0xFFFFFFFFFFFFFFFF),
			},
			1: {
				2:  uint64(0xFFFFFFFFFFFFFFFF),
				4:  uint64(0xFFFFFFFFFFFFFFFF),
				7:  uint64(0xFFFFFFFFFFFFFFFF),
				8:  uint64(0xFFFFFFFFFFFFFFFF),
				10: uint64(0xFFFFFFFFFFFFFFFF),
				11: uint64(0xFFFFFFFFFFFFFFFF),
			},
			2: {
				0:  uint64(0xFFFFFFFFFFFFFFFF),
				2:  uint64(0xFFFFFFFFFFFFFFFF),
				5:  uint64(0xFFFFFFFFFFFFFFFF),
				6:  uint64(0xFFFFFFFFFFFFFFFF),
				9:  uint64(0xFFFFFFFFFFFFFFFF),
				11: uint64(0xFFFFFFFFFFFFFFFF),
				12: uint64(0xFFFFFFFFFFFFFFFF),
			},
			3: {
				1:  uint64(0xFFFFFFFFFFFFFFFF),
				4:  uint64(0xFFFFFFFFFFFFFFFF),
				6:  uint64(0xFFFFFFFFFFFFFFFF),
				7:  uint64(0xFFFFFFFFFFFFFFFF),
				9:  uint64(0xFFFFFFFFFFFFFFFF),
				10: uint64(0xFFFFFFFFFFFFFFFF),
				12: uint64(0xFFFFFFFFFFFFFFFF),
			},
		},
	}
	//
	j = int32(6)
	for {
		if !(j >= 0) {
			break
		}
		if j < int32(6) {
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, in, in, bp+96+uintptr(j)*416)                   // scaling
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, in+1*104, in+1*104, bp+96+uintptr(j)*416+1*104) // scaling
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, in+2*104, in+2*104, bp+96+uintptr(j)*416+2*104) // scaling
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, in+3*104, in+3*104, bp+96+uintptr(j)*416+3*104) // scaling
		}
		k = j
		for {
			if !(k <= int32(4)) {
				break
			}
			i = 0
			for {
				if !(i < int32(GFBITS)) {
					break
				}
				*(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16)) << (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16 + 1*8)) << (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16)) << (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16 + 1*8)) << (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 2*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 2*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16)) << (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 2*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 2*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16 + 1*8)) << (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16)) << (int32(1) << k)
				*(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) & *(*vec)(__ccgo_ptr(bp + uintptr(k)*16 + 1*8)) << (int32(1) << k)
				goto _3
			_3:
				;
				i = i + 1
			}
			goto _2
		_2:
			;
			k = k + 1
		}
		if j <= int32(5) {
			i = 0
			for {
				if !(i < int32(GFBITS)) {
					break
				}
				*(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + uintptr(i)*8)) >> int32(32)
				*(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8)) << int32(32)
				*(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 2*104 + uintptr(i)*8)) >> int32(32)
				*(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) << int32(32)
				goto _4
			_4:
				;
				i = i + 1
			}
		}
		i = 0
		for {
			if !(i < int32(GFBITS)) {
				break
			}
			v6 = in + 2*104 + uintptr(i)*8
			*(*vec)(unsafe.Pointer(v6)) ^= *(*vec)(__ccgo_ptr(in + 1*104 + uintptr(i)*8))
			*(*vec)(__ccgo_ptr(in + 3*104 + uintptr(i)*8)) ^= *(*vec)(unsafe.Pointer(v6))
			goto _5
		_5:
			;
			i = i + 1
		}
		goto _1
	_1:
		;
		j = j - 1
	}
}

func butterflies_tr(tls *libc.TLS, out uintptr, in uintptr) {
	bp := tls.Alloc(15696)
	defer tls.Free(15696)
	var b, i, j, k, s int32
	var beta [6]uint16_t
	var consts_ptr uint64_t
	var reversal [128]uint8
	var _ /* buf at bp+1352 */ [2][64]vec
	var _ /* consts at bp+2376 */ [128][13]vec
	var _ /* pre at bp+104 */ [6][2][13]vec
	var _ /* tmp at bp+0 */ [13]vec
	_, _, _, _, _, _, _, _ = b, beta, consts_ptr, i, j, k, reversal, s
	*(*[128][13]vec)(__ccgo_ptr(bp + 2376)) = [128][13]vec{
		0: {
			0:  uint64(0x6969969669699696),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966669966999966),
			3:  uint64(0xFF0000FF00FFFF00),
			4:  uint64(0xCC3333CCCC3333CC),
			5:  uint64(0x9966669966999966),
			6:  uint64(0x6666666666666666),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xCCCC33333333CCCC),
			9:  uint64(0x5A5A5A5A5A5A5A5A),
			10: uint64(0x55AAAA55AA5555AA),
			11: uint64(0x0FF0F00FF00F0FF0),
			12: uint64(0x5AA55AA5A55AA55A),
		},
		1: {
			0:  uint64(0x6969969669699696),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966669966999966),
			3:  uint64(0xFF0000FF00FFFF00),
			4:  uint64(0xCC3333CCCC3333CC),
			5:  uint64(0x9966669966999966),
			6:  uint64(0x6666666666666666),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xCCCC33333333CCCC),
			9:  uint64(0x5A5A5A5A5A5A5A5A),
			10: uint64(0x55AAAA55AA5555AA),
			11: uint64(0x0FF0F00FF00F0FF0),
			12: uint64(0x5AA55AA5A55AA55A),
		},
		2: {
			0:  uint64(0xA55A5AA55AA5A55A),
			1:  uint64(0x6969696996969696),
			2:  uint64(0x5AA55AA5A55AA55A),
			3:  uint64(0x9999999966666666),
			4:  uint64(0x3C3CC3C3C3C33C3C),
			5:  uint64(0xFFFF0000FFFF0000),
			7:  uint64(0xCC33CC3333CC33CC),
			9:  uint64(0x3C3C3C3C3C3C3C3C),
			10: uint64(0xAA5555AAAA5555AA),
			11: uint64(0xC33C3CC33CC3C33C),
			12: uint64(0x00FFFF0000FFFF00),
		},
		3: {
			0:  uint64(0xA55A5AA55AA5A55A),
			1:  uint64(0x6969696996969696),
			2:  uint64(0x5AA55AA5A55AA55A),
			3:  uint64(0x6666666699999999),
			4:  uint64(0xC3C33C3C3C3CC3C3),
			5:  uint64(0x0000FFFF0000FFFF),
			7:  uint64(0x33CC33CCCC33CC33),
			9:  uint64(0x3C3C3C3C3C3C3C3C),
			10: uint64(0xAA5555AAAA5555AA),
			11: uint64(0xC33C3CC33CC3C33C),
			12: uint64(0xFF0000FFFF0000FF),
		},
		4: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0xA5A5A5A55A5A5A5A),
			2:  uint64(0x0FF0F00FF00F0FF0),
			3:  uint64(0x9669966969966996),
			4:  uint64(0x0000FFFFFFFF0000),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0xA55A5AA55AA5A55A),
			7:  uint64(0x00FFFF0000FFFF00),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAA55555555AAAA),
		},
		5: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0xA5A5A5A55A5A5A5A),
			2:  uint64(0x0FF0F00FF00F0FF0),
			3:  uint64(0x6996699696699669),
			4:  uint64(0xFFFF00000000FFFF),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0x5AA5A55AA55A5AA5),
			7:  uint64(0xFF0000FFFF0000FF),
			8:  uint64(0xFFFFFFFFFFFFFFFF),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0x5555AAAAAAAA5555),
		},
		6: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0x5A5A5A5AA5A5A5A5),
			2:  uint64(0xF00F0FF00FF0F00F),
			3:  uint64(0x6996699696699669),
			4:  uint64(0x0000FFFFFFFF0000),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0x5AA5A55AA55A5AA5),
			7:  uint64(0xFF0000FFFF0000FF),
			8:  uint64(0xFFFFFFFFFFFFFFFF),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAA55555555AAAA),
		},
		7: {
			0:  uint64(0xFFFFFFFF00000000),
			1:  uint64(0x5A5A5A5AA5A5A5A5),
			2:  uint64(0xF00F0FF00FF0F00F),
			3:  uint64(0x9669966969966996),
			4:  uint64(0xFFFF00000000FFFF),
			5:  uint64(0x33333333CCCCCCCC),
			6:  uint64(0xA55A5AA55AA5A55A),
			7:  uint64(0x00FFFF0000FFFF00),
			9:  uint64(0xC33CC33CC33CC33C),
			10: uint64(0x0F0FF0F00F0FF0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0x5555AAAAAAAA5555),
		},
		8: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x9966996699669966),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x9999999966666666),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x6666999999996666),
		},
		9: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x9966996699669966),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x6666666699999999),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x9999666666669999),
		},
		10: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x6699669966996699),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x6666666699999999),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x9999666666669999),
		},
		11: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0xAA55AA5555AA55AA),
			5:  uint64(0x6699669966996699),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x9999999966666666),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x6666999999996666),
		},
		12: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x9966996699669966),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x9999999966666666),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x6666999999996666),
		},
		13: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x9966996699669966),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0xC3C3C3C33C3C3C3C),
			8:  uint64(0xC33CC33C3CC33CC3),
			9:  uint64(0x3333CCCC3333CCCC),
			10: uint64(0x6666666699999999),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x9999666666669999),
		},
		14: {
			0:  uint64(0xC33C3CC33CC3C33C),
			1:  uint64(0x6699996699666699),
			2:  uint64(0x9966996699669966),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x6699669966996699),
			6:  uint64(0x5AA5A55A5AA5A55A),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x6666666699999999),
			11: uint64(0xC33CC33CC33CC33C),
			12: uint64(0x9999666666669999),
		},
		15: {
			0:  uint64(0x3CC3C33CC33C3CC3),
			1:  uint64(0x9966669966999966),
			2:  uint64(0x6699669966996699),
			3:  uint64(0x6969969669699696),
			4:  uint64(0x55AA55AAAA55AA55),
			5:  uint64(0x6699669966996699),
			6:  uint64(0xA55A5AA5A55A5AA5),
			7:  uint64(0x3C3C3C3CC3C3C3C3),
			8:  uint64(0x3CC33CC3C33CC33C),
			9:  uint64(0xCCCC3333CCCC3333),
			10: uint64(0x9999999966666666),
			11: uint64(0x3CC33CC33CC33CC3),
			12: uint64(0x6666999999996666),
		},
		16: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		17: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		18: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		19: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		20: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		21: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		22: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		23: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0x55555555AAAAAAAA),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		24: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		25: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		26: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		27: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x9669699696696996),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		28: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x6996699669966996),
		},
		29: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0xA55AA55A5AA55AA5),
			4:  uint64(0x55AAAA55AA5555AA),
			5:  uint64(0x0FF0F00F0FF0F00F),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0xAAAAAAAA55555555),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0x0000FFFFFFFF0000),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x9669966996699669),
		},
		30: {
			0:  uint64(0x3C3CC3C3C3C33C3C),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0xF00FF00F0FF00FF0),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0x5AA55AA55AA55AA5),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0x3333CCCCCCCC3333),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0xFF0000FF00FFFF00),
			12: uint64(0x9669966996699669),
		},
		31: {
			0:  uint64(0xC3C33C3C3C3CC3C3),
			1:  uint64(0xAAAAAAAA55555555),
			2:  uint64(0x0FF00FF0F00FF00F),
			3:  uint64(0x5AA55AA5A55AA55A),
			4:  uint64(0xAA5555AA55AAAA55),
			5:  uint64(0xF00F0FF0F00F0FF0),
			6:  uint64(0x6996966969969669),
			7:  uint64(0xA55AA55AA55AA55A),
			8:  uint64(0x55555555AAAAAAAA),
			9:  uint64(0xCCCC33333333CCCC),
			10: uint64(0xFFFF00000000FFFF),
			11: uint64(0x00FFFF00FF0000FF),
			12: uint64(0x6996699669966996),
		},
		32: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		33: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		34: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		35: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		36: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		37: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		38: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		39: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		40: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		41: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		42: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		43: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		44: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		45: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		46: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		47: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0xAAAAAAAAAAAAAAAA),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		48: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		49: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		50: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		51: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		52: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		53: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		54: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		55: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0x0000FFFF0000FFFF),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		56: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		57: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		58: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		59: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0xC33C3CC3C33C3CC3),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		60: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		61: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0x55AA55AA55AA55AA),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		62: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0xFFFF0000FFFF0000),
			6:  uint64(0x0F0F0F0FF0F0F0F0),
			7:  uint64(0x00FFFF00FF0000FF),
			8:  uint64(0xCC3333CC33CCCC33),
			9:  uint64(0xFF0000FF00FFFF00),
			10: uint64(0x6996966996696996),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		63: {
			0:  uint64(0x3CC3C33C3CC3C33C),
			1:  uint64(0x5555555555555555),
			2:  uint64(0xFFFF0000FFFF0000),
			3:  uint64(0x3CC3C33C3CC3C33C),
			4:  uint64(0xAA55AA55AA55AA55),
			5:  uint64(0x0000FFFF0000FFFF),
			6:  uint64(0xF0F0F0F00F0F0F0F),
			7:  uint64(0xFF0000FF00FFFF00),
			8:  uint64(0x33CCCC33CC3333CC),
			9:  uint64(0x00FFFF00FF0000FF),
			10: uint64(0x9669699669969669),
			11: uint64(0xA55A5AA55AA5A55A),
			12: uint64(0x6996966996696996),
		},
		64: {
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		65: {
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		66: {
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		67: {
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		68: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		69: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		70: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		71: {
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		72: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		73: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		74: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		75: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		76: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		77: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		78: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		79: {
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		80: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		81: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		82: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		83: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		84: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		85: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		86: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		87: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		88: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		89: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		90: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		91: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		92: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		93: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		94: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		95: {
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		96: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		97: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		98: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		99: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		100: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		101: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		102: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		103: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		104: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		105: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		106: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		107: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		108: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		109: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		110: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		111: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		112: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		113: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		114: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		115: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		116: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		117: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		118: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		119: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		120: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		121: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		122: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		123: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		124: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		125: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		126: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
		127: {
			1:  uint64(0xFFFFFFFFFFFFFFFF),
			2:  uint64(0xFFFFFFFFFFFFFFFF),
			3:  uint64(0xFFFFFFFFFFFFFFFF),
			4:  uint64(0xFFFFFFFFFFFFFFFF),
			5:  uint64(0xFFFFFFFFFFFFFFFF),
			6:  uint64(0xFFFFFFFFFFFFFFFF),
			7:  uint64(0xFFFFFFFF00000000),
			8:  uint64(0xFFFF0000FFFF0000),
			9:  uint64(0xFF00FF00FF00FF00),
			10: uint64(0xF0F0F0F0F0F0F0F0),
			11: uint64(0xCCCCCCCCCCCCCCCC),
			12: uint64(0xAAAAAAAAAAAAAAAA),
		},
	}
	consts_ptr = uint64(128)
	reversal = [128]uint8{
		1:   uint8(64),
		2:   uint8(32),
		3:   uint8(96),
		4:   uint8(16),
		5:   uint8(80),
		6:   uint8(48),
		7:   uint8(112),
		8:   uint8(8),
		9:   uint8(72),
		10:  uint8(40),
		11:  uint8(104),
		12:  uint8(24),
		13:  uint8(88),
		14:  uint8(56),
		15:  uint8(120),
		16:  uint8(4),
		17:  uint8(68),
		18:  uint8(36),
		19:  uint8(100),
		20:  uint8(20),
		21:  uint8(84),
		22:  uint8(52),
		23:  uint8(116),
		24:  uint8(12),
		25:  uint8(76),
		26:  uint8(44),
		27:  uint8(108),
		28:  uint8(28),
		29:  uint8(92),
		30:  uint8(60),
		31:  uint8(124),
		32:  uint8(2),
		33:  uint8(66),
		34:  uint8(34),
		35:  uint8(98),
		36:  uint8(18),
		37:  uint8(82),
		38:  uint8(50),
		39:  uint8(114),
		40:  uint8(10),
		41:  uint8(74),
		42:  uint8(42),
		43:  uint8(106),
		44:  uint8(26),
		45:  uint8(90),
		46:  uint8(58),
		47:  uint8(122),
		48:  uint8(6),
		49:  uint8(70),
		50:  uint8(38),
		51:  uint8(102),
		52:  uint8(22),
		53:  uint8(86),
		54:  uint8(54),
		55:  uint8(118),
		56:  uint8(14),
		57:  uint8(78),
		58:  uint8(46),
		59:  uint8(110),
		60:  uint8(30),
		61:  uint8(94),
		62:  uint8(62),
		63:  uint8(126),
		64:  uint8(1),
		65:  uint8(65),
		66:  uint8(33),
		67:  uint8(97),
		68:  uint8(17),
		69:  uint8(81),
		70:  uint8(49),
		71:  uint8(113),
		72:  uint8(9),
		73:  uint8(73),
		74:  uint8(41),
		75:  uint8(105),
		76:  uint8(25),
		77:  uint8(89),
		78:  uint8(57),
		79:  uint8(121),
		80:  uint8(5),
		81:  uint8(69),
		82:  uint8(37),
		83:  uint8(101),
		84:  uint8(21),
		85:  uint8(85),
		86:  uint8(53),
		87:  uint8(117),
		88:  uint8(13),
		89:  uint8(77),
		90:  uint8(45),
		91:  uint8(109),
		92:  uint8(29),
		93:  uint8(93),
		94:  uint8(61),
		95:  uint8(125),
		96:  uint8(3),
		97:  uint8(67),
		98:  uint8(35),
		99:  uint8(99),
		100: uint8(19),
		101: uint8(83),
		102: uint8(51),
		103: uint8(115),
		104: uint8(11),
		105: uint8(75),
		106: uint8(43),
		107: uint8(107),
		108: uint8(27),
		109: uint8(91),
		110: uint8(59),
		111: uint8(123),
		112: uint8(7),
		113: uint8(71),
		114: uint8(39),
		115: uint8(103),
		116: uint8(23),
		117: uint8(87),
		118: uint8(55),
		119: uint8(119),
		120: uint8(15),
		121: uint8(79),
		122: uint8(47),
		123: uint8(111),
		124: uint8(31),
		125: uint8(95),
		126: uint8(63),
		127: uint8(127),
	}
	beta = [6]uint16_t{
		0: uint16(5246),
		1: uint16(5306),
		2: uint16(6039),
		3: uint16(6685),
		4: uint16(4905),
		5: uint16(6755),
	}
	//
	i = int32(6)
	for {
		if !(i >= 0) {
			break
		}
		s = int32(1) << i
		consts_ptr = consts_ptr - libc.Uint64FromInt32(s)
		j = 0
		for {
			if !(j < int32(128)) {
				break
			}
			k = j
			for {
				if !(k < j+s) {
					break
				}
				b = 0
				for {
					if !(b < int32(GFBITS)) {
						break
					}
					*(*vec)(__ccgo_ptr(in + uintptr(k)*104 + uintptr(b)*8)) ^= *(*vec)(__ccgo_ptr(in + uintptr(k+s)*104 + uintptr(b)*8))
					goto _4
				_4:
					;
					b = b + 1
				}
				PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp, in+uintptr(k)*104, bp+2376+uintptr(consts_ptr+libc.Uint64FromInt32(k-j))*104)
				b = 0
				for {
					if !(b < int32(GFBITS)) {
						break
					}
					*(*vec)(__ccgo_ptr(in + uintptr(k+s)*104 + uintptr(b)*8)) ^= (*(*[13]vec)(__ccgo_ptr(bp)))[b]
					goto _5
				_5:
					;
					b = b + 1
				}
				goto _3
			_3:
				;
				k = k + 1
			}
			goto _2
		_2:
			;
			j = j + int32(2)*s
		}
		goto _1
	_1:
		;
		i = i - 1
	}
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		k = 0
		for {
			if !(k < int32(128)) {
				break
			}
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*8)) = *(*vec)(__ccgo_ptr(in + uintptr(reversal[k])*104 + uintptr(i)*8))
			goto _7
		_7:
			;
			k = k + 1
		}
		PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1352, bp+1352)
		PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls, bp+1352+1*512, bp+1352+1*512)
		k = 0
		for {
			if !(k < int32(2)) {
				break
			}
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 32*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 33*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 32*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 33*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 35*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 33*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 35*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 34*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 35*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 34*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 38*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 34*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 38*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 39*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 38*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 39*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 37*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 39*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 37*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 36*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 37*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 3*208 + uintptr(k)*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 36*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 44*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 36*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 44*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 45*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 44*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 45*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 47*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 45*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 47*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 46*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 47*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 46*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 42*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 46*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 42*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 43*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 42*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 43*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 41*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 43*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 41*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 40*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 41*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 4*208 + uintptr(k)*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 40*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 56*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 40*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 56*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 57*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 56*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 57*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 59*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 57*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 59*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 58*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 59*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 58*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 62*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 58*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 62*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 63*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 62*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 63*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 61*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 63*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 61*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 60*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 61*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 3*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 60*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 52*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 60*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 52*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 53*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 52*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 53*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 55*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 53*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 55*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 54*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 55*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 54*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 50*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 54*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 50*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 51*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 50*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 51*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 49*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 51*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 49*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 48*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 49*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 5*208 + uintptr(k)*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 48*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 16*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 48*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 16*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 17*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 16*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 17*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 19*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 17*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 19*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 18*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 19*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 18*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 22*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 18*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 22*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 23*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 22*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 23*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 21*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 23*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 21*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 20*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 21*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 3*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 20*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 28*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 20*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 28*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 29*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 28*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 29*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 31*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 29*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 31*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 30*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 31*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 30*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 26*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 30*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 26*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 27*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 26*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 27*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 25*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 27*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 25*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 24*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 25*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 4*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 24*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 8*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 24*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 8*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 9*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 8*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 9*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 11*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 9*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 11*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 10*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 11*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 10*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 14*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 10*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 14*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 15*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 14*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 15*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 13*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 15*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 13*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 12*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 13*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 3*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 12*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 4*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 12*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 4*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 5*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 4*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 5*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 7*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 5*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 7*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 6*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 7*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 2*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 6*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 2*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 6*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 2*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 3*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 2*8))
			*(*vec)(__ccgo_ptr(bp + 104 + 1*208 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 3*8))
			*(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 1*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 3*8))
			*(*vec)(__ccgo_ptr(bp + 104 + uintptr(k)*104 + uintptr(i)*8)) ^= *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 1*8))
			*(*vec)(__ccgo_ptr(out + uintptr(k)*104 + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512)) ^ *(*vec)(__ccgo_ptr(bp + 1352 + uintptr(k)*512 + 1*8))
			goto _8
		_8:
			;
			k = k + 1
		}
		goto _6
	_6:
		;
		i = i + 1
	}
	j = 0
	for {
		if !(j < int32(GFBITS)) {
			break
		}
		(*(*[13]vec)(__ccgo_ptr(bp)))[j] = PQCLEAN_MCELIECE460896_VEC_vec_setbits(tls, libc.Uint64FromInt32(libc.Int32FromUint16(beta[0])>>j&int32(1)))
		goto _9
	_9:
		;
		j = j + 1
	}
	PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, out+2*104, bp+104, bp)
	PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, out+3*104, bp+104+1*104, bp)
	i = int32(1)
	for {
		if !(i < int32(6)) {
			break
		}
		j = 0
		for {
			if !(j < int32(GFBITS)) {
				break
			}
			(*(*[13]vec)(__ccgo_ptr(bp)))[j] = PQCLEAN_MCELIECE460896_VEC_vec_setbits(tls, libc.Uint64FromInt32(libc.Int32FromUint16(beta[i])>>j&int32(1)))
			goto _11
		_11:
			;
			j = j + 1
		}
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+104+uintptr(i)*208, bp+104+uintptr(i)*208, bp)
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+104+uintptr(i)*208+1*104, bp+104+uintptr(i)*208+1*104, bp)
		b = 0
		for {
			if !(b < int32(GFBITS)) {
				break
			}
			*(*vec)(__ccgo_ptr(out + 2*104 + uintptr(b)*8)) ^= *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*208 + uintptr(b)*8))
			*(*vec)(__ccgo_ptr(out + 3*104 + uintptr(b)*8)) ^= *(*vec)(__ccgo_ptr(bp + 104 + uintptr(i)*208 + 1*104 + uintptr(b)*8))
			goto _12
		_12:
			;
			b = b + 1
		}
		goto _10
	_10:
		;
		i = i + 1
	}
}

// C documentation
//
//	/* justifying the length of the output */
func postprocess1(tls *libc.TLS, out uintptr) {
	var i int32
	_ = i
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		*(*vec)(__ccgo_ptr(out + 3*104 + uintptr(i)*8)) = uint64(0)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_fft_tr(tls *libc.TLS, out uintptr, in uintptr) {
	butterflies_tr(tls, out, in)
	radix_conversions_tr(tls, out)
	postprocess1(tls, out)
}

const NROUNDS = 24
const SHA3_256_RATE = 136
const SHA3_384_RATE = 104
const SHA3_512_RATE = 72
const SHAKE128_RATE = 168
const SHAKE256_RATE = 136

type shake128incctx = struct {
	Fctx uintptr
}

type shake128ctx = struct {
	Fctx uintptr
}

type shake256incctx = struct {
	Fctx uintptr
}

type shake256ctx = struct {
	Fctx uintptr
}

type sha3_256incctx = struct {
	Fctx uintptr
}

type sha3_384incctx = struct {
	Fctx uintptr
}

type sha3_512incctx = struct {
	Fctx uintptr
}

// C documentation
//
//	/*************************************************
//	 * Name:        load64
//	 *
//	 * Description: Load 8 bytes into uint64_t in little-endian order
//	 *
//	 * Arguments:   - const uint8_t *x: pointer to input byte array
//	 *
//	 * Returns the loaded 64-bit unsigned integer
//	 **************************************************/
func load64(tls *libc.TLS, x uintptr) (r1 uint64_t) {
	var i size_t
	var r uint64_t
	_, _ = i, r
	r = uint64(0)
	i = uint64(0)
	for {
		if !(i < uint64(8)) {
			break
		}
		r = r | uint64(*(*uint8_t)(__ccgo_ptr(x + uintptr(i))))<<(uint64(8)*i)
		goto _1
	_1:
		;
		i = i + 1
	}
	return r
}

// C documentation
//
//	/*************************************************
//	 * Name:        store64
//	 *
//	 * Description: Store a 64-bit integer to a byte array in little-endian order
//	 *
//	 * Arguments:   - uint8_t *x: pointer to the output byte array
//	 *              - uint64_t u: input 64-bit unsigned integer
//	 **************************************************/
func store64(tls *libc.TLS, x unsafe.Pointer, u uint64_t) {
	var i size_t
	_ = i
	i = uint64(0)
	for {
		if !(i < uint64(8)) {
			break
		}
		*(*uint8_t)(unsafe.Add(x, uintptr(i))) = uint8(u >> (libc.Uint64FromInt32(8) * i))
		goto _1
	_1:
		;
		i = i + 1
	}
}

// C documentation
//
//	/* Keccak round constants */
var KeccakF_RoundConstants = [24]uint64_t{
	0:  uint64(0x0000000000000001),
	1:  uint64(0x0000000000008082),
	2:  uint64(0x800000000000808a),
	3:  uint64(0x8000000080008000),
	4:  uint64(0x000000000000808b),
	5:  uint64(0x0000000080000001),
	6:  uint64(0x8000000080008081),
	7:  uint64(0x8000000000008009),
	8:  uint64(0x000000000000008a),
	9:  uint64(0x0000000000000088),
	10: uint64(0x0000000080008009),
	11: uint64(0x000000008000000a),
	12: uint64(0x000000008000808b),
	13: uint64(0x800000000000008b),
	14: uint64(0x8000000000008089),
	15: uint64(0x8000000000008003),
	16: uint64(0x8000000000008002),
	17: uint64(0x8000000000000080),
	18: uint64(0x000000000000800a),
	19: uint64(0x800000008000000a),
	20: uint64(0x8000000080008081),
	21: uint64(0x8000000000008080),
	22: uint64(0x0000000080000001),
	23: uint64(0x8000000080008008),
}

// C documentation
//
//	/*************************************************
//	 * Name:        KeccakF1600_StatePermute
//	 *
//	 * Description: The Keccak F1600 Permutation
//	 *
//	 * Arguments:   - uint64_t *state: pointer to input/output Keccak state
//	 **************************************************/
func KeccakF1600_StatePermute(tls *libc.TLS, state unsafe.Pointer) {
	var Aba, Abe, Abi, Abo, Abu, Aga, Age, Agi, Ago, Agu, Aka, Ake, Aki, Ako, Aku, Ama, Ame, Ami, Amo, Amu, Asa, Ase, Asi, Aso, Asu, BCa, BCe, BCi, BCo, BCu, Da, De, Di, Do, Du, Eba, Ebe, Ebi, Ebo, Ebu, Ega, Ege, Egi, Ego, Egu, Eka, Eke, Eki, Eko, Eku, Ema, Eme, Emi, Emo, Emu, Esa, Ese, Esi, Eso, Esu uint64_t
	var round int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Aba, Abe, Abi, Abo, Abu, Aga, Age, Agi, Ago, Agu, Aka, Ake, Aki, Ako, Aku, Ama, Ame, Ami, Amo, Amu, Asa, Ase, Asi, Aso, Asu, BCa, BCe, BCi, BCo, BCu, Da, De, Di, Do, Du, Eba, Ebe, Ebi, Ebo, Ebu, Ega, Ege, Egi, Ego, Egu, Eka, Eke, Eki, Eko, Eku, Ema, Eme, Emi, Emo, Emu, Esa, Ese, Esi, Eso, Esu, round
	// copyFromState(A, state)
	Aba = *(*uint64_t)(state)
	Abe = *(*uint64_t)(unsafe.Add(state, 8))
	Abi = *(*uint64_t)(unsafe.Add(state, 16))
	Abo = *(*uint64_t)(unsafe.Add(state, 24))
	Abu = *(*uint64_t)(unsafe.Add(state, 32))
	Aga = *(*uint64_t)(unsafe.Add(state, 40))
	Age = *(*uint64_t)(unsafe.Add(state, 48))
	Agi = *(*uint64_t)(unsafe.Add(state, 56))
	Ago = *(*uint64_t)(unsafe.Add(state, 64))
	Agu = *(*uint64_t)(unsafe.Add(state, 72))
	Aka = *(*uint64_t)(unsafe.Add(state, 80))
	Ake = *(*uint64_t)(unsafe.Add(state, 88))
	Aki = *(*uint64_t)(unsafe.Add(state, 96))
	Ako = *(*uint64_t)(unsafe.Add(state, 104))
	Aku = *(*uint64_t)(unsafe.Add(state, 112))
	Ama = *(*uint64_t)(unsafe.Add(state, 120))
	Ame = *(*uint64_t)(unsafe.Add(state, 128))
	Ami = *(*uint64_t)(unsafe.Add(state, 136))
	Amo = *(*uint64_t)(unsafe.Add(state, 144))
	Amu = *(*uint64_t)(unsafe.Add(state, 152))
	Asa = *(*uint64_t)(unsafe.Add(state, 160))
	Ase = *(*uint64_t)(unsafe.Add(state, 168))
	Asi = *(*uint64_t)(unsafe.Add(state, 176))
	Aso = *(*uint64_t)(unsafe.Add(state, 184))
	Asu = *(*uint64_t)(unsafe.Add(state, 192))
	round = 0
	for {
		if !(round < int32(NROUNDS)) {
			break
		}
		//    prepareTheta
		BCa = Aba ^ Aga ^ Aka ^ Ama ^ Asa
		BCe = Abe ^ Age ^ Ake ^ Ame ^ Ase
		BCi = Abi ^ Agi ^ Aki ^ Ami ^ Asi
		BCo = Abo ^ Ago ^ Ako ^ Amo ^ Aso
		BCu = Abu ^ Agu ^ Aku ^ Amu ^ Asu
		// thetaRhoPiChiIotaPrepareTheta(round  , A, E)
		Da = BCu ^ (BCe<<libc.Int32FromInt32(1) ^ BCe>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		De = BCa ^ (BCi<<libc.Int32FromInt32(1) ^ BCi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Di = BCe ^ (BCo<<libc.Int32FromInt32(1) ^ BCo>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Do = BCi ^ (BCu<<libc.Int32FromInt32(1) ^ BCu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Du = BCo ^ (BCa<<libc.Int32FromInt32(1) ^ BCa>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Aba = Aba ^ Da
		BCa = Aba
		Age = Age ^ De
		BCe = Age<<libc.Int32FromInt32(44) ^ Age>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(44))
		Aki = Aki ^ Di
		BCi = Aki<<libc.Int32FromInt32(43) ^ Aki>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(43))
		Amo = Amo ^ Do
		BCo = Amo<<libc.Int32FromInt32(21) ^ Amo>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(21))
		Asu = Asu ^ Du
		BCu = Asu<<libc.Int32FromInt32(14) ^ Asu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(14))
		Eba = BCa ^ ^BCe&BCi
		Eba = Eba ^ KeccakF_RoundConstants[round]
		Ebe = BCe ^ ^BCi&BCo
		Ebi = BCi ^ ^BCo&BCu
		Ebo = BCo ^ ^BCu&BCa
		Ebu = BCu ^ ^BCa&BCe
		Abo = Abo ^ Do
		BCa = Abo<<libc.Int32FromInt32(28) ^ Abo>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(28))
		Agu = Agu ^ Du
		BCe = Agu<<libc.Int32FromInt32(20) ^ Agu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(20))
		Aka = Aka ^ Da
		BCi = Aka<<libc.Int32FromInt32(3) ^ Aka>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(3))
		Ame = Ame ^ De
		BCo = Ame<<libc.Int32FromInt32(45) ^ Ame>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(45))
		Asi = Asi ^ Di
		BCu = Asi<<libc.Int32FromInt32(61) ^ Asi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(61))
		Ega = BCa ^ ^BCe&BCi
		Ege = BCe ^ ^BCi&BCo
		Egi = BCi ^ ^BCo&BCu
		Ego = BCo ^ ^BCu&BCa
		Egu = BCu ^ ^BCa&BCe
		Abe = Abe ^ De
		BCa = Abe<<libc.Int32FromInt32(1) ^ Abe>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1))
		Agi = Agi ^ Di
		BCe = Agi<<libc.Int32FromInt32(6) ^ Agi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(6))
		Ako = Ako ^ Do
		BCi = Ako<<libc.Int32FromInt32(25) ^ Ako>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(25))
		Amu = Amu ^ Du
		BCo = Amu<<libc.Int32FromInt32(8) ^ Amu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(8))
		Asa = Asa ^ Da
		BCu = Asa<<libc.Int32FromInt32(18) ^ Asa>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(18))
		Eka = BCa ^ ^BCe&BCi
		Eke = BCe ^ ^BCi&BCo
		Eki = BCi ^ ^BCo&BCu
		Eko = BCo ^ ^BCu&BCa
		Eku = BCu ^ ^BCa&BCe
		Abu = Abu ^ Du
		BCa = Abu<<libc.Int32FromInt32(27) ^ Abu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(27))
		Aga = Aga ^ Da
		BCe = Aga<<libc.Int32FromInt32(36) ^ Aga>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(36))
		Ake = Ake ^ De
		BCi = Ake<<libc.Int32FromInt32(10) ^ Ake>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(10))
		Ami = Ami ^ Di
		BCo = Ami<<libc.Int32FromInt32(15) ^ Ami>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(15))
		Aso = Aso ^ Do
		BCu = Aso<<libc.Int32FromInt32(56) ^ Aso>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(56))
		Ema = BCa ^ ^BCe&BCi
		Eme = BCe ^ ^BCi&BCo
		Emi = BCi ^ ^BCo&BCu
		Emo = BCo ^ ^BCu&BCa
		Emu = BCu ^ ^BCa&BCe
		Abi = Abi ^ Di
		BCa = Abi<<libc.Int32FromInt32(62) ^ Abi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(62))
		Ago = Ago ^ Do
		BCe = Ago<<libc.Int32FromInt32(55) ^ Ago>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(55))
		Aku = Aku ^ Du
		BCi = Aku<<libc.Int32FromInt32(39) ^ Aku>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(39))
		Ama = Ama ^ Da
		BCo = Ama<<libc.Int32FromInt32(41) ^ Ama>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(41))
		Ase = Ase ^ De
		BCu = Ase<<libc.Int32FromInt32(2) ^ Ase>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(2))
		Esa = BCa ^ ^BCe&BCi
		Ese = BCe ^ ^BCi&BCo
		Esi = BCi ^ ^BCo&BCu
		Eso = BCo ^ ^BCu&BCa
		Esu = BCu ^ ^BCa&BCe
		//    prepareTheta
		BCa = Eba ^ Ega ^ Eka ^ Ema ^ Esa
		BCe = Ebe ^ Ege ^ Eke ^ Eme ^ Ese
		BCi = Ebi ^ Egi ^ Eki ^ Emi ^ Esi
		BCo = Ebo ^ Ego ^ Eko ^ Emo ^ Eso
		BCu = Ebu ^ Egu ^ Eku ^ Emu ^ Esu
		// thetaRhoPiChiIotaPrepareTheta(round+1, E, A)
		Da = BCu ^ (BCe<<libc.Int32FromInt32(1) ^ BCe>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		De = BCa ^ (BCi<<libc.Int32FromInt32(1) ^ BCi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Di = BCe ^ (BCo<<libc.Int32FromInt32(1) ^ BCo>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Do = BCi ^ (BCu<<libc.Int32FromInt32(1) ^ BCu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Du = BCo ^ (BCa<<libc.Int32FromInt32(1) ^ BCa>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1)))
		Eba = Eba ^ Da
		BCa = Eba
		Ege = Ege ^ De
		BCe = Ege<<libc.Int32FromInt32(44) ^ Ege>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(44))
		Eki = Eki ^ Di
		BCi = Eki<<libc.Int32FromInt32(43) ^ Eki>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(43))
		Emo = Emo ^ Do
		BCo = Emo<<libc.Int32FromInt32(21) ^ Emo>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(21))
		Esu = Esu ^ Du
		BCu = Esu<<libc.Int32FromInt32(14) ^ Esu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(14))
		Aba = BCa ^ ^BCe&BCi
		Aba = Aba ^ KeccakF_RoundConstants[round+int32(1)]
		Abe = BCe ^ ^BCi&BCo
		Abi = BCi ^ ^BCo&BCu
		Abo = BCo ^ ^BCu&BCa
		Abu = BCu ^ ^BCa&BCe
		Ebo = Ebo ^ Do
		BCa = Ebo<<libc.Int32FromInt32(28) ^ Ebo>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(28))
		Egu = Egu ^ Du
		BCe = Egu<<libc.Int32FromInt32(20) ^ Egu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(20))
		Eka = Eka ^ Da
		BCi = Eka<<libc.Int32FromInt32(3) ^ Eka>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(3))
		Eme = Eme ^ De
		BCo = Eme<<libc.Int32FromInt32(45) ^ Eme>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(45))
		Esi = Esi ^ Di
		BCu = Esi<<libc.Int32FromInt32(61) ^ Esi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(61))
		Aga = BCa ^ ^BCe&BCi
		Age = BCe ^ ^BCi&BCo
		Agi = BCi ^ ^BCo&BCu
		Ago = BCo ^ ^BCu&BCa
		Agu = BCu ^ ^BCa&BCe
		Ebe = Ebe ^ De
		BCa = Ebe<<libc.Int32FromInt32(1) ^ Ebe>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(1))
		Egi = Egi ^ Di
		BCe = Egi<<libc.Int32FromInt32(6) ^ Egi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(6))
		Eko = Eko ^ Do
		BCi = Eko<<libc.Int32FromInt32(25) ^ Eko>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(25))
		Emu = Emu ^ Du
		BCo = Emu<<libc.Int32FromInt32(8) ^ Emu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(8))
		Esa = Esa ^ Da
		BCu = Esa<<libc.Int32FromInt32(18) ^ Esa>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(18))
		Aka = BCa ^ ^BCe&BCi
		Ake = BCe ^ ^BCi&BCo
		Aki = BCi ^ ^BCo&BCu
		Ako = BCo ^ ^BCu&BCa
		Aku = BCu ^ ^BCa&BCe
		Ebu = Ebu ^ Du
		BCa = Ebu<<libc.Int32FromInt32(27) ^ Ebu>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(27))
		Ega = Ega ^ Da
		BCe = Ega<<libc.Int32FromInt32(36) ^ Ega>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(36))
		Eke = Eke ^ De
		BCi = Eke<<libc.Int32FromInt32(10) ^ Eke>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(10))
		Emi = Emi ^ Di
		BCo = Emi<<libc.Int32FromInt32(15) ^ Emi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(15))
		Eso = Eso ^ Do
		BCu = Eso<<libc.Int32FromInt32(56) ^ Eso>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(56))
		Ama = BCa ^ ^BCe&BCi
		Ame = BCe ^ ^BCi&BCo
		Ami = BCi ^ ^BCo&BCu
		Amo = BCo ^ ^BCu&BCa
		Amu = BCu ^ ^BCa&BCe
		Ebi = Ebi ^ Di
		BCa = Ebi<<libc.Int32FromInt32(62) ^ Ebi>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(62))
		Ego = Ego ^ Do
		BCe = Ego<<libc.Int32FromInt32(55) ^ Ego>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(55))
		Eku = Eku ^ Du
		BCi = Eku<<libc.Int32FromInt32(39) ^ Eku>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(39))
		Ema = Ema ^ Da
		BCo = Ema<<libc.Int32FromInt32(41) ^ Ema>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(41))
		Ese = Ese ^ De
		BCu = Ese<<libc.Int32FromInt32(2) ^ Ese>>(libc.Int32FromInt32(64)-libc.Int32FromInt32(2))
		Asa = BCa ^ ^BCe&BCi
		Ase = BCe ^ ^BCi&BCo
		Asi = BCi ^ ^BCo&BCu
		Aso = BCo ^ ^BCu&BCa
		Asu = BCu ^ ^BCa&BCe
		goto _1
	_1:
		;
		round = round + int32(2)
	}
	// copyToState(state, A)
	*(*uint64_t)(state) = Aba
	*(*uint64_t)(unsafe.Add(state, 8)) = Abe
	*(*uint64_t)(unsafe.Add(state, 16)) = Abi
	*(*uint64_t)(unsafe.Add(state, 24)) = Abo
	*(*uint64_t)(unsafe.Add(state, 32)) = Abu
	*(*uint64_t)(unsafe.Add(state, 40)) = Aga
	*(*uint64_t)(unsafe.Add(state, 48)) = Age
	*(*uint64_t)(unsafe.Add(state, 56)) = Agi
	*(*uint64_t)(unsafe.Add(state, 64)) = Ago
	*(*uint64_t)(unsafe.Add(state, 72)) = Agu
	*(*uint64_t)(unsafe.Add(state, 80)) = Aka
	*(*uint64_t)(unsafe.Add(state, 88)) = Ake
	*(*uint64_t)(unsafe.Add(state, 96)) = Aki
	*(*uint64_t)(unsafe.Add(state, 104)) = Ako
	*(*uint64_t)(unsafe.Add(state, 112)) = Aku
	*(*uint64_t)(unsafe.Add(state, 120)) = Ama
	*(*uint64_t)(unsafe.Add(state, 128)) = Ame
	*(*uint64_t)(unsafe.Add(state, 136)) = Ami
	*(*uint64_t)(unsafe.Add(state, 144)) = Amo
	*(*uint64_t)(unsafe.Add(state, 152)) = Amu
	*(*uint64_t)(unsafe.Add(state, 160)) = Asa
	*(*uint64_t)(unsafe.Add(state, 168)) = Ase
	*(*uint64_t)(unsafe.Add(state, 176)) = Asi
	*(*uint64_t)(unsafe.Add(state, 184)) = Aso
	*(*uint64_t)(unsafe.Add(state, 192)) = Asu
}

// C documentation
//
//	/*************************************************
//	 * Name:        keccak_absorb
//	 *
//	 * Description: Absorb step of Keccak;
//	 *              non-incremental, starts by zeroeing the state.
//	 *
//	 * Arguments:   - uint64_t *s: pointer to (uninitialized) output Keccak state
//	 *              - uint32_t r: rate in bytes (e.g., 168 for SHAKE128)
//	 *              - const uint8_t *m: pointer to input to be absorbed into s
//	 *              - size_t mlen: length of input in bytes
//	 *              - uint8_t p: domain-separation byte for different
//	 *                                 Keccak-derived functions
//	 **************************************************/
func keccak_absorb(tls *libc.TLS, s unsafe.Pointer, r uint32_t, m uintptr, mlen size_t, p uint8_t) {
	bp := tls.Alloc(208)
	defer tls.Free(208)
	var i size_t
	var v5 uintptr
	var _ /* t at bp+0 */ [200]uint8_t
	_, _ = i, v5
	/* Zero state */
	i = uint64(0)
	for {
		if !(i < uint64(25)) {
			break
		}
		*(*uint64_t)(unsafe.Add(s, uintptr(i)*8)) = uint64(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	for mlen >= uint64(r) {
		i = uint64(0)
		for {
			if !(i < uint64(r/uint32(8))) {
				break
			}
			*(*uint64_t)(unsafe.Add(s, uintptr(i)*8)) ^= load64(tls, m+uintptr(uint64(8)*i))
			goto _2
		_2:
			;
			i = i + 1
		}
		KeccakF1600_StatePermute(tls, s)
		mlen = mlen - uint64(r)
		m = m + uintptr(r)
	}
	i = uint64(0)
	for {
		if !(i < uint64(r)) {
			break
		}
		(*(*[200]uint8_t)(__ccgo_ptr(bp)))[i] = uint8(0)
		goto _3
	_3:
		;
		i = i + 1
	}
	i = uint64(0)
	for {
		if !(i < mlen) {
			break
		}
		(*(*[200]uint8_t)(__ccgo_ptr(bp)))[i] = *(*uint8_t)(__ccgo_ptr(m + uintptr(i)))
		goto _4
	_4:
		;
		i = i + 1
	}
	(*(*[200]uint8_t)(__ccgo_ptr(bp)))[i] = p
	v5 = bp + uintptr(r-uint32(1))
	*(*uint8_t)(unsafe.Pointer(v5)) = uint8_t(int32(*(*uint8_t)(unsafe.Pointer(v5))) | libc.Int32FromInt32(128))
	i = uint64(0)
	for {
		if !(i < uint64(r/uint32(8))) {
			break
		}
		*(*uint64_t)(unsafe.Add(s, uintptr(i)*8)) ^= load64(tls, bp+uintptr(uint64(8)*i))
		goto _6
	_6:
		;
		i = i + 1
	}
}

// C documentation
//
//	/*************************************************
//	 * Name:        keccak_squeezeblocks
//	 *
//	 * Description: Squeeze step of Keccak. Squeezes full blocks of r bytes each.
//	 *              Modifies the state. Can be called multiple times to keep
//	 *              squeezing, i.e., is incremental.
//	 *
//	 * Arguments:   - uint8_t *h: pointer to output blocks
//	 *              - size_t nblocks: number of blocks to be
//	 *                                                squeezed (written to h)
//	 *              - uint64_t *s: pointer to input/output Keccak state
//	 *              - uint32_t r: rate in bytes (e.g., 168 for SHAKE128)
//	 **************************************************/
func keccak_squeezeblocks(tls *libc.TLS, h unsafe.Pointer, nblocks size_t, s unsafe.Pointer, r uint32_t) {
	var i size_t
	_ = i
	for nblocks > uint64(0) {
		KeccakF1600_StatePermute(tls, s)
		i = uint64(0)
		for {
			if !(i < uint64(r>>libc.Int32FromInt32(3))) {
				break
			}
			store64(tls, unsafe.Add(h, uintptr(uint64(8)*i)), *(*uint64_t)(unsafe.Add(s, uintptr(i)*8)))
			goto _1
		_1:
			;
			i = i + 1
		}
		h = unsafe.Add(h, uintptr(r))
		nblocks = nblocks - 1
	}
}

// C documentation
//
//	/*************************************************
//	 * Name:        keccak_inc_init
//	 *
//	 * Description: Initializes the incremental Keccak state to zero.
//	 *
//	 * Arguments:   - uint64_t *s_inc: pointer to input/output incremental state
//	 *                First 25 values represent Keccak state.
//	 *                26th value represents either the number of absorbed bytes
//	 *                that have not been permuted, or not-yet-squeezed bytes.
//	 **************************************************/
func keccak_inc_init(tls *libc.TLS, s_inc uintptr) {
	var i size_t
	_ = i
	i = uint64(0)
	for {
		if !(i < uint64(25)) {
			break
		}
		*(*uint64_t)(__ccgo_ptr(s_inc + uintptr(i)*8)) = uint64(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) = uint64(0)
}

// C documentation
//
//	/*************************************************
//	 * Name:        keccak_inc_absorb
//	 *
//	 * Description: Incremental keccak absorb
//	 *              Preceded by keccak_inc_init, succeeded by keccak_inc_finalize
//	 *
//	 * Arguments:   - uint64_t *s_inc: pointer to input/output incremental state
//	 *                First 25 values represent Keccak state.
//	 *                26th value represents either the number of absorbed bytes
//	 *                that have not been permuted, or not-yet-squeezed bytes.
//	 *              - uint32_t r: rate in bytes (e.g., 168 for SHAKE128)
//	 *              - const uint8_t *m: pointer to input to be absorbed into s
//	 *              - size_t mlen: length of input in bytes
//	 **************************************************/
func keccak_inc_absorb(tls *libc.TLS, s_inc uintptr, r uint32_t, m uintptr, mlen size_t) {
	var i size_t
	_ = i
	/* Recall that s_inc[25] is the non-absorbed bytes xored into the state */
	for mlen+*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) >= uint64(r) {
		i = uint64(0)
		for {
			if !(i < uint64(r-uint32(*(*uint64_t)(__ccgo_ptr(s_inc + 25*8))))) {
				break
			}
			/* Take the i'th byte from message
			   xor with the s_inc[25] + i'th byte of the state; little-endian */
			*(*uint64_t)(__ccgo_ptr(s_inc + uintptr((*(*uint64_t)(__ccgo_ptr(s_inc + 25*8))+i)>>int32(3))*8)) ^= uint64(*(*uint8_t)(__ccgo_ptr(m + uintptr(i)))) << (uint64(8) * ((*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) + i) & uint64(0x07)))
			goto _1
		_1:
			;
			i = i + 1
		}
		mlen = mlen - (uint64(r) - *(*uint64_t)(__ccgo_ptr(s_inc + 25*8)))
		m = m + uintptr(uint64(r)-*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)))
		*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) = uint64(0)
		KeccakF1600_StatePermute(tls, unsafe.Pointer(s_inc))
	}
	i = uint64(0)
	for {
		if !(i < mlen) {
			break
		}
		*(*uint64_t)(__ccgo_ptr(s_inc + uintptr((*(*uint64_t)(__ccgo_ptr(s_inc + 25*8))+i)>>int32(3))*8)) ^= uint64(*(*uint8_t)(__ccgo_ptr(m + uintptr(i)))) << (uint64(8) * ((*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) + i) & uint64(0x07)))
		goto _2
	_2:
		;
		i = i + 1
	}
	*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) += mlen
}

// C documentation
//
//	/*************************************************
//	 * Name:        keccak_inc_finalize
//	 *
//	 * Description: Finalizes Keccak absorb phase, prepares for squeezing
//	 *
//	 * Arguments:   - uint64_t *s_inc: pointer to input/output incremental state
//	 *                First 25 values represent Keccak state.
//	 *                26th value represents either the number of absorbed bytes
//	 *                that have not been permuted, or not-yet-squeezed bytes.
//	 *              - uint32_t r: rate in bytes (e.g., 168 for SHAKE128)
//	 *              - uint8_t p: domain-separation byte for different
//	 *                                 Keccak-derived functions
//	 **************************************************/
func keccak_inc_finalize(tls *libc.TLS, s_inc uintptr, r uint32_t, p uint8_t) {
	/* After keccak_inc_absorb, we are guaranteed that s_inc[25] < r,
	   so we can always use one more byte for p in the current state. */
	*(*uint64_t)(__ccgo_ptr(s_inc + uintptr(*(*uint64_t)(__ccgo_ptr(s_inc + 25*8))>>int32(3))*8)) ^= uint64(p) << (uint64(8) * (*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) & uint64(0x07)))
	*(*uint64_t)(__ccgo_ptr(s_inc + uintptr((r-uint32(1))>>int32(3))*8)) ^= libc.Uint64FromInt32(128) << (uint32(8) * ((r - uint32(1)) & uint32(0x07)))
	*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) = uint64(0)
}

// C documentation
//
//	/*************************************************
//	 * Name:        keccak_inc_squeeze
//	 *
//	 * Description: Incremental Keccak squeeze; can be called on byte-level
//	 *
//	 * Arguments:   - uint8_t *h: pointer to output bytes
//	 *              - size_t outlen: number of bytes to be squeezed
//	 *              - uint64_t *s_inc: pointer to input/output incremental state
//	 *                First 25 values represent Keccak state.
//	 *                26th value represents either the number of absorbed bytes
//	 *                that have not been permuted, or not-yet-squeezed bytes.
//	 *              - uint32_t r: rate in bytes (e.g., 168 for SHAKE128)
//	 **************************************************/
func keccak_inc_squeeze(tls *libc.TLS, h uintptr, outlen size_t, s_inc uintptr, r uint32_t) {
	var i size_t
	_ = i
	/* First consume any bytes we still have sitting around */
	i = uint64(0)
	for {
		if !(i < outlen && i < *(*uint64_t)(__ccgo_ptr(s_inc + 25*8))) {
			break
		}
		/* There are s_inc[25] bytes left, so r - s_inc[25] is the first
		   available byte. We consume from there, i.e., up to r. */
		*(*uint8_t)(__ccgo_ptr(h + uintptr(i))) = uint8(*(*uint64_t)(__ccgo_ptr(s_inc + uintptr((uint64(r)-*(*uint64_t)(__ccgo_ptr(s_inc + 25*8))+i)>>int32(3))*8)) >> (libc.Uint64FromInt32(8) * ((uint64(r) - *(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) + i) & libc.Uint64FromInt32(0x07))))
		goto _1
	_1:
		;
		i = i + 1
	}
	h = h + uintptr(i)
	outlen = outlen - i
	*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) -= i
	/* Then squeeze the remaining necessary blocks */
	for outlen > uint64(0) {
		KeccakF1600_StatePermute(tls, unsafe.Pointer(s_inc))
		i = uint64(0)
		for {
			if !(i < outlen && i < uint64(r)) {
				break
			}
			*(*uint8_t)(__ccgo_ptr(h + uintptr(i))) = uint8(*(*uint64_t)(__ccgo_ptr(s_inc + uintptr(i>>int32(3))*8)) >> (libc.Uint64FromInt32(8) * (i & libc.Uint64FromInt32(0x07))))
			goto _2
		_2:
			;
			i = i + 1
		}
		h = h + uintptr(i)
		outlen = outlen - i
		*(*uint64_t)(__ccgo_ptr(s_inc + 25*8)) = uint64(r) - i
	}
}

func shake128_inc_init(tls *libc.TLS, state uintptr) {
	(*shake128incctx)(unsafe.Pointer(state)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*shake128incctx)(unsafe.Pointer(state)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	keccak_inc_init(tls, (*shake128incctx)(unsafe.Pointer(state)).Fctx)
}

func shake128_inc_absorb(tls *libc.TLS, state uintptr, input uintptr, inlen size_t) {
	keccak_inc_absorb(tls, (*shake128incctx)(unsafe.Pointer(state)).Fctx, uint32(SHAKE128_RATE), input, inlen)
}

func shake128_inc_finalize(tls *libc.TLS, state uintptr) {
	keccak_inc_finalize(tls, (*shake128incctx)(unsafe.Pointer(state)).Fctx, uint32(SHAKE128_RATE), uint8(0x1F))
}

func shake128_inc_squeeze(tls *libc.TLS, output uintptr, outlen size_t, state uintptr) {
	keccak_inc_squeeze(tls, output, outlen, (*shake128incctx)(unsafe.Pointer(state)).Fctx, uint32(SHAKE128_RATE))
}

func shake128_inc_ctx_clone(tls *libc.TLS, dest uintptr, src uintptr) {
	(*shake128incctx)(unsafe.Pointer(dest)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*shake128incctx)(unsafe.Pointer(dest)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	libc.Xmemcpy(tls, (*shake128incctx)(unsafe.Pointer(dest)).Fctx, (*shake128incctx)(unsafe.Pointer(src)).Fctx, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
}

func shake128_inc_ctx_release(tls *libc.TLS, state uintptr) {
	libc.Xfree(tls, (*shake128incctx)(unsafe.Pointer(state)).Fctx)
}

func shake256_inc_init(tls *libc.TLS, state uintptr) {
	(*shake256incctx)(unsafe.Pointer(state)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*shake256incctx)(unsafe.Pointer(state)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	keccak_inc_init(tls, (*shake256incctx)(unsafe.Pointer(state)).Fctx)
}

func shake256_inc_absorb(tls *libc.TLS, state uintptr, input uintptr, inlen size_t) {
	keccak_inc_absorb(tls, (*shake256incctx)(unsafe.Pointer(state)).Fctx, uint32(SHAKE256_RATE), input, inlen)
}

func shake256_inc_finalize(tls *libc.TLS, state uintptr) {
	keccak_inc_finalize(tls, (*shake256incctx)(unsafe.Pointer(state)).Fctx, uint32(SHAKE256_RATE), uint8(0x1F))
}

func shake256_inc_squeeze(tls *libc.TLS, output uintptr, outlen size_t, state uintptr) {
	keccak_inc_squeeze(tls, output, outlen, (*shake256incctx)(unsafe.Pointer(state)).Fctx, uint32(SHAKE256_RATE))
}

func shake256_inc_ctx_clone(tls *libc.TLS, dest uintptr, src uintptr) {
	(*shake256incctx)(unsafe.Pointer(dest)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*shake256incctx)(unsafe.Pointer(dest)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	libc.Xmemcpy(tls, (*shake256incctx)(unsafe.Pointer(dest)).Fctx, (*shake256incctx)(unsafe.Pointer(src)).Fctx, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
}

func shake256_inc_ctx_release(tls *libc.TLS, state uintptr) {
	libc.Xfree(tls, (*shake256incctx)(unsafe.Pointer(state)).Fctx)
}

// C documentation
//
//	/*************************************************
//	 * Name:        shake128_absorb
//	 *
//	 * Description: Absorb step of the SHAKE128 XOF.
//	 *              non-incremental, starts by zeroeing the state.
//	 *
//	 * Arguments:   - uint64_t *s: pointer to (uninitialized) output Keccak state
//	 *              - const uint8_t *input: pointer to input to be absorbed
//	 *                                            into s
//	 *              - size_t inlen: length of input in bytes
//	 **************************************************/
func shake128_absorb__ccgo_gp(tls *libc.TLS, state unsafe.Pointer, input uintptr, inlen size_t) {
	*(*uintptr)(state) = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(25))
	if *(*uintptr)(state) == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	keccak_absorb(tls, unsafe.Pointer(*(*uintptr)(state)), uint32(SHAKE128_RATE), input, inlen, uint8(0x1F))
}

func shake128_absorb(tls *libc.TLS, state uintptr, input uintptr, inlen size_t) {
	shake128_absorb__ccgo_gp(tls, unsafe.Pointer(state), input, inlen)
}

// C documentation
//
//	/*************************************************
//	 * Name:        shake128_squeezeblocks
//	 *
//	 * Description: Squeeze step of SHAKE128 XOF. Squeezes full blocks of
//	 *              SHAKE128_RATE bytes each. Modifies the state. Can be called
//	 *              multiple times to keep squeezing, i.e., is incremental.
//	 *
//	 * Arguments:   - uint8_t *output: pointer to output blocks
//	 *              - size_t nblocks: number of blocks to be squeezed
//	 *                                            (written to output)
//	 *              - shake128ctx *state: pointer to input/output Keccak state
//	 **************************************************/
func shake128_squeezeblocks__ccgo_gp(tls *libc.TLS, output unsafe.Pointer, nblocks size_t, state unsafe.Pointer) {
	keccak_squeezeblocks(tls, output, nblocks, unsafe.Pointer(*(*uintptr)(state)), uint32(SHAKE128_RATE))
}

func shake128_squeezeblocks(tls *libc.TLS, output uintptr, nblocks size_t, state uintptr) {
	shake128_squeezeblocks__ccgo_gp(tls, unsafe.Pointer(output), nblocks, unsafe.Pointer(state))
}

func shake128_ctx_clone(tls *libc.TLS, dest uintptr, src uintptr) {
	(*shake128ctx)(unsafe.Pointer(dest)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(25))
	if (*shake128ctx)(unsafe.Pointer(dest)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	libc.Xmemcpy(tls, (*shake128ctx)(unsafe.Pointer(dest)).Fctx, (*shake128ctx)(unsafe.Pointer(src)).Fctx, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(25))
}

// C documentation
//
//	/** Release the allocated state. Call only once. */
func shake128_ctx_release__ccgo_gp(tls *libc.TLS, state unsafe.Pointer) {
	libc.Xfree(tls, *(*uintptr)(state))
}

func shake128_ctx_release(tls *libc.TLS, state uintptr) {
	shake128_ctx_release__ccgo_gp(tls, unsafe.Pointer(state))
}

// C documentation
//
//	/*************************************************
//	 * Name:        shake256_absorb
//	 *
//	 * Description: Absorb step of the SHAKE256 XOF.
//	 *              non-incremental, starts by zeroeing the state.
//	 *
//	 * Arguments:   - shake256ctx *state: pointer to (uninitialized) output Keccak state
//	 *              - const uint8_t *input: pointer to input to be absorbed
//	 *                                            into s
//	 *              - size_t inlen: length of input in bytes
//	 **************************************************/
func shake256_absorb__ccgo_gp(tls *libc.TLS, state unsafe.Pointer, input uintptr, inlen size_t) {
	*(*uintptr)(state) = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(25))
	if *(*uintptr)(state) == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	keccak_absorb(tls, unsafe.Pointer(*(*uintptr)(state)), uint32(SHAKE256_RATE), input, inlen, uint8(0x1F))
}

func shake256_absorb(tls *libc.TLS, state uintptr, input uintptr, inlen size_t) {
	shake256_absorb__ccgo_gp(tls, unsafe.Pointer(state), input, inlen)
}

// C documentation
//
//	/*************************************************
//	 * Name:        shake256_squeezeblocks
//	 *
//	 * Description: Squeeze step of SHAKE256 XOF. Squeezes full blocks of
//	 *              SHAKE256_RATE bytes each. Modifies the state. Can be called
//	 *              multiple times to keep squeezing, i.e., is incremental.
//	 *
//	 * Arguments:   - uint8_t *output: pointer to output blocks
//	 *              - size_t nblocks: number of blocks to be squeezed
//	 *                                (written to output)
//	 *              - shake256ctx *state: pointer to input/output Keccak state
//	 **************************************************/
func shake256_squeezeblocks__ccgo_gp(tls *libc.TLS, output unsafe.Pointer, nblocks size_t, state unsafe.Pointer) {
	keccak_squeezeblocks(tls, output, nblocks, unsafe.Pointer(*(*uintptr)(state)), uint32(SHAKE256_RATE))
}

func shake256_squeezeblocks(tls *libc.TLS, output uintptr, nblocks size_t, state uintptr) {
	shake256_squeezeblocks__ccgo_gp(tls, unsafe.Pointer(output), nblocks, unsafe.Pointer(state))
}

func shake256_ctx_clone(tls *libc.TLS, dest uintptr, src uintptr) {
	(*shake256ctx)(unsafe.Pointer(dest)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(25))
	if (*shake256ctx)(unsafe.Pointer(dest)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	libc.Xmemcpy(tls, (*shake256ctx)(unsafe.Pointer(dest)).Fctx, (*shake256ctx)(unsafe.Pointer(src)).Fctx, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(25))
}

// C documentation
//
//	/** Release the allocated state. Call only once. */
func shake256_ctx_release__ccgo_gp(tls *libc.TLS, state unsafe.Pointer) {
	libc.Xfree(tls, *(*uintptr)(state))
}

func shake256_ctx_release(tls *libc.TLS, state uintptr) {
	shake256_ctx_release__ccgo_gp(tls, unsafe.Pointer(state))
}

// C documentation
//
//	/*************************************************
//	 * Name:        shake128
//	 *
//	 * Description: SHAKE128 XOF with non-incremental API
//	 *
//	 * Arguments:   - uint8_t *output: pointer to output
//	 *              - size_t outlen: requested output length in bytes
//	 *              - const uint8_t *input: pointer to input
//	 *              - size_t inlen: length of input in bytes
//	 **************************************************/
func shake128(tls *libc.TLS, output uintptr, outlen size_t, input uintptr, inlen size_t) {
	var i, nblocks size_t
	var s shake128ctx
	var t [168]uint8_t
	_, _, _, _ = i, nblocks, s, t
	nblocks = outlen / uint64(SHAKE128_RATE)
	shake128_absorb__ccgo_gp(tls, unsafe.Pointer(&s), input, inlen)
	shake128_squeezeblocks__ccgo_gp(tls, unsafe.Pointer(output), nblocks, unsafe.Pointer(&s))
	output = output + uintptr(nblocks*uint64(SHAKE128_RATE))
	outlen = outlen - nblocks*uint64(SHAKE128_RATE)
	if outlen != 0 {
		shake128_squeezeblocks__ccgo_gp(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer(&s))
		i = uint64(0)
		for {
			if !(i < outlen) {
				break
			}
			*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	shake128_ctx_release__ccgo_gp(tls, unsafe.Pointer(&s))
}

// C documentation
//
//	/*************************************************
//	 * Name:        shake256
//	 *
//	 * Description: SHAKE256 XOF with non-incremental API
//	 *
//	 * Arguments:   - uint8_t *output: pointer to output
//	 *              - size_t outlen: requested output length in bytes
//	 *              - const uint8_t *input: pointer to input
//	 *              - size_t inlen: length of input in bytes
//	 **************************************************/
func shake256(tls *libc.TLS, output uintptr, outlen size_t, input uintptr, inlen size_t) {
	var i, nblocks size_t
	var s shake256ctx
	var t [136]uint8_t
	_, _, _, _ = i, nblocks, s, t
	nblocks = outlen / uint64(SHAKE256_RATE)
	shake256_absorb__ccgo_gp(tls, unsafe.Pointer(&s), input, inlen)
	shake256_squeezeblocks__ccgo_gp(tls, unsafe.Pointer(output), nblocks, unsafe.Pointer(&s))
	output = output + uintptr(nblocks*uint64(SHAKE256_RATE))
	outlen = outlen - nblocks*uint64(SHAKE256_RATE)
	if outlen != 0 {
		shake256_squeezeblocks__ccgo_gp(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer(&s))
		i = uint64(0)
		for {
			if !(i < outlen) {
				break
			}
			*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	shake256_ctx_release__ccgo_gp(tls, unsafe.Pointer(&s))
}

func sha3_256_inc_init(tls *libc.TLS, state uintptr) {
	(*sha3_256incctx)(unsafe.Pointer(state)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*sha3_256incctx)(unsafe.Pointer(state)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	keccak_inc_init(tls, (*sha3_256incctx)(unsafe.Pointer(state)).Fctx)
}

func sha3_256_inc_ctx_clone(tls *libc.TLS, dest uintptr, src uintptr) {
	(*sha3_256incctx)(unsafe.Pointer(dest)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*sha3_256incctx)(unsafe.Pointer(dest)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	libc.Xmemcpy(tls, (*sha3_256incctx)(unsafe.Pointer(dest)).Fctx, (*sha3_256incctx)(unsafe.Pointer(src)).Fctx, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
}

func sha3_256_inc_ctx_release(tls *libc.TLS, state uintptr) {
	libc.Xfree(tls, (*sha3_256incctx)(unsafe.Pointer(state)).Fctx)
}

func sha3_256_inc_absorb(tls *libc.TLS, state uintptr, input uintptr, inlen size_t) {
	keccak_inc_absorb(tls, (*sha3_256incctx)(unsafe.Pointer(state)).Fctx, uint32(SHA3_256_RATE), input, inlen)
}

func sha3_256_inc_finalize(tls *libc.TLS, output uintptr, state uintptr) {
	var i size_t
	var t [136]uint8_t
	_, _ = i, t
	keccak_inc_finalize(tls, (*sha3_256incctx)(unsafe.Pointer(state)).Fctx, uint32(SHA3_256_RATE), uint8(0x06))
	keccak_squeezeblocks(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer((*sha3_256incctx)(unsafe.Pointer(state)).Fctx), uint32(SHA3_256_RATE))
	sha3_256_inc_ctx_release(tls, state)
	i = uint64(0)
	for {
		if !(i < uint64(32)) {
			break
		}
		*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
		goto _1
	_1:
		;
		i = i + 1
	}
}

// C documentation
//
//	/*************************************************
//	 * Name:        sha3_256
//	 *
//	 * Description: SHA3-256 with non-incremental API
//	 *
//	 * Arguments:   - uint8_t *output:      pointer to output
//	 *              - const uint8_t *input: pointer to input
//	 *              - size_t inlen:   length of input in bytes
//	 **************************************************/
func sha3_256(tls *libc.TLS, output uintptr, input uintptr, inlen size_t) {
	var i size_t
	var s [25]uint64_t
	var t [136]uint8_t
	_, _, _ = i, s, t
	/* Absorb input */
	keccak_absorb(tls, unsafe.Pointer(&s), uint32(SHA3_256_RATE), input, inlen, uint8(0x06))
	/* Squeeze output */
	keccak_squeezeblocks(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer(&s), uint32(SHA3_256_RATE))
	i = uint64(0)
	for {
		if !(i < uint64(32)) {
			break
		}
		*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
		goto _1
	_1:
		;
		i = i + 1
	}
}

func sha3_384_inc_init(tls *libc.TLS, state uintptr) {
	(*sha3_384incctx)(unsafe.Pointer(state)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*sha3_384incctx)(unsafe.Pointer(state)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	keccak_inc_init(tls, (*sha3_384incctx)(unsafe.Pointer(state)).Fctx)
}

func sha3_384_inc_ctx_clone(tls *libc.TLS, dest uintptr, src uintptr) {
	(*sha3_384incctx)(unsafe.Pointer(dest)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*sha3_384incctx)(unsafe.Pointer(dest)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	libc.Xmemcpy(tls, (*sha3_384incctx)(unsafe.Pointer(dest)).Fctx, (*sha3_384incctx)(unsafe.Pointer(src)).Fctx, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
}

func sha3_384_inc_absorb(tls *libc.TLS, state uintptr, input uintptr, inlen size_t) {
	keccak_inc_absorb(tls, (*sha3_384incctx)(unsafe.Pointer(state)).Fctx, uint32(SHA3_384_RATE), input, inlen)
}

func sha3_384_inc_ctx_release(tls *libc.TLS, state uintptr) {
	libc.Xfree(tls, (*sha3_384incctx)(unsafe.Pointer(state)).Fctx)
}

func sha3_384_inc_finalize(tls *libc.TLS, output uintptr, state uintptr) {
	var i size_t
	var t [104]uint8_t
	_, _ = i, t
	keccak_inc_finalize(tls, (*sha3_384incctx)(unsafe.Pointer(state)).Fctx, uint32(SHA3_384_RATE), uint8(0x06))
	keccak_squeezeblocks(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer((*sha3_384incctx)(unsafe.Pointer(state)).Fctx), uint32(SHA3_384_RATE))
	sha3_384_inc_ctx_release(tls, state)
	i = uint64(0)
	for {
		if !(i < uint64(48)) {
			break
		}
		*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
		goto _1
	_1:
		;
		i = i + 1
	}
}

// C documentation
//
//	/*************************************************
//	 * Name:        sha3_384
//	 *
//	 * Description: SHA3-256 with non-incremental API
//	 *
//	 * Arguments:   - uint8_t *output:      pointer to output
//	 *              - const uint8_t *input: pointer to input
//	 *              - size_t inlen:   length of input in bytes
//	 **************************************************/
func sha3_384(tls *libc.TLS, output uintptr, input uintptr, inlen size_t) {
	var i size_t
	var s [25]uint64_t
	var t [104]uint8_t
	_, _, _ = i, s, t
	/* Absorb input */
	keccak_absorb(tls, unsafe.Pointer(&s), uint32(SHA3_384_RATE), input, inlen, uint8(0x06))
	/* Squeeze output */
	keccak_squeezeblocks(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer(&s), uint32(SHA3_384_RATE))
	i = uint64(0)
	for {
		if !(i < uint64(48)) {
			break
		}
		*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
		goto _1
	_1:
		;
		i = i + 1
	}
}

func sha3_512_inc_init(tls *libc.TLS, state uintptr) {
	(*sha3_512incctx)(unsafe.Pointer(state)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*sha3_512incctx)(unsafe.Pointer(state)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	keccak_inc_init(tls, (*sha3_512incctx)(unsafe.Pointer(state)).Fctx)
}

func sha3_512_inc_ctx_clone(tls *libc.TLS, dest uintptr, src uintptr) {
	(*sha3_512incctx)(unsafe.Pointer(dest)).Fctx = libc.Xmalloc(tls, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
	if (*sha3_512incctx)(unsafe.Pointer(dest)).Fctx == libc.UintptrFromInt32(0) {
		libc.Xexit(tls, int32(111))
	}
	libc.Xmemcpy(tls, (*sha3_512incctx)(unsafe.Pointer(dest)).Fctx, (*sha3_512incctx)(unsafe.Pointer(src)).Fctx, libc.Uint64FromInt64(8)*libc.Uint64FromInt32(26))
}

func sha3_512_inc_absorb(tls *libc.TLS, state uintptr, input uintptr, inlen size_t) {
	keccak_inc_absorb(tls, (*sha3_512incctx)(unsafe.Pointer(state)).Fctx, uint32(SHA3_512_RATE), input, inlen)
}

func sha3_512_inc_ctx_release(tls *libc.TLS, state uintptr) {
	libc.Xfree(tls, (*sha3_512incctx)(unsafe.Pointer(state)).Fctx)
}

func sha3_512_inc_finalize(tls *libc.TLS, output uintptr, state uintptr) {
	var i size_t
	var t [72]uint8_t
	_, _ = i, t
	keccak_inc_finalize(tls, (*sha3_512incctx)(unsafe.Pointer(state)).Fctx, uint32(SHA3_512_RATE), uint8(0x06))
	keccak_squeezeblocks(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer((*sha3_512incctx)(unsafe.Pointer(state)).Fctx), uint32(SHA3_512_RATE))
	sha3_512_inc_ctx_release(tls, state)
	i = uint64(0)
	for {
		if !(i < uint64(64)) {
			break
		}
		*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
		goto _1
	_1:
		;
		i = i + 1
	}
}

// C documentation
//
//	/*************************************************
//	 * Name:        sha3_512
//	 *
//	 * Description: SHA3-512 with non-incremental API
//	 *
//	 * Arguments:   - uint8_t *output:      pointer to output
//	 *              - const uint8_t *input: pointer to input
//	 *              - size_t inlen:   length of input in bytes
//	 **************************************************/
func sha3_512(tls *libc.TLS, output uintptr, input uintptr, inlen size_t) {
	var i size_t
	var s [25]uint64_t
	var t [72]uint8_t
	_, _, _ = i, s, t
	/* Absorb input */
	keccak_absorb(tls, unsafe.Pointer(&s), uint32(SHA3_512_RATE), input, inlen, uint8(0x06))
	/* Squeeze output */
	keccak_squeezeblocks(tls, unsafe.Pointer(&t), uint64(1), unsafe.Pointer(&s), uint32(SHA3_512_RATE))
	i = uint64(0)
	for {
		if !(i < uint64(64)) {
			break
		}
		*(*uint8_t)(__ccgo_ptr(output + uintptr(i))) = t[i]
		goto _1
	_1:
		;
		i = i + 1
	}
}

// C documentation
//
//	/* check if a == 0 */
func PQCLEAN_MCELIECE460896_VEC_gf_iszero(tls *libc.TLS, a gf) (r gf) {
	var t uint32_t
	_ = t
	t = uint32(a)
	t = t - uint32(1)
	t = t >> uint32(19)
	return uint16(t)
}

// C documentation
//
//	/* field multiplication */
func PQCLEAN_MCELIECE460896_VEC_gf_mul(tls *libc.TLS, in0 gf, in1 gf) (r gf) {
	var i int32
	var t, t0, t1, tmp uint64_t
	_, _, _, _, _ = i, t, t0, t1, tmp
	t0 = uint64(in0)
	t1 = uint64(in1)
	tmp = t0 * (t1 & uint64(1))
	i = int32(1)
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		tmp = tmp ^ t0*(t1&(libc.Uint64FromInt32(1)<<i))
		goto _1
	_1:
		;
		i = i + 1
	}
	//
	t = tmp & uint64(0x1FF0000)
	tmp = tmp ^ (t>>libc.Int32FromInt32(9) ^ t>>libc.Int32FromInt32(10) ^ t>>libc.Int32FromInt32(12) ^ t>>libc.Int32FromInt32(13))
	t = tmp & uint64(0x000E000)
	tmp = tmp ^ (t>>libc.Int32FromInt32(9) ^ t>>libc.Int32FromInt32(10) ^ t>>libc.Int32FromInt32(12) ^ t>>libc.Int32FromInt32(13))
	return uint16(tmp & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)))
}

// C documentation
//
//	/* square twice */
func gf_sq2(tls *libc.TLS, in gf) (r gf) {
	var B, M [4]uint64_t
	var i int32
	var t, x uint64_t
	_, _, _, _, _ = B, M, i, t, x
	B = [4]uint64_t{
		0: uint64(0x1111111111111111),
		1: uint64(0x0303030303030303),
		2: uint64(0x000F000F000F000F),
		3: uint64(0x000000FF000000FF),
	}
	M = [4]uint64_t{
		0: uint64(0x0001FF0000000000),
		1: uint64(0x000000FF80000000),
		2: uint64(0x000000007FC00000),
		3: uint64(0x00000000003FE000),
	}
	x = uint64(in)
	x = (x | x<<libc.Int32FromInt32(24)) & B[int32(3)]
	x = (x | x<<libc.Int32FromInt32(12)) & B[int32(2)]
	x = (x | x<<libc.Int32FromInt32(6)) & B[int32(1)]
	x = (x | x<<libc.Int32FromInt32(3)) & B[0]
	i = 0
	for {
		if !(i < int32(4)) {
			break
		}
		t = x & M[i]
		x = x ^ (t>>libc.Int32FromInt32(9) ^ t>>libc.Int32FromInt32(10) ^ t>>libc.Int32FromInt32(12) ^ t>>libc.Int32FromInt32(13))
		goto _1
	_1:
		;
		i = i + 1
	}
	return uint16(x & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)))
}

// C documentation
//
//	/* square and multiply */
func gf_sqmul(tls *libc.TLS, in gf, m gf) (r gf) {
	var M [3]uint64_t
	var i int32
	var t, t0, t1, x uint64_t
	_, _, _, _, _, _ = M, i, t, t0, t1, x
	M = [3]uint64_t{
		0: uint64(0x0000001FF0000000),
		1: uint64(0x000000000FF80000),
		2: uint64(0x000000000007E000),
	}
	t0 = uint64(in)
	t1 = uint64(m)
	x = t1 << libc.Int32FromInt32(6) * (t0 & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(6)))
	t0 = t0 ^ t0<<libc.Int32FromInt32(7)
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x04001)))
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x08002)))<<int32(1)
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x10004)))<<int32(2)
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x20008)))<<int32(3)
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x40010)))<<int32(4)
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x80020)))<<int32(5)
	i = 0
	for {
		if !(i < int32(3)) {
			break
		}
		t = x & M[i]
		x = x ^ (t>>libc.Int32FromInt32(9) ^ t>>libc.Int32FromInt32(10) ^ t>>libc.Int32FromInt32(12) ^ t>>libc.Int32FromInt32(13))
		goto _1
	_1:
		;
		i = i + 1
	}
	return uint16(x & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)))
}

// C documentation
//
//	/* square twice and multiply */
func gf_sq2mul(tls *libc.TLS, in gf, m gf) (r gf) {
	var M [6]uint64_t
	var i int32
	var t, t0, t1, x uint64_t
	_, _, _, _, _, _ = M, i, t, t0, t1, x
	M = [6]uint64_t{
		0: uint64(0x1FF0000000000000),
		1: uint64(0x000FF80000000000),
		2: uint64(0x000007FC00000000),
		3: uint64(0x00000003FE000000),
		4: uint64(0x0000000001FE0000),
		5: uint64(0x000000000001E000),
	}
	t0 = uint64(in)
	t1 = uint64(m)
	x = t1 << libc.Int32FromInt32(18) * (t0 & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(6)))
	t0 = t0 ^ t0<<libc.Int32FromInt32(21)
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x010000001)))
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x020000002)))<<int32(3)
	x = x ^ t1*(t0&libc.Uint64FromInt32(libc.Int32FromInt32(0x040000004)))<<int32(6)
	x = x ^ t1*(t0&uint64(libc.Uint32FromUint32(0x080000008)))<<int32(9)
	x = x ^ t1*(t0&libc.Uint64FromInt64(libc.Int64FromInt64(0x100000010)))<<int32(12)
	x = x ^ t1*(t0&libc.Uint64FromInt64(libc.Int64FromInt64(0x200000020)))<<int32(15)
	i = 0
	for {
		if !(i < int32(6)) {
			break
		}
		t = x & M[i]
		x = x ^ (t>>libc.Int32FromInt32(9) ^ t>>libc.Int32FromInt32(10) ^ t>>libc.Int32FromInt32(12) ^ t>>libc.Int32FromInt32(13))
		goto _1
	_1:
		;
		i = i + 1
	}
	return uint16(x & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)))
}

// C documentation
//
//	/* return num/den */
func PQCLEAN_MCELIECE460896_VEC_gf_frac(tls *libc.TLS, den gf, num gf) (r gf) {
	var out, tmp_11, tmp_1111 gf
	_, _, _ = out, tmp_11, tmp_1111
	tmp_11 = gf_sqmul(tls, den, den)          // ^11
	tmp_1111 = gf_sq2mul(tls, tmp_11, tmp_11) // ^1111
	out = gf_sq2(tls, tmp_1111)
	out = gf_sq2mul(tls, out, tmp_1111) // ^11111111
	out = gf_sq2(tls, out)
	out = gf_sq2mul(tls, out, tmp_1111) // ^111111111111
	return gf_sqmul(tls, out, num)      // ^1111111111110 = ^-1
}

// C documentation
//
//	/* return 1/den */
func PQCLEAN_MCELIECE460896_VEC_gf_inv(tls *libc.TLS, in gf) (r gf) {
	return PQCLEAN_MCELIECE460896_VEC_gf_frac(tls, in, libc.Uint16FromInt32(1))
}

// C documentation
//
//	/* multiplication in GF((2^m)^t) */
func PQCLEAN_MCELIECE460896_VEC_GF_mul(tls *libc.TLS, out uintptr, in0 uintptr, in1 uintptr) {
	bp := tls.Alloc(384)
	defer tls.Free(384)
	var i, j int32
	var v4 uintptr
	var _ /* prod at bp+0 */ [191]gf
	_, _, _ = i, j, v4
	i = 0
	for {
		if !(i < int32(191)) {
			break
		}
		(*(*[191]gf)(__ccgo_ptr(bp)))[i] = uint16(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(96)) {
			break
		}
		j = 0
		for {
			if !(j < int32(96)) {
				break
			}
			v4 = bp + uintptr(i+j)*2
			*(*gf)(unsafe.Pointer(v4)) = gf(int32(*(*gf)(unsafe.Pointer(v4))) ^ libc.Int32FromUint16(PQCLEAN_MCELIECE460896_VEC_gf_mul(tls, *(*gf)(__ccgo_ptr(in0 + uintptr(i)*2)), *(*gf)(__ccgo_ptr(in1 + uintptr(j)*2)))))
			goto _3
		_3:
			;
			j = j + 1
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	//
	i = int32(190)
	for {
		if !(i >= int32(96)) {
			break
		}
		v4 = bp + uintptr(i-int32(85))*2
		*(*gf)(unsafe.Pointer(v4)) = gf(int32(*(*gf)(unsafe.Pointer(v4))) ^ libc.Int32FromUint16(PQCLEAN_MCELIECE460896_VEC_gf_mul(tls, (*(*[191]gf)(__ccgo_ptr(bp)))[i], libc.Uint16FromInt32(714))))
		v4 = bp + uintptr(i-int32(91))*2
		*(*gf)(unsafe.Pointer(v4)) = gf(int32(*(*gf)(unsafe.Pointer(v4))) ^ libc.Int32FromUint16(PQCLEAN_MCELIECE460896_VEC_gf_mul(tls, (*(*[191]gf)(__ccgo_ptr(bp)))[i], libc.Uint16FromInt32(5296))))
		v4 = bp + uintptr(i-int32(92))*2
		*(*gf)(unsafe.Pointer(v4)) = gf(int32(*(*gf)(unsafe.Pointer(v4))) ^ libc.Int32FromUint16(PQCLEAN_MCELIECE460896_VEC_gf_mul(tls, (*(*[191]gf)(__ccgo_ptr(bp)))[i], libc.Uint16FromInt32(728))))
		v4 = bp + uintptr(i-int32(96))*2
		*(*gf)(unsafe.Pointer(v4)) = gf(int32(*(*gf)(unsafe.Pointer(v4))) ^ libc.Int32FromUint16(PQCLEAN_MCELIECE460896_VEC_gf_mul(tls, (*(*[191]gf)(__ccgo_ptr(bp)))[i], libc.Uint16FromInt32(5881))))
		goto _5
	_5:
		;
		i = i - 1
	}
	i = 0
	for {
		if !(i < int32(96)) {
			break
		}
		*(*gf)(__ccgo_ptr(out + uintptr(i)*2)) = (*(*[191]gf)(__ccgo_ptr(bp)))[i]
		goto _10
	_10:
		;
		i = i + 1
	}
}

const PQCLEAN_MCELIECE460896_VEC_CRYPTO_ALGNAME = "Classic McEliece 460896"
const PQCLEAN_MCELIECE460896_VEC_CRYPTO_BYTES = 32
const PQCLEAN_MCELIECE460896_VEC_CRYPTO_CIPHERTEXTBYTES = 188
const PQCLEAN_MCELIECE460896_VEC_CRYPTO_PUBLICKEYBYTES = 524160
const PQCLEAN_MCELIECE460896_VEC_CRYPTO_SECRETKEYBYTES = 13568

func PQCLEAN_MCELIECE460896_VEC_crypto_kem_enc(tls *libc.TLS, c uintptr, key uintptr, pk uintptr) (r int32) {
	bp := tls.Alloc(1344)
	defer tls.Free(1344)
	var e uintptr
	var _ /* one_ec at bp+577 */ [765]uint8_t
	var _ /* two_e at bp+0 */ [577]uint8_t
	_ = e
	*(*[577]uint8_t)(__ccgo_ptr(bp)) = [577]uint8_t{
		0: uint8(2),
	}
	e = bp + uintptr(1)
	*(*[765]uint8_t)(__ccgo_ptr(bp + 577)) = [765]uint8_t{
		0: uint8(1),
	}
	PQCLEAN_MCELIECE460896_VEC_encrypt(tls, c, e, pk)
	shake256(tls, c+uintptr((libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)), uint64(32), bp, uint64(577))
	libc.Xmemcpy(tls, bp+577+uintptr(1), e, libc.Uint64FromInt32(libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8)))
	libc.Xmemcpy(tls, bp+577+uintptr(1)+uintptr(libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8)), c, libc.Uint64FromInt32((libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)+libc.Int32FromInt32(32)))
	shake256(tls, key, uint64(32), bp+577, uint64(765))
	return 0
}

func PQCLEAN_MCELIECE460896_VEC_crypto_kem_dec(tls *libc.TLS, key uintptr, c uintptr, sk uintptr) (r int32) {
	bp := tls.Alloc(1376)
	defer tls.Free(1376)
	var e, x, v2 uintptr
	var i int32
	var m uint16_t
	var ret_confirm, ret_decrypt uint8_t
	var _ /* conf at bp+0 */ [32]uint8_t
	var _ /* preimage at bp+609 */ [765]uint8_t
	var _ /* two_e at bp+32 */ [577]uint8_t
	_, _, _, _, _, _, _ = e, i, m, ret_confirm, ret_decrypt, x, v2
	ret_confirm = uint8(0)
	ret_decrypt = uint8(0)
	*(*[577]uint8_t)(__ccgo_ptr(bp + 32)) = [577]uint8_t{
		0: uint8(2),
	}
	e = bp + 32 + uintptr(1)
	x = bp + 609
	//
	ret_decrypt = libc.Uint8FromInt32(PQCLEAN_MCELIECE460896_VEC_decrypt(tls, e, sk+uintptr(libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8)), c))
	shake256(tls, bp, uint64(32), bp+32, uint64(577))
	i = 0
	for {
		if !(i < int32(32)) {
			break
		}
		ret_confirm = libc.Uint8FromInt32(int32(ret_confirm) | (libc.Int32FromUint8((*(*[32]uint8_t)(__ccgo_ptr(bp)))[i]) ^ libc.Int32FromUint8(*(*uint8_t)(__ccgo_ptr(c + uintptr((libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)+i))))))
		goto _1
	_1:
		;
		i = i + 1
	}
	m = libc.Uint16FromInt32(libc.Int32FromUint8(ret_decrypt) | libc.Int32FromUint8(ret_confirm))
	m = libc.Uint16FromInt32(int32(m) - libc.Int32FromInt32(1))
	m = libc.Uint16FromInt32(int32(m) >> libc.Int32FromInt32(8))
	v2 = x
	x = x + 1
	*(*uint8_t)(__ccgo_ptr(v2)) = libc.Uint8FromInt32(^libc.Int32FromUint16(m)&0 | libc.Int32FromUint16(m)&int32(1))
	i = 0
	for {
		if !(i < libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8)) {
			break
		}
		v2 = x
		x = x + 1
		*(*uint8_t)(__ccgo_ptr(v2)) = libc.Uint8FromInt32(^libc.Int32FromUint16(m)&libc.Int32FromUint8(*(*uint8_t)(__ccgo_ptr(sk + uintptr(i)))) | libc.Int32FromUint16(m)&libc.Int32FromUint8(*(*uint8_t)(__ccgo_ptr(e + uintptr(i)))))
		goto _3
	_3:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < (libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)+libc.Int32FromInt32(32)) {
			break
		}
		v2 = x
		x = x + 1
		*(*uint8_t)(__ccgo_ptr(v2)) = *(*uint8_t)(__ccgo_ptr(c + uintptr(i)))
		goto _5
	_5:
		;
		i = i + 1
	}
	shake256(tls, key, uint64(32), bp+609, uint64(765))
	return 0
}

func PQCLEAN_MCELIECE460896_VEC_crypto_kem_keypair(tls *libc.TLS, pk uintptr, sk uintptr) (r int32) {
	bp := tls.Alloc(66768)
	defer tls.Free(66768)
	var i int32
	var rp uintptr
	var _ /* f at bp+33616 */ [96]gf
	var _ /* irr at bp+33808 */ [96]gf
	var _ /* nonce at bp+33600 */ [16]uint8_t
	var _ /* perm at bp+34000 */ [8192]uint32_t
	var _ /* r at bp+32 */ [33568]uint8_t
	var _ /* seed at bp+0 */ [32]uint8_t
	_, _ = i, rp
	*(*[16]uint8_t)(__ccgo_ptr(bp + 33600)) = [16]uint8_t{} // random permutation
	randombytes(tls, bp, uint64(32))
	for int32(1) != 0 {
		rp = bp + 32
		PQCLEAN_MCELIECE460896_VEC_aes256ctr(tls, bp+32, uint64(33568), bp+33600, bp)
		libc.Xmemcpy(tls, bp, bp+32+uintptr(libc.Uint64FromInt64(33568)-libc.Uint64FromInt32(32)), uint64(32))
		i = 0
		for {
			if !(i < int32(SYS_T)) {
				break
			}
			(*(*[96]gf)(__ccgo_ptr(bp + 33616)))[i] = PQCLEAN_MCELIECE460896_VEC_load2(tls, rp+uintptr(i*int32(2)))
			goto _1
		_1:
			;
			i = i + 1
		}
		rp = rp + uintptr(192)
		if PQCLEAN_MCELIECE460896_VEC_genpoly_gen(tls, bp+33808, bp+33616) != 0 {
			continue
		}
		i = 0
		for {
			if !(i < libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)) {
				break
			}
			(*(*[8192]uint32_t)(__ccgo_ptr(bp + 34000)))[i] = PQCLEAN_MCELIECE460896_VEC_load4(tls, rp+uintptr(i*int32(4)))
			goto _2
		_2:
			;
			i = i + 1
		}
		rp = rp + uintptr(32768)
		if PQCLEAN_MCELIECE460896_VEC_perm_check(tls, bp+34000) != 0 {
			continue
		}
		i = 0
		for {
			if !(i < int32(SYS_T)) {
				break
			}
			PQCLEAN_MCELIECE460896_VEC_store2(tls, sk+uintptr(libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8))+uintptr(i*int32(2)), (*(*[96]gf)(__ccgo_ptr(bp + 33808)))[i])
			goto _3
		_3:
			;
			i = i + 1
		}
		if PQCLEAN_MCELIECE460896_VEC_pk_gen(tls, pk, bp+34000, sk+uintptr(libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8))) != 0 {
			continue
		}
		libc.Xmemcpy(tls, sk, rp, libc.Uint64FromInt32(libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8)))
		PQCLEAN_MCELIECE460896_VEC_controlbits(tls, sk+uintptr(libc.Int32FromInt32(SYS_N)/libc.Int32FromInt32(8))+uintptr(libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(2)), bp+34000)
		break
	}
	return 0
}

func de_bitslicing(tls *libc.TLS, out unsafe.Pointer, in unsafe.Pointer) {
	var i, j, r int32
	_, _, _ = i, j, r
	i = 0
	for {
		if !(i < libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)) {
			break
		}
		*(*uint64_t)(unsafe.Add(out, uintptr(i)*8)) = uint64(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		j = libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)
		for {
			if !(j >= 0) {
				break
			}
			r = 0
			for {
				if !(r < int32(64)) {
					break
				}
				*(*uint64_t)(unsafe.Add(out, uintptr(i*int32(64)+r)*8)) <<= uint64(1)
				*(*uint64_t)(unsafe.Add(out, uintptr(i*int32(64)+r)*8)) |= *(*vec)(unsafe.Add(unsafe.Add(in, uintptr(i)*104), uintptr(j)*8)) >> r & uint64(1)
				goto _4
			_4:
				;
				r = r + 1
			}
			goto _3
		_3:
			;
			j = j - 1
		}
		goto _2
	_2:
		;
		i = i + 1
	}
}

func to_bitslicing_2x(tls *libc.TLS, out0 unsafe.Pointer, out1 unsafe.Pointer, in unsafe.Pointer) {
	var i, j, r int32
	_, _, _ = i, j, r
	i = 0
	for {
		if !(i < int32(128)) {
			break
		}
		j = libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)
		for {
			if !(j >= 0) {
				break
			}
			r = int32(63)
			for {
				if !(r >= 0) {
					break
				}
				*(*vec)(unsafe.Add(unsafe.Add(out1, uintptr(i)*104), uintptr(j)*8)) <<= uint64(1)
				*(*vec)(unsafe.Add(unsafe.Add(out1, uintptr(i)*104), uintptr(j)*8)) |= *(*uint64_t)(unsafe.Add(in, uintptr(i*int32(64)+r)*8)) >> (j + libc.Int32FromInt32(GFBITS)) & uint64(1)
				goto _3
			_3:
				;
				r = r - 1
			}
			goto _2
		_2:
			;
			j = j - 1
		}
		j = libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)
		for {
			if !(j >= 0) {
				break
			}
			r = int32(63)
			for {
				if !(r >= 0) {
					break
				}
				*(*vec)(unsafe.Add(unsafe.Add(out0, uintptr(i)*104), uintptr(libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)-j)*8)) <<= uint64(1)
				*(*vec)(unsafe.Add(unsafe.Add(out0, uintptr(i)*104), uintptr(libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)-j)*8)) |= *(*uint64_t)(unsafe.Add(in, uintptr(i*int32(64)+r)*8)) >> j & uint64(1)
				goto _5
			_5:
				;
				r = r - 1
			}
			goto _4
		_4:
			;
			j = j - 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_pk_gen(tls *libc.TLS, pk uintptr, perm uintptr, sk uintptr) (r int32) {
	bp := tls.Alloc(1025344)
	defer tls.Free(1025344)
	var block_idx, c, i, j, k, row, tail int32
	var column [1248]uint64_t
	var mask uint64_t
	var _ /* consts at bp+918736 */ [128][13]vec
	var _ /* eval at bp+932048 */ [128][13]vec
	var _ /* irr_int at bp+918528 */ [2][13]vec
	var _ /* list at bp+958776 */ [8192]uint64_t
	var _ /* mat at bp+0 */ [1248][72]uint64_t
	var _ /* one_row at bp+1024312 */ [128]uint64_t
	var _ /* ops at bp+718848 */ [1248][20]uint64_t
	var _ /* prod at bp+945360 */ [128][13]vec
	var _ /* tmp at bp+958672 */ [13]vec
	_, _, _, _, _, _, _, _, _ = block_idx, c, column, i, j, k, mask, row, tail
	block_idx = (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64) - libc.Int32FromInt32(1)
	tail = libc.Int32FromInt32(GFBITS) * libc.Int32FromInt32(SYS_T) % libc.Int32FromInt32(64)
	// compute the inverses
	PQCLEAN_MCELIECE460896_VEC_irr_load(tls, bp+918528, sk)
	PQCLEAN_MCELIECE460896_VEC_fft(tls, bp+932048, bp+918528)
	PQCLEAN_MCELIECE460896_VEC_vec_copy(tls, bp+945360, bp+932048)
	i = int32(1)
	for {
		if !(i < int32(128)) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+945360+uintptr(i)*104, bp+945360+uintptr(i-int32(1))*104, bp+932048+uintptr(i)*104)
		goto _1
	_1:
		;
		i = i + 1
	}
	PQCLEAN_MCELIECE460896_VEC_vec_inv(tls, bp+958672, bp+945360+127*104)
	i = int32(126)
	for {
		if !(i >= 0) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+945360+uintptr(i+int32(1))*104, bp+945360+uintptr(i)*104, bp+958672)
		PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+958672, bp+958672, bp+932048+uintptr(i+int32(1))*104)
		goto _2
	_2:
		;
		i = i - 1
	}
	PQCLEAN_MCELIECE460896_VEC_vec_copy(tls, bp+945360, bp+958672)
	// fill matrix
	de_bitslicing(tls, __ccgo_ptr(bp+958776), __ccgo_ptr(bp+945360))
	i = 0
	for {
		if !(i < libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)) {
			break
		}
		*(*uint64_t)(__ccgo_ptr(bp + 958776 + uintptr(i)*8)) <<= uint64(GFBITS)
		*(*uint64_t)(__ccgo_ptr(bp + 958776 + uintptr(i)*8)) |= libc.Uint64FromInt32(i)
		*(*uint64_t)(__ccgo_ptr(bp + 958776 + uintptr(i)*8)) |= uint64(*(*uint32_t)(__ccgo_ptr(perm + uintptr(i)*4))) << int32(31)
		goto _3
	_3:
		;
		i = i + 1
	}
	PQCLEAN_MCELIECE460896_VEC_sort_63b(tls, libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS), bp+958776)
	to_bitslicing_2x(tls, __ccgo_ptr(bp+918736), __ccgo_ptr(bp+945360), __ccgo_ptr(bp+958776))
	i = 0
	for {
		if !(i < libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)) {
			break
		}
		*(*uint32_t)(__ccgo_ptr(perm + uintptr(i)*4)) = uint32((*(*[8192]uint64_t)(__ccgo_ptr(bp + 958776)))[i] & libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)))
		goto _4
	_4:
		;
		i = i + 1
	}
	j = 0
	for {
		if !(j < (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
			break
		}
		k = 0
		for {
			if !(k < int32(GFBITS)) {
				break
			}
			*(*uint64_t)(__ccgo_ptr(bp + uintptr(k)*576 + uintptr(j)*8)) = *(*vec)(__ccgo_ptr(bp + 945360 + uintptr(j)*104 + uintptr(k)*8))
			goto _6
		_6:
			;
			k = k + 1
		}
		goto _5
	_5:
		;
		j = j + 1
	}
	i = int32(1)
	for {
		if !(i < int32(SYS_T)) {
			break
		}
		j = 0
		for {
			if !(j < (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
				break
			}
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+945360+uintptr(j)*104, bp+945360+uintptr(j)*104, bp+918736+uintptr(j)*104)
			k = 0
			for {
				if !(k < int32(GFBITS)) {
					break
				}
				*(*uint64_t)(__ccgo_ptr(bp + uintptr(i*int32(GFBITS)+k)*576 + uintptr(j)*8)) = *(*vec)(__ccgo_ptr(bp + 945360 + uintptr(j)*104 + uintptr(k)*8))
				goto _9
			_9:
				;
				k = k + 1
			}
			goto _8
		_8:
			;
			j = j + 1
		}
		goto _7
	_7:
		;
		i = i + 1
	}
	// gaussian elimination to obtain an upper triangular matrix
	// and keep track of the operations in ops
	i = 0
	for {
		if !(i < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
			break
		}
		j = 0
		for {
			if !(j < (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
				break
			}
			*(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(i)*160 + uintptr(j)*8)) = uint64(0)
			goto _11
		_11:
			;
			j = j + 1
		}
		goto _10
	_10:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
			break
		}
		*(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(i)*160 + uintptr(i/int32(64))*8)) = uint64(1)
		*(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(i)*160 + uintptr(i/int32(64))*8)) <<= libc.Uint64FromInt32(i % libc.Int32FromInt32(64))
		goto _12
	_12:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
			break
		}
		column[i] = *(*uint64_t)(__ccgo_ptr(bp + uintptr(i)*576 + uintptr(block_idx)*8))
		goto _13
	_13:
		;
		i = i + 1
	}
	row = 0
	for {
		if !(row < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
			break
		}
		i = row >> int32(6)
		j = row & int32(63)
		k = row + int32(1)
		for {
			if !(k < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
				break
			}
			mask = *(*uint64_t)(__ccgo_ptr(bp + uintptr(row)*576 + uintptr(i)*8)) >> j
			mask = mask & uint64(1)
			mask = mask - uint64(1)
			c = 0
			for {
				if !(c < (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
					break
				}
				*(*uint64_t)(__ccgo_ptr(bp + uintptr(row)*576 + uintptr(c)*8)) ^= *(*uint64_t)(__ccgo_ptr(bp + uintptr(k)*576 + uintptr(c)*8)) & mask
				*(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(row)*160 + uintptr(c)*8)) ^= *(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(k)*160 + uintptr(c)*8)) & mask
				goto _16
			_16:
				;
				c = c + 1
			}
			goto _15
		_15:
			;
			k = k + 1
		}
		if *(*uint64_t)(__ccgo_ptr(bp + uintptr(row)*576 + uintptr(i)*8))>>j&uint64(1) == uint64(0) { // return if not systematic
			return -int32(1)
		}
		k = row + int32(1)
		for {
			if !(k < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
				break
			}
			mask = *(*uint64_t)(__ccgo_ptr(bp + uintptr(k)*576 + uintptr(i)*8)) >> j
			mask = mask & uint64(1)
			mask = -mask
			c = 0
			for {
				if !(c < (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
					break
				}
				*(*uint64_t)(__ccgo_ptr(bp + uintptr(k)*576 + uintptr(c)*8)) ^= *(*uint64_t)(__ccgo_ptr(bp + uintptr(row)*576 + uintptr(c)*8)) & mask
				*(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(k)*160 + uintptr(c)*8)) ^= *(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(row)*160 + uintptr(c)*8)) & mask
				goto _18
			_18:
				;
				c = c + 1
			}
			goto _17
		_17:
			;
			k = k + 1
		}
		goto _14
	_14:
		;
		row = row + 1
	}
	// computing the lineaer map required to obatin the systematic form
	row = libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)
	for {
		if !(row >= 0) {
			break
		}
		k = 0
		for {
			if !(k < row) {
				break
			}
			mask = *(*uint64_t)(__ccgo_ptr(bp + uintptr(k)*576 + uintptr(row/int32(64))*8)) >> (row & int32(63))
			mask = mask & uint64(1)
			mask = -mask
			c = 0
			for {
				if !(c < (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
					break
				}
				*(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(k)*160 + uintptr(c)*8)) ^= *(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(row)*160 + uintptr(c)*8)) & mask
				goto _21
			_21:
				;
				c = c + 1
			}
			goto _20
		_20:
			;
			k = k + 1
		}
		goto _19
	_19:
		;
		row = row - 1
	}
	// apply the linear map to the non-systematic part
	j = (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T) + libc.Int32FromInt32(63)) / libc.Int32FromInt32(64)
	for {
		if !(j < (libc.Int32FromInt32(SYS_N)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
			break
		}
		k = 0
		for {
			if !(k < int32(GFBITS)) {
				break
			}
			*(*uint64_t)(__ccgo_ptr(bp + uintptr(k)*576 + uintptr(j)*8)) = *(*vec)(__ccgo_ptr(bp + 945360 + uintptr(j)*104 + uintptr(k)*8))
			goto _23
		_23:
			;
			k = k + 1
		}
		goto _22
	_22:
		;
		j = j + 1
	}
	i = int32(1)
	for {
		if !(i < int32(SYS_T)) {
			break
		}
		j = (libc.Int32FromInt32(GFBITS)*libc.Int32FromInt32(SYS_T) + libc.Int32FromInt32(63)) / libc.Int32FromInt32(64)
		for {
			if !(j < (libc.Int32FromInt32(SYS_N)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
				break
			}
			PQCLEAN_MCELIECE460896_VEC_vec_mul(tls, bp+945360+uintptr(j)*104, bp+945360+uintptr(j)*104, bp+918736+uintptr(j)*104)
			k = 0
			for {
				if !(k < int32(GFBITS)) {
					break
				}
				*(*uint64_t)(__ccgo_ptr(bp + uintptr(i*int32(GFBITS)+k)*576 + uintptr(j)*8)) = *(*vec)(__ccgo_ptr(bp + 945360 + uintptr(j)*104 + uintptr(k)*8))
				goto _26
			_26:
				;
				k = k + 1
			}
			goto _25
		_25:
			;
			j = j + 1
		}
		goto _24
	_24:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
			break
		}
		*(*uint64_t)(__ccgo_ptr(bp + uintptr(i)*576 + uintptr(block_idx)*8)) = column[i]
		goto _27
	_27:
		;
		i = i + 1
	}
	row = 0
	for {
		if !(row < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
			break
		}
		k = 0
		for {
			if !(k < (libc.Int32FromInt32(SYS_N)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
				break
			}
			(*(*[128]uint64_t)(__ccgo_ptr(bp + 1024312)))[k] = uint64(0)
			goto _29
		_29:
			;
			k = k + 1
		}
		c = 0
		for {
			if !(c < libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)) {
				break
			}
			mask = *(*uint64_t)(__ccgo_ptr(bp + 718848 + uintptr(row)*160 + uintptr(c>>int32(6))*8)) >> (c & int32(63))
			mask = mask & uint64(1)
			mask = -mask
			k = block_idx
			for {
				if !(k < (libc.Int32FromInt32(SYS_N)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)) {
					break
				}
				*(*uint64_t)(__ccgo_ptr(bp + 1024312 + uintptr(k)*8)) ^= *(*uint64_t)(__ccgo_ptr(bp + uintptr(c)*576 + uintptr(k)*8)) & mask
				goto _31
			_31:
				;
				k = k + 1
			}
			goto _30
		_30:
			;
			c = c + 1
		}
		k = block_idx
		for {
			if !(k < (libc.Int32FromInt32(SYS_N)+libc.Int32FromInt32(63))/libc.Int32FromInt32(64)-libc.Int32FromInt32(1)) {
				break
			}
			(*(*[128]uint64_t)(__ccgo_ptr(bp + 1024312)))[k] = (*(*[128]uint64_t)(__ccgo_ptr(bp + 1024312)))[k]>>tail | (*(*[128]uint64_t)(__ccgo_ptr(bp + 1024312)))[k+int32(1)]<<(libc.Int32FromInt32(64)-tail)
			PQCLEAN_MCELIECE460896_VEC_store8(tls, pk, (*(*[128]uint64_t)(__ccgo_ptr(bp + 1024312)))[k])
			pk = pk + uintptr(8)
			goto _32
		_32:
			;
			k = k + 1
		}
		*(*uint64_t)(__ccgo_ptr(bp + 1024312 + uintptr(k)*8)) >>= libc.Uint64FromInt32(tail)
		PQCLEAN_MCELIECE460896_VEC_store_i(tls, pk, (*(*[128]uint64_t)(__ccgo_ptr(bp + 1024312)))[k], (libc.Int32FromInt32(SYS_N)-libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)%libc.Int32FromInt32(8))
		pk = pk + uintptr((libc.Int32FromInt32(SYS_N)-libc.Int32FromInt32(SYS_T)*libc.Int32FromInt32(GFBITS)+libc.Int32FromInt32(7))/libc.Int32FromInt32(8)%libc.Int32FromInt32(8))
		goto _28
	_28:
		;
		row = row + 1
	}
	//
	return 0
}

func randombytes(tls *libc.TLS, out uintptr, outlen size_t) {
	var f uintptr
	_ = f
	f = libc.Xfopen(tls, __ccgo_ts, __ccgo_ts+13)
	if f == libc.UintptrFromInt32(0) {
		libc.Xabort(tls)
	}
	if libc.Xfread(tls, out, uint64(1), outlen, f) != outlen {
		libc.Xfclose(tls, f)
		libc.Xabort(tls)
	}
	libc.Xfclose(tls, f)
}

// C documentation
//
//	/* input: f, element in GF((2^m)^t) */
//	/* output: out, minimal polynomial of f */
//	/* return: 0 for success and -1 for failure */
func PQCLEAN_MCELIECE460896_VEC_genpoly_gen(tls *libc.TLS, out uintptr, f uintptr) (r int32) {
	bp := tls.Alloc(18624)
	defer tls.Free(18624)
	var c, i, j, k int32
	var inv, mask, t gf
	var v7 uintptr
	var _ /* mat at bp+0 */ [97][96]gf
	_, _, _, _, _, _, _, _ = c, i, inv, j, k, mask, t, v7
	// fill matrix
	*(*gf)(__ccgo_ptr(bp)) = uint16(1)
	i = int32(1)
	for {
		if !(i < int32(SYS_T)) {
			break
		}
		*(*gf)(__ccgo_ptr(bp + uintptr(i)*2)) = uint16(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(SYS_T)) {
			break
		}
		*(*gf)(__ccgo_ptr(bp + 1*192 + uintptr(i)*2)) = *(*gf)(__ccgo_ptr(f + uintptr(i)*2))
		goto _2
	_2:
		;
		i = i + 1
	}
	j = int32(2)
	for {
		if !(j <= int32(SYS_T)) {
			break
		}
		PQCLEAN_MCELIECE460896_VEC_GF_mul(tls, bp+uintptr(j)*192, bp+uintptr(j-int32(1))*192, f)
		goto _3
	_3:
		;
		j = j + 1
	}
	// gaussian
	j = 0
	for {
		if !(j < int32(SYS_T)) {
			break
		}
		k = j + int32(1)
		for {
			if !(k < int32(SYS_T)) {
				break
			}
			mask = PQCLEAN_MCELIECE460896_VEC_gf_iszero(tls, *(*gf)(__ccgo_ptr(bp + uintptr(j)*192 + uintptr(j)*2)))
			c = j
			for {
				if !(c < libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(1)) {
					break
				}
				v7 = bp + uintptr(c)*192 + uintptr(j)*2
				*(*gf)(unsafe.Pointer(v7)) = gf(int32(*(*gf)(unsafe.Pointer(v7))) ^ libc.Int32FromUint16(*(*gf)(__ccgo_ptr(bp + uintptr(c)*192 + uintptr(k)*2)))&libc.Int32FromUint16(mask))
				goto _6
			_6:
				;
				c = c + 1
			}
			goto _5
		_5:
			;
			k = k + 1
		}
		if libc.Int32FromUint16(*(*gf)(__ccgo_ptr(bp + uintptr(j)*192 + uintptr(j)*2))) == 0 { // return if not systematic
			return -int32(1)
		}
		inv = PQCLEAN_MCELIECE460896_VEC_gf_inv(tls, *(*gf)(__ccgo_ptr(bp + uintptr(j)*192 + uintptr(j)*2)))
		c = j
		for {
			if !(c < libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(1)) {
				break
			}
			*(*gf)(__ccgo_ptr(bp + uintptr(c)*192 + uintptr(j)*2)) = PQCLEAN_MCELIECE460896_VEC_gf_mul(tls, *(*gf)(__ccgo_ptr(bp + uintptr(c)*192 + uintptr(j)*2)), inv)
			goto _8
		_8:
			;
			c = c + 1
		}
		k = 0
		for {
			if !(k < int32(SYS_T)) {
				break
			}
			if k != j {
				t = *(*gf)(__ccgo_ptr(bp + uintptr(j)*192 + uintptr(k)*2))
				c = j
				for {
					if !(c < libc.Int32FromInt32(SYS_T)+libc.Int32FromInt32(1)) {
						break
					}
					v7 = bp + uintptr(c)*192 + uintptr(k)*2
					*(*gf)(unsafe.Pointer(v7)) = gf(int32(*(*gf)(unsafe.Pointer(v7))) ^ libc.Int32FromUint16(PQCLEAN_MCELIECE460896_VEC_gf_mul(tls, *(*gf)(__ccgo_ptr(bp + uintptr(c)*192 + uintptr(j)*2)), t)))
					goto _10
				_10:
					;
					c = c + 1
				}
			}
			goto _9
		_9:
			;
			k = k + 1
		}
		goto _4
	_4:
		;
		j = j + 1
	}
	i = 0
	for {
		if !(i < int32(SYS_T)) {
			break
		}
		*(*gf)(__ccgo_ptr(out + uintptr(i)*2)) = *(*gf)(__ccgo_ptr(bp + 96*192 + uintptr(i)*2))
		goto _12
	_12:
		;
		i = i + 1
	}
	return 0
}

// C documentation
//
//	/* input: permutation p represented as a list of 32-bit intergers */
//	/* output: -1 if some interger repeats in p */
//	/*          0 otherwise */
func PQCLEAN_MCELIECE460896_VEC_perm_check(tls *libc.TLS, p uintptr) (r int32) {
	bp := tls.Alloc(65536)
	defer tls.Free(65536)
	var i int32
	var _ /* list at bp+0 */ [8192]uint64_t
	_ = i
	i = 0
	for {
		if !(i < libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)) {
			break
		}
		(*(*[8192]uint64_t)(__ccgo_ptr(bp)))[i] = uint64(*(*uint32_t)(__ccgo_ptr(p + uintptr(i)*4)))
		goto _1
	_1:
		;
		i = i + 1
	}
	PQCLEAN_MCELIECE460896_VEC_sort_63b(tls, libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS), bp)
	i = int32(1)
	for {
		if !(i < libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS)) {
			break
		}
		if (*(*[8192]uint64_t)(__ccgo_ptr(bp)))[i-int32(1)] == (*(*[8192]uint64_t)(__ccgo_ptr(bp)))[i] {
			return -int32(1)
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	return 0
}

// C documentation
//
//	/* input: in, a 64x64 matrix over GF(2) */
//	/* output: out, transpose of in */
func PQCLEAN_MCELIECE460896_VEC_transpose_64x64(tls *libc.TLS, out uintptr, in uintptr) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var d, i, j, s int32
	var x, y uint64_t
	var _ /* masks at bp+0 */ [6][2]uint64_t
	_, _, _, _, _, _ = d, i, j, s, x, y
	*(*[6][2]uint64_t)(__ccgo_ptr(bp)) = [6][2]uint64_t{
		0: {
			0: uint64(0x5555555555555555),
			1: uint64(0xAAAAAAAAAAAAAAAA),
		},
		1: {
			0: uint64(0x3333333333333333),
			1: uint64(0xCCCCCCCCCCCCCCCC),
		},
		2: {
			0: uint64(0x0F0F0F0F0F0F0F0F),
			1: uint64(0xF0F0F0F0F0F0F0F0),
		},
		3: {
			0: uint64(0x00FF00FF00FF00FF),
			1: uint64(0xFF00FF00FF00FF00),
		},
		4: {
			0: uint64(0x0000FFFF0000FFFF),
			1: uint64(0xFFFF0000FFFF0000),
		},
		5: {
			0: uint64(0x00000000FFFFFFFF),
			1: uint64(0xFFFFFFFF00000000),
		},
	}
	i = 0
	for {
		if !(i < int32(64)) {
			break
		}
		*(*uint64_t)(__ccgo_ptr(out + uintptr(i)*8)) = *(*uint64_t)(__ccgo_ptr(in + uintptr(i)*8))
		goto _1
	_1:
		;
		i = i + 1
	}
	d = int32(5)
	for {
		if !(d >= 0) {
			break
		}
		s = int32(1) << d
		i = 0
		for {
			if !(i < int32(64)) {
				break
			}
			j = i
			for {
				if !(j < i+s) {
					break
				}
				x = *(*uint64_t)(__ccgo_ptr(out + uintptr(j)*8))&*(*uint64_t)(__ccgo_ptr(bp + uintptr(d)*16)) | *(*uint64_t)(__ccgo_ptr(out + uintptr(j+s)*8))&*(*uint64_t)(__ccgo_ptr(bp + uintptr(d)*16))<<s
				y = *(*uint64_t)(__ccgo_ptr(out + uintptr(j)*8))&*(*uint64_t)(__ccgo_ptr(bp + uintptr(d)*16 + 1*8))>>s | *(*uint64_t)(__ccgo_ptr(out + uintptr(j+s)*8))&*(*uint64_t)(__ccgo_ptr(bp + uintptr(d)*16 + 1*8))
				*(*uint64_t)(__ccgo_ptr(out + uintptr(j+0)*8)) = x
				*(*uint64_t)(__ccgo_ptr(out + uintptr(j+s)*8)) = y
				goto _4
			_4:
				;
				j = j + 1
			}
			goto _3
		_3:
			;
			i = i + s*int32(2)
		}
		goto _2
	_2:
		;
		d = d - 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_store_i(tls *libc.TLS, out uintptr, in uint64_t, i int32) {
	var j int32
	_ = j
	j = 0
	for {
		if !(j < i) {
			break
		}
		*(*uint8)(__ccgo_ptr(out + uintptr(j))) = uint8(in >> (j * libc.Int32FromInt32(8)) & uint64(0xFF))
		goto _1
	_1:
		;
		j = j + 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_store2(tls *libc.TLS, dest uintptr, a uint16_t) {
	*(*uint8)(__ccgo_ptr(dest)) = libc.Uint8FromInt32(libc.Int32FromUint16(a) & int32(0xFF))
	*(*uint8)(__ccgo_ptr(dest + 1)) = libc.Uint8FromInt32(libc.Int32FromUint16(a) >> int32(8))
}

func PQCLEAN_MCELIECE460896_VEC_load2(tls *libc.TLS, src uintptr) (r uint16_t) {
	var a uint16_t
	_ = a
	a = uint16(*(*uint8)(__ccgo_ptr(src + 1)))
	a = libc.Uint16FromInt32(int32(a) << libc.Int32FromInt32(8))
	a = libc.Uint16FromInt32(int32(a) | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(src))))
	return libc.Uint16FromInt32(libc.Int32FromUint16(a) & (libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)))
}

func PQCLEAN_MCELIECE460896_VEC_load4(tls *libc.TLS, src uintptr) (r uint32_t) {
	var a uint32_t
	_ = a
	a = uint32(*(*uint8)(__ccgo_ptr(src + 3)))
	a = a << uint32(8)
	a = a | uint32(*(*uint8)(__ccgo_ptr(src + 2)))
	a = a << uint32(8)
	a = a | uint32(*(*uint8)(__ccgo_ptr(src + 1)))
	a = a << uint32(8)
	a = a | uint32(*(*uint8)(__ccgo_ptr(src)))
	return a
}

func PQCLEAN_MCELIECE460896_VEC_irr_load(tls *libc.TLS, out uintptr, in uintptr) {
	bp := tls.Alloc(224)
	defer tls.Free(224)
	var i, j int32
	var v2 uintptr
	var v4 uint64_t
	var _ /* irr at bp+16 */ [97]uint16_t
	var _ /* v at bp+0 */ [2]uint64_t
	_, _, _, _ = i, j, v2, v4
	i = 0
	for {
		if !(i < int32(SYS_T)) {
			break
		}
		(*(*[97]uint16_t)(__ccgo_ptr(bp + 16)))[i] = PQCLEAN_MCELIECE460896_VEC_load2(tls, in+uintptr(i*int32(2)))
		v2 = bp + 16 + uintptr(i)*2
		*(*uint16_t)(unsafe.Pointer(v2)) = uint16_t(int32(*(*uint16_t)(unsafe.Pointer(v2))) & (libc.Int32FromInt32(1)<<libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(1)))
		goto _1
	_1:
		;
		i = i + 1
	}
	(*(*[97]uint16_t)(__ccgo_ptr(bp + 16)))[int32(SYS_T)] = uint16(1)
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		v4 = libc.Uint64FromInt32(0)
		(*(*[2]uint64_t)(__ccgo_ptr(bp)))[int32(1)] = v4
		(*(*[2]uint64_t)(__ccgo_ptr(bp)))[0] = v4
		j = int32(63)
		for {
			if !(j >= 0) {
				break
			}
			*(*uint64_t)(__ccgo_ptr(bp)) <<= uint64(1)
			*(*uint64_t)(__ccgo_ptr(bp)) |= libc.Uint64FromInt32(libc.Int32FromUint16((*(*[97]uint16_t)(__ccgo_ptr(bp + 16)))[j]) >> i & int32(1))
			goto _5
		_5:
			;
			j = j - 1
		}
		j = int32(SYS_T)
		for {
			if !(j >= int32(64)) {
				break
			}
			*(*uint64_t)(__ccgo_ptr(bp + 1*8)) <<= uint64(1)
			*(*uint64_t)(__ccgo_ptr(bp + 1*8)) |= libc.Uint64FromInt32(libc.Int32FromUint16((*(*[97]uint16_t)(__ccgo_ptr(bp + 16)))[j]) >> i & int32(1))
			goto _6
		_6:
			;
			j = j - 1
		}
		*(*vec)(__ccgo_ptr(out + uintptr(i)*8)) = (*(*[2]uint64_t)(__ccgo_ptr(bp)))[0]
		*(*vec)(__ccgo_ptr(out + 1*104 + uintptr(i)*8)) = (*(*[2]uint64_t)(__ccgo_ptr(bp)))[int32(1)]
		goto _3
	_3:
		;
		i = i + 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_store8(tls *libc.TLS, out uintptr, in uint64_t) {
	*(*uint8)(__ccgo_ptr(out)) = uint8(in >> libc.Int32FromInt32(0x00) & uint64(0xFF))
	*(*uint8)(__ccgo_ptr(out + 1)) = uint8(in >> libc.Int32FromInt32(0x08) & uint64(0xFF))
	*(*uint8)(__ccgo_ptr(out + 2)) = uint8(in >> libc.Int32FromInt32(0x10) & uint64(0xFF))
	*(*uint8)(__ccgo_ptr(out + 3)) = uint8(in >> libc.Int32FromInt32(0x18) & uint64(0xFF))
	*(*uint8)(__ccgo_ptr(out + 4)) = uint8(in >> libc.Int32FromInt32(0x20) & uint64(0xFF))
	*(*uint8)(__ccgo_ptr(out + 5)) = uint8(in >> libc.Int32FromInt32(0x28) & uint64(0xFF))
	*(*uint8)(__ccgo_ptr(out + 6)) = uint8(in >> libc.Int32FromInt32(0x30) & uint64(0xFF))
	*(*uint8)(__ccgo_ptr(out + 7)) = uint8(in >> libc.Int32FromInt32(0x38) & uint64(0xFF))
}

func PQCLEAN_MCELIECE460896_VEC_load8(tls *libc.TLS, in uintptr) (r uint64_t) {
	var i int32
	var ret uint64_t
	_, _ = i, ret
	ret = uint64(*(*uint8)(__ccgo_ptr(in + 7)))
	i = int32(6)
	for {
		if !(i >= 0) {
			break
		}
		ret = ret << uint64(8)
		ret = ret | uint64(*(*uint8)(__ccgo_ptr(in + uintptr(i))))
		goto _1
	_1:
		;
		i = i - 1
	}
	return ret
}

func PQCLEAN_MCELIECE460896_VEC_vec_setbits(tls *libc.TLS, b vec) (r vec) {
	var ret vec
	_ = ret
	ret = -b
	return ret
}

func PQCLEAN_MCELIECE460896_VEC_vec_set1_16b(tls *libc.TLS, v uint16_t) (r vec) {
	var ret vec
	_ = ret
	ret = uint64(v)
	ret = ret | ret<<int32(16)
	ret = ret | ret<<int32(32)
	return ret
}

func PQCLEAN_MCELIECE460896_VEC_vec_copy(tls *libc.TLS, out uintptr, in uintptr) {
	var i int32
	_ = i
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		*(*vec)(__ccgo_ptr(out + uintptr(i)*8)) = *(*vec)(__ccgo_ptr(in + uintptr(i)*8))
		goto _1
	_1:
		;
		i = i + 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_vec_or_reduce(tls *libc.TLS, a uintptr) (r vec) {
	var i int32
	var ret vec
	_, _ = i, ret
	ret = *(*vec)(__ccgo_ptr(a))
	i = int32(1)
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		ret = ret | *(*vec)(__ccgo_ptr(a + uintptr(i)*8))
		goto _1
	_1:
		;
		i = i + 1
	}
	return ret
}

func PQCLEAN_MCELIECE460896_VEC_vec_testz(tls *libc.TLS, a vec) (r int32) {
	a = a | a>>int32(32)
	a = a | a>>int32(16)
	a = a | a>>int32(8)
	a = a | a>>int32(4)
	a = a | a>>int32(2)
	a = a | a>>int32(1)
	return libc.Int32FromUint64(a)&int32(1) ^ int32(1)
}

func PQCLEAN_MCELIECE460896_VEC_vec_mul__ccgo_gp(tls *libc.TLS, h unsafe.Pointer, f uintptr, g unsafe.Pointer) {
	bp := tls.Alloc(208)
	defer tls.Free(208)
	var i, j int32
	var _ /* buf at bp+0 */ [25]vec
	_, _ = i, j
	i = 0
	for {
		if !(i < libc.Int32FromInt32(2)*libc.Int32FromInt32(GFBITS)-libc.Int32FromInt32(1)) {
			break
		}
		(*(*[25]vec)(__ccgo_ptr(bp)))[i] = uint64(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		j = 0
		for {
			if !(j < int32(GFBITS)) {
				break
			}
			*(*vec)(__ccgo_ptr(bp + uintptr(i+j)*8)) ^= *(*vec)(__ccgo_ptr(f + uintptr(i)*8)) & *(*vec)(unsafe.Add(g, uintptr(j)*8))
			goto _3
		_3:
			;
			j = j + 1
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	i = libc.Int32FromInt32(2)*libc.Int32FromInt32(GFBITS) - libc.Int32FromInt32(2)
	for {
		if !(i >= int32(GFBITS)) {
			break
		}
		*(*vec)(__ccgo_ptr(bp + uintptr(i-int32(GFBITS)+int32(4))*8)) ^= (*(*[25]vec)(__ccgo_ptr(bp)))[i]
		*(*vec)(__ccgo_ptr(bp + uintptr(i-int32(GFBITS)+int32(3))*8)) ^= (*(*[25]vec)(__ccgo_ptr(bp)))[i]
		*(*vec)(__ccgo_ptr(bp + uintptr(i-int32(GFBITS)+int32(1))*8)) ^= (*(*[25]vec)(__ccgo_ptr(bp)))[i]
		*(*vec)(__ccgo_ptr(bp + uintptr(i-int32(GFBITS)+0)*8)) ^= (*(*[25]vec)(__ccgo_ptr(bp)))[i]
		goto _4
	_4:
		;
		i = i - 1
	}
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		*(*vec)(unsafe.Add(h, uintptr(i)*8)) = (*(*[25]vec)(__ccgo_ptr(bp)))[i]
		goto _5
	_5:
		;
		i = i + 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_vec_mul(tls *libc.TLS, h uintptr, f uintptr, g uintptr) {
	PQCLEAN_MCELIECE460896_VEC_vec_mul__ccgo_gp(tls, unsafe.Pointer(h), f, unsafe.Pointer(g))
}

// C documentation
//
//	/* bitsliced field squarings */
func PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls *libc.TLS, out uintptr, in unsafe.Pointer) {
	var i int32
	var result [13]vec
	var t vec
	_, _, _ = i, result, t
	t = *(*vec)(unsafe.Add(in, 88)) ^ *(*vec)(unsafe.Add(in, 96))
	result[0] = *(*vec)(in) ^ *(*vec)(unsafe.Add(in, 88))
	result[int32(1)] = *(*vec)(unsafe.Add(in, 56)) ^ t
	result[int32(2)] = *(*vec)(unsafe.Add(in, 8)) ^ *(*vec)(unsafe.Add(in, 56))
	result[int32(3)] = *(*vec)(unsafe.Add(in, 64)) ^ t
	result[int32(4)] = *(*vec)(unsafe.Add(in, 16)) ^ *(*vec)(unsafe.Add(in, 56))
	result[int32(4)] = result[int32(4)] ^ *(*vec)(unsafe.Add(in, 64))
	result[int32(4)] = result[int32(4)] ^ t
	result[int32(5)] = *(*vec)(unsafe.Add(in, 56)) ^ *(*vec)(unsafe.Add(in, 72))
	result[int32(6)] = *(*vec)(unsafe.Add(in, 24)) ^ *(*vec)(unsafe.Add(in, 64))
	result[int32(6)] = result[int32(6)] ^ *(*vec)(unsafe.Add(in, 72))
	result[int32(6)] = result[int32(6)] ^ *(*vec)(unsafe.Add(in, 96))
	result[int32(7)] = *(*vec)(unsafe.Add(in, 64)) ^ *(*vec)(unsafe.Add(in, 80))
	result[int32(8)] = *(*vec)(unsafe.Add(in, 32)) ^ *(*vec)(unsafe.Add(in, 72))
	result[int32(8)] = result[int32(8)] ^ *(*vec)(unsafe.Add(in, 80))
	result[int32(9)] = *(*vec)(unsafe.Add(in, 72)) ^ *(*vec)(unsafe.Add(in, 88))
	result[int32(10)] = *(*vec)(unsafe.Add(in, 40)) ^ *(*vec)(unsafe.Add(in, 80))
	result[int32(10)] = result[int32(10)] ^ *(*vec)(unsafe.Add(in, 88))
	result[int32(11)] = *(*vec)(unsafe.Add(in, 80)) ^ *(*vec)(unsafe.Add(in, 96))
	result[int32(12)] = *(*vec)(unsafe.Add(in, 48)) ^ t
	i = 0
	for {
		if !(i < int32(GFBITS)) {
			break
		}
		*(*vec)(__ccgo_ptr(out + uintptr(i)*8)) = result[i]
		goto _1
	_1:
		;
		i = i + 1
	}
}

func PQCLEAN_MCELIECE460896_VEC_vec_sq(tls *libc.TLS, out uintptr, in uintptr) {
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(in))
}

// C documentation
//
//	/* bitsliced field inverses */
func PQCLEAN_MCELIECE460896_VEC_vec_inv(tls *libc.TLS, out uintptr, in uintptr) {
	var tmp_11, tmp_1111 [13]vec
	_, _ = tmp_11, tmp_1111
	PQCLEAN_MCELIECE460896_VEC_vec_copy(tls, out, in)
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_mul__ccgo_gp(tls, unsafe.Pointer(&tmp_11), out, unsafe.Pointer(in)) // ^11
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(&tmp_11))
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_mul__ccgo_gp(tls, unsafe.Pointer(&tmp_1111), out, unsafe.Pointer(&tmp_11)) // ^1111
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(&tmp_1111))
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_mul__ccgo_gp(tls, unsafe.Pointer(out), out, unsafe.Pointer(&tmp_1111)) // ^11111111
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))
	PQCLEAN_MCELIECE460896_VEC_vec_mul__ccgo_gp(tls, unsafe.Pointer(out), out, unsafe.Pointer(&tmp_1111)) // ^111111111111
	PQCLEAN_MCELIECE460896_VEC_vec_sq__ccgo_gp(tls, out, unsafe.Pointer(out))                             // ^1111111111110
}

func __ccgo_ptr(p uintptr) unsafe.Pointer {
	return unsafe.Pointer(p)
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "/dev/urandom\x00rb\x00"
