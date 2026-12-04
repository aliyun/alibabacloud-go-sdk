// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelCreateImageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CancelCreateImageResponseBody
	GetRequestId() *string
}

type CancelCreateImageResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CancelCreateImageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelCreateImageResponseBody) GoString() string {
	return s.String()
}

func (s *CancelCreateImageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelCreateImageResponseBody) SetRequestId(v string) *CancelCreateImageResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelCreateImageResponseBody) Validate() error {
	return dara.Validate(s)
}
