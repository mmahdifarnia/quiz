package services

import (
	"context"

	"github.com/visakm/archetype/config"
	"github.com/visakm/archetype/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ResultService struct {
	TakeQuizColl  *mongo.Collection
	ArchetypeColl *mongo.Collection
	ModeColl      *mongo.Collection
	ScoreService  *ScoreService
}

func NewResultService(db *mongo.Database, scoreService *ScoreService) *ResultService {
	return &ResultService{
		TakeQuizColl:  db.Collection(config.APP_CONFIG.MONGO_TAKE_QUIZ_COLL),
		ArchetypeColl: db.Collection(config.APP_CONFIG.MONGO_ARCHETYPE_COLL),
		ModeColl:      db.Collection(config.APP_CONFIG.MONGO_MODE_COLL),
		ScoreService:  scoreService,
	}
}

func (s *ResultService) MakeResult(
	ctx context.Context,
	options ArchetypeIntensityMap,
	takeQuizId primitive.ObjectID,
	errChan chan<- error,
) (<-chan *models.ModeBS, <-chan *models.ResultBS) {

	modeChan := make(chan *models.ModeBS, 3)
	modeResultCh := make(chan *models.ResultBS)

	scores, paramsID, err := s.ScoreService.ScoreArchetypes(ctx, options)

	if err != nil {
		errChan <- err
	}

	result := &models.ResultBS{
		Scores:   scores,
		ParamsID: paramsID,
	}

	//TODO add mode for results
	pipeline := mongo.Pipeline{
		bson.D{
			{Key: "$match", Value: bson.D{
				{Key: "name", Value: bson.D{
					{Key: "$in", Value: bson.A{
						scores[0].ArchetypeName,
						scores[1].ArchetypeName,
						scores[2].ArchetypeName,
					}},
				}},
			}},
		},
		bson.D{
			{Key: "$addFields", Value: bson.D{
				{Key: "mode_type", Value: bson.D{
					{Key: "$cond", Value: bson.D{
						{Key: "if", Value: bson.D{{Key: "$eq", Value: bson.A{"$name", scores[0].ArchetypeName}}}},
						{Key: "then", Value: models.ModeTypePrimary},
						{Key: "else", Value: bson.D{
							{Key: "$cond", Value: bson.D{
								{Key: "if", Value: bson.D{{Key: "$eq", Value: bson.A{"$name", scores[1].ArchetypeName}}}},
								{Key: "then", Value: models.ModeTypeSupporting},
								{Key: "else", Value: models.ModeTypeShadow},
							}},
						}},
					}},
				}},
			}},
		},
		bson.D{
			{Key: "$lookup", Value: bson.D{
				{Key: "from", Value: config.APP_CONFIG.MONGO_MODE_COLL},
				{Key: "localField", Value: "_id"},
				{Key: "foreignField", Value: "archetype_id"},
				{Key: "let", Value: bson.D{
					{Key: "mode_type", Value: "$mode_type"},
					{Key: "archetype_id", Value: "$_id"},
				}},
				{Key: "pipeline", Value: bson.A{
					bson.D{
						{Key: "$match", Value: bson.D{
							{Key: "$expr", Value: bson.D{
								{Key: "$and", Value: bson.A{
									bson.D{{Key: "$eq", Value: bson.A{"$type", "$$mode_type"}}},
									bson.D{{Key: "$eq", Value: bson.A{"$archetype_id", "$$archetype_id"}}},
								}},
							}},
						}},
					},
				}},
				{Key: "as", Value: "modes"},
			}},
		},
		bson.D{
			{Key: "$unwind", Value: "$modes"},
		},
		bson.D{
			{Key: "$replaceRoot", Value: bson.D{
				{Key: "newRoot", Value: bson.D{
					{Key: "_id", Value: "$modes._id"},
					{Key: "archetype_id", Value: "$modes.archetype_id"},
					{Key: "type", Value: "$modes.type"},
					// {Key: "symbolic_task", Value: "$modes.symbolic_task"},
					// {Key: "astrology", Value: "$modes.astrology"},
					// {Key: "description", Value: "$modes.description"},
					// {Key: "created_at", Value: "$modes.created_at"},
					// {Key: "updated_at", Value: "$modes.updated_at"},
					{Key: "archetype", Value: bson.D{
						{Key: "_id", Value: "$_id"},
						{Key: "name", Value: "$name"},
						{Key: "mantra", Value: "$mantra"},
						// {Key: "signs", Value: "$signs"},
						// {Key: "planets", Value: "$planets"},
						// {Key: "houses", Value: "$houses"},
						// {Key: "language", Value: "$language"},
					}},
				}},
			}},
		},
		bson.D{
			{Key: "$project", Value: bson.D{
				{Key: "_id", Value: 1},
				{Key: "archetype_id", Value: 1},
				{Key: "type", Value: 1},
				// {Key: "symbolic_task", Value: 1},
				// {Key: "astrology", Value: 1},
				// {Key: "description", Value: 1},
				// {Key: "created_at", Value: 1},
				// {Key: "updated_at", Value: 1},
				{Key: "archetype", Value: 1},
			}},
		},
	}

	cursor, err := s.ArchetypeColl.Aggregate(ctx, pipeline)
	if err != nil {
		errChan <- err
	}

	defer cursor.Close(ctx)

	var aggregationResult []models.ModeBS

	if err := cursor.All(ctx, &aggregationResult); err != nil {
		errChan <- err
	}

	go func() {
		defer close(modeChan)
		for _, mode := range aggregationResult {
			modeChan <- &mode
			switch mode.Type {
			case models.ModeTypePrimary:
				result.PrimaryModeID = mode.ID
				result.PrimaryMode = &mode
			case models.ModeTypeSupporting:
				result.SupportingModeID = mode.ID
				result.SupportingMode = &mode
			case models.ModeTypeShadow:
				result.ShadowModeID = mode.ID
				result.ShadowMode = &mode
			}
		}

		modeResultCh <- result
	}()

	return modeChan, modeResultCh
}
