package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/repositories"
	"github.com/siddharthrepo/MovieMania/Server/MagicStreamMovieServer/services"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type WorkerProcessor struct {
	videoRepo      *repositories.VideoRepository
	movieRepo      *repositories.MovieRepository
	s3Service      *services.S3Service
	sqsService     *services.SQSService
	ffmpegService  *services.FFmpegService
	logger         *zap.Logger
	running        atomic.Bool
	workDir        string
	maxConcurrency int32
	activeJobs     atomic.Int32
	pollInterval   time.Duration
}

func NewWorkerProcessor(
	videoRepo *repositories.VideoRepository,
	movieRepo *repositories.MovieRepository,
	s3Service *services.S3Service,
	sqsService *services.SQSService,
	ffmpegService *services.FFmpegService,
	logger *zap.Logger,
) *WorkerProcessor {
	// Create temp directory for video processing
	workDir := "/tmp/video-worker"
	os.MkdirAll(workDir, 0755)

	return &WorkerProcessor{
		videoRepo:      videoRepo,
		movieRepo:      movieRepo,
		s3Service:      s3Service,
		sqsService:     sqsService,
		ffmpegService:  ffmpegService,
		logger:         logger,
		workDir:        workDir,
		maxConcurrency: 2,
		pollInterval:   5 * time.Second,
	}
}

func (wp *WorkerProcessor) Start(ctx context.Context) error {
	wp.running.Store(true)
	wp.logger.Info("🚀 Worker processor started", zap.String("workDir", wp.workDir))

	for wp.running.Load() {
		select {
		case <-ctx.Done():
			wp.logger.Info("Context cancelled, stopping worker")
			wp.running.Store(false)
			return ctx.Err()
		default:
		}

		// Wait if we have too many concurrent jobs
		for wp.activeJobs.Load() >= wp.maxConcurrency {
			time.Sleep(1 * time.Second)
		}

		// Poll for messages
		messages, err := wp.sqsService.ReceiveMessages(ctx, 1, 10)
		if err != nil {
			wp.logger.Error("Failed to receive messages from SQS", zap.Error(err))
			time.Sleep(wp.pollInterval)
			continue
		}

		if len(messages) == 0 {
			time.Sleep(wp.pollInterval)
			continue
		}

		// Process each message
		for _, message := range messages {
			go wp.processMessage(ctx, message)
		}
	}

	return nil
}

func (wp *WorkerProcessor) Stop() {
	wp.running.Store(false)
	wp.logger.Info("🛑 Stopping worker processor...")
}

