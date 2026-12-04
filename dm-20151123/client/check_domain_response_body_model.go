// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckDomainResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDomainStatus(v int32) *CheckDomainResponseBody
	GetDomainStatus() *int32
	SetRequestId(v string) *CheckDomainResponseBody
	GetRequestId() *string
}

type CheckDomainResponseBody struct {
	// The domain name status. Indicates whether the verification is successful. Valid values:
	//
	// - **1**: Unavailable. The verification failed.
	//
	// - **Other than 1**: Available. The verification succeeded. For historical reasons, the actual returned value may be 0, 2, 3, or 4. Any value other than 1 indicates that the verification succeeded.
	//
	// example:
	//
	// 1
	DomainStatus *int32 `json:"DomainStatus,omitempty" xml:"DomainStatus,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F0B82E83-A1D9-4FE6-97D2-F4B231F80B02
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CheckDomainResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckDomainResponseBody) GoString() string {
	return s.String()
}

func (s *CheckDomainResponseBody) GetDomainStatus() *int32 {
	return s.DomainStatus
}

func (s *CheckDomainResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckDomainResponseBody) SetDomainStatus(v int32) *CheckDomainResponseBody {
	s.DomainStatus = &v
	return s
}

func (s *CheckDomainResponseBody) SetRequestId(v string) *CheckDomainResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckDomainResponseBody) Validate() error {
	return dara.Validate(s)
}
