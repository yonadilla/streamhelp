package youtube

import (
	"context"
	"fmt"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

func (s *YoutubeService) GetYouTubeAPIService(ctx context.Context, userID int) (*youtube.Service, error) {
	client, err := s.GetYouTubeClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	youtubeService, err := youtube.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat instance Youtube API service: %w", err)
	}
	return youtubeService, nil
}
