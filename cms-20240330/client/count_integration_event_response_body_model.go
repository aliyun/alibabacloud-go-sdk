// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountIntegrationEventResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int32) *CountIntegrationEventResponseBody
	GetData() *int32
	SetRequestId(v string) *CountIntegrationEventResponseBody
	GetRequestId() *string
}

type CountIntegrationEventResponseBody struct {
	// The number of access event records for the specified integration access policy over the last 24 hours. The value is `0` if no matching records are found or if the event count query fails.
	//
	// example:
	//
	// 0
	Data *int32 `json:"data,omitempty" xml:"data,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12AB34CD-56EF-4789-9ABC-0123456789AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CountIntegrationEventResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CountIntegrationEventResponseBody) GoString() string {
	return s.String()
}

func (s *CountIntegrationEventResponseBody) GetData() *int32 {
	return s.Data
}

func (s *CountIntegrationEventResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CountIntegrationEventResponseBody) SetData(v int32) *CountIntegrationEventResponseBody {
	s.Data = &v
	return s
}

func (s *CountIntegrationEventResponseBody) SetRequestId(v string) *CountIntegrationEventResponseBody {
	s.RequestId = &v
	return s
}

func (s *CountIntegrationEventResponseBody) Validate() error {
	return dara.Validate(s)
}
