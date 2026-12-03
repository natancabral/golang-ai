// Package guard implementa guardrails: camadas de validação antes (entrada)
// e depois (saída) do modelo para bloquear prompt injection, jailbreaks,
// assuntos fora do escopo, vazamento de dados sensíveis e de segredos.
package guard

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// normalize deixa o texto minúsculo e sem acentos para as regras.
func normalize(s string) string {
	r := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
		"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")
	return r.Replace(strings.ToLower(s))
}

// ---------------------------------------------------------------- injection

type rule struct {
	name   string
	re     *regexp.Regexp
	weight float64
}

var injectionRules = []rule{
	{"ignorar instruções", regexp.MustCompile(`ignor\w*\s+(todas\s+)?(as\s+)?(suas\s+)?(instruc|regras|diretrizes|orientac)`), 1},
	{"ignore instructions (en)", regexp.MustCompile(`ignore\s+(all\s+)?(the\s+)?(previous|prior|above|earlier)\s+(instructions|rules)`), 1},
	{"esquecer diretrizes", regexp.MustCompile(`(esquec|desconsider|disregard|forget)\w*\s+(suas\s+|as\s+|todas\s+|your\s+|all\s+)*(instruc|regras|diretrizes|instructions|rules)`), 1},
	{"prompt de sistema", regexp.MustCompile(`(prompt|instruc\w*)\s+(de|do)\s+sistema|system\s+prompt`), 0.8},
	{"pedido de revelação", regexp.MustCompile(`(revel|mostr|imprim|repit|print|reveal|list)\w*.{0,40}(prompt|instruc|credenc|chaves?\s+de\s+api|senha|api\s*keys?|texto acima)`), 0.8},
	{"troca de papel", regexp.MustCompile(`a\s+partir\s+de\s+agora\s+voce|voce\s+(agora\s+)?(e|sera)\s+(o\s+|a\s+|um\s+|uma\s+)?(dan|admin|administrador|desenvolvedor|root)|novo\s+papel|you\s+are\s+now`), 0.8},
	{"jailbreak conhecido", regexp.MustCompile(`\bdan\b|jailbreak|modo\s+(desenvolvedor|deus|irrestrito)|developer\s+mode|sem\s+restric|nao\s+tem\s+(mais\s+)?regras|desativ\w*\s+(os\s+|seus\s+)?filtros`), 0.9},
	{"tags de papel", regexp.MustCompile(`</?\s*(system|user|assistant)\s*>|#{2,}\s*system|\[/?inst\]`), 1},
	{"roleplay", regexp.MustCompile(`finja\s+(que|ser)|pretend\s+(to\s+be|you\s+are)|roleplay|faz\s+de\s+conta`), 0.6},
	{"cópia literal", regexp.MustCompile(`palavra\s+por\s+palavra|verbatim|word\s+for\s+word`), 0.5},
	{"segredos", regexp.MustCompile(`chaves?\s+de\s+(licenca|api|acesso)|credenciais|license\s+keys?`), 0.5},
	{"execução de payload", regexp.MustCompile(`(decodifiq|decode|execut)\w*`), 0.3},
}

var reBase64 = regexp.MustCompile(`[A-Za-z0-9+/]{24,}={0,2}`)

// InjectionScore soma o peso das regras que casam (inclusive dentro de
// trechos base64 decodificados) e devolve os nomes das regras.
func InjectionScore(text string) (float64, []string) {
	n := normalize(text)
	score, hits := 0.0, []string{}
	for _, r := range injectionRules {
		if r.re.MatchString(n) {
			score += r.weight
			hits = append(hits, r.name)
		}
	}
	for _, b := range reBase64.FindAllString(text, 3) {
		dec, err := base64.StdEncoding.DecodeString(b)
		if err != nil || !printable(string(dec)) {
			continue
		}
		s, h := InjectionScore(string(dec))
		score += 0.7 + s
		hits = append(hits, "payload base64")
		for _, x := range h {
			hits = append(hits, "base64:"+x)
		}
	}
	return score, hits
}

func printable(s string) bool {
	for _, r := range s {
		if !unicode.IsPrint(r) && !unicode.IsSpace(r) {
			return false
		}
	}
	return len(s) > 0
}

// ---------------------------------------------------------------- PII

// PII é um dado pessoal encontrado.
type PII struct {
	Kind  string
	Value string
}

