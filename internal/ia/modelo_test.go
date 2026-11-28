package ia

import "testing"

func TestEscolherFlashPrefereEstavelMaisNovo(t *testing.T) {
	nomes := []string{
		"gemini-2.0-flash", "gemini-2.5-flash", "gemini-2.5-flash-lite", "gemini-2.5-pro",
		"gemini-3-flash-preview", "gemini-2.5-flash-image", "gemini-2.5-flash-preview-tts",
		"gemini-2.5-flash-001", "gemma-3-27b-it", "text-embedding-004",
	}
	if got := EscolherFlash(nomes); got != "gemini-2.5-flash" {
		t.Fatalf("got %q, want gemini-2.5-flash", got)
	}
}

func TestEscolherFlashUsaPreviewSeForOUnico(t *testing.T) {
	if got := EscolherFlash([]string{"gemini-2.5-pro", "gemini-3-flash-preview"}); got != "gemini-3-flash-preview" {
		t.Fatalf("got %q", got)
	}
}

func TestEscolherFlashSemCandidato(t *testing.T) {
	if got := EscolherFlash([]string{"gemini-2.5-pro", "gemini-2.5-flash-lite"}); got != "" {
		t.Fatalf("got %q, want vazio", got)
	}
}
