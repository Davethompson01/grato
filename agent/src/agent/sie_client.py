import os

from dotenv import load_dotenv
from sie_sdk import SIEClient
from sie_sdk.types import Item

load_dotenv()

client = SIEClient(
    os.getenv("SIE_BASE_URL"),
    api_key=os.environ["SIE_API_KEY"],
)


def embed_code(code: str):
    result = client.encode(
        "sentence-transformers/all-MiniLM-L6-v2",
        Item(text=code),
    )

    return result["dense"]


def rerank_code(query: str, candidates: list[str]):
    items = [
        Item(text=candidate)
        for candidate in candidates
    ]

    result = client.score(
        "cross-encoder/ms-marco-MiniLM-L-6-v2",
        query=Item(text=query),
        items=items,
    )

    return result



  
