// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSchedulingPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteSchedulingPolicyResponseBody
	GetRequestId() *string
}

type DeleteSchedulingPolicyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteSchedulingPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSchedulingPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSchedulingPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSchedulingPolicyResponseBody) SetRequestId(v string) *DeleteSchedulingPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSchedulingPolicyResponseBody) Validate() error {
	return dara.Validate(s)
}
