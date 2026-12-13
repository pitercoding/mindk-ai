package app

import (
	"database/sql"
	"net/http"

	"github.com/pitercoding/mindk-ai/backend/internal/config"
	"github.com/pitercoding/mindk-ai/backend/internal/handlers"
	"github.com/pitercoding/mindk-ai/backend/internal/llm"
	"github.com/pitercoding/mindk-ai/backend/internal/middleware"
	"github.com/pitercoding/mindk-ai/backend/internal/repository"
	"github.com/pitercoding/mindk-ai/backend/internal/services"
)

type App struct {
	NoteHandler        *handlers.NoteHandler
	ChatHandler        *handlers.ChatHandler
	ChatMessageHandler *handlers.ChatMessageHandler
	ChatSessionHandler *handlers.ChatSessionHandler
	DocumentHandler    *handlers.DocumentHandler
	AuthMiddleware     func(http.Handler) http.Handler

	// Environment mirrors config.Config.Environment, so route registration
	// (e.g. the Swagger UI, which is development-only) can make
	// environment-based decisions without every caller needing a *config.Config.
	Environment string
}

func New(
	db *sql.DB,
	cfg *config.Config,
	llmClient llm.Client,
) *App {

	// Repository
	noteRepo := repository.NewNoteRepository(db)
	chatMessageRepo := repository.NewChatMessageRepository(db)
	chatSessionRepo := repository.NewChatSessionRepository(db)
	documentRepo := repository.NewDocumentRepository(db)
	documentChunkRepo := repository.NewDocumentChunkRepository(db)
	documentEmbeddingRepo := repository.NewDocumentEmbeddingRepository(db)

	// LLM Client
	embeddingGenerator := llm.NewOpenAIEmbeddingGenerator(llmClient)

	// Services
	noteService := services.NewNoteService(noteRepo)

	chatMessageService := services.NewChatMessageService(
		chatMessageRepo,
		chatSessionRepo,
	)

	chatSessionService := services.NewChatSessionService(
		chatSessionRepo,
		noteRepo,
	)

	documentChunkService := services.NewDocumentChunkService(
		documentChunkRepo,
	)

	documentEmbeddingService := services.NewDocumentEmbeddingService(
		documentEmbeddingRepo,
		embeddingGenerator,
	)

	documentSearchService := services.NewDocumentSearchService(
		documentEmbeddingRepo,
		embeddingGenerator,
		services.DefaultMinRelevanceScore,
	)

	documentContextService := services.NewDocumentContextService(documentSearchService)

	documentService := services.NewDocumentService(
		documentRepo,
		documentChunkService,
		documentEmbeddingService,
	)

	// Chat Service
	chatService := services.NewChatService(
		noteService,
		chatSessionService,
		documentContextService,
		chatMessageService,
		llmClient,
	)

	// Handlers
	noteHandler := handlers.NewNoteHandler(noteService)
	chatHandler := handlers.NewChatHandler(chatService)
	chatMessageHandler := handlers.NewChatMessageHandler(chatMessageService)
	chatSessionHandler := handlers.NewChatSessionHandler(chatSessionService)
	documentHandler := handlers.NewDocumentHandler(documentService)

	// Middleware
	authMiddleware := middleware.NewClerkAuth(cfg.ClerkSecretKey)

	return &App{
		NoteHandler:        noteHandler,
		ChatHandler:        chatHandler,
		ChatMessageHandler: chatMessageHandler,
		ChatSessionHandler: chatSessionHandler,
		DocumentHandler:    documentHandler,
		AuthMiddleware:     authMiddleware,
		Environment:        cfg.Environment,
	}
}
