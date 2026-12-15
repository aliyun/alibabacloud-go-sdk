// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntelligentAuditConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuditStatus(v string) *DescribeIntelligentAuditConfigsRequest
	GetAuditStatus() *string
	SetDBInstanceNames(v string) *DescribeIntelligentAuditConfigsRequest
	GetDBInstanceNames() *string
	SetMaxResults(v int32) *DescribeIntelligentAuditConfigsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeIntelligentAuditConfigsRequest
	GetNextToken() *string
	SetRegionId(v string) *DescribeIntelligentAuditConfigsRequest
	GetRegionId() *string
}

type DescribeIntelligentAuditConfigsRequest struct {
	// The configuration status filter for discovery mode. If this parameter is not specified, the server processes it as ACTIVE by default.
	//
	// example:
	//
	// ACTIVE
	AuditStatus *string `json:"AuditStatus,omitempty" xml:"AuditStatus,omitempty"`
	// The list of instance IDs. Separate multiple IDs with commas. You can specify up to 100 instance IDs. If this parameter is left empty, the system discovers the instances for which SQL analysis is enabled in the current region under the current account.
	//
	// example:
	//
	// rm-uf6wjk5xxxxxxx,rm-bp1xxxxxxx
	DBInstanceNames *string `json:"DBInstanceNames,omitempty" xml:"DBInstanceNames,omitempty"`
	// The maximum number of instances per page in discovery mode. If this parameter is not specified, the server processes it as 100 by default. The maximum value is 500.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination cursor for discovery mode. Do not specify this parameter in the first request. For subsequent requests, pass the NextToken value returned in the response.
	//
	// example:
	//
	// opaque-token-from-previous-response
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The region ID. This parameter is required in discovery mode and recommended in specified instance mode.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeIntelligentAuditConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntelligentAuditConfigsRequest) GoString() string {
	return s.String()
}

func (s *DescribeIntelligentAuditConfigsRequest) GetAuditStatus() *string {
	return s.AuditStatus
}

func (s *DescribeIntelligentAuditConfigsRequest) GetDBInstanceNames() *string {
	return s.DBInstanceNames
}

func (s *DescribeIntelligentAuditConfigsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeIntelligentAuditConfigsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeIntelligentAuditConfigsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeIntelligentAuditConfigsRequest) SetAuditStatus(v string) *DescribeIntelligentAuditConfigsRequest {
	s.AuditStatus = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsRequest) SetDBInstanceNames(v string) *DescribeIntelligentAuditConfigsRequest {
	s.DBInstanceNames = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsRequest) SetMaxResults(v int32) *DescribeIntelligentAuditConfigsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsRequest) SetNextToken(v string) *DescribeIntelligentAuditConfigsRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsRequest) SetRegionId(v string) *DescribeIntelligentAuditConfigsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeIntelligentAuditConfigsRequest) Validate() error {
	return dara.Validate(s)
}
