package services

import (
	"context"
	"fmt"
	"notification/internal/clients"
	"notification/internal/models"
	"notification/internal/repositories"
	"strings"

	"github.com/google/uuid"
)

type Services struct {
	repo     *repositories.Repository
	personCl *clients.PersonClient
	emailCl  *clients.EmailClient
}

func NewServices(r *repositories.Repository, p *clients.PersonClient, e *clients.EmailClient) *Services {
	return &Services{repo: r, personCl: p, emailCl: e}
}

func (s *Services) CreateTemplate(ctx context.Context, t models.Template) (models.Template, error) {
	return s.repo.CreateTemplate(ctx, t)
}

func (s *Services) CreateDelivery(ctx context.Context, d models.Delivery) (models.Delivery, error) {
	email, err := s.personCl.GetEmail(d.UserCASID)
	if err != nil {
		return d, err
	}

	tpl, err := s.repo.GetTemplateByName(ctx, d.TemplateName)
	if err != nil {
		return d, err
	}

	d.UUID = uuid.NewString()
	createdDelivery, err := s.repo.CreateDelivery(ctx, d, tpl.ID)
	if err != nil {
		return d, err
	}

	messageText := tpl.Text
	for _, param := range tpl.Params {
		val, ok := d.ParamsValues[param]
		if !ok {
			val = ""
		}
		messageText = strings.ReplaceAll(messageText, fmt.Sprintf("{{%s}}", param), val)
	}

	extID, err := s.emailCl.SendEmail(email, messageText)
	if err != nil {
		return d, err
	}

	createdDelivery.ExternalID = extID
	err = s.repo.UpdateDeliveryExternalID(ctx, createdDelivery.UUID, extID)
	if err != nil {
		return d, err
	}

	createdDelivery.ExternalID = extID
	return createdDelivery, nil
}
