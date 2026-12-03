package finetune

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// assistantJSON é a saída que queremos que o modelo aprenda: formato + tom.
func assistantJSON(e Example) string {
	b, _ := json.Marshal(map[string]string{"categoria": e.Label, "resposta": BrandReply(e.Label)})
	return string(b)
}

// WriteOpenAI escreve o formato de chat do fine-tuning supervisionado da OpenAI.
func WriteOpenAI(w io.Writer, ex []Example) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, e := range ex {
		if err := enc.Encode(map[string]any{"messages": []map[string]string{
			{"role": "system", "content": SystemPrompt},
			{"role": "user", "content": e.Text},
			{"role": "assistant", "content": assistantJSON(e)},
		}}); err != nil {
			return err
		}
	}
	return nil
}

// WriteGemini escreve o formato de supervised tuning do Gemini (Vertex AI).
func WriteGemini(w io.Writer, ex []Example) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	text := func(s string) []map[string]string { return []map[string]string{{"text": s}} }
	for _, e := range ex {
		if err := enc.Encode(map[string]any{
			"systemInstruction": map[string]any{"role": "system", "parts": text(SystemPrompt)},
			"contents": []map[string]any{
				{"role": "user", "parts": text(e.Text)},
				{"role": "model", "parts": text(assistantJSON(e))},
			},
		}); err != nil {
			return err
		}
	}
	return nil
}

// WriteModelfile gera um Modelfile do Ollama. Atenção: isso NÃO altera os
// pesos do modelo; fixa system prompt + exemplos (few-shot "embutido"), que é
// a forma mais barata de especializar estilo localmente.
func WriteModelfile(w io.Writer, base string, ex []Example, maxExamples int) {
	fmt.Fprintf(w, "FROM %s\nPARAMETER temperature 0.2\n", base)
	fmt.Fprintf(w, "SYSTEM \"\"\"%s\"\"\"\n", SystemPrompt)
	for _, e := range FewShot(ex, maxExamples) {
		fmt.Fprintf(w, "MESSAGE user %s\n", quote(e.Text))
		fmt.Fprintf(w, "MESSAGE assistant %s\n", quote(assistantJSON(e)))
	}
}

// FewShot escolhe até n exemplos alternando rótulos.
func FewShot(ex []Example, n int) []Example {
	by := map[string][]Example{}
	for _, e := range ex {
		by[e.Label] = append(by[e.Label], e)
	}
	var out []Example
	for i := 0; len(out) < n; i++ {
		added := false
		for _, l := range Labels {
			if i < len(by[l]) && len(out) < n {
				out = append(out, by[l][i])
				added = true
			}
		}
		if !added {
			break
		}
	}
	return out
}

func quote(s string) string {
	return `"""` + strings.ReplaceAll(s, `"""`, `\"\"\"`) + `"""`
}
