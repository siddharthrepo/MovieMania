package services

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type FFmpegService struct {
	ffmpegPath  string
	ffprobePath string
}

func NewFFmpegService() (*FFmpegService, error) {
	// Check if ffmpeg and ffprobe are available
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("ffmpeg not found in PATH: %w", err)
	}

	ffprobePath, err := exec.LookPath("ffprobe")
	if err != nil {
		return nil, fmt.Errorf("ffprobe not found in PATH: %w", err)
	}

	return &FFmpegService{
		ffmpegPath:  ffmpegPath,
		ffprobePath: ffprobePath,
	}, nil
}

// VideoMetadata holds information about a video file
type VideoMetadata struct {
	Duration  int // in seconds
	Width     int
	Height    int
	Bitrate   int64
	Codec     string
	Format    string
	FrameRate string
}

// GetVideoMetadata extracts metadata from a video file using ffprobe
func (f *FFmpegService) GetVideoMetadata(ctx context.Context, inputPath string) (*VideoMetadata, error) {
	cmd := exec.CommandContext(ctx, f.ffprobePath,
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height,codec_name,bit_rate,r_frame_rate",
		"-show_entries", "format=duration,format_name",
		"-of", "default=noprint_wrappers=1",
		inputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w, output: %s", err, string(output))
	}

	metadata := &VideoMetadata{}
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "width":
			metadata.Width, _ = strconv.Atoi(value)
		case "height":
			metadata.Height, _ = strconv.Atoi(value)
		case "codec_name":
			metadata.Codec = value
		case "bit_rate":
			metadata.Bitrate, _ = strconv.ParseInt(value, 10, 64)
		case "r_frame_rate":
			metadata.FrameRate = value
		case "duration":
			if duration, err := strconv.ParseFloat(value, 64); err == nil {
				metadata.Duration = int(duration)
			}
		case "format_name":
			metadata.Format = value
		}
	}

	return metadata, nil
}

// TranscodeToQuality transcodes a video to a specific quality
type TranscodeOptions struct {
	InputPath  string
	OutputPath string
	Quality    string // 360p, 480p, 720p, 1080p
	HLSOutput  bool   // If true, generates HLS segments
}

