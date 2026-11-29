// Utilidades de formatação e montagem de HTML.
import type { NotaMarca, Painel } from "./tipos.js";

const ESCAPES: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };

/** Escapa texto para inserir com segurança em HTML. */
export function esc(v: unknown): string {
  return String(v ?? "").replace(/[&<>"']/g, (c) => ESCAPES[c]);
}

export const CATEGORIAS: Record<string, string> = {
  problema_de_entrega: "Problema de entrega",
  marca_sem_suporte: "Marca sem suporte",
  produto_ruim: "Produto ruim",
  comissao_baixa: "Comissão baixa",
  motivo_pessoal: "Motivo pessoal",
  inconclusivo: "Inconclusivo",
};

export const ORIGENS: Record<string, string> = {
  resposta_saida: "Resposta de saída",
  report_marca: "Report de marca",
  ticket_comprador: "Ticket de comprador",
};

export const OPCOES_SAIDA: Record<string, string> = {
  marca_sem_suporte: "A marca não responde ou falta suporte",
  compradores_reclamando: "Compradores reclamando do produto ou da entrega",
  comissao_baixa: "Comissão ou vendas baixas",
  motivo_pessoal: "Motivo pessoal",
};

export const CONFIANCA: Record<string, string> = { alta: "alta", media: "média", baixa: "baixa" };

export const categoria = (c: string) => CATEGORIAS[c] ?? c;

/** -0.421 -> "−42%" */
export function pct(v: number): string {
  const n = Math.round(Math.abs(v) * 100);
  if (n === 0) return "0%";
  return (v < 0 ? "−" : "+") + n + "%";
}

/** "2026-11-23" -> "23/11" */
export function diaMes(iso: string): string {
  const [, m, d] = iso.split("-");
  return `${d}/${m}`;
}

/** "2026-11-23" -> "23 nov" */
export function dataCurta(iso: string): string {
  const meses = ["jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"];
  const [, m, d] = iso.split("-");
  return `${Number(d)} ${meses[Number(m) - 1]}`;
}

export function dataHora(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString("pt-BR", { day: "2-digit", month: "2-digit", year: "numeric", hour: "2-digit", minute: "2-digit" });
}

export async function carregarJSON<T>(caminho: string): Promise<T> {
  const r = await fetch(caminho, { cache: "no-store" });
  if (!r.ok) throw new Error(`não foi possível carregar ${caminho} (${r.status})`);
  return (await r.json()) as T;
}

export const notaDa = (painel: Painel, marca: string): NotaMarca | undefined => painel.marcas?.find((n) => n.marca === marca);

/**
 * Selo discreto com a nota da marca. Com dica "css", o motivo aparece num
 * balão ao passar o mouse ou focar; com "title", usa a dica nativa (para
 * lugares com rolagem, onde o balão seria cortado).
 */
export function seloNota(n: NotaMarca | undefined, dica: "css" | "title" = "css"): string {
  if (!n) return "";
  const ic = n.nivel === "atencao" ? icone.alerta : n.nivel === "boa" ? icone.check : icone.traco;
  const attr = dica === "css" ? `data-dica="${esc(n.motivo)}" tabindex="0"` : `title="${esc(n.motivo)}"`;
  return `<span class="nota-marca nota-${n.nivel}" ${attr} aria-label="Nota da marca: ${esc(n.rotulo)}. ${esc(n.motivo)}">${ic}${esc(n.rotulo)}</span>`;
}

/** Ícones em SVG inline (traço único, herdam a cor do texto). */
export const icone = {
  check: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M3.5 8.5l3 3 6-7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
  x: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M4 4l8 8M12 4l-8 8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>`,
  alerta: `<svg viewBox="0 0 20 20" width="18" height="18" aria-hidden="true"><path d="M10 2.5l8 14H2z" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"/><path d="M10 8v4" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/><circle cx="10" cy="14.6" r="1" fill="currentColor"/></svg>`,
  bandeira: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M3.5 14V2.5M3.5 3h8l-1.8 3 1.8 3h-8" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
  cadeado: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><rect x="3" y="7" width="10" height="7" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M5.5 7V5a2.5 2.5 0 015 0v2" fill="none" stroke="currentColor" stroke-width="1.6"/></svg>`,
  calc: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><rect x="3" y="1.8" width="10" height="12.4" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M5.5 5h5M5.5 8.2h1M7.6 8.2h1M9.7 8.2h.8M5.5 11h1M7.6 11h1M9.7 11h.8" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`,
  ia: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M8 1.8l1.5 4.2 4.3 1.5-4.3 1.5L8 13.2 6.5 9 2.2 7.5 6.5 6z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/></svg>`,
  traco: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M4.5 8h7" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>`,
  seta: `<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M3 8h10M9 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
};
