# URL Shortener em Go

Projeto de estudo para aprender Go, implementando um encurtador de URLs do zero.

## 🚀 Funcionalidades

- Encurtar URLs longas
- Redirecionar URLs curtas para originais
- Thread-safe com Mutex
- Arquitetura limpa em camadas

## 📁 Arquitetura

```
url_shortener/
├── storage/      # Armazenamento em memória (map)
├── shortener/    # Lógica de geração de códigos
├── handler/      # Handlers HTTP
└── main.go       # Inicialização do servidor
```

## 🔧 Como usar

### Iniciar o servidor:
```bash
go run main.go
```

O servidor inicia em `http://localhost:8080`

### Endpoints

#### POST /shorten - Encurtar URL
```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"original_url": "https://github.com/golang/go"}'
```

**Resposta:**
```json
{
  "url_short": "http://localhost:8080/xwjtjk"
}
```

#### GET /:code - Redirecionar
```bash
curl -L http://localhost:8080/xwjtjk
```

Redireciona automaticamente para a URL original.

## 🛠️ Tecnologias

- Go (net/http standard library)
- Arquitetura em camadas
- Concurrent-safe com sync.Mutex

## 📚 Aprendizados

Este projeto foi desenvolvido como exercício de aprendizado, focando em:
- Estruturação de projetos Go
- HTTP handlers e routing
- Concorrência e thread-safety
- Design patterns (Dependency Injection)
- Arquitetura limpa

## 🔜 Melhorias Futuras

- [ ] Persistência em banco de dados
- [ ] URLs customizadas
- [ ] Expiração automática
- [ ] Estatísticas de acesso
- [ ] Testes unitários
- [ ] Autenticação

---

**Desenvolvido como projeto de estudo em Go** 🚀
