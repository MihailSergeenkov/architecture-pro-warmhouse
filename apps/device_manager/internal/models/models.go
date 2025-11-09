package models

type User struct {
	ID         int    `json:"id"`
	CasID      int    `json:"cas_id"`
	UUID       string `json:"uuid,omitempty"`
	Email      string `json:"email,omitempty"`
	FirstName  string `json:"first_name,omitempty"`
	LastName   string `json:"last_name,omitempty"`
	MiddleName string `json:"middle_name,omitempty"`
}

type House struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	UserCasID int    `json:"user_cas_id"`
}

type DeviceType struct {
	ID             int      `json:"id"`
	Name           string   `json:"name"`
	Legacy         bool     `json:"legacy"`
	TelemetryTypes []string `json:"telemetry_types"`
}

type Device struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	SerialNumber string `json:"serial_number"`
	HouseID      int    `json:"house_id"`
	TypeID       int    `json:"type_id"`
	Active       bool   `json:"active"`
	Telemetry    any    `json:"telemetry,omitempty"`
}
