// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKBSyncLinksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*DescribeKBSyncLinksResponseBodyItems) *DescribeKBSyncLinksResponseBody
	GetItems() []*DescribeKBSyncLinksResponseBodyItems
	SetPageNumber(v int32) *DescribeKBSyncLinksResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeKBSyncLinksResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeKBSyncLinksResponseBody
	GetRequestId() *string
	SetTotalRecordCount(v int32) *DescribeKBSyncLinksResponseBody
	GetTotalRecordCount() *int32
}

type DescribeKBSyncLinksResponseBody struct {
	// The list of synchronization links.
	//
	// example:
	//
	// []
	Items []*DescribeKBSyncLinksResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The current page number of the returned results.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page in the current returned results.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EB07CFF0-D8A4-5C76-AED7-D00E26FC2***
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of synchronization links that meet the query conditions.
	//
	// example:
	//
	// 1
	TotalRecordCount *int32 `json:"TotalRecordCount,omitempty" xml:"TotalRecordCount,omitempty"`
}

func (s DescribeKBSyncLinksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeKBSyncLinksResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeKBSyncLinksResponseBody) GetItems() []*DescribeKBSyncLinksResponseBodyItems {
	return s.Items
}

func (s *DescribeKBSyncLinksResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeKBSyncLinksResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeKBSyncLinksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeKBSyncLinksResponseBody) GetTotalRecordCount() *int32 {
	return s.TotalRecordCount
}

func (s *DescribeKBSyncLinksResponseBody) SetItems(v []*DescribeKBSyncLinksResponseBodyItems) *DescribeKBSyncLinksResponseBody {
	s.Items = v
	return s
}

func (s *DescribeKBSyncLinksResponseBody) SetPageNumber(v int32) *DescribeKBSyncLinksResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBody) SetPageSize(v int32) *DescribeKBSyncLinksResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBody) SetRequestId(v string) *DescribeKBSyncLinksResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBody) SetTotalRecordCount(v int32) *DescribeKBSyncLinksResponseBody {
	s.TotalRecordCount = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBody) Validate() error {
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

type DescribeKBSyncLinksResponseBodyItems struct {
	// The client identifier.
	//
	// example:
	//
	// cli_xxxxxxbe8
	ClientId *string `json:"ClientId,omitempty" xml:"ClientId,omitempty"`
	// The creation time.
	//
	// The time follows the ISO 8601 standard in UTC (format: YYYY-MM-DDTHH:mm:ssZ).
	//
	// example:
	//
	// 2026-08-11T09:55:19Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The description of the synchronization link.
	//
	// example:
	//
	// testDesc
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The source channel of the synchronization link.
	//
	// example:
	//
	// FEISHU
	ImPlatform *string `json:"ImPlatform,omitempty" xml:"ImPlatform,omitempty"`
	// The ID of the synchronization link.
	//
	// example:
	//
	// pkbl-xxxxx
	LinkId *string `json:"LinkId,omitempty" xml:"LinkId,omitempty"`
	// The name of the synchronization link.
	//
	// example:
	//
	// testName
	LinkName *string `json:"LinkName,omitempty" xml:"LinkName,omitempty"`
	// The address of the synchronization source directory.
	//
	// example:
	//
	// https://example.feishu.cn/wiki/space/xxxxxx
	SourceDir *string `json:"SourceDir,omitempty" xml:"SourceDir,omitempty"`
	// The data source type. Valid values: OSS, DINGTALK, FEISHU, SHAREPOINT, and DINGTALK_MINUTES. DINGTALK_MINUTES indicates an independent source for DingTalk AI Minutes.
	//
	// example:
	//
	// DINGTALK_MINUTES
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The synchronization interval. Unit: minutes.
	//
	// example:
	//
	// 30
	SyncIntervalMinutes *int32 `json:"SyncIntervalMinutes,omitempty" xml:"SyncIntervalMinutes,omitempty"`
	// The synchronization status. Valid values:
	//
	// - CREATING
	//
	// - RUNNING
	//
	// - PAUSED
	//
	// - DELETING
	//
	// example:
	//
	// RUNNING
	SyncStatus *string `json:"SyncStatus,omitempty" xml:"SyncStatus,omitempty"`
}

func (s DescribeKBSyncLinksResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeKBSyncLinksResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetClientId() *string {
	return s.ClientId
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetDescription() *string {
	return s.Description
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetImPlatform() *string {
	return s.ImPlatform
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetLinkId() *string {
	return s.LinkId
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetLinkName() *string {
	return s.LinkName
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetSourceDir() *string {
	return s.SourceDir
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetSourceType() *string {
	return s.SourceType
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetSyncIntervalMinutes() *int32 {
	return s.SyncIntervalMinutes
}

func (s *DescribeKBSyncLinksResponseBodyItems) GetSyncStatus() *string {
	return s.SyncStatus
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetClientId(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.ClientId = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetCreationTime(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.CreationTime = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetDescription(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.Description = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetImPlatform(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.ImPlatform = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetLinkId(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.LinkId = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetLinkName(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.LinkName = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetSourceDir(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.SourceDir = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetSourceType(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.SourceType = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetSyncIntervalMinutes(v int32) *DescribeKBSyncLinksResponseBodyItems {
	s.SyncIntervalMinutes = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) SetSyncStatus(v string) *DescribeKBSyncLinksResponseBodyItems {
	s.SyncStatus = &v
	return s
}

func (s *DescribeKBSyncLinksResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
