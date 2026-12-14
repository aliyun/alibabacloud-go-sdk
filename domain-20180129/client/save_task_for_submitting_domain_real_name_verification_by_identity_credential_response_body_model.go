// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody
	GetRequestId() *string
	SetTaskNo(v string) *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody
	GetTaskNo() *string
}

type SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody struct {
	// The unique request ID.
	//
	// example:
	//
	// 51D584A2-0CCD-4336-AD7D-1AD4C67B5545
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The task ID.
	//
	// example:
	//
	// f1382d65-bab3-48ae-b61f-6680cc3595bf
	TaskNo *string `json:"TaskNo,omitempty" xml:"TaskNo,omitempty"`
}

func (s SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody) GoString() string {
	return s.String()
}

func (s *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody) GetTaskNo() *string {
	return s.TaskNo
}

func (s *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody) SetRequestId(v string) *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody {
	s.RequestId = &v
	return s
}

func (s *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody) SetTaskNo(v string) *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody {
	s.TaskNo = &v
	return s
}

func (s *SaveTaskForSubmittingDomainRealNameVerificationByIdentityCredentialResponseBody) Validate() error {
	return dara.Validate(s)
}
