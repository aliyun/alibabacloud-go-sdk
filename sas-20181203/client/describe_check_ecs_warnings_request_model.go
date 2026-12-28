// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCheckEcsWarningsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeCheckEcsWarningsRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeCheckEcsWarningsRequest
	GetSourceIp() *string
}

type DescribeCheckEcsWarningsRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 1.2.3.4
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeCheckEcsWarningsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCheckEcsWarningsRequest) GoString() string {
	return s.String()
}

func (s *DescribeCheckEcsWarningsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCheckEcsWarningsRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeCheckEcsWarningsRequest) SetResourceDirectoryAccountId(v int64) *DescribeCheckEcsWarningsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCheckEcsWarningsRequest) SetSourceIp(v string) *DescribeCheckEcsWarningsRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeCheckEcsWarningsRequest) Validate() error {
	return dara.Validate(s)
}
