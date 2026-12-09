// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRiskCheckResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetType(v string) *DescribeRiskCheckResultRequest
	GetAssetType() *string
	SetCurrentPage(v int32) *DescribeRiskCheckResultRequest
	GetCurrentPage() *int32
	SetGroupId(v int64) *DescribeRiskCheckResultRequest
	GetGroupId() *int64
	SetItemIds(v []*string) *DescribeRiskCheckResultRequest
	GetItemIds() []*string
	SetLang(v string) *DescribeRiskCheckResultRequest
	GetLang() *string
	SetName(v string) *DescribeRiskCheckResultRequest
	GetName() *string
	SetPageSize(v int32) *DescribeRiskCheckResultRequest
	GetPageSize() *int32
	SetQueryFlag(v string) *DescribeRiskCheckResultRequest
	GetQueryFlag() *string
	SetResourceOwnerId(v int64) *DescribeRiskCheckResultRequest
	GetResourceOwnerId() *int64
	SetRiskLevel(v string) *DescribeRiskCheckResultRequest
	GetRiskLevel() *string
	SetSourceIp(v string) *DescribeRiskCheckResultRequest
	GetSourceIp() *string
	SetStatus(v string) *DescribeRiskCheckResultRequest
	GetStatus() *string
}

type DescribeRiskCheckResultRequest struct {
	// Specifies the type of the Alibaba Cloud service to query. For more information about the risk check items corresponding to each service type, see the risk check item table after the response parameters in this topic.
	//
	// example:
	//
	// RDS
	AssetType *string `json:"AssetType,omitempty" xml:"AssetType,omitempty"`
	// Specifies the page number of the returned page. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the type of the check item to query. Valid values:
	//
	// - **1**: Identity authentication and permissions
	//
	// - **2**: Network access control
	//
	// - **3**: Log audit
	//
	// - **4**: Data security
	//
	// - **5**: Monitoring and alerting
	//
	// - **6**: Basic security protection
	//
	// > If you do not specify the check item type, all check item types are queried by default.
	//
	// example:
	//
	// 1
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The IDs of the check items. For more information about the risk check items corresponding to the IDs, see the risk check item table after the response parameters in this topic.
	//
	// example:
	//
	// 1
	ItemIds []*string `json:"ItemIds,omitempty" xml:"ItemIds,omitempty" type:"Repeated"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The name of the check item. For more information about the check item names and the corresponding risk check items, see the risk check item table after the response parameters in this topic.
	//
	// example:
	//
	// ALB_NetWorkAccessControl
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The number of check results to display on each page during a paged query. Default value: **20**, which indicates that 20 check results are displayed on each page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies the enabling status of the check item. Valid values:
	//
	// - **enabled**: Enabled
	//
	// - **disabled**: Disabled
	//
	// example:
	//
	// enabled
	QueryFlag       *string `json:"QueryFlag,omitempty" xml:"QueryFlag,omitempty"`
	ResourceOwnerId *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// Specifies the risk level of the check item to query. Valid values:
	//
	// - **high**: High
	//
	// - **medium**: Medium
	//
	// - **low**: Low
	//
	// example:
	//
	// high
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The IP address of the access source.
	//
	// example:
	//
	// 1.2.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// Specifies the status of the check result. Valid values:
	//
	// - **pass**: Passed
	//
	// - **failed**: Failed
	//
	// - **running**: Running
	//
	// - **waiting**: Waiting
	//
	// - **ignored**: Ignored
	//
	// - **falsePositive**: Marked as false positive
	//
	// example:
	//
	// pass
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeRiskCheckResultRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRiskCheckResultRequest) GoString() string {
	return s.String()
}

func (s *DescribeRiskCheckResultRequest) GetAssetType() *string {
	return s.AssetType
}

func (s *DescribeRiskCheckResultRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeRiskCheckResultRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *DescribeRiskCheckResultRequest) GetItemIds() []*string {
	return s.ItemIds
}

func (s *DescribeRiskCheckResultRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeRiskCheckResultRequest) GetName() *string {
	return s.Name
}

func (s *DescribeRiskCheckResultRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRiskCheckResultRequest) GetQueryFlag() *string {
	return s.QueryFlag
}

func (s *DescribeRiskCheckResultRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeRiskCheckResultRequest) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *DescribeRiskCheckResultRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeRiskCheckResultRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeRiskCheckResultRequest) SetAssetType(v string) *DescribeRiskCheckResultRequest {
	s.AssetType = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetCurrentPage(v int32) *DescribeRiskCheckResultRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetGroupId(v int64) *DescribeRiskCheckResultRequest {
	s.GroupId = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetItemIds(v []*string) *DescribeRiskCheckResultRequest {
	s.ItemIds = v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetLang(v string) *DescribeRiskCheckResultRequest {
	s.Lang = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetName(v string) *DescribeRiskCheckResultRequest {
	s.Name = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetPageSize(v int32) *DescribeRiskCheckResultRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetQueryFlag(v string) *DescribeRiskCheckResultRequest {
	s.QueryFlag = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetResourceOwnerId(v int64) *DescribeRiskCheckResultRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetRiskLevel(v string) *DescribeRiskCheckResultRequest {
	s.RiskLevel = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetSourceIp(v string) *DescribeRiskCheckResultRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) SetStatus(v string) *DescribeRiskCheckResultRequest {
	s.Status = &v
	return s
}

func (s *DescribeRiskCheckResultRequest) Validate() error {
	return dara.Validate(s)
}
