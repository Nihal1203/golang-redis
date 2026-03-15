package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/Nihal1203/golang-redis/tutorial"
	"github.com/julienschmidt/httprouter"
	"github.com/redis/go-redis/v9"

	amqp "github.com/rabbitmq/amqp091-go"
)

type AuthorController struct {
	queries *tutorial.Queries
	rds     *redis.Client
	ch      *amqp.Channel
}

func NewAuthorController(q *tutorial.Queries, rds *redis.Client, ch *amqp.Channel) *AuthorController{
	return &AuthorController{
		queries: q,
		rds:     rds,
		ch:      ch,
	}
}

func (a *AuthorController) GetAuthor(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	id := p.ByName("id")
	ctx := r.Context()

	num, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	cacheKey := "author:" + id

	cached, err := a.rds.Get(ctx, cacheKey).Result()
	if err == nil {
		fmt.Println("Key got in redis")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(cached))
		return
	}

	author, err := a.queries.GetAuthor(ctx, int64(num))
	if err != nil {
		http.Error(w, "author not found", http.StatusNotFound)
		return
	}

	bt, err := json.Marshal(author)
	if err != nil {
		http.Error(w, "erorr while marsheling data", http.StatusInternalServerError)
		return
	}

	err = a.rds.Set(ctx, cacheKey, bt, time.Minute).Err()
	if err != nil {
		fmt.Println("Error while Caching Key")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(bt)

}

func (a *AuthorController) GetAuthors(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	ctx := context.Background()
	authors, err := a.queries.ListAuthors(ctx)
	if err != nil {
		http.Error(w, "Failed to Get Authors", http.StatusNotFound)
		return
	}
	bt, err := json.Marshal(authors)
	if err != nil {
		http.Error(w, "erorr while marsheling data", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(bt)

}

func (a *AuthorController) AddAuthor(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	ctx := r.Context()
	var author tutorial.CreateAuthorParams
	err := json.NewDecoder(r.Body).Decode(&author)
	if err != nil {
		http.Error(w, "error while unmarsheling data", http.StatusBadRequest)
		return
	}
	createdAuthor, err := a.queries.CreateAuthor(ctx, author)
	if err != nil {
		http.Error(w, "error while creating author", http.StatusInternalServerError)
		return
	}
	bt, err := json.Marshal(createdAuthor)
	if err != nil {
		http.Error(w, "erorr while marsheling data", http.StatusInternalServerError)
		return
	}

	cachedKey := "author:" + strconv.FormatInt(createdAuthor.ID, 10)

	err = a.rds.Set(ctx, cachedKey, bt, time.Minute).Err()
	if err != nil {
		fmt.Println("Error while Caching Key")
	}

	// Publishing Message to RabbitMq Queue
	q, err := a.ch.QueueDeclare("hello", false, false, false, false, nil)
	failOnError(err, "failed to declare a Queue")

	err = a.ch.PublishWithContext(ctx, "", q.Name, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        bt,
	})
	log.Printf("[x] Sent %s\n", string(bt))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(bt)
}

func (a *AuthorController) DeleteAuthor(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	id := p.ByName("id")
	ctx := r.Context()

	num, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	cacheKey := "author:" + id

	err = a.rds.Del(ctx, cacheKey).Err()
	if err == nil {
		fmt.Println("Key Not Present in Redis")
	}

	err = a.queries.DeleteAuthor(ctx, int64(num))
	if err != nil {
		http.Error(w, "error while deleting author", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}

func failOnError(e error, m string) {
	if e != nil {
		fmt.Println("Error:", e, m)
	}
}
