// Roteador por hash: #creator, #operacoes, #relatorio (e #relatorio?demo=bloqueado).
import type { Painel } from "./tipos.js";
import { carregarJSON, esc } from "./util.js";
import { renderCreator } from "./telas/creator.js";
import { renderOperacoes } from "./telas/operacoes.js";
import { renderRelatorio } from "./telas/relatorio.js";

export interface Contexto {
  painel: Painel;
}

type Tela = (raiz: HTMLElement, ctx: Contexto, params: URLSearchParams) => Promise<void> | void;

const TELAS: Record<string, { titulo: string; render: Tela }> = {
  creator: { titulo: "Painel do creator", render: renderCreator },
  operacoes: { titulo: "Operações", render: renderOperacoes },
  relatorio: { titulo: "Relatório da IA", render: renderRelatorio },
};

const raiz = document.getElementById("tela") as HTMLElement;
let ctx: Contexto | null = null;

function lerHash(): { nome: string; params: URLSearchParams } {
  const [nome, query] = location.hash.replace(/^#/, "").split("?");
  return { nome: TELAS[nome] ? nome : "creator", params: new URLSearchParams(query ?? "") };
}

async function navegar(): Promise<void> {
  const { nome, params } = lerHash();
  document.querySelectorAll<HTMLAnchorElement>(".abas a").forEach((a) => {
    const ativa = a.dataset.tela === nome;
    a.classList.toggle("ativa", ativa);
    if (ativa) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  });
  document.title = `${TELAS[nome].titulo} · AvalIA`;
  try {
    ctx ??= { painel: await carregarJSON<Painel>("data/painel.json") };
    raiz.innerHTML = "";
    await TELAS[nome].render(raiz, ctx, params);
  } catch (e) {
    raiz.innerHTML = `<div class="card erro-carga"><h2>Não foi possível abrir esta tela</h2>
      <p>${esc((e as Error).message)}</p>
      <p class="sutil">Se você abriu o arquivo direto do disco, rode <code>go run ./cmd/servir</code> e acesse pelo navegador.</p></div>`;
  }
  document.body.dataset.pronto = nome;
}

window.addEventListener("hashchange", () => {
  window.scrollTo(0, 0);
  void navegar();
});
void navegar();
