// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulTargetStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v string) *DescribeVulTargetStatisticsRequest
	GetResourceDirectoryAccountId() *string
	SetType(v string) *DescribeVulTargetStatisticsRequest
	GetType() *string
}

type DescribeVulTargetStatisticsRequest struct {
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of the vulnerability to query. Valid values:
	//
	// - **cve**: Linux vulnerability
	//
	// - **sys**: Windows vulnerability
	//
	// - **cms**: Web-CMS vulnerability
	//
	// - **emg**: Emergency vulnerability
	//
	// example:
	//
	// cve
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeVulTargetStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulTargetStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulTargetStatisticsRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVulTargetStatisticsRequest) GetType() *string {
	return s.Type
}

func (s *DescribeVulTargetStatisticsRequest) SetResourceDirectoryAccountId(v string) *DescribeVulTargetStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVulTargetStatisticsRequest) SetType(v string) *DescribeVulTargetStatisticsRequest {
	s.Type = &v
	return s
}

func (s *DescribeVulTargetStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
