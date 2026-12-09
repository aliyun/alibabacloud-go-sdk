// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLLogContextRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnchorMessage(v string) *GetRLLogContextRequest
	GetAnchorMessage() *string
	SetAnchorTime(v string) *GetRLLogContextRequest
	GetAnchorTime() *string
	SetCollectTime(v string) *GetRLLogContextRequest
	GetCollectTime() *string
}

type GetRLLogContextRequest struct {
	// The text of the anchor log. The fallback path locates the log by prefix matching. This value is from Fatal[].RawMessage.
	//
	// example:
	//
	// [rank0]: torch.OutOfMemoryError: CUDA out of memory. Tried to allocate 2.00 GiB
	AnchorMessage *string `json:"AnchorMessage,omitempty" xml:"AnchorMessage,omitempty"`
	// The timestamp of the anchor log line in UTC RFC3339 format with second precision.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-08-05T16:36:55Z
	AnchorTime *string `json:"AnchorTime,omitempty" xml:"AnchorTime,omitempty"`
	// The agent_collect_time of the anchor line as a nanosecond string. This value is from Fatal[].CollectNs. If this parameter is provided, the exact path is used.
	//
	// example:
	//
	// 1785947815190122847
	CollectTime *string `json:"CollectTime,omitempty" xml:"CollectTime,omitempty"`
}

func (s GetRLLogContextRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRLLogContextRequest) GoString() string {
	return s.String()
}

func (s *GetRLLogContextRequest) GetAnchorMessage() *string {
	return s.AnchorMessage
}

func (s *GetRLLogContextRequest) GetAnchorTime() *string {
	return s.AnchorTime
}

func (s *GetRLLogContextRequest) GetCollectTime() *string {
	return s.CollectTime
}

func (s *GetRLLogContextRequest) SetAnchorMessage(v string) *GetRLLogContextRequest {
	s.AnchorMessage = &v
	return s
}

func (s *GetRLLogContextRequest) SetAnchorTime(v string) *GetRLLogContextRequest {
	s.AnchorTime = &v
	return s
}

func (s *GetRLLogContextRequest) SetCollectTime(v string) *GetRLLogContextRequest {
	s.CollectTime = &v
	return s
}

func (s *GetRLLogContextRequest) Validate() error {
	return dara.Validate(s)
}
