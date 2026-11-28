// Package relatorio define o formato da análise devolvida pelo modelo
// e do relatório final que o frontend lê.
package relatorio

// Categorias da lista fechada de causas.
const (
	ProblemaDeEntrega = "problema_de_entrega"
	MarcaSemSuporte   = "marca_sem_suporte"
	ProdutoRuim       = "produto_ruim"
	ComissaoBaixa     = "comissao_baixa"
	MotivoPessoal     = "motivo_pessoal"
	Inconclusivo      = "inconclusivo"
)

// Categorias lista todas as categorias válidas, na ordem de exibição.
var Categorias = []string{ProblemaDeEntrega, MarcaSemSuporte, ProdutoRuim, ComissaoBaixa, MotivoPessoal, Inconclusivo}

// Níveis de confiança.
var Confiancas = []string{"alta", "media", "baixa"}

// Áreas que recebem ações sugeridas.
var Areas = []string{"Comercial", "Operações"}

// Status de verificação de uma evidência.
const (
	Conferido     = "conferido"
	NaoEncontrado = "nao_encontrado"
)

// Status do relatório.
const (
	StatusLiberado  = "liberado"  // todas as citações conferidas
	StatusBloqueado = "bloqueado" // alguma citação não foi encontrada nos dados
	StatusErroIA    = "erro_ia"   // o modelo falhou ou respondeu fora do formato
)

// Evidencia é um trecho citado pelo modelo. Os campos depois de IDOrigem
// são preenchidos pela verificação em Go, nunca pelo modelo.
type Evidencia struct {
	Categoria   string `json:"categoria"`
	TrechoExato string `json:"trecho_exato"`
	IDOrigem    string `json:"id_origem"`

	Verificacao string `json:"verificacao,omitempty"`
	MotivoFalha string `json:"motivo_falha,omitempty"`
	// Posição do trecho no texto original, em unidades UTF-16 (índices de string em JS).
	Inicio *int `json:"inicio,omitempty"`
	Fim    *int `json:"fim,omitempty"`
}

// Descartado é uma causa que o modelo considerou e descartou.
type Descartado struct {
	Categoria string `json:"categoria"`
	Motivo    string `json:"motivo"`
}

// Acao é uma ação sugerida para uma área.
type Acao struct {
	Area string `json:"area"`
	Acao string `json:"acao"`
}

// Analise é o JSON que o modelo deve devolver.
type Analise struct {
	CausaPrincipal []string     `json:"causa_principal"`
	Confianca      string       `json:"confianca"`
	Resumo         string       `json:"resumo"`
	Evidencias     []Evidencia  `json:"evidencias"`
	Descartado     []Descartado `json:"descartado"`
	AcoesSugeridas []Acao       `json:"acoes_sugeridas"`
}

// Citacoes resume a verificação.
type Citacoes struct {
	Total      int `json:"total"`
	Conferidas int `json:"conferidas"`
}

// TextoFonte é um texto original que o modelo leu.
type TextoFonte struct {
	ID     string `json:"id"`
	Origem string `json:"origem"`
	Autor  string `json:"autor"`
	Data   string `json:"data"`
	Opcao  string `json:"opcao,omitempty"`
	Texto  string `json:"texto"`
}

// Relatorio é o arquivo final lido pelo frontend.
type Relatorio struct {
	ProdutoID string       `json:"produto_id"`
	Produto   string       `json:"produto"`
	Marca     string       `json:"marca"`
	GeradoEm  string       `json:"gerado_em"`
	Origem    string       `json:"origem"`  // ex.: "gemini-flash-latest" ou "exemplo"
	Exemplo   bool         `json:"exemplo"` // true quando veio da fixture
	Demo      string       `json:"demo,omitempty"`
	Status    string       `json:"status"`
	Erro      string       `json:"erro,omitempty"`
	Analise   *Analise     `json:"analise,omitempty"`
	Citacoes  Citacoes     `json:"citacoes"`
	Textos    []TextoFonte `json:"textos"`
}

// Contem diz se v está em lista.
func Contem(lista []string, v string) bool {
	for _, x := range lista {
		if x == v {
			return true
		}
	}
	return false
}
