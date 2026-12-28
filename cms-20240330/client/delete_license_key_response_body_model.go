// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLicenseKeyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteLicenseKeyResponseBody
	GetRequestId() *string
}

type DeleteLicenseKeyResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 12345678-1234-4ABC-8DEF-1234567890AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteLicenseKeyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteLicenseKeyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteLicenseKeyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteLicenseKeyResponseBody) SetRequestId(v string) *DeleteLicenseKeyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteLicenseKeyResponseBody) Validate() error {
	return dara.Validate(s)
}
