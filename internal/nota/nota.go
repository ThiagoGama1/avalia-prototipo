// Package nota calcula a nota de confiança da marca que os creators veem
// antes de escolher o que divulgar. Não há IA aqui: é uma contagem de
// relatos de creators diferentes, que só vale depois que Operações confirma.
package nota

import (
	"fmt"
	"time"

	"github.com/ThiagoGama1/avalia-prototipo/internal/dados"
)

// Parâmetros da regra.
const (
	JanelaDias      = 30 // relatos e confirmação contam nos últimos 30 dias
	MinimoCreators  = 5  // abaixo disso, a marca fica em "Poucos dados"
	MinimoRelatores = 3  // creators diferentes que precisam ter relatado problema
)

// Níveis possíveis.
const (
	Boa         = "boa"
	Atencao     = "atencao"
	PoucosDados = "poucos_dados"
)

var rotulos = map[string]string{Boa: "Boa", Atencao: "Atenção", PoucosDados: "Poucos dados"}

var causas = map[string]string{
	"problema_de_entrega": "Problema de entrega",
	"marca_sem_suporte":   "Falta de suporte da marca",
	"produto_ruim":        "Problema no produto",
	"comissao_baixa":      "Problema de comissão",
}

// Nota é o que o site mostra sobre a marca. Nunca inclui quem relatou.
type Nota struct {
	Marca          string `json:"marca"`
	Nivel          string `json:"nivel"`
	Rotulo         string `json:"rotulo"`
	Motivo         string `json:"motivo"`
	CreatorsAtivos int    `json:"creators_ativos"`
	Relatores      int    `json:"relatores"` // creators diferentes com relato na janela
	Causa          string `json:"causa,omitempty"`
	ConfirmadoEm   string `json:"confirmado_em,omitempty"`
}

// Calcular avalia uma marca a partir de todos os produtos, textos e
// confirmações da base, na data de referência.
func Calcular(marca string, produtos []dados.Produto, textos []dados.Texto, confs []dados.Confirmacao, ref time.Time) Nota {
	n := Nota{Marca: marca}

	daMarca := map[string]bool{}
	for _, p := range produtos {
		if p.Marca != marca {
			continue
		}
		daMarca[p.ID] = true
		if len(p.CreatorsAtivos) > 0 {
			n.CreatorsAtivos += p.CreatorsAtivos[len(p.CreatorsAtivos)-1]
		}
	}

	// Cada creator conta uma vez, não importa quantos relatos mandou.
	relatores := map[string]bool{}
	for _, t := range textos {
		if daMarca[t.ProdutoID] && relataProblema(t) && naJanela(t.Data, ref) {
			relatores[t.Autor] = true
		}
	}
	n.Relatores = len(relatores)

	var conf *dados.Confirmacao
	for i := range confs {
		c := &confs[i]
		if c.Marca == marca && naJanela(c.Data, ref) && (conf == nil || c.Data > conf.Data) {
			conf = c
		}
	}

	switch {
	case n.CreatorsAtivos < MinimoCreators:
		n.Nivel = PoucosDados
		n.Motivo = fmt.Sprintf("Só %d %s esta marca. A nota aparece a partir de %d.",
			n.CreatorsAtivos, plural(n.CreatorsAtivos, "creator ativo divulga", "creators ativos divulgam"), MinimoCreators)
	case n.Relatores >= MinimoRelatores && conf != nil:
		n.Nivel = Atencao
		n.Causa = conf.Causa
		n.ConfirmadoEm = conf.Data
		n.Motivo = fmt.Sprintf("%s confirmado em %s. %d creators relataram nos últimos %d dias.",
			nomeCausa(conf.Causa), diaMes(conf.Data), n.Relatores, JanelaDias)
	default:
		n.Nivel = Boa
		n.Motivo = fmt.Sprintf("Nenhum problema confirmado por Operações nos últimos %d dias.", JanelaDias)
	}
	n.Rotulo = rotulos[n.Nivel]
	return n
}

// CalcularTodas devolve a nota de cada marca, na ordem em que aparecem.
func CalcularTodas(b *dados.Base, ref time.Time) []Nota {
	var out []Nota
	vistas := map[string]bool{}
	for _, p := range b.Produtos {
		if vistas[p.Marca] {
			continue
		}
		vistas[p.Marca] = true
		out = append(out, Calcular(p.Marca, b.Produtos, b.Textos, b.Confirmacoes, ref))
	}
	return out
}

// relataProblema: reports sempre contam; respostas de saída contam, menos
// "motivo pessoal". Tickets de compradores não entram na nota.
func relataProblema(t dados.Texto) bool {
	if t.Autor == "" {
		return false
	}
	switch t.Origem {
	case dados.OrigemReport:
		return true
	case dados.OrigemRespostaSaida:
		return t.Opcao != "motivo_pessoal"
	}
	return false
}

// naJanela: data depois de ref-30 dias e até ref (inclusive).
func naJanela(data string, ref time.Time) bool {
	d, err := time.Parse(dados.FormatoData, data)
	if err != nil {
		return false
	}
	return d.After(ref.AddDate(0, 0, -JanelaDias)) && !d.After(ref)
}

func nomeCausa(c string) string {
	if s, ok := causas[c]; ok {
		return s
	}
	return "Problema"
}

func diaMes(iso string) string {
	d, _ := time.Parse(dados.FormatoData, iso)
	return d.Format("02/01")
}

func plural(n int, um, varios string) string {
	if n == 1 {
		return um
	}
	return varios
}
