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

## Executar no terminal ou no navegador

Com Go 1.27, compile a CLI Cobra e valide o [exemplo](valid.yaml) antes de iniciar a interface.

```sh
go test ./...
go build -o bin/oficina .
./bin/oficina list
./bin/oficina check 0 valid.yaml
./bin/oficina serve
```

Abra a [oficina](http://127.0.0.1:8000), o [Swagger UI](http://127.0.0.1:8000/docs) ou a [especificação OpenAPI](docs/openapi.json). O comando `check` retorna código diferente de zero em caso de falha.

![Operações HTTP](docs/swagger.png)

## Arquitetura e Kubernetes

O [domínio](domain/lab.go) compara os campos com o gabarito. A [aplicação](application/course.go) seleciona o laboratório e delega a leitura do documento a uma porta. Os adaptadores atendem YAML, CLI, HTTP e client-go. As duas interfaces usam o mesmo caso de uso e o [mesmo conteúdo](content/labs.json), incorporado ao executável.

Com `--namespace aula`, o client-go usa o contexto Kubernetes atual para ler somente a chave `labs.json` do ConfigMap `oficina`. O exemplo abaixo pressupõe namespace e ConfigMap existentes. Use uma fonte de exercícios confiável.

```sh
./bin/oficina list --namespace aula
./bin/oficina serve --namespace aula
```

O teste [do adaptador](adapters/kubernetes_test.go) simula a API Kubernetes e verifica o método e o caminho da leitura. O servidor web e o avaliador não alteram o cluster. A trilha usa validação declarativa, sem terminal remoto ou provisionamento de laboratórios isolados.
