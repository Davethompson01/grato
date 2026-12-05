from sie_client import embed_code, rerank_code

query = "Where is authentication handled?"

code = """
func AuthenticateUser(ctx context.Context) error {
    return validateSession(ctx)
}
"""

embedding = embed_code(code)

print("Embedding generated:", len(embedding))

results = rerank_code(
    query,
    [
        code,
        "func CreateProject() error { return nil }",
        "func DeleteUser() error { return nil }",
    ],
)

print("Reranking completed:")
print(results)