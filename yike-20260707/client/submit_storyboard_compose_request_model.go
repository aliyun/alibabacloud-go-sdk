// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardComposeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComposeParams(v string) *SubmitStoryboardComposeRequest
	GetComposeParams() *string
	SetStoryboardId(v string) *SubmitStoryboardComposeRequest
	GetStoryboardId() *string
}

type SubmitStoryboardComposeRequest struct {
	// The composition parameters in JSON string format. This parameter is optional. Fields:
	//
	// - subtitleParams (Object): The subtitle parameter object, which is passed through to the engine as-is.
	//
	// - bgmUrl (String): The URL of the background music. The URL must start with http:// or https:// and be no more than 2,048 characters in length. Otherwise, the request is rejected.
	//
	// - shotIds (Array): The array of shot IDs that participate in the composition and their sequence. By default, all completed shots are used. If this field is specified, each item must be a completed shot that has the status of completed and video artifacts generated. Otherwise, the request is rejected.
	//
	// example:
	//
	// "{\"bgmUrl\":\"https://example.com/bgm.mp3\",\"shotIds\":[\"shot_001\",\"shot_002\"]}"
	ComposeParams *string `json:"ComposeParams,omitempty" xml:"ComposeParams,omitempty"`
	// The storyboard ID.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
}

func (s SubmitStoryboardComposeRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardComposeRequest) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardComposeRequest) GetComposeParams() *string {
	return s.ComposeParams
}

func (s *SubmitStoryboardComposeRequest) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *SubmitStoryboardComposeRequest) SetComposeParams(v string) *SubmitStoryboardComposeRequest {
	s.ComposeParams = &v
	return s
}

func (s *SubmitStoryboardComposeRequest) SetStoryboardId(v string) *SubmitStoryboardComposeRequest {
	s.StoryboardId = &v
	return s
}

func (s *SubmitStoryboardComposeRequest) Validate() error {
	return dara.Validate(s)
}
