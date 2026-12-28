// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUuidVulNumClassifyStatisticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageVul(v bool) *DescribeUuidVulNumClassifyStatisticRequest
	GetImageVul() *bool
	SetResourceDirectoryAccountId(v int64) *DescribeUuidVulNumClassifyStatisticRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v string) *DescribeUuidVulNumClassifyStatisticRequest
	GetUuids() *string
}

type DescribeUuidVulNumClassifyStatisticRequest struct {
	// Specifies whether to query the statistics of image vulnerabilities. Valid values:
	//
	// - true: The Uuids parameter specifies image IDs.
	//
	// - false: The Uuids parameter specifies server UUIDs.
	//
	// Default value: false.
	//
	// example:
	//
	// true
	ImageVul *bool `json:"ImageVul,omitempty" xml:"ImageVul,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The unique identifiers of the assets. If ImageVul is set to false, specify the UUIDs of the servers. If ImageVul is set to true, specify the image IDs. Separate multiple values with commas (,).
	//
	// This parameter is required.
	//
	// example:
	//
	// 391abd09184cbd3743d7f5ec125d****,
	//
	// e6aeb2a5b6004479398b0bcd1160****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s DescribeUuidVulNumClassifyStatisticRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUuidVulNumClassifyStatisticRequest) GoString() string {
	return s.String()
}

func (s *DescribeUuidVulNumClassifyStatisticRequest) GetImageVul() *bool {
	return s.ImageVul
}

func (s *DescribeUuidVulNumClassifyStatisticRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeUuidVulNumClassifyStatisticRequest) GetUuids() *string {
	return s.Uuids
}

func (s *DescribeUuidVulNumClassifyStatisticRequest) SetImageVul(v bool) *DescribeUuidVulNumClassifyStatisticRequest {
	s.ImageVul = &v
	return s
}

func (s *DescribeUuidVulNumClassifyStatisticRequest) SetResourceDirectoryAccountId(v int64) *DescribeUuidVulNumClassifyStatisticRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeUuidVulNumClassifyStatisticRequest) SetUuids(v string) *DescribeUuidVulNumClassifyStatisticRequest {
	s.Uuids = &v
	return s
}

func (s *DescribeUuidVulNumClassifyStatisticRequest) Validate() error {
	return dara.Validate(s)
}
