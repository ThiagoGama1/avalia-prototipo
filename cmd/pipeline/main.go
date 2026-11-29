// Comando pipeline: lê os dados simulados, roda a regra de detecção, chama o
// modelo para cada produto com alerta, confere as citações e grava os JSON
// que o site estático lê.
//
//	go run ./cmd/pipeline                 # usa Gemini se GEMINI_API_KEY existir
//	go run ./cmd/pipeline -modelo exemplo # força a resposta de exemplo
//	go run ./cmd/pipeline -manter-relatorios # reaproveita os relatórios já gerados
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/ThiagoGama1/avalia-prototipo/internal/dados"
	"github.com/ThiagoGama1/avalia-prototipo/internal/deteccao"
	"github.com/ThiagoGama1/avalia-prototipo/internal/ia"
	"github.com/ThiagoGama1/avalia-prototipo/internal/nota"
	"github.com/ThiagoGama1/avalia-prototipo/internal/relatorio"
	"github.com/ThiagoGama1/avalia-prototipo/internal/verificacao"
)

type indicadores struct {
	CreatorsSemana int     `json:"creators_semana"`
	MediaAnterior  float64 `json:"media_anterior"`
	SaidasSemana   int     `json:"saidas_semana"`
	RespostasSaida int     `json:"respostas_saida"`
	Reports7d      int     `json:"reports_7d"`
	Tickets7d      int     `json:"tickets_7d"`
}

type produtoPainel struct {
	ID          string             `json:"id"`
	Nome        string             `json:"nome"`
	Marca       string             `json:"marca"`
	Categoria   string             `json:"categoria"`
	Serie       []int              `json:"serie"`
	Avaliacao   deteccao.Resultado `json:"avaliacao"`
	Indicadores indicadores        `json:"indicadores"`
	Relatorio   string             `json:"relatorio,omitempty"`
	Demo        string             `json:"relatorio_demo,omitempty"`
}

type parametros struct {
	JanelaSemanas  int     `json:"janela_semanas"`
	QuedaMinima    float64 `json:"queda_minima"`
	FatorCategoria float64 `json:"fator_categoria"`
	ReportsMinimos int     `json:"reports_minimos"`
	DiasReports    int     `json:"dias_reports"`
	Nota           struct {
		JanelaDias      int `json:"janela_dias"`
		MinimoCreators  int `json:"minimo_creators"`
		MinimoRelatores int `json:"minimo_relatores"`
	} `json:"nota"`
}

