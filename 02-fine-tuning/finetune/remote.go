package finetune

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

// OpenAIJob envia um JSONL para a OpenAI e cria um job de fine-tuning real.
// Custa dinheiro: só é chamado pelo comando "submit-openai".
func OpenAIJob(ctx context.Context, baseURL, apiKey, model string, jsonl []byte) (string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("purpose", "fine-tune")
	fw, _ := mw.CreateFormFile("file", "train.jsonl")
	fw.Write(jsonl)
	mw.Close()

	var file struct {
		ID string `json:"id"`
	}
	if err := do(ctx, http.MethodPost, baseURL+"/v1/files", apiKey, mw.FormDataContentType(), &body, &file); err != nil {
		return "", fmt.Errorf("upload: %w", err)
	}
	req, _ := json.Marshal(map[string]string{"training_file": file.ID, "model": model})
	var job struct {
		ID string `json:"id"`
	}
	if err := do(ctx, http.MethodPost, baseURL+"/v1/fine_tuning/jobs", apiKey, "application/json", bytes.NewReader(req), &job); err != nil {
		return "", fmt.Errorf("criando job: %w", err)
	}
	return job.ID, nil
}

// OpenAIJobStatus consulta o estado do job (validating_files, running, succeeded...).
func OpenAIJobStatus(ctx context.Context, baseURL, apiKey, id string) (status, model string, err error) {
	var job struct {
		Status         string `json:"status"`
		FineTunedModel string `json:"fine_tuned_model"`
	}
	err = do(ctx, http.MethodGet, baseURL+"/v1/fine_tuning/jobs/"+id, apiKey, "", nil, &job)
	return job.Status, job.FineTunedModel, err
}

// OllamaCreate cria um modelo derivado no Ollama (system + exemplos) via /api/create.
func OllamaCreate(ctx context.Context, baseURL, name, from string, ex []Example, maxExamples int) error {
	var msgs []map[string]string
	for _, e := range FewShot(ex, maxExamples) {
		msgs = append(msgs, map[string]string{"role": "user", "content": e.Text}, map[string]string{"role": "assistant", "content": assistantJSON(e)})
	}
	req, _ := json.Marshal(map[string]any{
		"model": name, "from": from, "system": SystemPrompt, "messages": msgs,
		"parameters": map[string]any{"temperature": 0.2}, "stream": false,
	})
	var out map[string]any
	return do(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/api/create", "", "application/json", bytes.NewReader(req), &out)
}

func do(ctx context.Context, method, url, key, ctype string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, b)
	}
	return json.Unmarshal(b, out)
}
