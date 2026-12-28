// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePropertyUsageTopRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribePropertyUsageTopRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *DescribePropertyUsageTopRequest
	GetType() *string
}

type DescribePropertyUsageTopRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of Asset Fingerprints. Valid values:
	//
	// - **port**: port
	//
	// - **process**: process
	//
	// - **software**: software
	//
	// - **user**: account
	//
	// - **sca**: middleware
	//
	// This parameter is required.
	//
	// example:
	//
	// port
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribePropertyUsageTopRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyUsageTopRequest) GoString() string {
	return s.String()
}

func (s *DescribePropertyUsageTopRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePropertyUsageTopRequest) GetType() *string {
	return s.Type
}

func (s *DescribePropertyUsageTopRequest) SetResourceDirectoryAccountId(v int64) *DescribePropertyUsageTopRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePropertyUsageTopRequest) SetType(v string) *DescribePropertyUsageTopRequest {
	s.Type = &v
	return s
}

func (s *DescribePropertyUsageTopRequest) Validate() error {
	return dara.Validate(s)
}
