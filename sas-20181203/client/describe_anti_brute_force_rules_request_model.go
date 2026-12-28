// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAntiBruteForceRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeAntiBruteForceRulesRequest
	GetCurrentPage() *int32
	SetId(v int64) *DescribeAntiBruteForceRulesRequest
	GetId() *int64
	SetName(v string) *DescribeAntiBruteForceRulesRequest
	GetName() *string
	SetPageSize(v string) *DescribeAntiBruteForceRulesRequest
	GetPageSize() *string
	SetResourceDirectoryAccountId(v int64) *DescribeAntiBruteForceRulesRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeAntiBruteForceRulesRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *DescribeAntiBruteForceRulesRequest
	GetSourceIp() *string
}

type DescribeAntiBruteForceRulesRequest struct {
	// Specifies the page number from which to display the query results. Default value: **1**, which indicates that the first page is displayed.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The ID of the rule against brute-force attacks.
	//
	// >You can invoke the [DescribeAntiBruteForceRules](~~DescribeAntiBruteForceRules~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 1141****
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the rule against brute-force attacks.
	//
	// example:
	//
	// testName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The maximum number of entries to return on each page in a paging query.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource directory. The member account is an Alibaba Cloud account.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 121.69.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeAntiBruteForceRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAntiBruteForceRulesRequest) GoString() string {
	return s.String()
}

func (s *DescribeAntiBruteForceRulesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeAntiBruteForceRulesRequest) GetId() *int64 {
	return s.Id
}

func (s *DescribeAntiBruteForceRulesRequest) GetName() *string {
	return s.Name
}

func (s *DescribeAntiBruteForceRulesRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *DescribeAntiBruteForceRulesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAntiBruteForceRulesRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeAntiBruteForceRulesRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeAntiBruteForceRulesRequest) SetCurrentPage(v int32) *DescribeAntiBruteForceRulesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeAntiBruteForceRulesRequest) SetId(v int64) *DescribeAntiBruteForceRulesRequest {
	s.Id = &v
	return s
}

func (s *DescribeAntiBruteForceRulesRequest) SetName(v string) *DescribeAntiBruteForceRulesRequest {
	s.Name = &v
	return s
}

func (s *DescribeAntiBruteForceRulesRequest) SetPageSize(v string) *DescribeAntiBruteForceRulesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAntiBruteForceRulesRequest) SetResourceDirectoryAccountId(v int64) *DescribeAntiBruteForceRulesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAntiBruteForceRulesRequest) SetResourceOwnerId(v int64) *DescribeAntiBruteForceRulesRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeAntiBruteForceRulesRequest) SetSourceIp(v string) *DescribeAntiBruteForceRulesRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeAntiBruteForceRulesRequest) Validate() error {
	return dara.Validate(s)
}
