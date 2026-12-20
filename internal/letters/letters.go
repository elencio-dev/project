// Package letters gera o texto das mensagens de cobrança por estágio e idioma.
package letters

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/elencio-dev/project/internal/latepay"
)

// Lang é o idioma da carta.
type Lang string

const (
	PT Lang = "pt"
	EN Lang = "en"
)

// ParseLang valida o idioma pedido; devolve PT se desconhecido.
func ParseLang(s string) Lang {
	if Lang(strings.ToLower(s)) == EN {
		return EN
	}
	return PT
}

// Data são os dados que alimentam a mensagem.
type Data struct {
	SenderName    string
	ClientName    string
	InvoiceNumber string
	DueDate       string // já formatada (DD/MM/AAAA)
	DaysOverdue   int
	Principal     string // valores já formatados, ex.: "R$ 1.000,00"
	Multa         string
	Juros         string
	Total         string
	MultaRate     string // ex.: "2%"
	JurosRate     string // ex.: "1% ao mês"
	Stage         latepay.Stage
}

var funcs = template.FuncMap{}

var tpl = map[Lang]map[latepay.Stage]*template.Template{}

func init() {
	src := map[Lang]map[latepay.Stage]string{
		PT: {
			latepay.StageNotDue: `Assunto: Lembrete — fatura {{.InvoiceNumber}} vence em {{.DueDate}}

Olá, {{.ClientName}}!

Passando para lembrar que a fatura {{.InvoiceNumber}}, no valor de {{.Principal}}, vence em {{.DueDate}}.
Se o pagamento já estiver programado, pode desconsiderar esta mensagem.

Um abraço,
{{.SenderName}}`,
			latepay.StageFriendly: `Assunto: Fatura {{.InvoiceNumber}} — pagamento não identificado

Olá, {{.ClientName}}!

Sem querer incomodar: a fatura {{.InvoiceNumber}} ({{.Principal}}) venceu em {{.DueDate}} e ainda não identificamos o pagamento ({{.DaysOverdue}} dia(s) de atraso).
Você consegue me confirmar a previsão? Se já pagou, me envie o comprovante, por favor.

Um abraço,
{{.SenderName}}`,
			latepay.StageFirm: `Assunto: 2º aviso — fatura {{.InvoiceNumber}} em atraso há {{.DaysOverdue}} dias

Prezado(a) {{.ClientName}},

A fatura {{.InvoiceNumber}} ({{.Principal}}) está vencida desde {{.DueDate}}, há {{.DaysOverdue}} dias, e já enviamos um lembrete anterior.
Pedimos o pagamento em até 7 dias. Caso contrário, passaremos a cobrar a multa e os juros de mora previstos em contrato.

Atenciosamente,
{{.SenderName}}`,
			latepay.StageFormal: `Assunto: Notificação de cobrança — fatura {{.InvoiceNumber}}

Prezado(a) {{.ClientName}},

A fatura {{.InvoiceNumber}} está vencida desde {{.DueDate}} ({{.DaysOverdue}} dias). Conforme o combinado entre as partes, são devidos:

  Valor original ................ {{.Principal}}
  Multa moratória ({{.MultaRate}}) ...... {{.Multa}}
  Juros de mora ({{.JurosRate}}) ... {{.Juros}}
  ---------------------------------------
  Total atualizado .............. {{.Total}}

Solicitamos o pagamento integral em até 8 dias. Decorrido o prazo, reservamo-nos o direito de adotar as medidas cabíveis, incluindo protesto do título e cobrança judicial.

Os juros continuam a incidir até o pagamento efetivo.

{{.SenderName}}`,
		},
		EN: {
			latepay.StageNotDue: `Subject: Reminder — invoice {{.InvoiceNumber}} due on {{.DueDate}}

Hi {{.ClientName}},

Invoice {{.InvoiceNumber}} for {{.Principal}} is due on {{.DueDate}}.
If payment is already scheduled, please ignore this message.

Best regards,
{{.SenderName}}`,
			latepay.StageFriendly: `Subject: Invoice {{.InvoiceNumber}} — payment not received

Hi {{.ClientName}},

A quick note: invoice {{.InvoiceNumber}} ({{.Principal}}) was due on {{.DueDate}} and we have not yet received payment ({{.DaysOverdue}} day(s) overdue).
Could you let us know when to expect it? If you have already paid, please send the proof of payment.

Best regards,
{{.SenderName}}`,
			latepay.StageFirm: `Subject: Second notice — invoice {{.InvoiceNumber}} is {{.DaysOverdue}} days overdue

Dear {{.ClientName}},

Invoice {{.InvoiceNumber}} ({{.Principal}}) has been overdue since {{.DueDate}} ({{.DaysOverdue}} days) and we already sent a previous reminder.
Please pay within 7 days. Otherwise we will charge the late fee and default interest provided for in the contract.

Best regards,
{{.SenderName}}`,
			latepay.StageFormal: `Subject: Payment demand — invoice {{.InvoiceNumber}}

Dear {{.ClientName}},

Invoice {{.InvoiceNumber}} has been overdue since {{.DueDate}} ({{.DaysOverdue}} days). As agreed between the parties, the following is due:

  Original amount ..................... {{.Principal}}
  Late fee ({{.MultaRate}}) ................... {{.Multa}}
  Default interest ({{.JurosRate}}) ... {{.Juros}}
  ---------------------------------------
  Total due ........................... {{.Total}}

Please pay in full within 8 days. Failing that, we reserve the right to take the appropriate legal measures without further notice.

Interest continues to accrue until payment is made.

{{.SenderName}}`,
		},
	}
	for lang, stages := range src {
		tpl[lang] = map[latepay.Stage]*template.Template{}
		for st, s := range stages {
			tpl[lang][st] = template.Must(template.New(string(lang) + st.String()).Funcs(funcs).Parse(s))
		}
	}
}

// Render devolve o texto da carta para o estágio de d.
func Render(lang Lang, d Data) (string, error) {
	t, ok := tpl[lang][d.Stage]
	if !ok {
		return "", fmt.Errorf("letters: sem modelo para %s/%s", lang, d.Stage)
	}
	var b bytes.Buffer
	if err := t.Execute(&b, d); err != nil {
		return "", err
	}
	return b.String(), nil
}
