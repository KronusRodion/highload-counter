package repository

import (
	"context"
	domain "highloadCounter/internal/config"
	"log"
	"sync"
	"time"

	redis "github.com/redis/go-redis/v9"
)

type RedisClient struct {
    Conn        *redis.Client
    mu          *sync.Mutex
    pipeline    redis.Pipeliner
    
    batchSize   int64
    commands    int
    timeout     time.Duration
}

func NewRedisClient(cfg *domain.Config) *RedisClient {
	conn := redis.NewClient(&redis.Options{
        Addr:           cfg.RedisConfig.URL,
        Password:       cfg.RedisConfig.Password, // no password set
        DB:             cfg.RedisConfig.DB,  // use default DB
    })

    var mu sync.Mutex

    return &RedisClient{
        Conn: conn,
        batchSize: 1000,
        mu: &mu,
        pipeline: conn.Pipeline(),
        timeout: time.Duration(cfg.RedisConfig.Timeout) * time.Second,
        commands: 0,
    }
}


func (rc *RedisClient) Increment (ctx context.Context,key string) {
    rc.mu.Lock()

    rc.pipeline.Incr(ctx, key)
    rc.commands++
    rc.mu.Unlock()

    if rc.commands >= int(rc.batchSize) {
        go rc.flush()
    }
}

func (rc *RedisClient) flush () {
    rc.mu.Lock()

    if rc.commands == 0 {
        rc.mu.Unlock()
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), rc.timeout)
    defer cancel()

    _, err := rc.pipeline.Exec(ctx)
    if err != nil {
        log.Println("Ошибка исполнения команд: ", err)
    }

    rc.commands = 0
    rc.pipeline = rc.Conn.Pipeline()
    rc.mu.Unlock()
}


func (rc *RedisClient) SetTickerFlush()  {

    ticker := time.NewTicker(50 * time.Millisecond)
    defer ticker.Stop()

    for range ticker.C {
        go rc.flush()
    }

    log.Panicln("Тикек остановлен!")
}

func (rc *RedisClient) GetCountertValue (ctx context.Context,key string) (int64, error) {
    val := rc.Conn.Get(ctx, key)

    if err := val.Err(); err != nil {
        return -1, err
    }

    return val.Int64()
}