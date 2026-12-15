// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package io.agntcy.slim.bindings.slimrpc

import kotlin.coroutines.cancellation.CancellationException

class ClientRequestStream<ReqT, ResT>(
    private val inner: RequestStreamWriter,
    private val serializer: (ReqT) -> ByteArray,
    private val parser: (ByteArray) -> ResT
) {
    suspend fun send(request: ReqT) {
        cancelOnCancellation { inner.sendAsync(serializer(request)) }
    }

    suspend fun finalizeStream(): ResT = cancelOnCancellation { parser(inner.finalizeStreamAsync()) }

    /**
     * Cancel the call: the server stops its handler.
     *
     * After it, [send] and [finalizeStream] fail. Does nothing if the call has finished.
     *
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