// TranscodeToQuality transcodes video to specified quality
func (f *FFmpegService) TranscodeToQuality(ctx context.Context, opts TranscodeOptions) error {
	var height, videoBitrate, audioBitrate string

	// Determine resolution and bitrates based on quality
	switch opts.Quality {
	case "360p":
		height = "360"
		videoBitrate = "800k"
		audioBitrate = "96k"
	case "480p":
		height = "480"
		videoBitrate = "1400k"
		audioBitrate = "128k"
	case "720p":
		height = "720"
		videoBitrate = "2800k"
		audioBitrate = "128k"
	case "1080p":
		height = "1080"
		videoBitrate = "5000k"
		audioBitrate = "192k"
	default:
		return fmt.Errorf("unsupported quality: %s", opts.Quality)
	}

	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(opts.OutputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	var args []string

	if opts.HLSOutput {
		// Generate HLS segments
		args = []string{
			"-i", opts.InputPath,
			"-vf", fmt.Sprintf("scale=-2:%s", height),
			"-c:v", "libx264",
			"-b:v", videoBitrate,
			"-maxrate", videoBitrate,
			"-bufsize", fmt.Sprintf("%dk", 2*parseInt(videoBitrate)),
			"-preset", "fast",
			"-g", "48",
			"-sc_threshold", "0",
			"-c:a", "aac",
			"-b:a", audioBitrate,
			"-hls_time", "6",
			"-hls_playlist_type", "vod",
			"-hls_segment_filename", filepath.Join(outputDir, "segment_%03d.ts"),
			opts.OutputPath,
		}
	} else {
		// Regular MP4 output
		args = []string{
			"-i", opts.InputPath,
			"-vf", fmt.Sprintf("scale=-2:%s", height),
			"-c:v", "libx264",
			"-b:v", videoBitrate,
			"-preset", "fast",
			"-c:a", "aac",
			"-b:a", audioBitrate,
			opts.OutputPath,
		}
	}

	cmd := exec.CommandContext(ctx, f.ffmpegPath, args...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg transcoding failed for %s: %w, output: %s", opts.Quality, err, string(output))
	}

	return nil
}

// TranscodeToAllQualities transcodes video to all supported qualities
func (f *FFmpegService) TranscodeToAllQualities(ctx context.Context, inputPath string, outputBasePath string, useHLS bool) (map[string]string, error) {
	qualities := []string{"360p", "480p", "720p", "1080p"}
	results := make(map[string]string)

	for _, quality := range qualities {
		var outputPath string
		var outputFile string

		if useHLS {
			outputDir := filepath.Join(outputBasePath, quality)
			outputFile = "playlist.m3u8"
			outputPath = filepath.Join(outputDir, outputFile)
		} else {
			outputDir := filepath.Join(outputBasePath, quality)
			outputFile = "video.mp4"
			outputPath = filepath.Join(outputDir, outputFile)
		}

		opts := TranscodeOptions{
			InputPath:  inputPath,
			OutputPath: outputPath,
			Quality:    quality,
			HLSOutput:  useHLS,
		}

		if err := f.TranscodeToQuality(ctx, opts); err != nil {
			// Log error but continue with other qualities
			fmt.Printf("Warning: Failed to transcode to %s: %v\n", quality, err)
			continue
		}

		results[quality] = outputPath
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("failed to transcode to any quality")
	}

	return results, nil
}

// GenerateMasterPlaylist creates an HLS master playlist for adaptive bitrate streaming
func (f *FFmpegService) GenerateMasterPlaylist(outputPath string, qualityPlaylists map[string]string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create master playlist: %w", err)
	}
	defer file.Close()

	// Write HLS header
	file.WriteString("#EXTM3U\n")
	file.WriteString("#EXT-X-VERSION:3\n\n")

	// Define stream info for each quality
	qualityInfo := map[string]struct {
		bandwidth  int
		resolution string
	}{
		"360p":  {bandwidth: 800000, resolution: "640x360"},
		"480p":  {bandwidth: 1400000, resolution: "854x480"},
		"720p":  {bandwidth: 2800000, resolution: "1280x720"},
		"1080p": {bandwidth: 5000000, resolution: "1920x1080"},
	}

	// Write stream information for each available quality
	for _, quality := range []string{"360p", "480p", "720p", "1080p"} {
		if playlistPath, exists := qualityPlaylists[quality]; exists {
			info := qualityInfo[quality]
			file.WriteString(fmt.Sprintf("#EXT-X-STREAM-INF:BANDWIDTH=%d,RESOLUTION=%s\n",
				info.bandwidth, info.resolution))

			// Get relative path from master playlist to quality playlist
			relPath, _ := filepath.Rel(filepath.Dir(outputPath), playlistPath)
			file.WriteString(relPath + "\n")
		}
	}

	return nil
}

// GenerateThumbnail extracts a thumbnail from the video at a specific timestamp
func (f *FFmpegService) GenerateThumbnail(ctx context.Context, inputPath string, outputPath string, timestamp int) error {
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create thumbnail directory: %w", err)
	}

	cmd := exec.CommandContext(ctx, f.ffmpegPath,
		"-i", inputPath,
		"-ss", fmt.Sprintf("%d", timestamp),
		"-vframes", "1",
		"-vf", "scale=320:-2",
		"-q:v", "2",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("thumbnail generation failed: %w, output: %s", err, string(output))
	}

	return nil
}

// ValidateVideoFormat checks if the video format is supported
func (f *FFmpegService) ValidateVideoFormat(ctx context.Context, inputPath string) error {
	metadata, err := f.GetVideoMetadata(ctx, inputPath)
	if err != nil {
		return fmt.Errorf("failed to get video metadata: %w", err)
	}

	// Check if video has valid dimensions
	if metadata.Width == 0 || metadata.Height == 0 {
		return fmt.Errorf("invalid video dimensions: %dx%d", metadata.Width, metadata.Height)
	}

	// Check if video has valid duration
	if metadata.Duration == 0 {
		return fmt.Errorf("invalid video duration: %d seconds", metadata.Duration)
	}

	supportedFormats := []string{"mp4", "mov", "avi", "mkv", "flv", "webm"}
	formatSupported := false
	for _, format := range supportedFormats {
		if strings.Contains(metadata.Format, format) {
			formatSupported = true
			break
		}
	}

	if !formatSupported {
		return fmt.Errorf("unsupported video format: %s", metadata.Format)
	}

	return nil
}

// Helper function to parse bitrate string to int
func parseInt(s string) int {
	s = strings.TrimSuffix(s, "k")
	val, _ := strconv.Atoi(s)
	return val
}
