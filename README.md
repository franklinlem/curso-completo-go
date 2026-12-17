# Curso Completo de Go: Do Zero à API REST com Chi

Código-fonte de todos os episódios do curso gratuito do canal [@franklem_](https://www.youtube.com/@franklem_) no YouTube.

**Playlist completa:** https://www.youtube.com/playlist?list=PLTPUV3q9xbVk

Cada pasta `episodio-XX` traz o arquivo `CODIGO.md` com todos os programas mostrados no vídeo,
as saídas reais de cada um e os erros comuns do episódio. Todos os códigos foram testados com **Go 1.27.4**.
O episódio 17 traz ainda o projeto final completo e executável (API REST com Chi, testes e Dockerfile).

## Episódios

### Módulo 1 — Fundamentos

| # | Episódio | Vídeo | Código |
|---|----------|-------|--------|
| 1 | Por que Go? Instalação e primeiro programa | [assistir](https://www.youtube.com/watch?v=yN7rIr5K6F4) | [episodio-01](episodio-01/) |
| 2 | Variáveis, constantes, tipos e zero values | [assistir](https://www.youtube.com/watch?v=4IcHGrb02dA) | [episodio-02](episodio-02/) |
| 3 | Controle de fluxo: if, for e switch | [assistir](https://www.youtube.com/watch?v=S21YlOvfisQ) | [episodio-03](episodio-03/) |
| 4 | Funções, closures e defer | [assistir](https://www.youtube.com/watch?v=xla5_AAbUBY) | [episodio-04](episodio-04/) |

### Módulo 2 — Dados

| # | Episódio | Vídeo | Código |
|---|----------|-------|--------|
| 5 | Arrays, slices e maps | [assistir](https://www.youtube.com/watch?v=LBuChCdKVQk) | [episodio-05](episodio-05/) |
| 6 | Strings, bytes e runes | [assistir](https://www.youtube.com/watch?v=GCTa8eQERZg) | [episodio-06](episodio-06/) |
| 7 | Structs, métodos e embedding | [assistir](https://www.youtube.com/watch?v=vxAUjTHcib0) | [episodio-07](episodio-07/) |
| 8 | Ponteiros | [assistir](https://www.youtube.com/watch?v=fdQiLxWpXrA) | [episodio-08](episodio-08/) |

### Módulo 3 — O jeito Go

| # | Episódio | Vídeo | Código |
|---|----------|-------|--------|
| 9 | Interfaces e duck typing | [assistir](https://www.youtube.com/watch?v=2NruEknzcQ0) | [episodio-09](episodio-09/) |
| 10 | Erros como valores | [assistir](https://www.youtube.com/watch?v=5iofvZ9t4sA) | [episodio-10](episodio-10/) |
| 11 | Pacotes e módulos na prática | [assistir](https://www.youtube.com/watch?v=X7bBt-TyIQo) | [episodio-11](episodio-11/) |
| 12 | Generics | [assistir](https://www.youtube.com/watch?v=pYreOeCdsAU) | [episodio-12](episodio-12/) |

### Módulo 4 — Concorrência

| # | Episódio | Vídeo | Código |
|---|----------|-------|--------|
| 13 | Goroutines e channels | [assistir](https://www.youtube.com/watch?v=PeH5fs0PIFM) | [episodio-13](episodio-13/) |
| 14 | Context e padrões de concorrência | [assistir](https://www.youtube.com/watch?v=W7xHSh7w51E) | [episodio-14](episodio-14/) |

### Módulo 5 — Na prática

| # | Episódio | Vídeo | Código |
|---|----------|-------|--------|
| 15 | Testes, benchmarks e fuzzing | [assistir](https://www.youtube.com/watch?v=Flb-47SnfBQ) | [episodio-15](episodio-15/) |
| 16 | net/http, JSON e API REST | [assistir](https://www.youtube.com/watch?v=8dcPnzHrs98) | [episodio-16](episodio-16/) |
| 17 | Projeto final: API REST completa com Chi | [assistir](https://www.youtube.com/watch?v=muxIyQ35Huk) | [episodio-17-projeto-final](episodio-17-projeto-final/) |

## Como rodar o projeto final

```bash
cd episodio-17-projeto-final
go run ./cmd/api        # sobe em http://localhost:8080
go test ./...           # roda os testes
```

Detalhes, exemplos com `curl` e o Dockerfile estão no [CODIGO.md do episódio 17](episodio-17-projeto-final/CODIGO.md).

## Licença

MIT — use, copie e adapte à vontade. Veja [LICENSE](LICENSE).
