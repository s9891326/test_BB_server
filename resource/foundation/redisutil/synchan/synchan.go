package synchan

import (
	"bytes"
	"context"
	"encoding/gob"
	"foundation"
	"time"

	"github.com/redis/go-redis/v9"
)

type Chan[T any] struct {
	Topic    string
	Do       func(T) error
	DB       *redis.Client
	Logger   ILogger
	CacheKey func(T) string
}

func NewSyncChan[T any](topic string, do func(T) error, db *redis.Client, logger ILogger) Chan[T] {
	gob.Register(new(T))
	return Chan[T]{
		Topic:  topic,
		Do:     do,
		DB:     db,
		Logger: logger,
	}
}

func NewSyncCatchChan[T any](topic string, do func(T) error, db *redis.Client, logger ILogger, cacheKey func(T) string) Chan[T] {
	gob.Register(new(T))
	return Chan[T]{
		Topic:    topic,
		Do:       do,
		DB:       db,
		Logger:   logger,
		CacheKey: cacheKey,
	}
}

// ChanReceive replaceDo is option , if nil , Chan.Do()
func (c Chan[T]) ChanReceive(replaceDo func(T) error) {
	subChan := c.DB.Subscribe(context.Background(), c.Topic).Channel()
	if replaceDo != nil {
		c.Do = replaceDo
	}
	go func() {
		for {
			msg, keep := <-subChan
			if !keep {
				c.Logger.Info("ChanReceive Close", "topic", c.Topic, "time", time.Now())
				return
			}

			payloadBody := new(T)
			err := gob.NewDecoder(bytes.NewBufferString(msg.Payload)).Decode(payloadBody)
			if err != nil {
				c.Logger.Error("ChanReceive error (err := gob.NewDecoder(bytes.NewBufferString(msg.Payload))) fail,maybe Collision topic", "err", err.Error())
				continue
			}
			err = c.Do(*payloadBody)
			if err != nil {
				c.Logger.Error("ChanReceive error (err = c.Do(*tmpT)) fail", "err", err.Error())
				continue
			}
		}
	}()
}

func (c Chan[T]) ChanPush(t T) error {
	buffer := bytes.NewBuffer([]byte{})
	err := gob.NewEncoder(buffer).Encode(t)
	if err != nil {
		return err
	}
	return c.DB.Publish(context.Background(), c.Topic, foundation.Stringu(buffer.Bytes())).Err()
}

// ChanCachePush 和ChanPush差不多 但是會cache 沒有設置CacheKey會panic
func (c Chan[T]) ChanCachePush(ctx context.Context, t T, ttl time.Duration) error {
	buffer := bytes.NewBuffer([]byte{})
	err := gob.NewEncoder(buffer).Encode(t)
	if err != nil {
		return err
	}
	err = c.DB.Publish(context.Background(), c.Topic, foundation.Stringu(buffer.Bytes())).Err()
	if err != nil {
		return err
	}

	return c.DB.Set(ctx, c.CacheKey(t), buffer.String(), ttl).Err()
}

// ChanCacheRead ChanCachePush 過後才讀的到東西 沒有設置CacheKey會panic
func (c Chan[T]) ChanCacheRead(ctx context.Context, t T) (T, error) {
	r, err := c.DB.Get(ctx, c.CacheKey(t)).Result()
	if err != nil {
		return t, err
	}
	err = gob.NewDecoder(bytes.NewBufferString(r)).Decode(&t)
	if err != nil {
		return t, err
	}
	return t, nil
}

type ILogger interface {
	Info(format string, a ...any)
	Error(format string, a ...any)
}
