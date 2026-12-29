// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v string) *DescribeVulConfigRequest
	GetResourceDirectoryAccountId() *string
	SetSourceIp(v string) *DescribeVulConfigRequest
	GetSourceIp() *string
	SetType(v string) *DescribeVulConfigRequest
	GetType() *string
}

type DescribeVulConfigRequest struct {
	// The ID of the member account in the Resource Directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address of the request.
	//
	// example:
	//
	// 113.110.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The type of the vulnerability management configuration. By default, configurations of all types are queried. Valid values:
	//
	// - **cve**: Linux software vulnerability
	//
	// - **sys**: Windows system vulnerability
	//
	// - **cms**: Web-CMS vulnerability
	//
	// - **app**: application vulnerability (web scanner)
	//
	// - **emg**: emergency vulnerability
	//
	// - **scanMode**: display real-risk vulnerabilities
	//
	// - **imageVulClean**: vulnerability retention period
	//
	// - **yum**: prioritize Alibaba Cloud repositories for vulnerability fixing
	//
	// example:
	//
	// cve
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeVulConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulConfigRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVulConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeVulConfigRequest) GetType() *string {
	return s.Type
}

func (s *DescribeVulConfigRequest) SetResourceDirectoryAccountId(v string) *DescribeVulConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVulConfigRequest) SetSourceIp(v string) *DescribeVulConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeVulConfigRequest) SetType(v string) *DescribeVulConfigRequest {
	s.Type = &v
	return s
}

func (s *DescribeVulConfigRequest) Validate() error {
	return dara.Validate(s)
}