func (wp *WorkerProcessor) processMessage(ctx context.Context, message types.Message) {
	wp.activeJobs.Add(1)
	defer wp.activeJobs.Add(-1)

	startTime := time.Now()
	wp.logger.Info("📨 Processing message", zap.String("messageID", *message.MessageId))

	// Parse message
	videoMsg, err := services.ParseMessage(message)
	if err != nil {
		wp.logger.Error("Failed to parse message", zap.Error(err), zap.String("messageID", *message.MessageId))
		wp.deleteMessage(ctx, message)
		return
	}

	wp.logger.Info("Processing video",
		zap.String("movieID", videoMsg.MovieID),
		zap.String("s3Key", videoMsg.S3Key),
		zap.String("userID", videoMsg.UserID),
	)

	// Create job directory
	jobDir := filepath.Join(wp.workDir, videoMsg.MovieID)
	os.MkdirAll(jobDir, 0755)
	defer os.RemoveAll(jobDir) // Cleanup after processing

	// Download video from S3
	inputPath := filepath.Join(jobDir, "input_video")
	err = wp.downloadVideoFromS3(ctx, videoMsg.S3Key, inputPath)
	if err != nil {
		wp.logger.Error("Failed to download video from S3",
			zap.Error(err),
			zap.String("movieID", videoMsg.MovieID),
		)
		wp.updateVideoStatus(ctx, videoMsg.MovieID, "failed", "")
		wp.deleteMessage(ctx, message)
		return
	}
	wp.logger.Info("✅ Downloaded video from S3", zap.String("movieID", videoMsg.MovieID))

	// Get video metadata
	metadata, err := wp.ffmpegService.GetVideoMetadata(ctx, inputPath)
	if err != nil {
		wp.logger.Error("Failed to get video metadata",
			zap.Error(err),
			zap.String("movieID", videoMsg.MovieID),
		)
		wp.updateVideoStatus(ctx, videoMsg.MovieID, "failed", "")
		wp.deleteMessage(ctx, message)
		return
	}
	wp.logger.Info("✅ Got video metadata",
		zap.String("movieID", videoMsg.MovieID),
		zap.String("duration", fmt.Sprintf("%d", metadata.Duration)),
		zap.String("codec", metadata.Codec),
	)

	// Transcode to all qualities
	outputDir := filepath.Join(jobDir, "output")
	os.MkdirAll(outputDir, 0755)

	qualityOutputs, err := wp.ffmpegService.TranscodeToAllQualities(ctx, inputPath, outputDir, true)
	if err != nil {
		wp.logger.Error("Failed to transcode video",
			zap.Error(err),
			zap.String("movieID", videoMsg.MovieID),
		)
		wp.updateVideoStatus(ctx, videoMsg.MovieID, "failed", "")
		wp.deleteMessage(ctx, message)
		return
	}
	wp.logger.Info("✅ Transcoding completed", zap.String("movieID", videoMsg.MovieID))

	// Generate master playlist
	masterPlaylistPath := filepath.Join(outputDir, "master.m3u8")
	err = wp.ffmpegService.GenerateMasterPlaylist(masterPlaylistPath, qualityOutputs)
	if err != nil {
		wp.logger.Error("Failed to generate master playlist",
			zap.Error(err),
			zap.String("movieID", videoMsg.MovieID),
		)
		wp.updateVideoStatus(ctx, videoMsg.MovieID, "failed", "")
		wp.deleteMessage(ctx, message)
		return
	}
	wp.logger.Info("✅ Master playlist generated", zap.String("movieID", videoMsg.MovieID))

	// Upload HLS segments to S3
	hlsS3Prefix := fmt.Sprintf("hls/%s", videoMsg.MovieID)
	err = wp.uploadHLSToS3(ctx, outputDir, hlsS3Prefix)
	if err != nil {
		wp.logger.Error("Failed to upload HLS to S3",
			zap.Error(err),
			zap.String("movieID", videoMsg.MovieID),
		)
		wp.updateVideoStatus(ctx, videoMsg.MovieID, "failed", "")
		wp.deleteMessage(ctx, message)
		return
	}
	wp.logger.Info("✅ HLS uploaded to S3",
		zap.String("movieID", videoMsg.MovieID),
		zap.String("prefix", hlsS3Prefix),
	)

	// Update all video records with HLS URLs
	hlsPlaylistURL := fmt.Sprintf("s3://movie-streaming-bucket-1204/%s/master.m3u8", hlsS3Prefix)
	qualities := []string{"360p", "480p", "720p", "1080p"}
	for _, quality := range qualities {
		qualityPlaylistURL := fmt.Sprintf("s3://movie-streaming-bucket-1204/%s/%s/playlist.m3u8", hlsS3Prefix, quality)
		err = wp.videoRepo.UpdateVideoByQuality(ctx, videoMsg.MovieID, quality, bson.M{
			"status":              "ready",
			"hls_playlist_url":    qualityPlaylistURL,
			"master_playlist_url": hlsPlaylistURL,
			"processing_progress": 100,
			"updated_at":          time.Now(),
		})
		if err != nil {
			wp.logger.Error("Failed to update video record",
				zap.Error(err),
				zap.String("movieID", videoMsg.MovieID),
				zap.String("quality", quality),
			)
		}
	}
	wp.logger.Info("✅ Video records updated with HLS URLs", zap.String("movieID", videoMsg.MovieID))

	// Delete message from SQS
	wp.deleteMessage(ctx, message)

	duration := time.Since(startTime)
	wp.logger.Info("✅ Message processed successfully",
		zap.String("movieID", videoMsg.MovieID),
		zap.Duration("duration", duration),
	)
}

func (wp *WorkerProcessor) downloadVideoFromS3(ctx context.Context, s3Key string, localPath string) error {
	// Download file from S3
	body, err := wp.s3Service.GetObject(ctx, s3Key)
	if err != nil {
		return fmt.Errorf("failed to get object from S3: %w", err)
	}
	defer body.Close()

	// Write to local file
	file, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (wp *WorkerProcessor) uploadHLSToS3(ctx context.Context, localDir string, s3Prefix string) error {
	return filepath.Walk(localDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Get relative path
		relPath, err := filepath.Rel(localDir, path)
		if err != nil {
			return err
		}

		// Create S3 key
		s3Key := filepath.ToSlash(filepath.Join(s3Prefix, relPath))

		// Upload file
		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()

		err = wp.s3Service.PutObject(ctx, s3Key, file, info.Size())
		if err != nil {
			wp.logger.Error("Failed to upload file to S3",
				zap.Error(err),
				zap.String("s3Key", s3Key),
			)
			return err
		}

		wp.logger.Debug("Uploaded file to S3", zap.String("s3Key", s3Key))
		return nil
	})
}

func (wp *WorkerProcessor) updateVideoStatus(ctx context.Context, movieID string, status string, hlsURL string) error {
	updateData := bson.M{
		"status":     status,
		"updated_at": time.Now(),
	}

	if hlsURL != "" {
		updateData["hls_playlist_url"] = hlsURL
	}

	if status == "failed" {
		updateData["processing_progress"] = 0
	}

	// Update all quality variants for this movie
	qualities := []string{"360p", "480p", "720p", "1080p"}
	for _, quality := range qualities {
		err := wp.videoRepo.UpdateVideoByQuality(ctx, movieID, quality, updateData)
		if err != nil {
			wp.logger.Error("Failed to update video status",
				zap.Error(err),
				zap.String("movieID", movieID),
				zap.String("quality", quality),
			)
		}
	}

	return nil
}

func (wp *WorkerProcessor) deleteMessage(ctx context.Context, message types.Message) {
	err := wp.sqsService.DeleteMessage(ctx, *message.ReceiptHandle)
	if err != nil {
		wp.logger.Error("Failed to delete message from SQS",
			zap.Error(err),
			zap.String("messageID", *message.MessageId),
		)
	} else {
		wp.logger.Debug("Message deleted from SQS", zap.String("messageID", *message.MessageId))
	}
}
