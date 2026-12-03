// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserTagsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateUserTagsResponseBody
	GetRequestId() *string
}

type CreateUserTagsResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateUserTagsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateUserTagsResponseBody) GoString() string {
	return s.String()
}

func (s *CreateUserTagsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateUserTagsResponseBody) SetRequestId(v string) *CreateUserTagsResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateUserTagsResponseBody) Validate() error {
	return dara.Validate(s)
}
