// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package io.agntcy.slim.bindings.slimrpc

import kotlin.coroutines.cancellation.CancellationException

class MulticastClientBidiStream<ReqT, RespT>(
    private val inner: MulticastBidiStreamHandler,
    private val serializer: (ReqT) -> ByteArray,
    private val parser: (ByteArray) -> RespT
) {
    suspend fun send(request: ReqT) {
        cancelOnCancellation { inner.sendAsync(serializer(request)) }
    }

    suspend fun closeSend() {
        cancelOnCancellation { inner.closeSendAsync() }
    }

    suspend fun recv(): MulticastStreamMessage = cancelOnCancellation { inner.recvAsync() }

    /**
     * Cancel the call: the server stops its handlers.
     *
     * Messages already received can still be read; after them, [recv] returns a `Cancelled`
     * error, and [send] fails. Does nothing if the call has finished.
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
