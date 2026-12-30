"""Chaque appel gRPC laisse une ligne de journal avec son identifiant et son résultat."""

from types import SimpleNamespace

import grpc
import pytest

from interceptors import ObserveInterceptor, code_name
from telemetry import request_id


@pytest.mark.parametrize("sent, name", [(0, "OK"), (None, "OK"), (5, "NotFound"), (grpc.StatusCode.INTERNAL, "Internal")])
def test_les_codes_s_ecrivent_comme_en_go(sent, name):
    assert code_name(sent) == name


@pytest.mark.parametrize("code, level", [(5, "INFO"), (13, "ERROR")])
async def test_un_appel_est_journalise_avec_son_identifiant(caplog, code, level):
    caplog.set_level("INFO")
    seen = []

    async def get_product(_request, _context):
        seen.append(request_id.get())
        return "produit"

    async def continuation(_details):
        return grpc.unary_unary_rpc_method_handler(get_product)

    details = SimpleNamespace(
        method="/nexusflow.CatalogService/GetProduct", invocation_metadata=(("x-request-id", "abc"),)
    )
    handler = await ObserveInterceptor().intercept_service(continuation, details)
    assert await handler.unary_unary(None, SimpleNamespace(code=lambda: code)) == "produit"

    assert seen == ["abc"]
    (record,) = caplog.records
    assert (record.operation, record.code, record.levelname) == ("GetProduct", code_name(code), level)
