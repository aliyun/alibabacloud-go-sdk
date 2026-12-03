// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserTagsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteUserTagsResponseBody
	GetRequestId() *string
}

type DeleteUserTagsResponseBody struct {
	// The unique identifier of the API request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteUserTagsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserTagsResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteUserTagsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteUserTagsResponseBody) SetRequestId(v string) *DeleteUserTagsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteUserTagsResponseBody) Validate() error {
	return dara.Validate(s)
}
