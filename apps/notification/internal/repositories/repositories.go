package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"notification/internal/models"

	"github.com/lib/pq"
)

type Repository struct {
	db *sql.DB
}

func NewRepositories(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTemplate(ctx context.Context, t models.Template) (models.Template, error) {
	var id int64

	err := r.db.QueryRowContext(ctx, "INSERT INTO templates (name, text, params) VALUES ($1, $2, $3) RETURNING id",
		t.Name, t.Text, pq.Array(t.Params)).Scan(&id)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" { // unique_violation
			return models.Template{}, errors.New("template exists")
		}
		return models.Template{}, err
	}
	t.ID = id
	return t, nil
}

func (r *Repository) CreateDelivery(ctx context.Context, d models.Delivery, template_id int64) (models.Delivery, error) {
	paramsJSON, err := json.Marshal(d.ParamsValues)
	if err != nil {
		return d, err
	}

	_, err = r.db.ExecContext(ctx, "INSERT INTO deliveries (uuid, template_id, user_cas_id, external_id, params_values) VALUES ($1, $2, $3, $4, $5)",
		d.UUID, template_id, d.UserCASID, d.ExternalID, paramsJSON)
	if err != nil {
		return d, err
	}
	return d, nil
}

func (r *Repository) UpdateDeliveryExternalID(ctx context.Context, uuid string, externalID string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE deliveries SET external_id=$1 WHERE uuid=$2", externalID, uuid)
	return err
}

func (r *Repository) GetTemplateByName(ctx context.Context, name string) (models.Template, error) {
	var t models.Template
	err := r.db.QueryRowContext(ctx, "SELECT id, name, text, params FROM templates WHERE name=$1", name).
		Scan(&t.ID, &t.Name, &t.Text, pq.Array(&t.Params))
	return t, err
}
