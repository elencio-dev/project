// Package model define os tipos partilhados entre scanner, limpeza e servidor.
package model

// Kind classifica a origem de um item.
type Kind string

const (
	KindCache   Kind = "cache"   // cache de ferramenta (regenera sozinho)
	KindProject Kind = "project" // artefato de build/dependências de um projeto parado
	KindDocker  Kind = "docker"  // recurso do Docker, limpo via CLI
)

// Risk indica o quanto custa se o usuário se arrepender.
type Risk string

const (
	RiskSafe    Risk = "seguro"  // regenera sozinho, sem rede nem demora relevante
	RiskCaution Risk = "atenção" // regenera, mas precisa de rede/tempo ou pode perder algo local
)

// Item é algo que o Faxina encontrou e pode liberar.
type Item struct {
	ID      string `json:"id"`
	Kind    Kind   `json:"kind"`
	Name    string `json:"name"`
	Path    string `json:"path,omitempty"`
	Detail  string `json:"detail"` // o que é isto
	Hint    string `json:"hint"`   // como recuperar depois
	Bytes   int64  `json:"bytes"`  // espaço em disco liberado ao remover
	Risk    Risk   `json:"risk"`
	AgeDays int    `json:"ageDays,omitempty"` // dias sem atividade (projetos)
	Group   string `json:"group,omitempty"`   // projeto ao qual pertence
}
