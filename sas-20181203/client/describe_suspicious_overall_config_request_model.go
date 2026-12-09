// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSuspiciousOverallConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeSuspiciousOverallConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeSuspiciousOverallConfigRequest
	GetSourceIp() *string
	SetType(v string) *DescribeSuspiciousOverallConfigRequest
	GetType() *string
}

type DescribeSuspiciousOverallConfigRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 39.161.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The switch type. Valid values:
	//
	// - **auto_breaking**: Anti-virus.
	//
	// - **ransomware_breaking**: Anti-ransomware (decoy capture).
	//
	// - **webshell_cloud_breaking**: Web shell connection defense.
	//
	// - **alinet**: Malicious network behavior defense.
	//
	// - **k8s_log_analysis**: Container K8s threat detection.
	//
	// - **alisecguard**: Client self-protection defense mode.
	//
	// This parameter is required.
	//
	// example:
	//
	// auto_breaking
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeSuspiciousOverallConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSuspiciousOverallConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeSuspiciousOverallConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSuspiciousOverallConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSuspiciousOverallConfigRequest) GetType() *string {
	return s.Type
}

func (s *DescribeSuspiciousOverallConfigRequest) SetResourceDirectoryAccountId(v int64) *DescribeSuspiciousOverallConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSuspiciousOverallConfigRequest) SetSourceIp(v string) *DescribeSuspiciousOverallConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSuspiciousOverallConfigRequest) SetType(v string) *DescribeSuspiciousOverallConfigRequest {
	s.Type = &v
	return s
}

func (s *DescribeSuspiciousOverallConfigRequest) Validate() error {
	return dara.Validate(s)
}
