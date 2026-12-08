// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iArchiveAgentSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ArchiveAgentSessionResponseBody
	GetRequestId() *string
}

type ArchiveAgentSessionResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ArchiveAgentSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ArchiveAgentSessionResponseBody) GoString() string {
	return s.String()
}

func (s *ArchiveAgentSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ArchiveAgentSessionResponseBody) SetRequestId(v string) *ArchiveAgentSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *ArchiveAgentSessionResponseBody) Validate() error {
	return dara.Validate(s)
}
