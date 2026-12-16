// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStoryboardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetStoryboardResponseBody
	GetRequestId() *string
	SetStoryboard(v string) *GetStoryboardResponseBody
	GetStoryboard() *string
}

type GetStoryboardResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// ******11-DB8D-4A9A-875B-275798******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The complete JSON of the storyboard.
	//
	// example:
	//
	// {"xxx":"xxx"}
	Storyboard *string `json:"Storyboard,omitempty" xml:"Storyboard,omitempty"`
}

func (s GetStoryboardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStoryboardResponseBody) GoString() string {
	return s.String()
}

func (s *GetStoryboardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStoryboardResponseBody) GetStoryboard() *string {
	return s.Storyboard
}

func (s *GetStoryboardResponseBody) SetRequestId(v string) *GetStoryboardResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStoryboardResponseBody) SetStoryboard(v string) *GetStoryboardResponseBody {
	s.Storyboard = &v
	return s
}

func (s *GetStoryboardResponseBody) Validate() error {
	return dara.Validate(s)
}
