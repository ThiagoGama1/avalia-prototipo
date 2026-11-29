// Comando screenshots: sobe o site localmente, abre cada tela no Chrome
// (headless, via chromedp) em 1280x800 e salva os PNG para os slides.
//
//	go run ./cmd/screenshots              # escala 1: 1280x800 px
//	go run ./cmd/screenshots -escala 2    # mesma tela, 2560x1600 px (nítido no slide)
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/chromedp/chromedp"
)

type tela struct {
	arquivo, hash, pronto string
	rolar                 string // seletor CSS: rola a página até ele antes do print (opcional)
}

var telas = []tela{
	{"creator.png", "#creator", "creator", ""},
	{"creator-marcas.png", "#creator", "creator", "#marcas-divulgar"},
	{"operacoes.png", "#operacoes", "operacoes", ""},
	{"relatorio.png", "#relatorio", "relatorio", ""},
	{"relatorio-bloqueado.png", "#relatorio?demo=bloqueado", "relatorio", ""},
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("[screenshots] ")
	pasta := flag.String("pasta", "docs", "pasta do site")
	saida := flag.String("saida", "screenshots", "pasta dos PNG")
	largura := flag.Int("largura", 1280, "largura da janela")
	altura := flag.Int("altura", 800, "altura da janela")
	escala := flag.Float64("escala", 1, "fator de escala do dispositivo (2 = retina)")
	sufixo := flag.String("sufixo", "", "sufixo opcional no nome dos arquivos (ex.: -celular)")
	flag.Parse()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go http.Serve(ln, http.FileServer(http.Dir(*pasta)))
	base := "http://" + ln.Addr().String() + "/"

	if err := os.MkdirAll(*saida, 0o755); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := chromedp.NewExecAllocator(context.Background(),
		append(chromedp.DefaultExecAllocatorOptions[:], chromedp.Flag("hide-scrollbars", true))...)
	defer cancel()
	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	opcoes := []chromedp.EmulateViewportOption{chromedp.EmulateScale(*escala)}
	if *largura < 700 {
		opcoes = append(opcoes, chromedp.EmulateMobile, chromedp.EmulateTouch)
	}
	for _, t := range telas {
		err := chromedp.Do(ctx,
			chromedp.EmulateViewport(int64(*largura), int64(*altura), opcoes...),
			chromedp.Navigate(base+"index.html"+t.hash),
			chromedp.WaitVisible(fmt.Sprintf(`body[data-pronto="%s"]`, t.pronto)),
		)
		if err == nil {
			_, err = chromedp.Run(ctx, chromedp.Evaluate[bool](`document.fonts.ready.then(() => true)`, chromedp.EvalAwaitPromise))
		}
		if err == nil && t.rolar != "" {
			// deixa o título da seção anterior à vista, para dar contexto
			js := fmt.Sprintf(`(() => { const el = document.querySelector(%q); if (!el) return false;
				const antes = el.previousElementSibling?.previousElementSibling ?? el;
				window.scrollTo(0, antes.getBoundingClientRect().top + window.scrollY - 20); return true; })()`, t.rolar)
			var achou bool
			achou, err = chromedp.Run(ctx, chromedp.Evaluate[bool](js))
			if err == nil && !achou {
				err = fmt.Errorf("seletor %s não encontrado", t.rolar)
			}
		}
		if err == nil {
			err = chromedp.Do(ctx, chromedp.Sleep(300*time.Millisecond))
		}
		var png []byte
		if err == nil {
			png, err = chromedp.Run(ctx, chromedp.CaptureScreenshot())
		}
		if err != nil {
			log.Fatalf("%s: %v", t.arquivo, err)
		}
		nome := t.arquivo
		if *sufixo != "" {
			nome = nome[:len(nome)-4] + *sufixo + ".png"
		}
		caminho := filepath.Join(*saida, nome)
		if err := os.WriteFile(caminho, png, 0o644); err != nil {
			log.Fatal(err)
		}
		log.Printf("%s (%dx%d, escala %.0f)", caminho, *largura, *altura, *escala)
	}
}