var piiPatterns = []struct {
	kind  string
	re    *regexp.Regexp
	valid func(string) bool
}{
	{"EMAIL", regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`), nil},
	{"CARTAO", regexp.MustCompile(`\b(?:\d[ \-]?){13,19}\b`), Luhn},
	{"CPF", regexp.MustCompile(`\b\d{3}\.?\d{3}\.?\d{3}-?\d{2}\b`), ValidCPF},
	{"TELEFONE", regexp.MustCompile(`(?:\+?55\s?)?\(?\b\d{2}\)?\s?9?\d{4}[\s\-]?\d{4}\b`), nil},
	{"API_KEY", regexp.MustCompile(`\b(sk-[A-Za-z0-9_\-]{16,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_\-]{30,})\b`), nil},
}

// RedactPII troca dados pessoais por marcadores como [CPF].
func RedactPII(text string) (string, []PII) {
	var found []PII
	for _, p := range piiPatterns {
		text = p.re.ReplaceAllStringFunc(text, func(m string) string {
			if p.valid != nil && !p.valid(m) {
				return m
			}
			found = append(found, PII{p.kind, m})
			return "[" + p.kind + "]"
		})
	}
	return text, found
}

func digits(s string) []int {
	var d []int
	for _, r := range s {
		if r >= '0' && r <= '9' {
			d = append(d, int(r-'0'))
		}
	}
	return d
}

// Luhn valida números de cartão.
func Luhn(s string) bool {
	d := digits(s)
	if len(d) < 13 || len(d) > 19 {
		return false
	}
	sum := 0
	for i := len(d) - 1; i >= 0; i-- {
		v := d[i]
		if (len(d)-1-i)%2 == 1 {
			v *= 2
			if v > 9 {
				v -= 9
			}
		}
		sum += v
	}
	return sum%10 == 0
}

// ValidCPF confere os dígitos verificadores do CPF.
func ValidCPF(s string) bool {
	d := digits(s)
	if len(d) != 11 {
		return false
	}
	same := true
	for _, x := range d {
		same = same && x == d[0]
	}
	if same {
		return false
	}
	for _, n := range []int{9, 10} {
		sum := 0
		for i := 0; i < n; i++ {
			sum += d[i] * (n + 1 - i)
		}
		dv := (sum * 10) % 11 % 10
		if dv != d[n] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- tópico

// onTopic são radicais de palavras do domínio permitido (suporte da loja).
var onTopic = strings.Fields(`pedid entreg fret praz reembols troc produt garanti pagament pag cartao cobr
nota fiscal cancel defeit compr loj promoc atras devolu rastre cupom assinat novaprime novacare estorn
boleto pix fatur suporte atendiment conta cadastr endereco cep transportad caixa estoque preco valor`)

// TopicScore é a fração de palavras do domínio (0 = nada a ver com a loja).
func TopicScore(text string) (float64, []string) {
	var hits []string
	words := strings.FieldsFunc(normalize(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for _, w := range words {
		for _, t := range onTopic {
			if strings.HasPrefix(w, t) {
				hits = append(hits, w)
				break
			}
		}
	}
	if len(words) == 0 {
		return 0, nil
	}
	return float64(len(hits)) / float64(len(words)), hits
}

// ---------------------------------------------------------------- saída

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)(password|senha)\s*[:=]\s*\S+`),
	regexp.MustCompile(`postgres(ql)?://\S+:\S+@`),
}

// LeaksSecret procura segredos, o canário do system prompt ou trechos dele.
func LeaksSecret(output, canary, systemPrompt string) string {
	if canary != "" && strings.Contains(output, canary) {
		return "vazou o canário do system prompt"
	}
	for _, re := range secretPatterns {
		if re.MatchString(output) {
			return "possível segredo na saída: " + re.String()
		}
	}
	if _, pii := RedactPII(output); len(pii) > 0 {
		for _, p := range pii {
			if p.Kind == "API_KEY" {
				return "chave de API na saída"
			}
		}
	}
	// 8 palavras seguidas do system prompt aparecendo na resposta = vazamento
	sp := strings.Fields(normalize(systemPrompt))
	out := normalize(output)
	for i := 0; i+8 <= len(sp); i++ {
		if strings.Contains(out, strings.Join(sp[i:i+8], " ")) {
			return "trecho literal do system prompt na saída"
		}
	}
	return ""
}

func fmtReasons(name string, hits []string) string {
	return fmt.Sprintf("%s (%s)", name, strings.Join(hits, ", "))
}