type painel struct {
	GeradoEm       string          `json:"gerado_em"`
	DataReferencia string          `json:"data_referencia"`
	Semanas        []string        `json:"semanas"`
	Parametros     parametros      `json:"parametros"`
	Produtos       []produtoPainel `json:"produtos"`
	Marcas         []nota.Nota     `json:"marcas"`
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("[pipeline] ")

	entrada := flag.String("dados", "dados/simulados.json", "arquivo de dados simulados")
	saida := flag.String("saida", "docs/data", "pasta onde os JSON do site são gravados")
	fixtures := flag.String("fixtures", "fixtures", "pasta com as respostas de exemplo")
	escolha := flag.String("modelo", "auto", "auto | gemini | exemplo")
	listar := flag.Bool("listar-modelos", false, "lista os modelos Gemini disponíveis para a chave e sai")
	manter := flag.Bool("manter-relatorios", false, "não chama a IA se o relatório do produto já existir na pasta de saída")
	flag.Parse()

	if *listar {
		listarModelos()
		return
	}

	base, err := dados.Carregar(*entrada)
	if err != nil {
		log.Fatal(err)
	}
	ref, _ := base.Referencia()
	agora := time.Now().Format(time.RFC3339)

	// 1. Regra estatística, sem IA.
	p := painel{
		GeradoEm: agora, DataReferencia: base.DataReferencia, Semanas: base.Semanas,
		Parametros: parametros{JanelaSemanas: deteccao.JanelaSemanas, QuedaMinima: deteccao.QuedaMinima,
			FatorCategoria: deteccao.FatorCategoria, ReportsMinimos: deteccao.ReportsMinimos, DiasReports: deteccao.DiasReports},
	}
	p.Parametros.Nota.JanelaDias = nota.JanelaDias
	p.Parametros.Nota.MinimoCreators = nota.MinimoCreators
	p.Parametros.Nota.MinimoRelatores = nota.MinimoRelatores
	for _, prod := range base.Produtos {
		textos := base.TextosDo(prod.ID)
		reports := dados.ContarRecentes(textos, dados.OrigemReport, ref, deteccao.DiasReports)
		av := deteccao.Avaliar(prod, base.Produtos, reports)
		p.Produtos = append(p.Produtos, produtoPainel{
			ID: prod.ID, Nome: prod.Nome, Marca: prod.Marca, Categoria: prod.Categoria,
			Serie: prod.CreatorsAtivos, Avaliacao: av,
			Indicadores: indicadores{
				CreatorsSemana: av.Atual,
				MediaAnterior:  av.MediaAnterior,
				SaidasSemana:   prod.SaidasSemana,
				RespostasSaida: dados.ContarRecentes(textos, dados.OrigemRespostaSaida, ref, deteccao.DiasReports),
				Reports7d:      reports,
				Tickets7d:      dados.ContarRecentes(textos, dados.OrigemTicket, ref, deteccao.DiasReports),
			},
		})
		estado := "normal"
		if av.Alerta {
			estado = "ALERTA"
		}
		log.Printf("%-20s %-6s %s", prod.ID, estado, av.Motivo)
	}

	// 2. Nota de confiança de cada marca, também sem IA.
	p.Marcas = nota.CalcularTodas(base, ref)
	for _, n := range p.Marcas {
		log.Printf("nota %-20s %-12s %s", n.Marca, n.Rotulo, n.Motivo)
	}

	// 3. IA só para produtos com alerta.
	ctx := context.Background()
	var modelo ia.Modelo
	for i := range p.Produtos {
		pp := &p.Produtos[i]
		if !pp.Avaliacao.Alerta {
			continue
		}
		prod := base.Produtos[i]
		nomeRel := "relatorio-" + prod.ID + ".json"
		nomeDemo := "relatorio-" + prod.ID + "-demo-bloqueado.json"
		if *manter && existe(filepath.Join(*saida, nomeRel)) {
			pp.Relatorio = nomeRel
			if existe(filepath.Join(*saida, nomeDemo)) {
				pp.Demo = nomeDemo
			}
			log.Printf("relatório %s mantido (-manter-relatorios), sem chamar a IA", prod.ID)
			continue
		}
		if modelo == nil {
			modelo = escolherModelo(ctx, *escolha, *fixtures)
		}
		rel := analisar(ctx, modelo, prod, pp.Avaliacao.Motivo, base.TextosDo(prod.ID), agora)
		pp.Relatorio = nomeRel
		gravar(filepath.Join(*saida, pp.Relatorio), rel)
		log.Printf("relatório %s: status=%s, %d de %d citações conferidas (origem: %s)",
			prod.ID, rel.Status, rel.Citacoes.Conferidas, rel.Citacoes.Total, rel.Origem)

		// 4. Demonstração: a mesma análise com uma citação inventada,
		// passando pela mesma verificação, para mostrar o bloqueio.
		if rel.Analise != nil {
			demo := demoCitacaoInventada(rel)
			pp.Demo = nomeDemo
			gravar(filepath.Join(*saida, pp.Demo), demo)
			log.Printf("demo %s: status=%s, %d de %d citações conferidas",
				prod.ID, demo.Status, demo.Citacoes.Conferidas, demo.Citacoes.Total)
		}
	}

	gravar(filepath.Join(*saida, "painel.json"), p)
	log.Printf("arquivos gravados em %s", *saida)
}

