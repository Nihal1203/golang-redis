package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Nihal1203/golang-redis/controllers"
	"github.com/Nihal1203/golang-redis/tutorial"
	"github.com/Nihal1203/golang-redis/utils"
	"github.com/julienschmidt/httprouter"
	_ "github.com/lib/pq"
)

func main() {

	r := httprouter.New()
	ctx := context.Background()

	rds := utils.ConnectRedis(ctx)
	fmt.Println("Redis Connected Successfully")
	fmt.Println(rds)

	db := utils.ConnectPostgres(ctx)
	fmt.Println("Postgres Connected Succcessfully")
	// fmt.Println(db)

	ch := utils.ConnectRabbitMq(ctx)
	fmt.Println("RabbitMQ Connected Successfully")

	queries := tutorial.New(db)
	// fmt.Println(queries)

	controller := controllers.NewAuthorController(queries, rds, ch)

	r.GET("/authors", controller.GetAuthors)
	r.GET("/author/:id", controller.GetAuthor)
	r.POST("/author", controller.AddAuthor)
	r.DELETE("/author/:id", controller.DeleteAuthor)

	// err := rdb.Set(ctx, "foo", "bar", 0).Err()
	// if err != nil {
	// 	panic(err)
	// }

	// val, err := rdb.Do(ctx, "SET", "abc", "def").Result()
	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(val)

	http.ListenAndServe("localhost:9000", r)

}
