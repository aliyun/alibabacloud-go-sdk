// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveDesktopGroupConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveDesktopGroupConfigResponseBody
	GetRequestId() *string
}

type RemoveDesktopGroupConfigResponseBody struct {
	// The unique identifier of the API request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RemoveDesktopGroupConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveDesktopGroupConfigResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveDesktopGroupConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveDesktopGroupConfigResponseBody) SetRequestId(v string) *RemoveDesktopGroupConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveDesktopGroupConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