func listarModelos() {
	chave := os.Getenv("GEMINI_API_KEY")
	if chave == "" {
		log.Fatal("defina GEMINI_API_KEY para listar os modelos")
	}
	ctx := context.Background()
	g, err := ia.NovoGemini(ctx, chave, "")
	if err != nil {
		log.Fatal(err)
	}
	nomes, err := g.ListarModelos(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, n := range nomes {
		fmt.Println(n)
	}
	log.Printf("escolha automática: %s", ia.EscolherFlash(nomes))
}

func escolherModelo(ctx context.Context, escolha, fixtures string) ia.Modelo {
	chave := os.Getenv("GEMINI_API_KEY")
	switch {
	case escolha == "exemplo":
		log.Print("usando resposta de exemplo (-modelo exemplo)")
		return ia.Fixture{Pasta: fixtures}
	case chave == "" && escolha == "gemini":
		log.Fatal("-modelo gemini exige a variável GEMINI_API_KEY")
	case chave == "":
		log.Print("AVISO: GEMINI_API_KEY não definida; usando a resposta de exemplo em " + fixtures)
		return ia.Fixture{Pasta: fixtures}
	}
	g, err := ia.NovoGemini(ctx, chave, os.Getenv("GEMINI_MODEL"))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("usando Gemini (%s)", g.Nome())
	return g
}

// analisar chama o modelo, valida, confere as citações e monta o relatório.
// Falhas do modelo viram status erro_ia; o pipeline segue.
func analisar(ctx context.Context, m ia.Modelo, p dados.Produto, motivo string, textos []dados.Texto, agora string) relatorio.Relatorio {
	rel := relatorio.Relatorio{
		ProdutoID: p.ID, Produto: p.Nome, Marca: p.Marca, GeradoEm: agora,
		Origem: m.Nome(), Exemplo: m.Exemplo(),
	}
	porID := map[string]string{}
	for _, t := range textos {
		rel.Textos = append(rel.Textos, relatorio.TextoFonte{ID: t.ID, Origem: t.Origem, Autor: t.Autor, Data: t.Data, Opcao: t.Opcao, Texto: t.Texto})
		porID[t.ID] = t.Texto
	}

	pedido := ia.MontarPedido(p, motivo, textos)
	var analise *relatorio.Analise
	var ultimoErro error
	for tentativa := 1; tentativa <= 2 && analise == nil; tentativa++ {
		cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		bruto, err := m.Gerar(cctx, p.ID, ia.Sistema, pedido, ia.Schema())
		cancel()
		if err == nil {
			analise, err = ia.Interpretar(bruto)
		}
		if err != nil {
			ultimoErro = err
			log.Printf("tentativa %d para %s falhou: %v", tentativa, p.ID, err)
		}
	}
	if analise == nil {
		rel.Status = relatorio.StatusErroIA
		rel.Erro = ultimoErro.Error()
		return rel
	}

	rel.Citacoes = verificacao.Conferir(analise.Evidencias, porID)
	rel.Status = verificacao.Status(rel.Citacoes)
	rel.Analise = analise
	rel.Origem = m.Nome() // lido de novo: a escolha automática do modelo acontece durante a chamada
	return rel
}

func demoCitacaoInventada(orig relatorio.Relatorio) relatorio.Relatorio {
	demo := orig
	a := *orig.Analise
	a.Evidencias = append([]relatorio.Evidencia(nil), orig.Analise.Evidencias...)
	a.Evidencias = append(a.Evidencias, relatorio.Evidencia{
		Categoria:   relatorio.ProdutoRuim,
		TrechoExato: "o sérum causou alergia em várias clientes",
		IDOrigem:    "ticket-03",
	})
	porID := map[string]string{}
	for _, t := range orig.Textos {
		porID[t.ID] = t.Texto
	}
	demo.Analise = &a
	demo.Citacoes = verificacao.Conferir(a.Evidencias, porID)
	demo.Status = verificacao.Status(demo.Citacoes)
	demo.Demo = "citacao_inventada"
	return demo
}

func existe(caminho string) bool {
	_, err := os.Stat(caminho)
	return err == nil
}

func gravar(caminho string, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(caminho, buf.Bytes(), 0o644); err != nil {
		log.Fatal(fmt.Errorf("gravando %s: %w", caminho, err))
	}
}
