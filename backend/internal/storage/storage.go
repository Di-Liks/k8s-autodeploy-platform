package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Storage struct {
	DB    *pgxpool.Pool
	MinIO *minio.Client
}

func New(ctx context.Context, databaseURL, minioEndpoint, minioUser, minioPassword string, minioSecure bool) (*Storage, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("postgres pool: %w", err)
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	client, err := minio.New(minioEndpoint, &minio.Options{Creds: credentials.NewStaticV4(minioUser, minioPassword, ""), Secure: minioSecure})
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("minio client: %w", err)
	}
	return &Storage{DB: pool, MinIO: client}, nil
}

func (s *Storage) Close() {
	if s != nil && s.DB != nil {
		s.DB.Close()
	}
}

func (s *Storage) Health(ctx context.Context) map[string]string {
	result := map[string]string{"postgres": "ok", "minio": "ok"}
	if err := s.DB.Ping(ctx); err != nil {
		result["postgres"] = err.Error()
	}
	if _, err := s.MinIO.ListBuckets(ctx); err != nil {
		result["minio"] = err.Error()
	}
	return result
}

type Repository struct {
	ID, Name, URL, Provider, DefaultBranch string
	CreatedAt, UpdatedAt                   time.Time
}
type Pipeline struct {
	ID, RepositoryID, CommitSHA, Branch, Status string
	Attempt                                     int
	ArtifactKey                                 *string
	CreatedAt                                   time.Time
}

func (s *Storage) CreateRepository(ctx context.Context, r Repository) (Repository, error) {
	err := s.DB.QueryRow(ctx, `INSERT INTO repositories (name,url,provider,default_branch) VALUES ($1,$2,$3,$4) RETURNING id,created_at,updated_at`, r.Name, r.URL, r.Provider, r.DefaultBranch).Scan(&r.ID, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

func (s *Storage) GetRepository(ctx context.Context, id string) (Repository, error) {
	var r Repository
	err := s.DB.QueryRow(ctx, `SELECT id,name,url,provider,default_branch,created_at,updated_at FROM repositories WHERE id=$1`, id).Scan(&r.ID, &r.Name, &r.URL, &r.Provider, &r.DefaultBranch, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

func (s *Storage) DeleteRepository(ctx context.Context, id string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM repositories WHERE id=$1`, id)
	return err
}

func (s *Storage) CreatePipeline(ctx context.Context, p Pipeline) (Pipeline, error) {
	err := s.DB.QueryRow(ctx, `INSERT INTO pipelines (repository_id,commit_sha,branch,status,attempt,artifact_key) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,created_at`, p.RepositoryID, p.CommitSHA, p.Branch, p.Status, p.Attempt, p.ArtifactKey).Scan(&p.ID, &p.CreatedAt)
	return p, err
}

func (s *Storage) GetPipeline(ctx context.Context, id string) (Pipeline, error) {
	var p Pipeline
	err := s.DB.QueryRow(ctx, `SELECT id,repository_id,commit_sha,branch,status,attempt,artifact_key,created_at FROM pipelines WHERE id=$1`, id).Scan(&p.ID, &p.RepositoryID, &p.CommitSHA, &p.Branch, &p.Status, &p.Attempt, &p.ArtifactKey, &p.CreatedAt)
	return p, err
}

func (s *Storage) UpdatePipelineStatus(ctx context.Context, id, status string) error {
	_, err := s.DB.Exec(ctx, `UPDATE pipelines SET status=$2, finished_at=CASE WHEN $2 IN ('succeeded','failed','cancelled') THEN now() ELSE finished_at END WHERE id=$1`, id, status)
	return err
}

func (s *Storage) DeletePipeline(ctx context.Context, id string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM pipelines WHERE id=$1`, id)
	return err
}

func (s *Storage) Audit(ctx context.Context, actor, entityType, entityID, correlationID string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(ctx, `INSERT INTO audit_events (actor,entity_type,entity_id,payload_json,correlation_id) VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5)`, actor, entityType, entityID, b, correlationID)
	return err
}
