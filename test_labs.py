from fastapi.testclient import TestClient
from app import app, labs

c = TestClient(app)


def run(i, text):
    return c.post(f"/labs/{i}/check", json={"source": text})


def test_curriculum():
    for i, lab in enumerate(labs):
        assert not run(i, lab.starter).json()["passed"]
        solution = (
            lab.starter.replace("image: nginx\n", "image: nginx:1.27-alpine\n")
            .replace('"8080:80"', '"127.0.0.1:8080:80"')
            .replace("app: web", "app: oficina")
            .replace("replicas: 1", "replicas: 3")
            .replace("NodePort", "ClusterIP")
            .replace("targetPort: 8000", "targetPort: 80")
        )
        assert run(i, solution).json()["passed"]


def test_malformed():
    for source in ("x: [", "x: &a [*a]", "x" * 6001):
        assert run(0, source).status_code == 422
    assert run(-1, "x").status_code == 404
