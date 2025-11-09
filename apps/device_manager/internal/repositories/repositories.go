package repositories

import (
	"context"
	"device_manager/internal/models"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lib/pq"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SaveUser(casID int) (int, error) {
	query := `INSERT INTO users (cas_id) VALUES ($1) RETURNING id`
	var id int
	err := r.db.QueryRow(context.Background(), query, casID).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return id, nil
		}
		return id, err
	}
	return id, nil
}

func (r *Repository) InsertHouse(h models.House) (models.House, error) {
	row := r.db.QueryRow(context.Background(),
		"INSERT INTO houses (name, user_cas_id) VALUES ($1, $2) RETURNING id, name, user_cas_id",
		h.Name, h.UserCasID)
	var house models.House
	err := row.Scan(&house.ID, &house.Name, &house.UserCasID)
	return house, err
}

func (r *Repository) ListHousesByUserCasID(casID int) ([]models.House, error) {
	rows, err := r.db.Query(context.Background(),
		"SELECT id, name, user_cas_id FROM houses WHERE user_cas_id = $1", casID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	houses := []models.House{}
	for rows.Next() {
		var h models.House
		if err := rows.Scan(&h.ID, &h.Name, &h.UserCasID); err != nil {
			return nil, err
		}
		houses = append(houses, h)
	}
	return houses, nil
}

func (r *Repository) InsertDeviceType(dt models.DeviceType) (models.DeviceType, error) {
	var id int

	err := r.db.QueryRow(context.Background(),
		"INSERT INTO device_types (name, legacy, telemetry_types) VALUES ($1, $2, $3) RETURNING id",
		dt.Name, dt.Legacy, pq.Array(dt.TelemetryTypes)).Scan(&id)
	if err != nil {
		return models.DeviceType{}, err
	}
	dt.ID = id
	return dt, nil
}

func (r *Repository) InsertDevice(d models.Device) (models.Device, error) {
	row := r.db.QueryRow(context.Background(),
		`INSERT INTO devices (name, serial_number, house_id, type_id, active)
		VALUES ($1, $2, $3, $4, $5) RETURNING id, name, serial_number, house_id, type_id, active`,
		d.Name, d.SerialNumber, d.HouseID, d.TypeID, d.Active)
	var dev models.Device
	err := row.Scan(&dev.ID, &dev.Name, &dev.SerialNumber, &dev.HouseID, &dev.TypeID, &dev.Active)
	return dev, err
}

func (r *Repository) GetDevicesByUserCasID(casID int) ([]models.Device, error) {
	houses, err := r.ListHousesByUserCasID(casID)
	if err != nil {
		return nil, err
	}
	if len(houses) == 0 {
		return []models.Device{}, nil
	}
	// Вытаскиваем id домов
	houseIds := make([]string, len(houses))
	for i, h := range houses {
		houseIds[i] = strconv.Itoa(h.ID)
	}
	idsList := strings.Join(houseIds, ",")
	rows, err := r.db.Query(context.Background(),
		fmt.Sprintf("SELECT id, name, serial_number, house_id, type_id, active FROM devices WHERE house_id IN (%s)", idsList))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	devices := []models.Device{}
	for rows.Next() {
		var d models.Device
		if err := rows.Scan(&d.ID, &d.Name, &d.SerialNumber, &d.HouseID, &d.TypeID, &d.Active); err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, nil
}

func (r *Repository) GetDeviceTypeByID(id int) (models.DeviceType, error) {
	row := r.db.QueryRow(context.Background(),
		"SELECT id, name, legacy, telemetry_types FROM device_types WHERE id = $1", id)
	var d models.DeviceType
	// var tt string
	// err := row.Scan(&d.ID, &d.Name, &d.Legacy, &tt)
	err := row.Scan(&d.ID, &d.Name, &d.Legacy, &d.TelemetryTypes)
	if err != nil {
		return d, err
	}
	// d.TelemetryTypes = strings.Split(strings.Trim(tt, "{}"), ",")
	return d, nil
}

func (r *Repository) GetDeviceByID(id int) (models.Device, error) {
	row := r.db.QueryRow(context.Background(),
		"SELECT id, name, serial_number, house_id, type_id, active FROM devices WHERE id = $1", id)
	var d models.Device
	err := row.Scan(&d.ID, &d.Name, &d.SerialNumber, &d.HouseID, &d.TypeID, &d.Active)
	return d, err
}

func (r *Repository) GetHouseByID(id int) (models.House, error) {
	row := r.db.QueryRow(context.Background(),
		"SELECT id, name, user_cas_id FROM houses WHERE id = $1", id)
	var h models.House
	err := row.Scan(&h.ID, &h.Name, &h.UserCasID)
	return h, err
}
