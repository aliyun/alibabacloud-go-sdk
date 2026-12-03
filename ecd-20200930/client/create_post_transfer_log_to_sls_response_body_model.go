// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePostTransferLogToSlsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreatePostTransferLogToSlsResponseBody
	GetRequestId() *string
}

type CreatePostTransferLogToSlsResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreatePostTransferLogToSlsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreatePostTransferLogToSlsResponseBody) GoString() string {
	return s.String()
}

func (s *CreatePostTransferLogToSlsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreatePostTransferLogToSlsResponseBody) SetRequestId(v string) *CreatePostTransferLogToSlsResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreatePostTransferLogToSlsResponseBody) Validate() error {
	return dara.Validate(s)
}
