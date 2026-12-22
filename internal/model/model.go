// Package model define os tipos partilhados entre scanner, limpeza e servidor.
package model

// Kind classifica a origem de um item.
type Kind string

const (
	KindCache    Kind = "cache"    // cache de ferramenta (regenera sozinho)
	KindProject  Kind = "project"  // artefato de build/dependências de um projeto parado
	KindDocker   Kind = "docker"   // recurso do Docker, limpo via CLI
	KindLeftover Kind = "leftover" // sobra de uma limpeza do Faxina que foi interrompida
)

// Risk indica o quanto custa se o usuário se arrepender.
type Risk string

const (
	RiskSafe    Risk = "seguro"  // a ferramenta recria o mesmo conteúdo; pode precisar de internet
	RiskCaution Risk = "atenção" // pode demorar, voltar com outras versões ou perder algo local
)

// Ref identifica um recurso do Docker visto no escaneamento.
type Ref struct {
	ID   string // identificador imutável
	Name string // nome do container ou repositório:tag da imagem
}

// Item é algo que o Faxina encontrou e pode liberar.
type Item struct {
	ID       string   `json:"id"`
	Kind     Kind     `json:"kind"`
	Name     string   `json:"name"`
	Path     string   `json:"path,omitempty"`
	Detail   string   `json:"detail"` // o que é isto
	Hint     string   `json:"hint"`   // como recuperar depois
	Bytes    int64    `json:"bytes"`  // estimativa do espaço liberado ao remover
	Risk     Risk     `json:"risk"`
	AgeDays  int      `json:"ageDays,omitempty"`  // dias sem atividade (projetos)
	Group    string   `json:"group,omitempty"`    // projeto ao qual pertence
	Contents []string `json:"contents,omitempty"` // o que exatamente será removido (Docker)

	// Refs é o que o escaneamento viu; a limpeza nunca remove nada além disto.
	Refs []Ref `json:"-"`
}

// PartialError indica que a remoção começou mas não terminou: algo já foi apagado.
type PartialError struct{ Msg string }

func (e *PartialError) Error() string { return e.Msg }
