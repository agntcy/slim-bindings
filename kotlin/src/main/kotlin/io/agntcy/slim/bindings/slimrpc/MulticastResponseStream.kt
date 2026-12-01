// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package io.agntcy.slim.bindings.slimrpc

import kotlin.coroutines.cancellation.CancellationException

class MulticastResponseStream<RespT>(
    private val inner: MulticastResponseReader,
    private val parser: (ByteArray) -> RespT
) {
    suspend fun next(): MulticastStreamMessage = cancelOnCancellation { inner.nextAsync() }

    /**
     * Cancel the call: the server stops its handlers.
     *
     * Messages already received can still be read; after them, [next] returns a `Cancelled`
     * error. Does nothing if the call has finished.
     * Cancelling the coroutine suspended in one of these calls cancels the call too.
     */
    fun cancel() {
        inner.cancel()
    }

    private suspend inline fun <T> cancelOnCancellation(block: () -> T): T =
        try {
            block()
        } catch (e: CancellationException) {
            inner.cancel()
            throw e
        }
}
