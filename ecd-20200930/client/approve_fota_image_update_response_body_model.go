// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveFotaImageUpdateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ApproveFotaImageUpdateResponseBody
	GetRequestId() *string
}

type ApproveFotaImageUpdateResponseBody struct {
	// The unique ID of the API request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ApproveFotaImageUpdateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ApproveFotaImageUpdateResponseBody) GoString() string {
	return s.String()
}

func (s *ApproveFotaImageUpdateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ApproveFotaImageUpdateResponseBody) SetRequestId(v string) *ApproveFotaImageUpdateResponseBody {
	s.RequestId = &v
	return s
}

func (s *ApproveFotaImageUpdateResponseBody) Validate() error {
	return dara.Validate(s)
}
