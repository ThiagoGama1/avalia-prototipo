// Formatos dos JSON gerados pelo pipeline em Go (cmd/pipeline).

export interface Avaliacao {
  produto_id: string;
  atual: number;
  media_anterior: number;
  variacao: number;
  variacao_categoria: number;
  tem_comparacao: boolean;
  reports_7d: number;
  queda_anormal: boolean;
  reports_acima: boolean;
  alerta: boolean;
  motivo: string;
}

export interface Indicadores {
  creators_semana: number;
  media_anterior: number;
  saidas_semana: number;
  respostas_saida: number;
  reports_7d: number;
  tickets_7d: number;
}

export interface ProdutoPainel {
  id: string;
  nome: string;
  marca: string;
  categoria: string;
  serie: number[];
  avaliacao: Avaliacao;
  indicadores: Indicadores;
  relatorio?: string;
  relatorio_demo?: string;
}

export interface Painel {
  gerado_em: string;
  data_referencia: string;
  semanas: string[];
  parametros: {
    janela_semanas: number;
    queda_minima: number;
    fator_categoria: number;
    reports_minimos: number;
    dias_reports: number;
    nota: { janela_dias: number; minimo_creators: number; minimo_relatores: number };
  };
  produtos: ProdutoPainel[];
  marcas: NotaMarca[];
}

/** Nota de confiança da marca (internal/nota). Nunca traz quem relatou. */
export interface NotaMarca {
  marca: string;
  nivel: "boa" | "atencao" | "poucos_dados";
  rotulo: string;
  motivo: string;
  creators_ativos: number;
  relatores: number;
  causa?: string;
  confirmado_em?: string;
}

export interface Evidencia {
  categoria: string;
  trecho_exato: string;
  id_origem: string;
  verificacao?: "conferido" | "nao_encontrado";
  motivo_falha?: string;
  inicio?: number;
  fim?: number;
}

export interface Analise {
  causa_principal: string[];
  confianca: "alta" | "media" | "baixa";
  resumo: string;
  evidencias: Evidencia[];
  descartado: { categoria: string; motivo: string }[];
  acoes_sugeridas: { area: string; acao: string }[];
}

export interface TextoFonte {
  id: string;
  origem: string;
  autor: string;
  data: string;
  opcao?: string;
  texto: string;
}

export interface Relatorio {
  produto_id: string;
  produto: string;
  marca: string;
  gerado_em: string;
  origem: string;
  exemplo: boolean;
  demo?: string;
  status: "liberado" | "bloqueado" | "erro_ia";
  erro?: string;
  analise?: Analise;
  citacoes: { total: number; conferidas: number };
  textos: TextoFonte[];
}
