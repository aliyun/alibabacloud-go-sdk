// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLicenseKeyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateLicenseKeyResponseBody
	GetRequestId() *string
}

type CreateLicenseKeyResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 12345678-1234-4ABC-8DEF-1234567890AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateLicenseKeyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateLicenseKeyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateLicenseKeyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateLicenseKeyResponseBody) SetRequestId(v string) *CreateLicenseKeyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateLicenseKeyResponseBody) Validate() error {
	return dara.Validate(s)
}
