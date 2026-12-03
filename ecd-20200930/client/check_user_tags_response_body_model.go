// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckUserTagsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v bool) *CheckUserTagsResponseBody
	GetData() *bool
	SetRequestId(v string) *CheckUserTagsResponseBody
	GetRequestId() *string
}

type CheckUserTagsResponseBody struct {
	// Indicates whether user instances have the specified tags.
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CheckUserTagsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckUserTagsResponseBody) GoString() string {
	return s.String()
}

func (s *CheckUserTagsResponseBody) GetData() *bool {
	return s.Data
}

func (s *CheckUserTagsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckUserTagsResponseBody) SetData(v bool) *CheckUserTagsResponseBody {
	s.Data = &v
	return s
}

func (s *CheckUserTagsResponseBody) SetRequestId(v string) *CheckUserTagsResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckUserTagsResponseBody) Validate() error {
	return dara.Validate(s)
}
