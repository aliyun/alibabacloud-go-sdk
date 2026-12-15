// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableTransformerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DisableTransformerResponseBody
	GetRequestId() *string
	SetTransformerId(v string) *DisableTransformerResponseBody
	GetTransformerId() *string
}

type DisableTransformerResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 0CEC5375-C554-562B-A65F-***
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the event processing flow.
	//
	// example:
	//
	// 1123123123123
	TransformerId *string `json:"transformerId,omitempty" xml:"transformerId,omitempty"`
}

func (s DisableTransformerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableTransformerResponseBody) GoString() string {
	return s.String()
}

func (s *DisableTransformerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableTransformerResponseBody) GetTransformerId() *string {
	return s.TransformerId
}

func (s *DisableTransformerResponseBody) SetRequestId(v string) *DisableTransformerResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableTransformerResponseBody) SetTransformerId(v string) *DisableTransformerResponseBody {
	s.TransformerId = &v
	return s
}

func (s *DisableTransformerResponseBody) Validate() error {
	return dara.Validate(s)
}
