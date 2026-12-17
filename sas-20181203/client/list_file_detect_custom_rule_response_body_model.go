// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFileDetectCustomRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListFileDetectCustomRuleResponseBodyData) *ListFileDetectCustomRuleResponseBody
	GetData() []*ListFileDetectCustomRuleResponseBodyData
	SetPageInfo(v *ListFileDetectCustomRuleResponseBodyPageInfo) *ListFileDetectCustomRuleResponseBody
	GetPageInfo() *ListFileDetectCustomRuleResponseBodyPageInfo
	SetRequestId(v string) *ListFileDetectCustomRuleResponseBody
	GetRequestId() *string
}

type ListFileDetectCustomRuleResponseBody struct {
	// The data details.
	Data []*ListFileDetectCustomRuleResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The pagination information.
	PageInfo *ListFileDetectCustomRuleResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 52870893-48A7-5A9E-9E05-6253E5B6****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListFileDetectCustomRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomRuleResponseBody) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomRuleResponseBody) GetData() []*ListFileDetectCustomRuleResponseBodyData {
	return s.Data
}

func (s *ListFileDetectCustomRuleResponseBody) GetPageInfo() *ListFileDetectCustomRuleResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListFileDetectCustomRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListFileDetectCustomRuleResponseBody) SetData(v []*ListFileDetectCustomRuleResponseBodyData) *ListFileDetectCustomRuleResponseBody {
	s.Data = v
	return s
}

func (s *ListFileDetectCustomRuleResponseBody) SetPageInfo(v *ListFileDetectCustomRuleResponseBodyPageInfo) *ListFileDetectCustomRuleResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListFileDetectCustomRuleResponseBody) SetRequestId(v string) *ListFileDetectCustomRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFileDetectCustomRuleResponseBodyData struct {
	// The selected asset scope. Valid values:
	//
	// - **all_bucket**: All buckets.
	//
	// example:
	//
	// all_bucket
	AssetSelectionFlag *string `json:"AssetSelectionFlag,omitempty" xml:"AssetSelectionFlag,omitempty"`
	// The list of buckets where the rule takes effect.
	BucketList []*string `json:"BucketList,omitempty" xml:"BucketList,omitempty" type:"Repeated"`
	// The description.
	//
	// example:
	//
	// Custom defense configuration
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the threat tag.
	//
	// example:
	//
	// WebShell
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// The time when the rule was last modified. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1731290400000
	GmtModified *int64 `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The rule IDs.
	//
	// example:
	//
	// 8199
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The remark.
	//
	// example:
	//
	// Core business directory detection rule
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The risk level. Valid values:
	//
	// - **high**: High-risk.
	//
	// - **medium**: Medium-risk.
	//
	// - **low**: Low-risk.
	//
	// example:
	//
	// medium
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The rule content.
	RuleContent []*ListFileDetectCustomRuleResponseBodyDataRuleContent `json:"RuleContent,omitempty" xml:"RuleContent,omitempty" type:"Repeated"`
	// The product type for which the rule takes effect. Valid values:
	//
	// - **OSS**: Object Storage Service (OSS).
	//
	// - **NAS**: File Storage NAS.
	//
	// This parameter may be empty for historical rules.
	//
	// example:
	//
	// OSS
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The status of the rule. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListFileDetectCustomRuleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomRuleResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetAssetSelectionFlag() *string {
	return s.AssetSelectionFlag
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetBucketList() []*string {
	return s.BucketList
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetEventName() *string {
	return s.EventName
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetRemark() *string {
	return s.Remark
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetRuleContent() []*ListFileDetectCustomRuleResponseBodyDataRuleContent {
	return s.RuleContent
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetSource() *string {
	return s.Source
}

func (s *ListFileDetectCustomRuleResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetAssetSelectionFlag(v string) *ListFileDetectCustomRuleResponseBodyData {
	s.AssetSelectionFlag = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetBucketList(v []*string) *ListFileDetectCustomRuleResponseBodyData {
	s.BucketList = v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetDescription(v string) *ListFileDetectCustomRuleResponseBodyData {
	s.Description = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetEventName(v string) *ListFileDetectCustomRuleResponseBodyData {
	s.EventName = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetGmtModified(v int64) *ListFileDetectCustomRuleResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetId(v int64) *ListFileDetectCustomRuleResponseBodyData {
	s.Id = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetRemark(v string) *ListFileDetectCustomRuleResponseBodyData {
	s.Remark = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetRiskLevel(v string) *ListFileDetectCustomRuleResponseBodyData {
	s.RiskLevel = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetRuleContent(v []*ListFileDetectCustomRuleResponseBodyDataRuleContent) *ListFileDetectCustomRuleResponseBodyData {
	s.RuleContent = v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetSource(v string) *ListFileDetectCustomRuleResponseBodyData {
	s.Source = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) SetStatus(v int32) *ListFileDetectCustomRuleResponseBodyData {
	s.Status = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyData) Validate() error {
	if s.RuleContent != nil {
		for _, item := range s.RuleContent {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListFileDetectCustomRuleResponseBodyDataRuleContent struct {
	// The type of the matching item. Valid values:
	//
	// - **MD5**: The MD5 hash of the file.
	//
	// - **SHA256**: The SHA-256 hash of the file.
	//
	// - **PATH**: The file path.
	//
	// example:
	//
	// PATH
	ItemType *string `json:"ItemType,omitempty" xml:"ItemType,omitempty"`
	// The value of the matching item.
	//
	// example:
	//
	// wei
	ItemValue *string `json:"ItemValue,omitempty" xml:"ItemValue,omitempty"`
	// The matching operator. Valid values:
	//
	// - **str_equal**: Equal to.
	//
	// - **str_not_equal**: Not equal to.
	//
	// - **contains**: Contains.
	//
	// - **not_contains**: Does not contain.
	//
	// - **regex**: Regular expression match.
	//
	// example:
	//
	// str_equal
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
}

func (s ListFileDetectCustomRuleResponseBodyDataRuleContent) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomRuleResponseBodyDataRuleContent) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomRuleResponseBodyDataRuleContent) GetItemType() *string {
	return s.ItemType
}

func (s *ListFileDetectCustomRuleResponseBodyDataRuleContent) GetItemValue() *string {
	return s.ItemValue
}

func (s *ListFileDetectCustomRuleResponseBodyDataRuleContent) GetOperator() *string {
	return s.Operator
}

func (s *ListFileDetectCustomRuleResponseBodyDataRuleContent) SetItemType(v string) *ListFileDetectCustomRuleResponseBodyDataRuleContent {
	s.ItemType = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyDataRuleContent) SetItemValue(v string) *ListFileDetectCustomRuleResponseBodyDataRuleContent {
	s.ItemValue = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyDataRuleContent) SetOperator(v string) *ListFileDetectCustomRuleResponseBodyDataRuleContent {
	s.Operator = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyDataRuleContent) Validate() error {
	return dara.Validate(s)
}

type ListFileDetectCustomRuleResponseBodyPageInfo struct {
	// The number of entries returned on the current page.
	//
	// example:
	//
	// 20
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number of the returned result.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries returned per page in a paging query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListFileDetectCustomRuleResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomRuleResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) SetCount(v int32) *ListFileDetectCustomRuleResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) SetCurrentPage(v int32) *ListFileDetectCustomRuleResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) SetPageSize(v int32) *ListFileDetectCustomRuleResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) SetTotalCount(v int32) *ListFileDetectCustomRuleResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListFileDetectCustomRuleResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
