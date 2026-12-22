# Oficina · Laboratórios interativos

Uma trilha prática com três desafios de containers e Kubernetes. Cada etapa inclui um manifesto incompleto, uma dica, validação por campo e uma versão inicial recuperável.

## Percurso

**1. Servir uma página.** Ajuste a imagem e a publicação local de porta em um arquivo Compose.

![Editor do primeiro exercício](docs/editor.png)

**2. Interpretar o resultado.** Clique em **Validar manifesto**. O painel identifica os caminhos que precisam de correção. Use **Restaurar** para recomeçar o exercício.

![Resultado de uma tentativa com erros](docs/feedback.png)

**3. Replicar.** Configure um Deployment de três réplicas com seletor compatível com o template dos Pods.

![Deployment aprovado](docs/replicas.png)

**4. Conectar.** Direcione um Service ClusterIP para os Pods da etapa anterior. Ao terminar, é possível reiniciar a trilha.

![Trilha concluída](docs/conclusao.png)

## Modelo de avaliação

`GET /labs` entrega os enunciados. `POST /labs/{index}/check` recebe o campo `source` e devolve os resultados de cada regra. Os índices começam em zero. O navegador libera o avanço quando todos os campos conferem e guarda o índice selecionado no armazenamento local. Os rascunhos se perdem ao recarregar a página.

O servidor usa leitura segura do YAML, recusa âncoras, aliases e entradas acima de 6.000 caracteres. Os exercícios verificam campos específicos e seus tipos. Uma aprovação não equivale a validar o esquema completo nem a executar o manifesto. O ambiente dispensa shell, Docker e cluster. A progressão é didática e pode ser reiniciada pelo aluno.

### Execução local

Com Python 3.12, na raiz do projeto, execute os comandos abaixo. A interface fica em [localhost:8000](http://localhost:8000).

```sh
python -m venv .venv
. .venv/bin/activate
pip install -r requirements.txt
uvicorn app:app --host 127.0.0.1 --port 8000
```

Use `python -m pytest -q` para executar os testes.

Para adicionar uma etapa, defina um `Lab` em [labs.py](labs.py) com enunciado, dica, manifesto e pares de caminho e valor esperado. Inclua uma solução em [test_labs.py](test_labs.py). Os testes verificam os exemplos incompletos, as soluções e entradas malformadas.

## Contrato da API

Abra o [Swagger UI](http://localhost:8000/docs) com o serviço em execução ou consulte o [OpenAPI versionado](docs/openapi.json). A rota `GET /health` informa se o processo está ativo.

<details><summary>Visualizar o Swagger local</summary>

![Operações no Swagger UI](docs/swagger.png)

</details>
