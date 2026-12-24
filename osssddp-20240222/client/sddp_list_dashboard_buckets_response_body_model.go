// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListDashboardBucketsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *SddpListDashboardBucketsResponseBody
	GetCurrentPage() *int32
	SetItems(v []*SddpListDashboardBucketsResponseBodyItems) *SddpListDashboardBucketsResponseBody
	GetItems() []*SddpListDashboardBucketsResponseBodyItems
	SetPageSize(v int32) *SddpListDashboardBucketsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *SddpListDashboardBucketsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *SddpListDashboardBucketsResponseBody
	GetTotalCount() *int64
}

type SddpListDashboardBucketsResponseBody struct {
	// example:
	//
	// 1
	CurrentPage *int32                                       `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	Items       []*SddpListDashboardBucketsResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// 12
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s SddpListDashboardBucketsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpListDashboardBucketsResponseBody) GoString() string {
	return s.String()
}

func (s *SddpListDashboardBucketsResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListDashboardBucketsResponseBody) GetItems() []*SddpListDashboardBucketsResponseBodyItems {
	return s.Items
}

func (s *SddpListDashboardBucketsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListDashboardBucketsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpListDashboardBucketsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *SddpListDashboardBucketsResponseBody) SetCurrentPage(v int32) *SddpListDashboardBucketsResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBody) SetItems(v []*SddpListDashboardBucketsResponseBodyItems) *SddpListDashboardBucketsResponseBody {
	s.Items = v
	return s
}

func (s *SddpListDashboardBucketsResponseBody) SetPageSize(v int32) *SddpListDashboardBucketsResponseBody {
	s.PageSize = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBody) SetRequestId(v string) *SddpListDashboardBucketsResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBody) SetTotalCount(v int64) *SddpListDashboardBucketsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpListDashboardBucketsResponseBodyItems struct {
	// example:
	//
	// 22,0,8,0,0,0,0,0,0,0,0
	CountDetails *string `json:"CountDetails,omitempty" xml:"CountDetails,omitempty"`
	// example:
	//
	// example-archive
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// example:
	//
	// 1797552000000
	LastFinishTime *int64                                                `json:"LastFinishTime,omitempty" xml:"LastFinishTime,omitempty"`
	ModelTags      []*SddpListDashboardBucketsResponseBodyItemsModelTags `json:"ModelTags,omitempty" xml:"ModelTags,omitempty" type:"Repeated"`
	// example:
	//
	// example-archive
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// example:
	//
	// OSS
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// example:
	//
	// 华东1（杭州）
	RegionName *string `json:"RegionName,omitempty" xml:"RegionName,omitempty"`
	// example:
	//
	// 3
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// example:
	//
	// 8
	SensitiveCount *int64 `json:"SensitiveCount,omitempty" xml:"SensitiveCount,omitempty"`
	// example:
	//
	// 99
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// example:
	//
	// 30
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s SddpListDashboardBucketsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s SddpListDashboardBucketsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetCountDetails() *string {
	return s.CountDetails
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetId() *string {
	return s.Id
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetLastFinishTime() *int64 {
	return s.LastFinishTime
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetModelTags() []*SddpListDashboardBucketsResponseBodyItemsModelTags {
	return s.ModelTags
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetProductCode() *string {
	return s.ProductCode
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetRegionName() *string {
	return s.RegionName
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetRiskLevelId() *int64 {
	return s.RiskLevelId
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetSensitiveCount() *int64 {
	return s.SensitiveCount
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *SddpListDashboardBucketsResponseBodyItems) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetCountDetails(v string) *SddpListDashboardBucketsResponseBodyItems {
	s.CountDetails = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetId(v string) *SddpListDashboardBucketsResponseBodyItems {
	s.Id = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetLastFinishTime(v int64) *SddpListDashboardBucketsResponseBodyItems {
	s.LastFinishTime = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetModelTags(v []*SddpListDashboardBucketsResponseBodyItemsModelTags) *SddpListDashboardBucketsResponseBodyItems {
	s.ModelTags = v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetName(v string) *SddpListDashboardBucketsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetProductCode(v string) *SddpListDashboardBucketsResponseBodyItems {
	s.ProductCode = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetRegionId(v string) *SddpListDashboardBucketsResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetRegionName(v string) *SddpListDashboardBucketsResponseBodyItems {
	s.RegionName = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetRiskLevelId(v int64) *SddpListDashboardBucketsResponseBodyItems {
	s.RiskLevelId = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetSensitiveCount(v int64) *SddpListDashboardBucketsResponseBodyItems {
	s.SensitiveCount = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetTemplateId(v int64) *SddpListDashboardBucketsResponseBodyItems {
	s.TemplateId = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) SetTotalCount(v int64) *SddpListDashboardBucketsResponseBodyItems {
	s.TotalCount = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItems) Validate() error {
	if s.ModelTags != nil {
		for _, item := range s.ModelTags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpListDashboardBucketsResponseBodyItemsModelTags struct {
	// example:
	//
	// 101
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// example:
	//
	// 敏感数据
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s SddpListDashboardBucketsResponseBodyItemsModelTags) String() string {
	return dara.Prettify(s)
}

func (s SddpListDashboardBucketsResponseBodyItemsModelTags) GoString() string {
	return s.String()
}

func (s *SddpListDashboardBucketsResponseBodyItemsModelTags) GetId() *int64 {
	return s.Id
}

func (s *SddpListDashboardBucketsResponseBodyItemsModelTags) GetName() *string {
	return s.Name
}

func (s *SddpListDashboardBucketsResponseBodyItemsModelTags) SetId(v int64) *SddpListDashboardBucketsResponseBodyItemsModelTags {
	s.Id = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItemsModelTags) SetName(v string) *SddpListDashboardBucketsResponseBodyItemsModelTags {
	s.Name = &v
	return s
}

func (s *SddpListDashboardBucketsResponseBodyItemsModelTags) Validate() error {
	return dara.Validate(s)
}
