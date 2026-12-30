"""Comportement du service catalogue, sans base ni Redis réels."""

import grpc
import pytest

import catalog_pb2
import grpc_server
from cache import ProductCache

PRODUCT = {
    "id": "p1",
    "name": "Casque Audio BT",
    "description": "Sans fil",
    "price": 75000,
    "currency": "XOF",
    "category": "Audio",
    "stock": 100,
    "image_url": None,
    "is_active": True,
    "created_at": "2026-01-01",
    "updated_at": "2026-01-01",
}


class FakeDB:
    def __init__(self):
        self.list_args = None

    async def get_product(self, product_id):
        return PRODUCT if product_id == "p1" else None

    async def update_product(self, product_id, data):
        self.updated = data
        return {**PRODUCT, **data}

    async def delete_product(self, product_id):
        return product_id == "p1"

    async def list_products(self, **kwargs):
        self.list_args = kwargs
        return [PRODUCT], 1

    async def list_categories(self):
        return ["Accessoires", "Audio"]


class FakeContext:
    code = None
    details = None

    def set_code(self, code):
        self.code = code

    def set_details(self, details):
        self.details = details


class BrokenRedis:
    """Redis injoignable : chaque appel échoue."""

    async def get(self, *_):
        raise ConnectionError("redis indisponible")

    setex = delete = get


@pytest.fixture
def db(monkeypatch):
    fake = FakeDB()
    monkeypatch.setattr(grpc_server, "db", fake)
    return fake


@pytest.fixture
def servicer(db):
    return grpc_server.CatalogServiceServicer()


async def test_produit_lu_meme_si_redis_est_en_panne(servicer, monkeypatch):
    cache = ProductCache()
    cache._redis = BrokenRedis()
    monkeypatch.setattr(grpc_server, "cache", cache)
    context = FakeContext()

    product = await servicer.GetProduct(catalog_pb2.GetProductRequest(id="p1"), context)

    assert product.name == "Casque Audio BT"
    assert product.price == 75000
    assert context.code is None


async def test_produit_inconnu(servicer):
    context = FakeContext()
    await servicer.GetProduct(catalog_pb2.GetProductRequest(id="absent"), context)
    assert context.code == grpc.StatusCode.NOT_FOUND


@pytest.mark.parametrize("asked, used", [(0, 20), (50, 50), (5000, 100)])
async def test_taille_de_page_bornee(servicer, db, asked, used):
    await servicer.ListProducts(catalog_pb2.ListProductsRequest(limit=asked), FakeContext())
    assert db.list_args["limit"] == used
    assert db.list_args["page"] == 1


async def test_les_categories_sont_celles_de_tout_le_catalogue(servicer):
    page = await servicer.ListProducts(
        catalog_pb2.ListProductsRequest(category="Audio"), FakeContext()
    )
    assert list(page.categories) == ["Accessoires", "Audio"]


async def test_modification_partielle(servicer, db):
    context = FakeContext()
    product = await servicer.UpdateProduct(
        catalog_pb2.UpdateProductRequest(id="p1", price=60000), context
    )
    assert context.code is None
    assert product.price == 60000
    assert db.updated == {"price": 60000}, "les champs absents ne doivent pas être écrasés"


async def test_suppression(servicer):
    context = FakeContext()
    await servicer.DeleteProduct(catalog_pb2.DeleteProductRequest(id="p1"), context)
    assert context.code is None
    await servicer.DeleteProduct(catalog_pb2.DeleteProductRequest(id="absent"), context)
    assert context.code == grpc.StatusCode.NOT_FOUND
