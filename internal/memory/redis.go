package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
	"multi-agent/pkg/models"

	"github.com/go-redis/redis/v8"
)

type RedisClient struct {
	client *redis.Client
	ctx    context.Context
	ttl    time.Duration
}

// NewRedisClient cria uma nova instância do cliente Redis
func NewRedisClient() (*RedisClient, error) {
	addr := getEnv("REDIS_ADDR", "localhost:6379")
	password := getEnv("REDIS_PASSWORD", "")
	dbStr := getEnv("REDIS_DB", "0")
	ttlStr := getEnv("REDIS_TTL", "3600") // 1 hora padrão
	
	db, err := strconv.Atoi(dbStr)
	if err != nil {
		db = 0
	}
	
	ttlSeconds, err := strconv.Atoi(ttlStr)
	if err != nil {
		ttlSeconds = 3600
	}
	
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	
	ctx := context.Background()
	
	// Testar conexão
	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}
	
	return &RedisClient{
		client: rdb,
		ctx:    ctx,
		ttl:    time.Duration(ttlSeconds) * time.Second,
	}, nil
}

// GetConversationContext obtém o contexto de conversa de um usuário
func (r *RedisClient) GetConversationContext(userID string) (*models.ConversationContext, error) {
	key := fmt.Sprintf("conversation:%s", userID)
	
	val, err := r.client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		// Contexto não existe, criar novo
		return &models.ConversationContext{
			UserID:    userID,
			Messages:  []models.Message{},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to get conversation context: %w", err)
	}
	
	var context models.ConversationContext
	if err := json.Unmarshal([]byte(val), &context); err != nil {
		return nil, fmt.Errorf("failed to unmarshal conversation context: %w", err)
	}
	
	return &context, nil
}

// SaveConversationContext salva o contexto de conversa de um usuário
func (r *RedisClient) SaveConversationContext(context *models.ConversationContext) error {
	key := fmt.Sprintf("conversation:%s", context.UserID)
	
	context.UpdatedAt = time.Now()
	
	data, err := json.Marshal(context)
	if err != nil {
		return fmt.Errorf("failed to marshal conversation context: %w", err)
	}
	
	err = r.client.Set(r.ctx, key, data, r.ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to save conversation context: %w", err)
	}
	
	return nil
}

// AddMessage adiciona uma mensagem ao contexto de conversa
func (r *RedisClient) AddMessage(userID string, message models.Message) error {
	context, err := r.GetConversationContext(userID)
	if err != nil {
		return err
	}
	
	// Limitar número de mensagens no contexto (ex: últimas 20)
	maxMessages := 20
	if len(context.Messages) >= maxMessages {
		// Remove mensagens mais antigas
		context.Messages = context.Messages[len(context.Messages)-maxMessages+1:]
	}
	
	message.Timestamp = time.Now()
	context.Messages = append(context.Messages, message)
	
	return r.SaveConversationContext(context)
}

// UpdateLastIntent atualiza a última intenção do usuário
func (r *RedisClient) UpdateLastIntent(userID, intent string) error {
	context, err := r.GetConversationContext(userID)
	if err != nil {
		return err
	}
	
	context.LastIntent = intent
	
	return r.SaveConversationContext(context)
}

// ClearConversationContext limpa o contexto de conversa de um usuário
func (r *RedisClient) ClearConversationContext(userID string) error {
	key := fmt.Sprintf("conversation:%s", userID)
	
	err := r.client.Del(r.ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to clear conversation context: %w", err)
	}
	
	return nil
}

// GetUserSessions obtém todas as sessões ativas
func (r *RedisClient) GetUserSessions() ([]string, error) {
	pattern := "conversation:*"
	
	keys, err := r.client.Keys(r.ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user sessions: %w", err)
	}
	
	var userIDs []string
	for _, key := range keys {
		// Extrair userID da chave
		if len(key) > 13 { // "conversation:" = 13 chars
			userIDs = append(userIDs, key[13:])
		}
	}
	
	return userIDs, nil
}

// SetCache armazena dados em cache com TTL
func (r *RedisClient) SetCache(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal cache data: %w", err)
	}
	
	err = r.client.Set(r.ctx, key, data, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}
	
	return nil
}

// GetCache obtém dados do cache
func (r *RedisClient) GetCache(key string, dest interface{}) error {
	val, err := r.client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return fmt.Errorf("cache key not found")
	} else if err != nil {
		return fmt.Errorf("failed to get cache: %w", err)
	}
	
	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return fmt.Errorf("failed to unmarshal cache data: %w", err)
	}
	
	return nil
}

// HealthCheck verifica se o Redis está funcionando
func (r *RedisClient) HealthCheck() error {
	_, err := r.client.Ping(r.ctx).Result()
	if err != nil {
		return fmt.Errorf("redis health check failed: %w", err)
	}
	
	return nil
}

// Close fecha a conexão com Redis
func (r *RedisClient) Close() error {
	return r.client.Close()
}

// GetStats retorna estatísticas do Redis
func (r *RedisClient) GetStats() (map[string]interface{}, error) {
	info, err := r.client.Info(r.ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get redis info: %w", err)
	}
	
	// Contar chaves de conversação
	conversationKeys, err := r.client.Keys(r.ctx, "conversation:*").Result()
	if err != nil {
		conversationKeys = []string{} // Não falhar por conta disso
	}
	
	return map[string]interface{}{
		"active_conversations": len(conversationKeys),
		"ttl_seconds":         r.ttl.Seconds(),
		"redis_info":          info,
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}