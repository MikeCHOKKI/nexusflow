"""Suivi des appels gRPC : identifiant de requête, durée et résultat."""

from __future__ import annotations

import logging
import time

import grpc
from grpc import aio as grpc_aio

from telemetry import request_id

logger = logging.getLogger(__name__)

# Nos pannes, à distinguer des demandes refusées à juste titre.
_FAILURES = {"Internal", "Unknown", "Unavailable", "DeadlineExceeded", "DataLoss", "Unimplemented"}
_NAMES = {
    status.value[0]: "OK" if status is grpc.StatusCode.OK else status.name.title().replace("_", "")
    for status in grpc.StatusCode
}


def code_name(code: int | grpc.StatusCode | None) -> str:
    """Nom du code écrit comme dans les services Go : « NotFound »."""
    value = code.value[0] if isinstance(code, grpc.StatusCode) else code or 0
    return _NAMES.get(value, "Unknown")


class ObserveInterceptor(grpc_aio.ServerInterceptor):
    async def intercept_service(self, continuation, details):
        handler = await continuation(details)
        if handler is None or handler.unary_unary is None:
            return handler
        sent = {key: value for key, value in details.invocation_metadata or ()}
        operation = details.method.rsplit("/", 1)[-1]

        async def observed(request, context):
            request_id.set(sent.get("x-request-id", ""))
            start = time.perf_counter()
            code = "Unknown"
            try:
                response = await handler.unary_unary(request, context)
                code = code_name(context.code())
                return response
            finally:
                logger.log(
                    logging.ERROR if code in _FAILURES else logging.INFO,
                    "request",
                    extra={
                        "operation": operation,
                        "code": code,
                        "duration_ms": int((time.perf_counter() - start) * 1000),
                    },
                )

        return grpc.unary_unary_rpc_method_handler(
            observed, handler.request_deserializer, handler.response_serializer
        )
