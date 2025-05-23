package server

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/ast"

	"github.com/visakm/archetype/graph/generated"
	"github.com/visakm/archetype/graph/resolvers"
	"github.com/visakm/archetype/services"
	"github.com/visakm/database"
)

func injectServices() *resolvers.Resolver {

	//shared services
	database := database.GetMirrorMapDB()
	fileService, err := services.NewFileService()
	if err != nil {
		log.Fatal(err)
	}

	return &resolvers.Resolver{
		ArchetypeService: services.NewArchetypeService(
			database,
		),
		QuizService: services.NewQuizService(
			database,
			fileService,
		),
	}
}

func Server() (*handler.Server, http.Handler) {

	srv := handler.New(generated.NewExecutableSchema(generated.Config{
		Resolvers: injectServices(),
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	playground := playground.ApolloSandboxHandler("GraphQL Playground", "/graphql")

	return srv, playground
}
