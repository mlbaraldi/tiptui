# tiptui

Um widget de terminal em Go que mostra o relógio (HH:MM:SS) com dígitos em gradiente e, uma vez por hora, uma dica curta de programação ou design de sistemas, feito para viver num pequeno painel no canto do tmux.

![tiptui — tela da aplicação](tiptui.png)

## Funcionalidades

- Relógio ao vivo `HH:MM:SS` com cada dígito em uma cor (paleta inspirada em Tokyo Night).
- Uma dica nova a cada hora, selecionada de forma determinística.
- 100 dicas em português (`tips_pt.go`) e 100 em inglês (`tips_en.go`), cada uma com 25 a 50 palavras.
- Flag `-lang` para escolher o idioma das dicas.
- Interface bilíngue: rótulo "◆ dica" / "◆ tip" e rodapé "próxima dica em Xm" / "next tip in Xm".
- Limpa a tela antes de abrir, então o painel começa limpo.
- Layout adaptativo para telas pequenas: linhas são descartadas em ordem de prioridade e a dica é truncada com "…" quando falta espaço.
- Somente exibição: não edita nada, sai com `q` ou `ctrl+c`.

## Instalação / build

Requer Go 1.26+.

```sh
cd ~/dev/tiptui && go build -o tiptui .
```

## Uso

| Comando                  | Comportamento                                                       |
| ------------------------ | ------------------------------------------------------------------- |
| `./tiptui`               | Dicas em português (padrão).                                        |
| `./tiptui -lang=pt`      | Dicas em português.                                                 |
| `./tiptui -lang=en`      | Dicas em inglês.                                                    |
| `./tiptui -lang=xx`      | Valor inválido: imprime o uso e sai com código de saída 2.          |

## Colocando no canto do tmux

O widget foi desenhado para um painel pequeno, em torno de 30×12. Um exemplo de como montar isso no tmux:

```sh
# divide a janela atual, criando um painel à direita com 30 colunas
tmux split-window -h -l 30

# divide o painel da direita, deixando 12 linhas embaixo
tmux split-window -v -l 12

# roda o widget no painel resultante
./tiptui
```

Ajuste os valores de `-l` para o tamanho que você quiser. Em painéis muito pequenos o tiptui descarta as linhas menos importantes sozinho, mantendo sempre o relógio e a dica visíveis.

## Teclas

| Tecla     | Ação           |
| --------- | -------------- |
| `q`       | Sai.           |
| `ctrl+c`  | Sai.           |

## Como as dicas funcionam

A dica é escolhida por hora, de forma determinística:

1. O programa pega o timestamp Unix e divide por 3600 (o "bucket" da hora).
2. Aplica o hash FNV-1a nesse valor.
3. Tira o módulo pelo tamanho da lista ativa (`tipsEN` ou `tipsPT`).

Resultado: a mesma hora sempre mostra a mesma dica, e a hora seguinte mostra uma nova. Nada é aleatório e nada precisa de rede.

As listas vivem embutidas no binário em `tips_en.go` e `tips_pt.go`. Cada dica tem entre 25 e 50 palavras, um único parágrafo. A dica muda quando o bucket de hora muda; o rodapé "próxima dica em Xm" é atualizado uma vez por minuto.

## Testes

```sh
go test ./...
```

São 10 testes: 6 em `render_test.go` (renderização compacta, descarte de linhas, rótulo de idioma, rodapé de idioma, `footerFor` e `tipForHour`) e 4 em `tips_test.go` (tamanho das listas, sem strings vazias, contagem de palavras e paridade entre idiomas).

## Estrutura do projeto

| Arquivo          | Conteúdo                                              |
| ---------------- | ----------------------------------------------------- |
| `main.go`        | Lógica principal, renderização e seleção das dicas.   |
| `tips_en.go`     | Lista de 100 dicas em inglês (`tipsEN`).              |
| `tips_pt.go`     | Lista de 100 dicas em português (`tipsPT`).           |
| `render_test.go` | Testes de renderização e layout.                      |
| `tips_test.go`   | Testes das listas de dicas.                           |
| `go.mod`         | Módulo `tiptui`, dependências do Bubble Tea e Lip Gloss. |

## Exemplo visual

O que aparece na tela, em um painel de 44 colunas:

```
            14:16:00
       Sat, 01 Aug 2026
      ────────────────────
             ◆ dica
    Um módulo deve mudar por exatamente um
    motivo. Quando uma função lida com análise,
    validação, persistência e renderização...
         próxima dica em 44m
```

De cima para baixo: o relógio centralizado com dígitos coloridos, a data em tom apagado, um separador, o rótulo "◆ dica" (ou "◆ tip" em inglês), o parágrafo da dica e o rodapé com os minutos restantes até a próxima dica. Os espaços em volta e o texto exato dependem do tamanho do painel, mas a ordem é sempre essa.
