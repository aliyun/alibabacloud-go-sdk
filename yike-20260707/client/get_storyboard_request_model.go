// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStoryboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetStoryboardId(v string) *GetStoryboardRequest
	GetStoryboardId() *string
}

type GetStoryboardRequest struct {
	// The ID of the storyboard. This ID is returned by the CreateStoryboard operation and serves as the unique identifier for the storyboard.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
}

func (s GetStoryboardRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStoryboardRequest) GoString() string {
	return s.String()
}

func (s *GetStoryboardRequest) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *GetStoryboardRequest) SetStoryboardId(v string) *GetStoryboardRequest {
	s.StoryboardId = &v
	return s
}

func (s *GetStoryboardRequest) Validate() error {
	return dara.Validate(s)
}
