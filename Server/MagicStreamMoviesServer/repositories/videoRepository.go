package repositories

import (
	"context"
	"time"

	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/logger"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

type VideoRepository struct {
	collection *mongo.Collection
}

func NewVideoRepository(collection *mongo.Collection) *VideoRepository {
	return &VideoRepository{
		collection: collection,
	}
}

func (r *VideoRepository) CreateVideo(ctx context.Context, video models.Video) (*mongo.InsertOneResult, error) {
	result, err := r.collection.InsertOne(ctx, video)
	if err != nil {
		logger.Logger.Error("Failed to insert video meta data", zap.Error(err))
	}
	return result, nil
}

func (r *VideoRepository) GetVideoByID(ctx context.Context, videoID string) (*models.Video, error) {
	var video models.Video
	err := r.collection.FindOne(ctx, bson.M{"video_id": videoID}).Decode(&video)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) GetUserVideos(ctx context.Context, userID string) ([]models.Video, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID, "status": "ready"})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var videos []models.Video
	if err = cursor.All(ctx, &videos); err != nil {
		return nil, err
	}

	if videos == nil {
		videos = []models.Video{}
	}

	return videos, nil
}

func (r *VideoRepository) DeleteVideo(ctx context.Context, videoID string) (bool, error) {
	result, err := r.collection.DeleteOne(ctx, bson.M{"video_id": videoID})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}

func (r *VideoRepository) UpdateVideoMetadata(ctx context.Context, videoID string, updateData bson.M) (bool, error) {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"video_id": videoID},
		bson.M{"$set": updateData},
	)
	if err != nil {
		return false, err
	}
	return result.ModifiedCount > 0, nil
}

func (r *VideoRepository) GetVideoByS3Key(ctx context.Context, s3Key string) (*models.Video, error) {
	var video models.Video
	err := r.collection.FindOne(ctx, bson.M{"s3_key": s3Key}).Decode(&video)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) UpdateVideoStatus(ctx context.Context, videoID string, status string) (bool, error) {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"video_id": videoID},
		bson.M{"$set": bson.M{"status": status, "updated_at": time.Now()}},
	)
	if err != nil {
		return false, err
	}
	return result.ModifiedCount > 0, nil
}

func (r *VideoRepository) UpdateVideo(ctx context.Context, videoID string, updateData bson.M) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"video_id": videoID},
		bson.M{"$set": updateData},
	)
	if err != nil {
		return err
	}
	if result.ModifiedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

// GetVideosByMovieID retrieves all videos for a specific movie
func (r *VideoRepository) GetVideosByMovieID(ctx context.Context, movieID string) ([]models.Video, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"movie_id": movieID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var videos []models.Video
	if err = cursor.All(ctx, &videos); err != nil {
		return nil, err
	}

	if videos == nil {
		videos = []models.Video{}
	}

	return videos, nil
}

// DeleteVideosByMovieID deletes all videos associated with a movie
func (r *VideoRepository) DeleteVideosByMovieID(ctx context.Context, movieID string) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"movie_id": movieID})
	return err
}

// UpdateVideoByQuality updates a video for a specific movie and quality
func (r *VideoRepository) UpdateVideoByQuality(ctx context.Context, movieID string, quality string, updateData bson.M) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"movie_id": movieID, "quality": quality},
		bson.M{"$set": updateData},
	)
	if err != nil {
		return err
	}
	if result.ModifiedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
