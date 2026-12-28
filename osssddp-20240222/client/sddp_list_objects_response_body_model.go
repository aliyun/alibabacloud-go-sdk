// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListObjectsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *SddpListObjectsResponseBody
	GetCurrentPage() *int32
	SetItems(v []*SddpListObjectsResponseBodyItems) *SddpListObjectsResponseBody
	GetItems() []*SddpListObjectsResponseBodyItems
	SetPageSize(v int32) *SddpListObjectsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *SddpListObjectsResponseBody
	GetRequestId() *string
	SetTruncated(v bool) *SddpListObjectsResponseBody
	GetTruncated() *bool
}

type SddpListObjectsResponseBody struct {
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The OSS object recognition results on the current page.
	Items []*SddpListObjectsResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The unique identifier of the request. You can use this ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether more pages are available under the current filter conditions. A value of true indicates that more data is available. A value of false indicates that the last page is returned.
	Truncated *bool `json:"Truncated,omitempty" xml:"Truncated,omitempty"`
}

func (s SddpListObjectsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpListObjectsResponseBody) GoString() string {
	return s.String()
}

func (s *SddpListObjectsResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListObjectsResponseBody) GetItems() []*SddpListObjectsResponseBodyItems {
	return s.Items
}

func (s *SddpListObjectsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListObjectsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpListObjectsResponseBody) GetTruncated() *bool {
	return s.Truncated
}

func (s *SddpListObjectsResponseBody) SetCurrentPage(v int32) *SddpListObjectsResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *SddpListObjectsResponseBody) SetItems(v []*SddpListObjectsResponseBodyItems) *SddpListObjectsResponseBody {
	s.Items = v
	return s
}

func (s *SddpListObjectsResponseBody) SetPageSize(v int32) *SddpListObjectsResponseBody {
	s.PageSize = &v
	return s
}

func (s *SddpListObjectsResponseBody) SetRequestId(v string) *SddpListObjectsResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpListObjectsResponseBody) SetTruncated(v bool) *SddpListObjectsResponseBody {
	s.Truncated = &v
	return s
}

func (s *SddpListObjectsResponseBody) Validate() error {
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

type SddpListObjectsResponseBodyItems struct {
	// The name of the OSS bucket.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The file category code. You can call the SddpListFileCategories operation to obtain the code.
	//
	// example:
	//
	// 3
	FileCategoryCode *int64 `json:"FileCategoryCode,omitempty" xml:"FileCategoryCode,omitempty"`
	// The name of the file category.
	//
	// example:
	//
	// Document
	FileCategoryName *string `json:"FileCategoryName,omitempty" xml:"FileCategoryName,omitempty"`
	// The object identifier. The value is the same as the value of Name.
	//
	// example:
	//
	// reports/2026/summary.pdf
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The time when the object was last scanned. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1797552000000
	LastScanTime *int64 `json:"LastScanTime,omitempty" xml:"LastScanTime,omitempty"`
	// The full name of the object, also known as the object key. The name includes the directory prefix and is case-sensitive.
	//
	// example:
	//
	// reports/2026/summary.pdf
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the OSS region.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The risk level of the object recognition result. ID 1 corresponds to S0, and IDs 2 to 11 correspond to S1 to S10 in sequence. A larger number indicates a higher risk level.
	//
	// example:
	//
	// 3
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// The number of recognition rules matched by the object.
	//
	// example:
	//
	// 3
	RuleCount *int64 `json:"RuleCount,omitempty" xml:"RuleCount,omitempty"`
	// The number of sensitive data entries matched in the object.
	//
	// example:
	//
	// 12
	SensitiveCount *int64 `json:"SensitiveCount,omitempty" xml:"SensitiveCount,omitempty"`
	// The size of the object, in bytes.
	//
	// example:
	//
	// 1048576
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s SddpListObjectsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s SddpListObjectsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *SddpListObjectsResponseBodyItems) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpListObjectsResponseBodyItems) GetFileCategoryCode() *int64 {
	return s.FileCategoryCode
}

func (s *SddpListObjectsResponseBodyItems) GetFileCategoryName() *string {
	return s.FileCategoryName
}

func (s *SddpListObjectsResponseBodyItems) GetId() *string {
	return s.Id
}

func (s *SddpListObjectsResponseBodyItems) GetLastScanTime() *int64 {
	return s.LastScanTime
}

func (s *SddpListObjectsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *SddpListObjectsResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *SddpListObjectsResponseBodyItems) GetRiskLevelId() *int64 {
	return s.RiskLevelId
}

func (s *SddpListObjectsResponseBodyItems) GetRuleCount() *int64 {
	return s.RuleCount
}

func (s *SddpListObjectsResponseBodyItems) GetSensitiveCount() *int64 {
	return s.SensitiveCount
}

func (s *SddpListObjectsResponseBodyItems) GetSize() *int64 {
	return s.Size
}

func (s *SddpListObjectsResponseBodyItems) SetBucketName(v string) *SddpListObjectsResponseBodyItems {
	s.BucketName = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetFileCategoryCode(v int64) *SddpListObjectsResponseBodyItems {
	s.FileCategoryCode = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetFileCategoryName(v string) *SddpListObjectsResponseBodyItems {
	s.FileCategoryName = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetId(v string) *SddpListObjectsResponseBodyItems {
	s.Id = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetLastScanTime(v int64) *SddpListObjectsResponseBodyItems {
	s.LastScanTime = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetName(v string) *SddpListObjectsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetRegionId(v string) *SddpListObjectsResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetRiskLevelId(v int64) *SddpListObjectsResponseBodyItems {
	s.RiskLevelId = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetRuleCount(v int64) *SddpListObjectsResponseBodyItems {
	s.RuleCount = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetSensitiveCount(v int64) *SddpListObjectsResponseBodyItems {
	s.SensitiveCount = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) SetSize(v int64) *SddpListObjectsResponseBodyItems {
	s.Size = &v
	return s
}

func (s *SddpListObjectsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
