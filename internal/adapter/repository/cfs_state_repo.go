package repository

import (
	"context"
	"database/sql"
	"fmt"

	"idac-haruka-bot/internal/config"
	"idac-haruka-bot/internal/domain/entity"
	"idac-haruka-bot/internal/domain/port"
	"idac-haruka-bot/pkg/logger"
)

type CfsStateRepo struct {
	DB        *sql.DB
	tableName string
}

func NewCfsStateRepository(db *sql.DB, tables config.DatabaseTablesConfig) port.CfsStateRepository {
	return &CfsStateRepo{DB: db, tableName: quoteIdent(tables.CfsState)}
}

func (r *CfsStateRepo) GetLatestCfsState(ctx context.Context) (*entity.CfsState, error) {
	query := fmt.Sprintf(`SELECT id FROM %s ORDER BY created_at DESC LIMIT 1;`, r.tableName)
	row := r.DB.QueryRowContext(ctx, query)

	var cfsState entity.CfsState
	err := row.Scan(&cfsState.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found is not an error
		}
		logger.Error(ctx, "failed to get latest cfs state", err)
		return nil, err
	}
	return &cfsState, nil
}

func (r *CfsStateRepo) CreateCfsState(ctx context.Context, discordID, content string) (int64, error) {
	// Let the database automatically generate the next `id` using SERIAL,
	// and then immediately return that new `id` back to us.
	query := fmt.Sprintf(`
		INSERT INTO %s (discord_id, content, created_at)
		VALUES ($1, $2, NOW())
		RETURNING id;
	`, r.tableName)
	var newID int64
	err := r.DB.QueryRowContext(ctx, query, discordID, content).Scan(&newID)

	return newID, err
}
