package utils

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

func ConnectRedis(ctx context.Context) *redis.Client {
	fmt.Println("Connecting to Redis")
	rdb := redis.NewClient(&redis.Options{
		Addr:     "redis-14695.crce276.ap-south-1-3.ec2.cloud.redislabs.com:14695",
		Username: "default",
		Password: "nihal-db",
		DB:       0,
		Protocol: 2,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalln(err)
	}

	return rdb
}

func ConnectPostgres(ctx context.Context) *pgxpool.Pool {
	fmt.Println("Connecting to Postgres")
	pool, err := pgxpool.New(ctx,
		"postgres://postgres:mypassword@localhost:5432/test",
	)
	if err != nil {
		log.Fatalln(err)
	}

	if err := pool.Ping(ctx); err != nil {
		log.Fatalln(err)
	}

	log.Println("Postgres connected")
	return pool
}

func ConnectRabbitMq(ctx context.Context) *amqp.Channel {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "failed to open a channel")

	ch, err := conn.Channel()
	failOnError(err, "failed to open a channel")

	return ch
}

func failOnError(e error, m string) {
	if e != nil {
		fmt.Println("Error:", e, m)
	}
}