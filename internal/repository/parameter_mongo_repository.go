package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/emerarteaga/products-api/internal/domain/parameter"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type parameterMongoRepository struct {
	collection *mongo.Collection
}

// NewParameterMongoRepository creates a new parameter repository
func NewParameterMongoRepository(collection *mongo.Collection) parameter.Repository {
	return &parameterMongoRepository{collection: collection}
}

// CreateIndexes creates the necessary indexes for the parameters collection
func (r *parameterMongoRepository) CreateIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "key", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}

	_, err := r.collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

// Create creates a new parameter
func (r *parameterMongoRepository) Create(ctx context.Context, p *parameter.Parameter) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.collection.InsertOne(ctx, p)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return parameter.ErrDuplicateKey
		}
		return fmt.Errorf("failed to insert parameter: %w", err)
	}

	return nil
}

// FindByKey finds a parameter by key
func (r *parameterMongoRepository) FindByKey(ctx context.Context, key string) (*parameter.Parameter, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var p parameter.Parameter
	err := r.collection.FindOne(ctx, bson.M{"key": key}).Decode(&p)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, parameter.ErrParameterNotFound
		}
		return nil, fmt.Errorf("failed to find parameter: %w", err)
	}

	return &p, nil
}

// FindAll retrieves all parameters with optional filters
func (r *parameterMongoRepository) FindAll(ctx context.Context, filters parameter.ParameterFilters) ([]*parameter.Parameter, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Build filter
	filter := bson.M{}
	if filters.Key != nil && *filters.Key != "" {
		// Use regex for partial match on key
		filter["key"] = bson.M{"$regex": *filters.Key, "$options": "i"}
	}

	// Build options
	opts := options.Find()
	if filters.Limit > 0 {
		opts.SetLimit(int64(filters.Limit))
	}
	if filters.Offset > 0 {
		opts.SetSkip(int64(filters.Offset))
	}
	opts.SetSort(bson.D{{Key: "key", Value: 1}}) // Sort by key ascending

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find parameters: %w", err)
	}
	defer cursor.Close(ctx)

	var parameters []*parameter.Parameter
	if err := cursor.All(ctx, &parameters); err != nil {
		return nil, fmt.Errorf("failed to decode parameters: %w", err)
	}

	return parameters, nil
}

// Count returns the total number of parameters matching the filters
func (r *parameterMongoRepository) Count(ctx context.Context, filters parameter.ParameterFilters) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Build filter
	filter := bson.M{}
	if filters.Key != nil && *filters.Key != "" {
		filter["key"] = bson.M{"$regex": *filters.Key, "$options": "i"}
	}

	count, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count parameters: %w", err)
	}

	return count, nil
}

// ExistsByKey checks if a parameter with the given key exists
func (r *parameterMongoRepository) ExistsByKey(ctx context.Context, key string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	count, err := r.collection.CountDocuments(ctx, bson.M{"key": key})
	if err != nil {
		return false, fmt.Errorf("failed to check key existence: %w", err)
	}

	return count > 0, nil
}

// Update updates an existing parameter by key
func (r *parameterMongoRepository) Update(ctx context.Context, key string, value map[string]interface{}) (*parameter.Parameter, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"key": key}
	update := bson.M{
		"$set": bson.M{
			"value":      value,
			"updated_at": time.Now(),
		},
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var p parameter.Parameter
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&p)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, parameter.ErrParameterNotFound
		}
		return nil, fmt.Errorf("failed to update parameter: %w", err)
	}

	return &p, nil
}
