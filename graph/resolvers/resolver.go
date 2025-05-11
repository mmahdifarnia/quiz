package resolvers

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.
import (
	"github.com/visakm/archetype/services"
)

type Resolver struct {
	ArchetypeService *services.ArchetypeService
	QuizService      *services.QuizService
}
