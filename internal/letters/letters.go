// Package letters gera o texto das cartas de cobrança por estágio e idioma.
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

// Data são os dados que alimentam a carta.
type Data struct {
	SenderName    string
	ClientName    string
	InvoiceNumber string
	DueDate       string // já formatada (AAAA-MM-DD)
	DaysOverdue   int
	Principal     string // valores já formatados, ex.: "1000,00 EUR"
	Interest      string
	Compensation  string
	Total         string
	AnnualRate    string // ex.: "10,65%"
	Stage         latepay.Stage
}

var funcs = template.FuncMap{}

var tpl = map[Lang]map[latepay.Stage]*template.Template{}

func init() {
	src := map[Lang]map[latepay.Stage]string{
		PT: {
			latepay.StageNotDue: `Assunto: Lembrete — fatura {{.InvoiceNumber}} vence em {{.DueDate}}

Olá {{.ClientName}},

A fatura {{.InvoiceNumber}}, no valor de {{.Principal}}, vence em {{.DueDate}}.
Se já tiver programado o pagamento, ignore esta mensagem.

Cumprimentos,
{{.SenderName}}`,
			latepay.StageFriendly: `Assunto: Fatura {{.InvoiceNumber}} — pagamento em falta

Olá {{.ClientName}},

Sem querer incomodar: a fatura {{.InvoiceNumber}} ({{.Principal}}) venceu a {{.DueDate}} e ainda não identificámos o pagamento ({{.DaysOverdue}} dia(s) de atraso).
Poderá confirmar quando está previsto? Se já pagou, agradecemos que nos envie o comprovativo.

Cumprimentos,
{{.SenderName}}`,
			latepay.StageFirm: `Assunto: 2.º aviso — fatura {{.InvoiceNumber}} em atraso há {{.DaysOverdue}} dias

Exmo(a). {{.ClientName}},

A fatura {{.InvoiceNumber}} ({{.Principal}}) está vencida desde {{.DueDate}}, há {{.DaysOverdue}} dias, e já enviámos um lembrete anterior.
Pedimos o pagamento nos próximos 7 dias. Caso contrário, passaremos a exigir os juros de mora e a indemnização previstos na lei para transações comerciais.

Cumprimentos,
{{.SenderName}}`,
			latepay.StageFormal: `Assunto: Interpelação formal — fatura {{.InvoiceNumber}}

Exmo(a). {{.ClientName}},

A fatura {{.InvoiceNumber}} está vencida desde {{.DueDate}} ({{.DaysOverdue}} dias). Nos termos da Diretiva 2011/7/UE e da legislação nacional que a transpõe, são devidos:

  Capital em dívida ............. {{.Principal}}
  Juros de mora ({{.AnnualRate}} ao ano) ... {{.Interest}}
  Indemnização por custos de cobrança ... {{.Compensation}}
  ---------------------------------------
  Total a pagar ................. {{.Total}}

Solicitamos o pagamento integral no prazo de 8 dias. Findo o prazo, reservamo-nos o direito de recorrer aos meios legais, incluindo a injunção, sem aviso adicional.

Os juros continuam a vencer-se até ao pagamento efetivo.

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
Could you let us know when to expect it? If you have already paid, please send the remittance advice.

Best regards,
{{.SenderName}}`,
			latepay.StageFirm: `Subject: Second notice — invoice {{.InvoiceNumber}} is {{.DaysOverdue}} days overdue

Dear {{.ClientName}},

Invoice {{.InvoiceNumber}} ({{.Principal}}) has been overdue since {{.DueDate}} ({{.DaysOverdue}} days) and we already sent a previous reminder.
Please pay within 7 days. Otherwise we will claim statutory late-payment interest and compensation for commercial transactions.

Best regards,
{{.SenderName}}`,
			latepay.StageFormal: `Subject: Formal demand — invoice {{.InvoiceNumber}}

Dear {{.ClientName}},

Invoice {{.InvoiceNumber}} has been overdue since {{.DueDate}} ({{.DaysOverdue}} days). Under Directive 2011/7/EU and the national law implementing it, the following is due:

  Outstanding principal ............... {{.Principal}}
  Late-payment interest ({{.AnnualRate}} p.a.) ... {{.Interest}}
  Fixed recovery-cost compensation .... {{.Compensation}}
  ---------------------------------------
  Total due ........................... {{.Total}}

Please pay in full within 8 days. Failing that, we reserve the right to pursue legal remedies without further notice.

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
