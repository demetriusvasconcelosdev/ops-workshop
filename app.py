import yaml
from fastapi import HTTPException
from pydantic import BaseModel, Field
from web import app
from labs import labs, matches


@app.get("/labs", summary="Carregar roteiro e exemplos iniciais")
def catalog():
    return [
        {"title": x.title, "prompt": x.prompt, "hint": x.hint, "starter": x.starter}
        for x in labs
    ]


class Submission(BaseModel):
    source: str = Field(min_length=1, max_length=6000)


@app.post(
    "/labs/{index}/check", summary="Avaliar campos do exercício a partir do índice zero"
)
def check(index: int, item: Submission):
    if not 0 <= index < len(labs):
        raise HTTPException(404, "Etapa desconhecida")
    try:
        if any(
            isinstance(t, (yaml.tokens.AliasToken, yaml.tokens.AnchorToken))
            for t in yaml.scan(item.source)
        ):
            raise HTTPException(422, "Remova aliases e âncoras")
        obj = yaml.safe_load(item.source)
    except (yaml.YAMLError, RecursionError):
        raise HTTPException(422, "Verifique a sintaxe e o recuo do YAML")
    items = [
        {"path": path, "ok": matches(obj, path, expected)}
        for path, expected in labs[index].rules
    ]
    return {"passed": all(x["ok"] for x in items), "checks": items}
