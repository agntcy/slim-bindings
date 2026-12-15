// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package io.agntcy.slim.bindings.slimrpc

import kotlin.coroutines.cancellation.CancellationException

class ClientResponseStream<RespT>(
    private val inner: ResponseStreamReader,
    private val parser: (ByteArray) -> RespT
) {
    suspend fun recv(): RespT? {
        val message = try {
            inner.nextAsync()
        } catch (e: CancellationException) {
            inner.cancel()
            throw e
        }
        return when (message) {
            is StreamMessage.End -> null
            is StreamMessage.Error -> throw message.v1
            is StreamMessage.Data -> parser(message.v1)
        }
    }

    /**
     * Cancel the call: the server stops its handler.
     *
     * Messages already received can still be read; after them, [recv] throws a `Cancelled`
     * error. Does nothing if the call has finished.
     * Cancelling the coroutine suspended in [recv] cancels the call too.
     */
    fun cancel() {
        inner.cancel()
    }

    companion object {
        fun <RespT> create(
            reader: ResponseStreamReader,
            parser: (ByteArray) -> RespT
        ): ClientResponseStream<RespT> {
            return ClientResponseStream(reader, parser)
        }
    }
}
