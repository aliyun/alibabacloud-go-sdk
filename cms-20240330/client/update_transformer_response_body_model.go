// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTransformerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateTransformerResponseBody
	GetRequestId() *string
	SetTransformerId(v string) *UpdateTransformerResponseBody
	GetTransformerId() *string
}

type UpdateTransformerResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 0CEC5375-C554-562B-A65F-******
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the event processing flow.
	//
	// example:
	//
	// 1123123123123
	TransformerId *string `json:"transformerId,omitempty" xml:"transformerId,omitempty"`
}

func (s UpdateTransformerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTransformerResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTransformerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTransformerResponseBody) GetTransformerId() *string {
	return s.TransformerId
}

func (s *UpdateTransformerResponseBody) SetRequestId(v string) *UpdateTransformerResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTransformerResponseBody) SetTransformerId(v string) *UpdateTransformerResponseBody {
	s.TransformerId = &v
	return s
}

func (s *UpdateTransformerResponseBody) Validate() error {
	return dara.Validate(s)
}
