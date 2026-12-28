// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSasInstallCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *SasInstallCodeRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *SasInstallCodeRequest
	GetSourceIp() *string
}

type SasInstallCodeRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 120.41.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s SasInstallCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s SasInstallCodeRequest) GoString() string {
	return s.String()
}

func (s *SasInstallCodeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *SasInstallCodeRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *SasInstallCodeRequest) SetResourceDirectoryAccountId(v int64) *SasInstallCodeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *SasInstallCodeRequest) SetSourceIp(v string) *SasInstallCodeRequest {
	s.SourceIp = &v
	return s
}

func (s *SasInstallCodeRequest) Validate() error {
	return dara.Validate(s)
}
