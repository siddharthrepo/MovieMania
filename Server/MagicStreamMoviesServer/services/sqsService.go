package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"go.uber.org/zap"
)

type SQSService struct {
	client   *sqs.Client
	queueURL string
	logger   *zap.Logger
}

func NewSQSService(logger *zap.Logger) (*SQSService, error) {
	ctx := context.Background()

	// Load AWS configuration
	var cfg aws.Config
	var err error

	// Check if we're running in local environment
	env := os.Getenv("ENV")
	if env == "local" {
		// LocalStack configuration
		customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			return aws.Endpoint{
				URL:           "http://localhost:4566",
				SigningRegion: "us-east-1",
			}, nil
		})

		cfg, err = config.LoadDefaultConfig(ctx,
			config.WithRegion("us-east-1"),
			config.WithEndpointResolverWithOptions(customResolver),
		)
	} else {
		// Production AWS configuration
		cfg, err = config.LoadDefaultConfig(ctx,
			config.WithRegion(os.Getenv("AWS_REGION")),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create SQS client
	client := sqs.NewFromConfig(cfg)

	// Get queue URL from environment variable
	queueURL := os.Getenv("SQS_QUEUE_URL")
	if queueURL == "" {
		// Default for LocalStack
		if env == "local" {
			queueURL = "http://localhost:4566/000000000000/video-processing-queue"
		} else {
			return nil, fmt.Errorf("SQS_QUEUE_URL environment variable not set")
		}
	}

	logger.Info("SQS Service initialized", zap.String("queueURL", queueURL), zap.String("env", env))

	return &SQSService{
		client:   client,
		queueURL: queueURL,
		logger:   logger,
	}, nil
}

// VideoProcessingMessage represents the message structure for video processing jobs
type VideoProcessingMessage struct {
	MovieID string `json:"movie_id"`
	S3Key   string `json:"s3_key"`
	UserID  string `json:"user_id"`
}

// PublishVideoProcessingJob sends a message to SQS queue for video processing
func (s *SQSService) PublishVideoProcessingJob(ctx context.Context, movieID string, s3Key string, userID string) error {
	message := VideoProcessingMessage{
		MovieID: movieID,
		S3Key:   s3Key,
		UserID:  userID,
	}

	messageBody, err := json.Marshal(message)
	if err != nil {
		s.logger.Error("Failed to marshal SQS message", zap.Error(err))
		return fmt.Errorf("failed to marshal SQS message: %w", err)
	}

	// Send message to SQS
	input := &sqs.SendMessageInput{
		QueueUrl:    aws.String(s.queueURL),
		MessageBody: aws.String(string(messageBody)),
		MessageAttributes: map[string]types.MessageAttributeValue{
			"MovieID": {
				DataType:    aws.String("String"),
				StringValue: aws.String(movieID),
			},
			"UserID": {
				DataType:    aws.String("String"),
				StringValue: aws.String(userID),
			},
		},
	}

	result, err := s.client.SendMessage(ctx, input)
	if err != nil {
		s.logger.Error("Failed to send SQS message", zap.Error(err), zap.String("movieID", movieID))
		return fmt.Errorf("failed to send SQS message: %w", err)
	}

	s.logger.Info("SQS message sent successfully",
		zap.String("messageID", *result.MessageId),
		zap.String("movieID", movieID),
		zap.String("s3Key", s3Key),
	)

	return nil
}

// ReceiveMessages receives messages from SQS queue (for worker service)
// maxMessages: maximum number of messages to receive (1-10)
// waitTimeSeconds: long polling wait time (0-20 seconds)
func (s *SQSService) ReceiveMessages(ctx context.Context, maxMessages int32, waitTimeSeconds int32) ([]types.Message, error) {
	if maxMessages < 1 {
		maxMessages = 1
	}
	if maxMessages > 10 {
		maxMessages = 10
	}

	input := &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(s.queueURL),
		MaxNumberOfMessages: maxMessages,
		WaitTimeSeconds:     waitTimeSeconds,
		MessageAttributeNames: []string{
			"All",
		},
		AttributeNames: []types.QueueAttributeName{
			types.QueueAttributeNameAll,
		},
	}

	result, err := s.client.ReceiveMessage(ctx, input)
	if err != nil {
		s.logger.Error("Failed to receive SQS messages", zap.Error(err))
		return nil, fmt.Errorf("failed to receive SQS messages: %w", err)
	}

	if len(result.Messages) > 0 {
		s.logger.Info("Received SQS messages", zap.Int("count", len(result.Messages)))
	}

	return result.Messages, nil
}

// DeleteMessage deletes a processed message from SQS queue
func (s *SQSService) DeleteMessage(ctx context.Context, receiptHandle string) error {
	input := &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(s.queueURL),
		ReceiptHandle: aws.String(receiptHandle),
	}

	_, err := s.client.DeleteMessage(ctx, input)
	if err != nil {
		s.logger.Error("Failed to delete SQS message", zap.Error(err))
		return fmt.Errorf("failed to delete SQS message: %w", err)
	}

	s.logger.Debug("SQS message deleted successfully")
	return nil
}

// ParseMessage parses an SQS message into VideoProcessingMessage
func ParseMessage(message types.Message) (*VideoProcessingMessage, error) {
	if message.Body == nil {
		return nil, fmt.Errorf("message body is nil")
	}

	var videoMsg VideoProcessingMessage
	err := json.Unmarshal([]byte(*message.Body), &videoMsg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal message body: %w", err)
	}

	return &videoMsg, nil
}

// GetQueueAttributes retrieves queue attributes like message count
func (s *SQSService) GetQueueAttributes(ctx context.Context) (map[string]string, error) {
	input := &sqs.GetQueueAttributesInput{
		QueueUrl: aws.String(s.queueURL),
		AttributeNames: []types.QueueAttributeName{
			types.QueueAttributeNameApproximateNumberOfMessages,
			types.QueueAttributeNameApproximateNumberOfMessagesNotVisible,
			types.QueueAttributeNameApproximateNumberOfMessagesDelayed,
		},
	}

	result, err := s.client.GetQueueAttributes(ctx, input)
	if err != nil {
		s.logger.Error("Failed to get queue attributes", zap.Error(err))
		return nil, fmt.Errorf("failed to get queue attributes: %w", err)
	}

	return result.Attributes, nil
}
