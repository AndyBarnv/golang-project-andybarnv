package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/AndyBarnv/golang-project-andybarnv/internal/domain"
	goredis "github.com/redis/go-redis/v9"
)

const (
	indexPrefix = "idx:"
	cachePrefix = "cache:search:"
	cacheTTL    = 3600 * time.Second
)

func NewClient(ctx context.Context, addr string) (*goredis.Client, error) {
	rdb := goredis.NewClient(&goredis.Options{Addr: addr})

	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		return nil, fmt.Errorf("ping redis client: %w", err)
	}

	return rdb, nil
}

type Repository struct {
	redisClient *goredis.Client
}

func NewRepository(rdb *goredis.Client) *Repository {
	return &Repository{redisClient: rdb}
}

func (r *Repository) RebuildIndex(ctx context.Context, movies []domain.Movie) error {
	if err := r.deleteByPattern(ctx, indexPrefix+"*"); err != nil {
		return fmt.Errorf("clear old index: %w", err)
	}

	if err := r.deleteByPattern(ctx, cachePrefix+"*"); err != nil {
		return fmt.Errorf("clear old cache: %w", err)
	}

	if len(movies) == 0 {
		return nil
	}

	index := make(map[string][]int)
	for _, m := range movies {
		words := tokenize(m.Title + " " + m.Director)
		for _, w := range words {
			index[w] = append(index[w], m.ID)
		}
	}

	pipe := r.redisClient.Pipeline()
	for word, ids := range index {
		members := make([]any, len(ids))
		for i, id := range ids {
			members[i] = strconv.Itoa(id)
		}
		pipe.SAdd(ctx, indexPrefix+word, members...)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("exec index pipeline: %w", err)
	}

	return nil
}

func (r *Repository) SearchIDs(ctx context.Context, query string) ([]int, error) {
	words := tokenize(query)
	if len(words) == 0 {
		return []int{}, nil
	}

	keys := make([]string, len(words))
	for i, w := range words {
		keys[i] = indexPrefix + w
	}

	rawIDs, err := r.redisClient.SInter(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("redis sinter: %w", err)
	}

	ids := make([]int, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id, err := strconv.Atoi(raw)
		if err != nil {
			return nil, fmt.Errorf("parse movie id %q: %w", raw, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func (r *Repository) GetCachedQuery(ctx context.Context, query string) ([]domain.Movie, bool, error) {
	key := cacheKey(query)
	val, err := r.redisClient.Get(ctx, key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("redis get cache: %w", err)
	}

	var moviesDTO []movieDTO
	if err := json.Unmarshal(val, &moviesDTO); err != nil {
		return nil, false, fmt.Errorf("unmarshal cached movies: %w", err)
	}

	result := make([]domain.Movie, len(moviesDTO))
	for i, m := range moviesDTO {
		result[i] = m.toDomain()
	}

	return result, true, nil
}

func (r *Repository) SetCachedQuery(ctx context.Context, query string, movies []domain.Movie) error {
	key := cacheKey(query)
	moviesDTO := make([]movieDTO, len(movies))
	for i, m := range movies {
		moviesDTO[i] = toDTO(m)
	}

	data, err := json.Marshal(moviesDTO)
	if err != nil {
		return fmt.Errorf("marshal movies for cache: %w", err)
	}

	if err = r.redisClient.Set(ctx, key, data, cacheTTL).Err(); err != nil {
		return fmt.Errorf("redis set cache: %w", err)
	}

	return nil
}

func (r *Repository) deleteByPattern(ctx context.Context, pattern string) error {
	var cursor uint64
	for {
		keys, nextCursor, err := r.redisClient.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := r.redisClient.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

func tokenize(text string) []string {
	text = strings.ToLower(text)
	tokens := strings.FieldsFunc(text, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r))
	})

	seen := make(map[string]struct{}, len(tokens))
	result := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if _, exists := seen[token]; !exists {
			seen[token] = struct{}{}
			result = append(result, token)
		}
	}

	return result
}

func cacheKey(query string) string {
	normalized := strings.ToLower(strings.TrimSpace(query))
	return cachePrefix + normalized
}

type movieDTO struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Director string `json:"director"`
}

func (dto movieDTO) toDomain() domain.Movie {
	return domain.Movie{
		ID:       dto.ID,
		Title:    dto.Title,
		Year:     dto.Year,
		Director: dto.Director,
	}
}

func toDTO(movie domain.Movie) movieDTO {
	return movieDTO{
		ID:       movie.ID,
		Title:    movie.Title,
		Year:     movie.Year,
		Director: movie.Director,
	}
}
