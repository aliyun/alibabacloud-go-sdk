// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTransformerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateTransformerResponseBody
	GetRequestId() *string
	SetTransformerId(v string) *CreateTransformerResponseBody
	GetTransformerId() *string
}

type CreateTransformerResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the created event processing flow.
	//
	// example:
	//
	// 1123123123123
	TransformerId *string `json:"transformerId,omitempty" xml:"transformerId,omitempty"`
}

func (s CreateTransformerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateTransformerResponseBody) GoString() string {
	return s.String()
}

func (s *CreateTransformerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateTransformerResponseBody) GetTransformerId() *string {
	return s.TransformerId
}

func (s *CreateTransformerResponseBody) SetRequestId(v string) *CreateTransformerResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateTransformerResponseBody) SetTransformerId(v string) *CreateTransformerResponseBody {
	s.TransformerId = &v
	return s
}

func (s *CreateTransformerResponseBody) Validate() error {
	return dara.Validate(s)
}
