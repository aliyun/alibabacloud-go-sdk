// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSearchServerlessResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DisableSearchServerlessResponseBody
	GetRequestId() *string
}

type DisableSearchServerlessResponseBody struct {
	// The unique identifier of the request, which is used to locate the request. This is not a background task ID.
	//
	// example:
	//
	// 5E71541A-6007-4DCC-A38A-F872C31FEB45
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DisableSearchServerlessResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableSearchServerlessResponseBody) GoString() string {
	return s.String()
}

func (s *DisableSearchServerlessResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableSearchServerlessResponseBody) SetRequestId(v string) *DisableSearchServerlessResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableSearchServerlessResponseBody) Validate() error {
	return dara.Validate(s)
}
