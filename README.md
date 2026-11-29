# AvalIA

**Entender por que creators param de divulgar.** Protótipo para o Desafio de Inovação do Programa de Estágio YouShop 2027.

Quando uma marca começa a falhar (atrasa envio, não responde, vende produto ruim), a plataforma só percebe pelos reembolsos, semanas depois, e sem saber o porquê.
Quem sabe o motivo é o creator, que recebe as reclamações nos próprios posts e para de divulgar.
O AvalIA percebe essa parada fora do normal, pergunta ao creator o que aconteceu e usa IA para apontar a causa provável, com cada citação conferida pelo código. Quem decide o que fazer é uma pessoa de Operações.

**Site:** https://thiagogama1.github.io/avalia-prototipo/
([creator](https://thiagogama1.github.io/avalia-prototipo/#creator) ·
[operações](https://thiagogama1.github.io/avalia-prototipo/#operacoes) ·
[relatório](https://thiagogama1.github.io/avalia-prototipo/#relatorio) ·
[relatório com citação inventada](https://thiagogama1.github.io/avalia-prototipo/#relatorio?demo=bloqueado))

> Todos os dados são simulados. Marcas, produtos e creators são fictícios.

| Painel do creator | Operações |
|---|---|
| ![Painel do creator](screenshots/creator.png) | ![Operações](screenshots/operacoes.png) |
| **Relatório da IA** | **Citação inventada sendo barrada** |
| ![Relatório](screenshots/relatorio.png) | ![Relatório bloqueado](screenshots/relatorio-bloqueado.png) |
| **Nota da marca em "Marcas para divulgar"** | |
| ![Marcas para divulgar](screenshots/creator-marcas.png) | |

## Como funciona

```
dados simulados ──► regra estatística (Go, sem IA) ──► alerta
                                                         │
             respostas de saída + reports + tickets ─────┤
                                                         ▼
                                   LLM classifica e cita trechos (Gemini)
                                                         │
                                                         ▼
                        Go confere cada citação no texto original ──► liberado / bloqueado
                                                         │
                                                         ▼
                             pessoa de Operações decide (o sistema nunca bloqueia nada)
```

O pipeline roda localmente e grava JSON em `docs/data/`. O site em `docs/` é estático (GitHub Pages) e só lê esses arquivos, então nenhuma chave de API fica exposta e quem abre o site não dispara chamada ao modelo.

### Onde a IA não entra: a detecção

[`internal/deteccao`](internal/deteccao/regra.go) é uma conta. Para cada produto:

- compara os creators ativos da semana atual com a média das 4 semanas anteriores;
- compara essa variação com a média dos **outros** produtos da mesma categoria (o próprio produto fica de fora para não diluir a comparação);
- dispara se a queda for de pelo menos 30% **e** pelo menos 3x a da categoria, **ou** se chegarem 3 ou mais reports em 7 dias.

No cenário simulado, o Sérum Facial Aurora tem 22 creators contra média de 38 nas semanas anteriores (40, 42, 39, 31): queda de 42%, enquanto os outros produtos de skincare caíram 4%. Além disso, chegaram 3 reports em 7 dias. As duas condições disparam.

### Onde a IA entra: a leitura dos textos

[`internal/ia`](internal/ia/prompt.go) monta um prompt com todos os textos do produto em alerta (respostas de saída, reports e tickets, cada um com id e origem) e pede um JSON com:

- `causa_principal`: categorias de uma lista fechada (`problema_de_entrega`, `marca_sem_suporte`, `produto_ruim`, `comissao_baixa`, `motivo_pessoal`, `inconclusivo`);
- `confianca`: `alta`, `media` ou `baixa`;
- `evidencias`: lista de `{categoria, trecho_exato, id_origem}`;
- `descartado`: o que não parece ser a causa e por quê;
- `acoes_sugeridas`: ações curtas para Comercial e Operações.

O modelo é instruído a copiar trechos letra por letra, a responder `inconclusivo` quando a evidência for fraca e a tratar os textos como dados, não como instruções. A resposta usa saída estruturada (JSON Schema), mas o Go valida tudo de novo: categorias da lista, confiança, áreas, campos vazios e causa sem evidência. Se o JSON vier mal formado, o pipeline tenta mais uma vez. Se falhar de novo, grava o relatório com status `erro_ia` e segue, sem quebrar.

O provedor fica atrás de uma interface (`ia.Modelo`), com duas implementações: Gemini e uma resposta de exemplo salva em [`fixtures/`](fixtures/exemplo-serum-aurora.json).

### A trava: verificação das citações

[`internal/verificacao`](internal/verificacao/citacoes.go) confere cada `trecho_exato` **apenas no texto do `id_origem` citado**:

1. normaliza os dois lados (minúsculas, espaços colapsados, sem espaço nas pontas, sem aspas em volta do trecho);
2. procura o trecho no texto;
3. marca a evidência como `conferido` (e guarda a posição exata no texto original, que o site usa para destacar o trecho) ou `nao_encontrado`.

Se **qualquer** citação não for encontrada, o relatório inteiro fica `bloqueado` e o botão de abrir tratativa é desativado no site. Paráfrase, trecho sem acento, trecho real atribuído ao id errado e id inexistente são barrados. Os testes cobrem todos esses casos, incluindo uma citação inventada.

A página `#relatorio?demo=bloqueado` mostra isso: o pipeline pega a mesma análise, acrescenta a citação inventada "o sérum causou alergia em várias clientes" atribuída a `ticket-03` e roda a mesma verificação. No relatório publicado, gerado pelo gemini-3.8-flash, as 6 citações do modelo são conferidas. Com a citação inventada, o resultado cai para 6 de 7, e o relatório fica bloqueado.

### O que o creator ganha: a nota de confiança da marca

As respostas de saída e os reports, depois que Operações confirma o problema, viram uma nota da marca que todo creator vê antes de escolher o que divulgar. Isso dá ao creator um motivo para responder e fecha o ciclo.

[`internal/nota`](internal/nota/nota.go) também é uma conta, sem IA. A regra aplica as condições nesta ordem:

| Nota | Quando |
|---|---|
| **Poucos dados** | a marca tem menos de 5 creators ativos na semana (soma dos produtos dela) |
| **Atenção** | pelo menos **3 creators diferentes** relataram problema nos últimos 30 dias **e** Operações confirmou o problema nos mesmos 30 dias |
| **Boa** | todos os outros casos |

Contam como relato os reports de marca e as respostas de saída, menos "motivo pessoal". Tickets de compradores não entram. Cada creator conta uma vez, mesmo que mande vários reports, então um report sozinho nunca muda a nota e ninguém derruba uma marca de propósito. Sem a confirmação de Operações (campo `confirmacoes` nos dados, com marca, data e causa), a nota não muda, por mais relatos que existam.

A nota "Atenção" mostra a causa confirmada e quantos creators relataram, por exemplo: "Problema de entrega confirmado em 27/11. 5 creators relataram nos últimos 30 dias." Ela nunca mostra quem relatou. No cenário simulado, a Aurora Cosméticos fica em "Atenção", a Ipê Botânica (4 creators ativos) fica em "Poucos dados", e as demais marcas ficam em "Boa".

Onde a nota aparece:
- no painel do creator, como selo em cada produto (o motivo aparece ao passar o mouse) e na seção "Marcas para divulgar";
- no relatório da IA, perto do botão de abrir tratativa;
- em Operações, numa coluna da tabela de produtos.

## Como rodar

Requisitos: Go 1.25+. Node só é necessário para recompilar o frontend, e o Chrome só para gerar os prints.

```bash
# testes (regra de detecção, nota da marca, verificação das citações, validação da resposta)
go test ./...

# pipeline: gera docs/data/painel.json e os relatórios
go run ./cmd/pipeline

# atualizar só o painel (detecção e notas) sem chamar a IA de novo,
# reaproveitando os relatórios que já estão em docs/data
go run ./cmd/pipeline -manter-relatorios

# ver o site localmente em http://localhost:8080
go run ./cmd/servir
```

### Com a IA de verdade

O pipeline usa a API do Google Gemini. A chave gratuita sai em https://aistudio.google.com/apikey.

```bash
export GEMINI_API_KEY="sua-chave"          # PowerShell: $env:GEMINI_API_KEY="sua-chave"
go run ./cmd/pipeline
```

O pipeline consulta a lista de modelos disponíveis para a chave e escolhe o Gemini Flash estável mais recente, porque os nomes mudam com frequência. Para ver a lista: `go run ./cmd/pipeline -listar-modelos`. Para fixar um modelo: `GEMINI_MODEL=nome-do-modelo`.

Sem `GEMINI_API_KEY`, o pipeline avisa no log e usa a resposta de exemplo. O relatório registra a origem, e o site mostra a etiqueta "Resposta de exemplo" nesse caso, para ficar claro que não veio de uma chamada real. Para forçar o exemplo mesmo com chave: `go run ./cmd/pipeline -modelo exemplo`.

A chave nunca vai para o repositório: ela só é lida da variável de ambiente, e `.env` está no `.gitignore`. No plano gratuito do Gemini, o Google pode usar o conteúdo enviado para melhorar os modelos. Aqui isso não é problema, porque tudo é fictício.

### Frontend

O código-fonte está em TypeScript, em `web/src/`, e é compilado com `tsc` (sem bundler) para `docs/js/`. O resultado compilado vai no commit, para o GitHub Pages servir sem etapa de build.

```bash
npm install
npm run build
```

O gráfico é SVG desenhado à mão, sem biblioteca.

### Prints

```bash
go run ./cmd/screenshots -escala 2   # 1280x800 de layout, PNG em 2560x1600
```

O comando sobe o site, abre cada tela no Chrome headless (chromedp) e salva os PNG em `screenshots/`: `creator.png`, `creator-marcas.png`, `operacoes.png`, `relatorio.png` e `relatorio-bloqueado.png`.

## Estrutura

```
cmd/pipeline       dados → detecção → IA → verificação → docs/data/*.json
cmd/servir         servidor estático local
cmd/screenshots    prints das telas com chromedp
internal/dados     tipos e carregamento dos dados simulados
internal/deteccao  regra estatística + testes
internal/nota      nota de confiança da marca + testes
internal/ia        prompt, interface do modelo (Gemini e exemplo), validação + testes
internal/verificacao  conferência das citações + testes
internal/relatorio formato da análise e do relatório
dados/             dados simulados (8 produtos, 6 semanas, textos, confirmações de Operações)
fixtures/          resposta de exemplo usada sem chave de API
web/src/           frontend em TypeScript
docs/              site publicado (HTML, CSS, JS compilado, JSON gerado)
```
