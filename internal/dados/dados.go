// Package dados define os tipos dos dados simulados e carrega o arquivo de entrada.
package dados

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// FormatoData é o layout usado em todas as datas do arquivo de entrada.
const FormatoData = "2006-01-02"

// Origens possíveis de um texto.
const (
	OrigemRespostaSaida = "resposta_saida"
	OrigemReport        = "report_marca"
	OrigemTicket        = "ticket_comprador"
)

// Produto é um produto monitorado, com a contagem semanal de creators ativos.
type Produto struct {
	ID             string `json:"id"`
	Nome           string `json:"nome"`
	Marca          string `json:"marca"`
	Categoria      string `json:"categoria"`
	CreatorsAtivos []int  `json:"creators_ativos"`
	SaidasSemana   int    `json:"saidas_semana"`
}

// Texto é uma resposta de saída, um report de marca ou um ticket de comprador.
type Texto struct {
	ID        string `json:"id"`
	ProdutoID string `json:"produto_id"`
	Origem    string `json:"origem"`
	Autor     string `json:"autor"`
	Data      string `json:"data"`
	Opcao     string `json:"opcao,omitempty"`
	Texto     string `json:"texto"`
}

// Confirmacao registra que Operações conferiu e confirmou um problema com a marca.
type Confirmacao struct {
	Marca string `json:"marca"`
	Data  string `json:"data"`
	Causa string `json:"causa"` // uma das categorias da lista fechada (ex.: problema_de_entrega)
}

// Base é o conteúdo completo do arquivo de dados simulados.
type Base struct {
	DataReferencia string        `json:"data_referencia"`
	Semanas        []string      `json:"semanas"`
	Produtos       []Produto     `json:"produtos"`
	Confirmacoes   []Confirmacao `json:"confirmacoes"`
	Textos         []Texto       `json:"textos"`
}

// Carregar lê e valida o arquivo de dados.
func Carregar(caminho string) (*Base, error) {
	bruto, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", caminho, err)
	}
	var b Base
	if err := json.Unmarshal(bruto, &b); err != nil {
		return nil, fmt.Errorf("interpretando %s: %w", caminho, err)
	}
	if _, err := b.Referencia(); err != nil {
		return nil, err
	}
	for _, p := range b.Produtos {
		if len(p.CreatorsAtivos) != len(b.Semanas) {
			return nil, fmt.Errorf("produto %s tem %d semanas, esperado %d", p.ID, len(p.CreatorsAtivos), len(b.Semanas))
		}
	}
	for _, c := range b.Confirmacoes {
		if _, err := time.Parse(FormatoData, c.Data); err != nil {
			return nil, fmt.Errorf("confirmação de %s com data inválida: %w", c.Marca, err)
		}
	}
	return &b, nil
}

// Referencia devolve a data de referência ("hoje" da simulação).
func (b *Base) Referencia() (time.Time, error) {
	t, err := time.Parse(FormatoData, b.DataReferencia)
	if err != nil {
		return time.Time{}, fmt.Errorf("data_referencia inválida: %w", err)
	}
	return t, nil
}

// TextosDo devolve os textos de um produto, na ordem do arquivo.
func (b *Base) TextosDo(produtoID string) []Texto {
	var out []Texto
	for _, t := range b.Textos {
		if t.ProdutoID == produtoID {
			out = append(out, t)
		}
	}
	return out
}

// ContarRecentes conta textos de uma origem nos últimos `dias` dias até a referência (inclusive).
func ContarRecentes(textos []Texto, origem string, ref time.Time, dias int) int {
	inicio := ref.AddDate(0, 0, -dias)
	n := 0
	for _, t := range textos {
		if t.Origem != origem {
			continue
		}
		d, err := time.Parse(FormatoData, t.Data)
		if err != nil {
			continue
		}
		if d.After(inicio) && !d.After(ref) {
			n++
		}
	}
	return n
}
