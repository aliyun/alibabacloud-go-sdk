// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSuspiciousUUIDConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeSuspiciousUUIDConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *DescribeSuspiciousUUIDConfigRequest
	GetType() *string
}

type DescribeSuspiciousUUIDConfigRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of proactive defense to query. Valid values:
	//
	// - **auto_breaking**: anti-virus
	//
	// - **ransomware_breaking**: anti-ransomware (bait capture)
	//
	// - **webshell_cloud_breaking**: web shell connection defense
	//
	// - **alinet**: malicious network behavior defense
	//
	// - **alisecguard**: client self-protection
	//
	// This parameter is required.
	//
	// example:
	//
	// alinet
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeSuspiciousUUIDConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSuspiciousUUIDConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeSuspiciousUUIDConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSuspiciousUUIDConfigRequest) GetType() *string {
	return s.Type
}

func (s *DescribeSuspiciousUUIDConfigRequest) SetResourceDirectoryAccountId(v int64) *DescribeSuspiciousUUIDConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSuspiciousUUIDConfigRequest) SetType(v string) *DescribeSuspiciousUUIDConfigRequest {
	s.Type = &v
	return s
}

func (s *DescribeSuspiciousUUIDConfigRequest) Validate() error {
	return dara.Validate(s)
}
