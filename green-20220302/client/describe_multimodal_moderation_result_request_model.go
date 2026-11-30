// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMultimodalModerationResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetReqId(v string) *DescribeMultimodalModerationResultRequest
	GetReqId() *string
}

type DescribeMultimodalModerationResultRequest struct {
	// The Data.ReqId field returned by the MultimodalAsyncModeration operation. This parameter is required. If you do not specify this parameter, the operation returns an HTTP 400 error with the message "parameter is null(reqId)".
	//
	// example:
	//
	// AAAAA-BBBBB-AIXI-1314-CCCCC
	ReqId *string `json:"ReqId,omitempty" xml:"ReqId,omitempty"`
}

func (s DescribeMultimodalModerationResultRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMultimodalModerationResultRequest) GoString() string {
	return s.String()
}

func (s *DescribeMultimodalModerationResultRequest) GetReqId() *string {
	return s.ReqId
}

func (s *DescribeMultimodalModerationResultRequest) SetReqId(v string) *DescribeMultimodalModerationResultRequest {
	s.ReqId = &v
	return s
}

func (s *DescribeMultimodalModerationResultRequest) Validate() error {
	return dara.Validate(s)
}
