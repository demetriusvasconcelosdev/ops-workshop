from dataclasses import dataclass


@dataclass
class Lab:
    title: str
    prompt: str
    hint: str
    starter: str
    rules: list


labs = [
    Lab(
        "Subir o serviço",
        "Crie um serviço Compose chamado web com a imagem nginx:1.27-alpine e publique a porta 80 em 8080 apenas no loopback.",
        "A sintaxe curta usa endereço:porta-do-host:porta-do-container.",
        """services:
  web:
    image: nginx
    ports:
      - "8080:80"
""",
        [
            ("services.web.image", "nginx:1.27-alpine"),
            ("services.web.ports", ["127.0.0.1:8080:80"]),
        ],
    ),
    Lab(
        "Replicar a aplicação",
        "Ajuste o Deployment para três réplicas. Use o rótulo app igual a oficina no seletor e no template. Preserve a imagem do Nginx.",
        "O Deployment identifica seus Pods pelo seletor spec.selector.matchLabels.",
        """apiVersion: apps/v1
kind: Deployment
metadata:
  name: oficina
spec:
  replicas: 1
  selector:
    matchLabels:
      app: oficina
  template:
    metadata:
      labels:
        app: web
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
""",
        [
            ("apiVersion", "apps/v1"),
            ("kind", "Deployment"),
            ("metadata.name", "oficina"),
            ("spec.replicas", 3),
            ("spec.selector.matchLabels", {"app": "oficina"}),
            ("spec.template.metadata.labels.app", "oficina"),
            ("spec.template.spec.containers.0.image", "nginx:1.27-alpine"),
        ],
    ),
    Lab(
        "Conectar o tráfego",
        "Complete o Service ClusterIP. Selecione os Pods com app igual a oficina e encaminhe a porta 8080 para 80.",
        "port é a porta do Service. targetPort é a porta do container.",
        """apiVersion: v1
kind: Service
metadata:
  name: entrada
spec:
  type: NodePort
  selector:
    app: web
  ports:
    - port: 8080
      targetPort: 8000
""",
        [
            ("apiVersion", "v1"),
            ("kind", "Service"),
            ("metadata.name", "entrada"),
            ("spec.type", "ClusterIP"),
            ("spec.selector", {"app": "oficina"}),
            ("spec.ports.0.port", 8080),
            ("spec.ports.0.targetPort", 80),
        ],
    ),
]


def matches(obj, path, expected):
    for part in path.split("."):
        if isinstance(obj, dict):
            obj = obj.get(part)
        elif isinstance(obj, list) and part.isdigit() and int(part) < len(obj):
            obj = obj[int(part)]
        else:
            return False
    return type(obj) is type(expected) and obj == expected
