// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetObservabilityConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetObservabilityTag(v string) *GetObservabilityConfigResponseBody
	GetObservabilityTag() *string
	SetRequestId(v string) *GetObservabilityConfigResponseBody
	GetRequestId() *string
	SetStatus(v string) *GetObservabilityConfigResponseBody
	GetStatus() *string
}

type GetObservabilityConfigResponseBody struct {
	// example:
	//
	// kvcs-insight-0123456789abcdef0123456789abcdef
	ObservabilityTag *string `json:"ObservabilityTag,omitempty" xml:"ObservabilityTag,omitempty"`
	// example:
	//
	// request-id-xxx
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetObservabilityConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetObservabilityConfigResponseBody) GoString() string {
	return s.String()
}

func (s *GetObservabilityConfigResponseBody) GetObservabilityTag() *string {
	return s.ObservabilityTag
}

func (s *GetObservabilityConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetObservabilityConfigResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetObservabilityConfigResponseBody) SetObservabilityTag(v string) *GetObservabilityConfigResponseBody {
	s.ObservabilityTag = &v
	return s
}

func (s *GetObservabilityConfigResponseBody) SetRequestId(v string) *GetObservabilityConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetObservabilityConfigResponseBody) SetStatus(v string) *GetObservabilityConfigResponseBody {
	s.Status = &v
	return s
}

func (s *GetObservabilityConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
