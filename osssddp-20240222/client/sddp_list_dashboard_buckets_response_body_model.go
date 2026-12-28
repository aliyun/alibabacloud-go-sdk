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
	SetSyncStatus(v string) *SddpListDashboardBucketsResponseBody
	GetSyncStatus() *string
	SetTotalCount(v int64) *SddpListDashboardBucketsResponseBody
	GetTotalCount() *int64
}

type SddpListDashboardBucketsResponseBody struct {
	// The current page number returned.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The recognition statistics for each bucket on the current page.
	Items []*SddpListDashboardBucketsResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The number of records per page used for the current pagination.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The unique identifier of the request, which can be used to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the asynchronous query. Processing indicates that the query is in progress, and Completed indicates that the results are ready.
	//
	// example:
	//
	// Completed
	SyncStatus *string `json:"SyncStatus,omitempty" xml:"SyncStatus,omitempty"`
	// The total number of records that meet the current query conditions.
	//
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

func (s *SddpListDashboardBucketsResponseBody) GetSyncStatus() *string {
	return s.SyncStatus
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

func (s *SddpListDashboardBucketsResponseBody) SetSyncStatus(v string) *SddpListDashboardBucketsResponseBody {
	s.SyncStatus = &v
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
	// The number of objects at each risk level, corresponding to S0 to S10 in sequence, separated by commas (,).
	//
	// example:
	//
	// 22,0,8,0,0,0,0,0,0,0,0
	CountDetails *string `json:"CountDetails,omitempty" xml:"CountDetails,omitempty"`
	// The bucket identifier, which is the same as the Name.
	//
	// example:
	//
	// example-archive
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The latest scan time among the recognized objects in the bucket, in the format of a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1797552000000
	LastFinishTime *int64 `json:"LastFinishTime,omitempty" xml:"LastFinishTime,omitempty"`
	// The list of model tags matched in the latest recognition results of the bucket.
	ModelTags []*SddpListDashboardBucketsResponseBodyItemsModelTags `json:"ModelTags,omitempty" xml:"ModelTags,omitempty" type:"Repeated"`
	// The bucket name.
	//
	// example:
	//
	// example-archive
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The asset type code. OSS is returned for OSS buckets.
	//
	// example:
	//
	// OSS
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The ID of the OSS region.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The name of the OSS region.
	//
	// example:
	//
	// China (Hangzhou)
	RegionName *string `json:"RegionName,omitempty" xml:"RegionName,omitempty"`
	// The highest risk level of the recognized objects in the bucket. The risk level ID. ID `1` corresponds to `S0`, and IDs `2` to `11` correspond to `S1` to `S10` in sequence. A larger number indicates a higher risk level.
	//
	// example:
	//
	// 3
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// The number of objects in the bucket that match at least one piece of sensitive data.
	//
	// example:
	//
	// 8
	SensitiveCount *int64 `json:"SensitiveCount,omitempty" xml:"SensitiveCount,omitempty"`
	// The ID of the recognition template used by OSS.
	//
	// example:
	//
	// 99
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The number of objects included in the recognition result statistics for the bucket.
	//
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
	// The model tag ID.
	//
	// example:
	//
	// 101
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The model tag name. Available only when the name is included in the response.
	//
	// example:
	//
	// Sensitive data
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
