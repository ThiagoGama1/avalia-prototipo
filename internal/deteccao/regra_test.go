package deteccao

import (
	"math"
	"strings"
	"testing"

	"github.com/ThiagoGama1/avalia-prototipo/internal/dados"
)

func prod(id, cat string, serie ...int) dados.Produto {
	return dados.Produto{ID: id, Categoria: cat, CreatorsAtivos: serie}
}

// Cenário dos dados simulados.
var (
	aurora   = prod("serum-aurora", "skincare", 41, 40, 42, 39, 31, 22)
	whey     = prod("whey-vertice", "suplementos", 55, 57, 54, 56, 55, 53)
	brisa    = prod("kit-brisa", "cabelo", 28, 27, 29, 28, 27, 26)
	lumen    = prod("tonico-lumen", "skincare", 33, 34, 35, 34, 33, 33)
	orvalho  = prod("hidratante-orvalho", "skincare", 48, 49, 47, 50, 48, 46)
	mare     = prod("protetor-mare", "skincare", 62, 61, 63, 62, 60, 59)
	catalogo = []dados.Produto{aurora, whey, brisa, lumen, orvalho, mare}
)

func perto(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

func TestVariacaoUsaAsQuatroSemanasAnteriores(t *testing.T) {
	atual, media, v, ok := Variacao(aurora.CreatorsAtivos)
	if !ok || atual != 22 || media != 38 {
		t.Fatalf("got atual=%d media=%v ok=%v; want 22, 38, true", atual, media, ok)
	}
	if !perto(v, 22.0/38-1) {
		t.Fatalf("variacao = %v", v)
	}
}

func TestVariacaoHistoricoInsuficiente(t *testing.T) {
	if _, _, _, ok := Variacao([]int{10, 10, 10, 10}); ok {
		t.Fatal("4 semanas não bastam: precisa de 4 anteriores + a atual")
	}
	if _, _, _, ok := Variacao([]int{0, 0, 0, 0, 5}); ok {
		t.Fatal("média zero não pode gerar variação")
	}
}

func TestCategoriaExcluiOProprioProduto(t *testing.T) {
	v, ok := VariacaoCategoria(aurora, catalogo)
	if !ok {
		t.Fatal("skincare tem outros produtos")
	}
	if v > -0.03 || v < -0.05 {
		t.Fatalf("variação da categoria = %v, esperado em torno de -4%%", v)
	}
}

func TestAuroraDisparaPelasDuasCondicoes(t *testing.T) {
	r := Avaliar(aurora, catalogo, 3)
	if !r.Alerta || !r.QuedaAnormal || !r.ReportsAcima {
		t.Fatalf("esperado alerta pelas duas condições: %+v", r)
	}
	want := "Creators ativos caíram 42% contra a média das 4 semanas anteriores. Outros produtos de skincare caíram 4%. 3 reports em 7 dias."
	if r.Motivo != want {
		t.Fatalf("motivo:\n got %q\nwant %q", r.Motivo, want)
	}
}

func TestProdutosEstaveisNaoDisparam(t *testing.T) {
	for _, p := range []dados.Produto{whey, brisa, lumen, orvalho, mare} {
		if r := Avaliar(p, catalogo, 0); r.Alerta {
			t.Errorf("%s não deveria disparar: %+v", p.ID, r)
		}
	}
}

func TestQuedaDeExatamenteTrintaPorCentoDispara(t *testing.T) {
	p := prod("x", "nova", 40, 40, 40, 40, 28)
	if r := Avaliar(p, []dados.Produto{p}, 0); !r.QuedaAnormal {
		t.Fatalf("30%% exatos deveria disparar: %+v", r)
	}
	p2 := prod("y", "nova", 40, 40, 40, 40, 29)
	if r := Avaliar(p2, []dados.Produto{p2}, 0); r.QuedaAnormal {
		t.Fatalf("27,5%% não deveria disparar: %+v", r)
	}
}

func TestQuedaGrandeComCategoriaCaindoJuntoNaoDispara(t *testing.T) {
	// queda de 40%, mas a categoria inteira caiu 20%: 40 < 3*20
	alvo := prod("a", "sazonal", 50, 50, 50, 50, 30)
	par := prod("b", "sazonal", 50, 50, 50, 50, 40)
	r := Avaliar(alvo, []dados.Produto{alvo, par}, 0)
	if r.QuedaAnormal || r.Alerta {
		t.Fatalf("queda acompanhou a categoria, não deveria disparar: %+v", r)
	}
}

func TestCategoriaSubindoNaoAtrapalha(t *testing.T) {
	alvo := prod("a", "alta", 50, 50, 50, 50, 30)
	par := prod("b", "alta", 50, 50, 50, 50, 60)
	if r := Avaliar(alvo, []dados.Produto{alvo, par}, 0); !r.QuedaAnormal {
		t.Fatalf("categoria subiu, queda de 40%% deveria disparar: %+v", r)
	}
}

func TestSoReportsDisparam(t *testing.T) {
	r := Avaliar(whey, catalogo, 3)
	if !r.Alerta || r.QuedaAnormal || !r.ReportsAcima {
		t.Fatalf("3 reports deveriam disparar sozinhos: %+v", r)
	}
	if r := Avaliar(whey, catalogo, 2); r.Alerta {
		t.Fatalf("2 reports não bastam: %+v", r)
	}
}

func TestSemComparacaoNaCategoria(t *testing.T) {
	r := Avaliar(whey, catalogo, 0)
	if r.TemComparacao {
		t.Fatal("whey é o único de suplementos")
	}
	if !strings.Contains(r.Motivo, "Sem outros produtos de suplementos para comparar.") {
		t.Fatalf("motivo = %q", r.Motivo)
	}
}

func TestMotivoSingularEEstavel(t *testing.T) {
	p := prod("z", "nova", 10, 10, 10, 10, 10)
	r := Avaliar(p, []dados.Produto{p}, 1)
	if !strings.Contains(r.Motivo, "ficaram estáveis") || !strings.Contains(r.Motivo, "1 report em 7 dias.") {
		t.Fatalf("motivo = %q", r.Motivo)
	}
}

func TestContarReportsNaJanelaDeSeteDias(t *testing.T) {
	ref, _ := (&dados.Base{DataReferencia: "2026-11-27"}).Referencia()
	textos := []dados.Texto{
		{Origem: dados.OrigemReport, Data: "2026-11-27"}, // hoje: conta
		{Origem: dados.OrigemReport, Data: "2026-11-21"}, // 6 dias atrás: conta
		{Origem: dados.OrigemReport, Data: "2026-11-20"}, // 7 dias atrás: fora
		{Origem: dados.OrigemReport, Data: "2026-11-28"}, // futuro: fora
		{Origem: dados.OrigemTicket, Data: "2026-11-26"}, // outra origem
	}
	if n := dados.ContarRecentes(textos, dados.OrigemReport, ref, 7); n != 2 {
		t.Fatalf("got %d, want 2", n)
	}
}
