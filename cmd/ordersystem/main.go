package main

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	graphql_handler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/configs"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/internal/event/handler"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/internal/infra/database"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/internal/infra/graph"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/internal/infra/grpc/pb"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/internal/infra/grpc/service"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/internal/infra/web/webserver"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/internal/usecase"
	"github.com/Hanzouphs/PosGoExpert-Desafio-4/pkg/events"
	"github.com/streadway/amqp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg, err := configs.LoadConfig(".")
	if err != nil {
		panic(err)
	}

	db, err := sql.Open(cfg.DBDriver, fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	waitForDB(db)
	if err := runMigrations(db); err != nil {
		panic(err)
	}

	rabbitMQChannel := getRabbitMQChannel(cfg.RabbitMQURL)

	eventDispatcher := events.NewEventDispatcher()
	eventDispatcher.Register("OrderCreated", &handler.OrderCreatedHandler{
		RabbitMQChannel: rabbitMQChannel,
	})

	createOrderUseCase := NewCreateOrderUseCase(db, eventDispatcher)
	listOrdersUseCase := usecase.NewListOrdersUseCase(database.NewOrderRepository(db))

	webserver := webserver.NewWebServer(cfg.WebServerPort)
	webOrderHandler := NewWebOrderHandler(db, eventDispatcher)
	webserver.AddHandler(http.MethodPost, "/order", webOrderHandler.Create)
	webserver.AddHandler(http.MethodGet, "/order", webOrderHandler.List)
	fmt.Println("Starting web server on port", cfg.WebServerPort)
	go webserver.Start()

	grpcServer := grpc.NewServer()
	orderService := service.NewOrderService(*createOrderUseCase, *listOrdersUseCase)
	pb.RegisterOrderServiceServer(grpcServer, orderService)
	reflection.Register(grpcServer)

	fmt.Println("Starting gRPC server on port", cfg.GRPCServerPort)
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCServerPort))
	if err != nil {
		panic(err)
	}
	go grpcServer.Serve(lis)

	srv := graphql_handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{
		CreateOrderUseCase: *createOrderUseCase,
		ListOrdersUseCase:  *listOrdersUseCase,
	}}))
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	fmt.Println("Starting GraphQL server on port", cfg.GraphQLServerPort)
	http.ListenAndServe(":"+cfg.GraphQLServerPort, nil)
}

func waitForDB(db *sql.DB) {
	var err error
	for i := 0; i < 30; i++ {
		err = db.Ping()
		if err == nil {
			return
		}
		fmt.Println("waiting for database...", err)
		time.Sleep(2 * time.Second)
	}
	panic(err)
}

func runMigrations(db *sql.DB) error {
	content, err := os.ReadFile("migrations/000001_create_orders.up.sql")
	if err != nil {
		return err
	}
	_, err = db.Exec(string(content))
	return err
}

func getRabbitMQChannel(url string) *amqp.Channel {
	var conn *amqp.Connection
	var err error
	for i := 0; i < 30; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		fmt.Println("waiting for rabbitmq...", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		panic(err)
	}
	ch, err := conn.Channel()
	if err != nil {
		panic(err)
	}
	return ch
}
