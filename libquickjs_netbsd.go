// Copyright 2026 The libquickjs-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libquickjs // import "pocketone.dev/quickjs"

import (
	"math"

	"pocketone.dev/quickjs/libc"
)

// NetBSD's <pthread.h> renames the pthread functions to __libc_ stubs for
// programs not linked with libpthread, and its <math.h> implements isnan,
// isfinite and signbit as calls to __isnand, __isfinited and __signbitd.
// modernc.org/libc has neither set, so they forward to what it has, as
// modernc.org/libsqlite3 does on NetBSD.

func ___libc_cond_broadcast(tls *libc.TLS, pCond uintptr) int32 {
	return libc.Xpthread_cond_broadcast(tls, pCond)
}

func ___libc_cond_destroy(tls *libc.TLS, pCond uintptr) int32 {
	return libc.Xpthread_cond_destroy(tls, pCond)
}

func ___libc_cond_init(tls *libc.TLS, pCond, pAttr uintptr) int32 {
	return libc.Xpthread_cond_init(tls, pCond, pAttr)
}

func ___libc_cond_signal(tls *libc.TLS, pCond uintptr) int32 {
	return libc.Xpthread_cond_signal(tls, pCond)
}

func ___libc_cond_timedwait(tls *libc.TLS, pCond, pMutex, pAbsTime uintptr) int32 {
	return libc.Xpthread_cond_timedwait(tls, pCond, pMutex, pAbsTime)
}

func ___libc_cond_wait(tls *libc.TLS, pCond, pMutex uintptr) int32 {
	return libc.Xpthread_cond_wait(tls, pCond, pMutex)
}

func ___libc_mutex_destroy(tls *libc.TLS, pMutex uintptr) int32 {
	return libc.Xpthread_mutex_destroy(tls, pMutex)
}

func ___libc_mutex_init(tls *libc.TLS, pMutex, pAttr uintptr) int32 {
	return libc.Xpthread_mutex_init(tls, pMutex, pAttr)
}

func ___libc_mutex_lock(tls *libc.TLS, pMutex uintptr) int32 {
	return libc.Xpthread_mutex_lock(tls, pMutex)
}

func ___libc_mutex_unlock(tls *libc.TLS, pMutex uintptr) int32 {
	return libc.Xpthread_mutex_unlock(tls, pMutex)
}

func ___isnand(tls *libc.TLS, x float64) int32 {
	return libc.Xisnan(tls, x)
}

func ___isfinited(tls *libc.TLS, x float64) int32 {
	return libc.X__isfinite(tls, x)
}

func ___signbitd(tls *libc.TLS, x float64) int32 {
	if math.Signbit(x) {
		return 1
	}

	return 0
}
