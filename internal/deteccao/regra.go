// Package deteccao implementa a regra estatística que dispara alertas.
// Não há IA aqui: é uma conta comparando a semana atual com o histórico
// do próprio produto e com a variação dos outros produtos da categoria.
package deteccao

import (
	"fmt"
	"math"
	"strings"

	"github.com/ThiagoGama1/avalia-prototipo/internal/dados"
)

// Parâmetros da regra.
const (
	JanelaSemanas  = 4    // semanas anteriores usadas como base
	QuedaMinima    = 0.30 // queda mínima contra a base (30%)
	FatorCategoria = 3.0  // a queda precisa ser pelo menos 3x a da categoria
	ReportsMinimos = 3    // reports em 7 dias que disparam sozinhos
	DiasReports    = 7
)

// tolerância para comparações de ponto flutuante (ex.: queda de exatamente 30%).
const eps = 1e-9

// Resultado é a avaliação de um produto na semana atual.
type Resultado struct {
	ProdutoID         string  `json:"produto_id"`
	Atual             int     `json:"atual"`
	MediaAnterior     float64 `json:"media_anterior"`
	Variacao          float64 `json:"variacao"`           // ex.: -0.42 para queda de 42%
	VariacaoCategoria float64 `json:"variacao_categoria"` // média dos outros produtos da categoria
	TemComparacao     bool    `json:"tem_comparacao"`     // existe outro produto na categoria?
	Reports7d         int     `json:"reports_7d"`
	QuedaAnormal      bool    `json:"queda_anormal"`
	ReportsAcima      bool    `json:"reports_acima"`
	Alerta            bool    `json:"alerta"`
	Motivo            string  `json:"motivo"`
}

// Variacao compara a última semana com a média das JanelaSemanas anteriores.
// ok é falso quando não há histórico suficiente ou a média é zero.
func Variacao(serie []int) (atual int, media, variacao float64, ok bool) {
	if len(serie) < JanelaSemanas+1 {
		return 0, 0, 0, false
	}
	atual = serie[len(serie)-1]
	base := serie[len(serie)-1-JanelaSemanas : len(serie)-1]
	soma := 0
	for _, v := range base {
		soma += v
	}
	media = float64(soma) / float64(len(base))
	if media == 0 {
		return atual, 0, 0, false
	}
	return atual, media, float64(atual)/media - 1, true
}

// VariacaoCategoria é a média das variações dos outros produtos da mesma
// categoria. O próprio produto fica de fora para não diluir a comparação.
func VariacaoCategoria(alvo dados.Produto, todos []dados.Produto) (float64, bool) {
	soma, n := 0.0, 0
	for _, p := range todos {
		if p.ID == alvo.ID || p.Categoria != alvo.Categoria {
			continue
		}
		if _, _, v, ok := Variacao(p.CreatorsAtivos); ok {
			soma += v
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return soma / float64(n), true
}

// Avaliar aplica a regra a um produto.
// Dispara se (queda >= 30% E queda >= 3x a queda da categoria) OU reports >= 3 em 7 dias.
func Avaliar(p dados.Produto, todos []dados.Produto, reports7d int) Resultado {
	r := Resultado{ProdutoID: p.ID, Reports7d: reports7d}

	atual, media, v, ok := Variacao(p.CreatorsAtivos)
	r.Atual, r.MediaAnterior, r.Variacao = atual, media, v
	r.VariacaoCategoria, r.TemComparacao = VariacaoCategoria(p, todos)

	if ok {
		queda := -v
		quedaCategoria := math.Max(0, -r.VariacaoCategoria)
		r.QuedaAnormal = queda >= QuedaMinima-eps && queda >= FatorCategoria*quedaCategoria-eps
	}
	r.ReportsAcima = reports7d >= ReportsMinimos
	r.Alerta = r.QuedaAnormal || r.ReportsAcima
	r.Motivo = motivo(p, r, ok)
	return r
}

func motivo(p dados.Produto, r Resultado, temHistorico bool) string {
	var partes []string
	if temHistorico {
		partes = append(partes, fmt.Sprintf("Creators ativos %s contra a média das %d semanas anteriores.", descrever(r.Variacao), JanelaSemanas))
	} else {
		partes = append(partes, "Histórico insuficiente para comparar creators ativos.")
	}
	if r.TemComparacao {
		partes = append(partes, fmt.Sprintf("Outros produtos de %s %s.", p.Categoria, descrever(r.VariacaoCategoria)))
	} else {
		partes = append(partes, fmt.Sprintf("Sem outros produtos de %s para comparar.", p.Categoria))
	}
	if r.Reports7d == 1 {
		partes = append(partes, "1 report em 7 dias.")
	} else {
		partes = append(partes, fmt.Sprintf("%d reports em %d dias.", r.Reports7d, DiasReports))
	}
	return strings.Join(partes, " ")
}

// descrever transforma -0.42 em "caíram 42%".
func descrever(v float64) string {
	pct := int(math.Round(math.Abs(v) * 100))
	switch {
	case pct == 0:
		return "ficaram estáveis"
	case v < 0:
		return fmt.Sprintf("caíram %d%%", pct)
	default:
		return fmt.Sprintf("subiram %d%%", pct)
	}
}
