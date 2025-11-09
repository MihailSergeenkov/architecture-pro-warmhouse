package models

type Template struct {
	ID     int64    `json:"id"`
	Name   string   `json:"name"`
	Text   string   `json:"text"`
	Params []string `json:"params"`
}

type Delivery struct {
	UUID         string            `json:"uuid"`
	TemplateName string            `json:"template_name"`
	UserCASID    int64             `json:"user_cas_id"`
	ExternalID   string            `json:"external_id"`
	ParamsValues map[string]string `json:"params_values"`
}
