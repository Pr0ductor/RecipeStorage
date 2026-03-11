package main

import (
	"egorov-recipe-storage/app/db"
	"egorov-recipe-storage/app/handler"
	"egorov-recipe-storage/app/middleware"
	"egorov-recipe-storage/app/repository"
	"egorov-recipe-storage/app/service"
	"egorov-recipe-storage/graph"
	"log"
	"net/http"
	"time"

	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {

	if err := db.Init(); err != nil {
		log.Fatal("failed to init database:", err)
	}
	defer db.Close()

	database := db.GetDB()

	categoryRepo := repository.NewCategoryRepository(database)
	recipeRepo := repository.NewRecipeRepository(database)
	ingredientRepo := repository.NewIngredientRepository(database)
	stepRepo := repository.NewStepRepository(database)
	recipeCatRepo := repository.NewRecipeCategoryRepository(database)

	categoryService := service.NewCategoryService(categoryRepo)
	recipeService := service.NewRecipeService(
		recipeRepo, ingredientRepo, stepRepo, categoryRepo, recipeCatRepo,
	)

	categoryHandler := handler.NewCategoryHandler(categoryService)
	recipeHandler := handler.NewRecipeHandler(recipeService)

	resolver := &graph.Resolver{
		RecipeService:   recipeService,
		CategoryService: categoryService,
	}
	graphqlHandler := gqlhandler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))
	playgroundHandler := playground.Handler("GraphQL Playground", "/graphql")

	mux := http.NewServeMux()
	setupRoutes(mux, categoryHandler, recipeHandler, graphqlHandler, playgroundHandler)

	handlerWithMiddleware := middleware.Logging(mux)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      handlerWithMiddleware,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Println("Server started at http://localhost:8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed:", err)
	}
}

func setupRoutes(mux *http.ServeMux,
	categoryHandler *handler.CategoryHandler,
	recipeHandler *handler.RecipeHandler,
	graphqlHandler http.Handler,
	playgroundHandler http.Handler) {

	mux.Handle("/graphql", graphqlHandler)
	mux.Handle("/playground", playgroundHandler)

	swaggerHandler := httpSwagger.Handler(
		httpSwagger.URL("/docs/openapi.yaml"),
	)
	mux.HandleFunc("/swagger/", swaggerHandler)

	mux.HandleFunc("/docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-yaml")
		http.ServeFile(w, r, "docs/openapi.yaml")
	})

	mux.HandleFunc("/api/recipes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			recipeHandler.SearchRecipes(w, r)
		case http.MethodPost:
			recipeHandler.CreateRecipe(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	mux.HandleFunc("/api/recipes/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			recipeHandler.GetRecipe(w, r)
		case http.MethodPut:
			recipeHandler.UpdateRecipe(w, r)
		case http.MethodDelete:
			recipeHandler.DeleteRecipe(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	// Категории
	mux.HandleFunc("/api/categories", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			categoryHandler.GetAllCategories(w, r)
		case http.MethodPost:
			categoryHandler.CreateCategory(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	mux.HandleFunc("/api/categories/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			categoryHandler.GetCategory(w, r)
		case http.MethodPut:
			categoryHandler.UpdateCategory(w, r)
		case http.MethodDelete:
			categoryHandler.DeleteCategory(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}
