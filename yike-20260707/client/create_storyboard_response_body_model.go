// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateStoryboardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateStoryboardResponseBody
	GetRequestId() *string
	SetStoryboardId(v string) *CreateStoryboardResponseBody
	GetStoryboardId() *string
}

type CreateStoryboardResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// ******11-DB8D-4A9A-875B-275798******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The storyboard ID.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
}

func (s CreateStoryboardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateStoryboardResponseBody) GoString() string {
	return s.String()
}

func (s *CreateStoryboardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateStoryboardResponseBody) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *CreateStoryboardResponseBody) SetRequestId(v string) *CreateStoryboardResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateStoryboardResponseBody) SetStoryboardId(v string) *CreateStoryboardResponseBody {
	s.StoryboardId = &v
	return s
}

func (s *CreateStoryboardResponseBody) Validate() error {
	return dara.Validate(s)
}
