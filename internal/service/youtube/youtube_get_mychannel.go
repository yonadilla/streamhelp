package youtube

import (
	"context"
	"fmt"

	"google.golang.org/api/youtube/v3"
)

func (s *YoutubeService) GetChannelInfo(ctx context.Context, userID int)(*youtube.Channel, error){
	youtubeService, err := s.GetYouTubeAPIService(ctx, userID)

	if err != nil {
		return  nil, fmt.Errorf("failed getting youtube service : %v", err)
	}

	call := youtubeService.Channels.List([]string{"snippet"}).Mine(true)
	response, err := call.Do()

	if err != nil {
		return nil, fmt.Errorf("failed getting channel : %v", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("response empty : %v" , err)
	}
	return response.Items[0], nil
}