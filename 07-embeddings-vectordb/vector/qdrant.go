package vector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"strings"
	"time"
)

// Qdrant usa um servidor Qdrant real via REST.
//
//	docker run -p 6333:6333 qdrant/qdrant
type Qdrant struct {
	URL        string
	Collection string
	Dim        int
	http       *http.Client
}

// NewQdrant cria (ou recria, se reset) a coleção com distância de cosseno.
func NewQdrant(ctx context.Context, url, collection string, dim int, reset bool) (*Qdrant, error) {
	q := &Qdrant{URL: strings.TrimRight(url, "/"), Collection: collection, Dim: dim, http: &http.Client{Timeout: 30 * time.Second}}
	if reset {
		q.do(ctx, http.MethodDelete, "/collections/"+collection, nil, nil)
	}
	var info map[string]any
	if err := q.do(ctx, http.MethodGet, "/collections/"+collection, nil, &info); err == nil {
		return q, nil
	}
	err := q.do(ctx, http.MethodPut, "/collections/"+collection, map[string]any{
		"vectors": map[string]any{"size": dim, "distance": "Cosine"},
	}, nil)
	return q, err
}

func (q *Qdrant) Name() string { return "qdrant (" + q.URL + ")" }

func (q *Qdrant) Len() int {
	var out struct {
		Result struct {
			Count int `json:"count"`
		} `json:"result"`
	}
	q.do(context.Background(), http.MethodPost, "/collections/"+q.Collection+"/points/count", map[string]any{"exact": true}, &out)
	return out.Result.Count
}

// pointID converte o ID textual em inteiro (Qdrant aceita uint64 ou UUID).
func pointID(id string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(id))
	return h.Sum64() >> 1
}

func (q *Qdrant) Upsert(items ...Item) error {
	var pts []map[string]any
	for _, it := range items {
		payload := map[string]any{"_id": it.ID, "_text": it.Text}
		for k, v := range it.Meta {
			payload[k] = v
		}
		pts = append(pts, map[string]any{"id": pointID(it.ID), "vector": it.Vector, "payload": payload})
	}
	return q.do(context.Background(), http.MethodPut, "/collections/"+q.Collection+"/points?wait=true", map[string]any{"points": pts}, nil)
}

func (q *Qdrant) Search(vec []float32, k int, filter map[string]string) ([]Result, error) {
	body := map[string]any{"vector": vec, "limit": k, "with_payload": true, "with_vector": false}
	if len(filter) > 0 {
		var must []map[string]any
		for key, v := range filter {
			must = append(must, map[string]any{"key": key, "match": map[string]any{"value": v}})
		}
		body["filter"] = map[string]any{"must": must}
	}
	var out struct {
		Result []struct {
			Score   float64        `json:"score"`
			Payload map[string]any `json:"payload"`
		} `json:"result"`
	}
	if err := q.do(context.Background(), http.MethodPost, "/collections/"+q.Collection+"/points/search", body, &out); err != nil {
		return nil, err
	}
	var rs []Result
	for _, r := range out.Result {
		it := Item{Meta: map[string]string{}}
		for k, v := range r.Payload {
			switch k {
			case "_id":
				it.ID = fmt.Sprint(v)
			case "_text":
				it.Text = fmt.Sprint(v)
			default:
				it.Meta[k] = fmt.Sprint(v)
			}
		}
		rs = append(rs, Result{it, r.Score})
	}
	return rs, nil
}

func (q *Qdrant) do(ctx context.Context, method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, q.URL+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := q.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("qdrant %s %s: HTTP %d %s", method, path, resp.StatusCode, b)
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}
