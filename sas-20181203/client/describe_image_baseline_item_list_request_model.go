// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageBaselineItemListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBaselineClassKey(v string) *DescribeImageBaselineItemListRequest
	GetBaselineClassKey() *string
	SetBaselineNameKey(v string) *DescribeImageBaselineItemListRequest
	GetBaselineNameKey() *string
	SetCurrentPage(v int32) *DescribeImageBaselineItemListRequest
	GetCurrentPage() *int32
	SetImageUuid(v string) *DescribeImageBaselineItemListRequest
	GetImageUuid() *string
	SetLang(v string) *DescribeImageBaselineItemListRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeImageBaselineItemListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineItemListRequest
	GetResourceDirectoryAccountId() *int64
	SetScanRange(v []*string) *DescribeImageBaselineItemListRequest
	GetScanRange() []*string
	SetStatus(v string) *DescribeImageBaselineItemListRequest
	GetStatus() *string
	SetUuids(v []*string) *DescribeImageBaselineItemListRequest
	GetUuids() []*string
}

type DescribeImageBaselineItemListRequest struct {
	// The key of the baseline category.
	//
	// example:
	//
	// ak_leak
	BaselineClassKey *string `json:"BaselineClassKey,omitempty" xml:"BaselineClassKey,omitempty"`
	// The key of the baseline name.
	//
	// example:
	//
	// AccessKey leak
	BaselineNameKey *string `json:"BaselineNameKey,omitempty" xml:"BaselineNameKey,omitempty"`
	// The page number of the current page in a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The UUID of the image.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0b5c7193300da2070220038718ad****
	ImageUuid *string `json:"ImageUuid,omitempty" xml:"ImageUuid,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of entries to return per page in a paging query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The scan ranges.
	ScanRange []*string `json:"ScanRange,omitempty" xml:"ScanRange,omitempty" type:"Repeated"`
	// The fix status of the baseline risk. Valid values:
	//
	// - **0**: unfixed
	//
	// - **1**: fixed
	//
	// - **2**: pending verification
	//
	// - **3**: fix failed
	//
	// example:
	//
	// 0
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of image UUIDs.
	Uuids []*string `json:"Uuids,omitempty" xml:"Uuids,omitempty" type:"Repeated"`
}

func (s DescribeImageBaselineItemListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageBaselineItemListRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageBaselineItemListRequest) GetBaselineClassKey() *string {
	return s.BaselineClassKey
}

func (s *DescribeImageBaselineItemListRequest) GetBaselineNameKey() *string {
	return s.BaselineNameKey
}

func (s *DescribeImageBaselineItemListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageBaselineItemListRequest) GetImageUuid() *string {
	return s.ImageUuid
}

func (s *DescribeImageBaselineItemListRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeImageBaselineItemListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageBaselineItemListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageBaselineItemListRequest) GetScanRange() []*string {
	return s.ScanRange
}

func (s *DescribeImageBaselineItemListRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeImageBaselineItemListRequest) GetUuids() []*string {
	return s.Uuids
}

func (s *DescribeImageBaselineItemListRequest) SetBaselineClassKey(v string) *DescribeImageBaselineItemListRequest {
	s.BaselineClassKey = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetBaselineNameKey(v string) *DescribeImageBaselineItemListRequest {
	s.BaselineNameKey = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetCurrentPage(v int32) *DescribeImageBaselineItemListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetImageUuid(v string) *DescribeImageBaselineItemListRequest {
	s.ImageUuid = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetLang(v string) *DescribeImageBaselineItemListRequest {
	s.Lang = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetPageSize(v int32) *DescribeImageBaselineItemListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineItemListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetScanRange(v []*string) *DescribeImageBaselineItemListRequest {
	s.ScanRange = v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetStatus(v string) *DescribeImageBaselineItemListRequest {
	s.Status = &v
	return s
}

func (s *DescribeImageBaselineItemListRequest) SetUuids(v []*string) *DescribeImageBaselineItemListRequest {
	s.Uuids = v
	return s
}

func (s *DescribeImageBaselineItemListRequest) Validate() error {
	return dara.Validate(s)
}
