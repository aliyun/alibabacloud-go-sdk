// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliUid(v int64) *DescribeWebLockEventsRequest
	GetAliUid() *int64
	SetBid(v string) *DescribeWebLockEventsRequest
	GetBid() *string
	SetCurrentPage(v int32) *DescribeWebLockEventsRequest
	GetCurrentPage() *int32
	SetDealed(v string) *DescribeWebLockEventsRequest
	GetDealed() *string
	SetEventIds(v string) *DescribeWebLockEventsRequest
	GetEventIds() *string
	SetEventName(v string) *DescribeWebLockEventsRequest
	GetEventName() *string
	SetFrom(v string) *DescribeWebLockEventsRequest
	GetFrom() *string
	SetGmtEventEndTs(v int64) *DescribeWebLockEventsRequest
	GetGmtEventEndTs() *int64
	SetGmtEventStartTs(v int64) *DescribeWebLockEventsRequest
	GetGmtEventStartTs() *int64
	SetGroupId(v string) *DescribeWebLockEventsRequest
	GetGroupId() *string
	SetLang(v string) *DescribeWebLockEventsRequest
	GetLang() *string
	SetLevel(v string) *DescribeWebLockEventsRequest
	GetLevel() *string
	SetOperation(v string) *DescribeWebLockEventsRequest
	GetOperation() *string
	SetPageSize(v int32) *DescribeWebLockEventsRequest
	GetPageSize() *int32
	SetProcessName(v string) *DescribeWebLockEventsRequest
	GetProcessName() *string
	SetRemark(v string) *DescribeWebLockEventsRequest
	GetRemark() *string
	SetStatusList(v string) *DescribeWebLockEventsRequest
	GetStatusList() *string
	SetTag(v string) *DescribeWebLockEventsRequest
	GetTag() *string
	SetTimeBegin(v int64) *DescribeWebLockEventsRequest
	GetTimeBegin() *int64
	SetTimeEnd(v int64) *DescribeWebLockEventsRequest
	GetTimeEnd() *int64
	SetUuid(v string) *DescribeWebLockEventsRequest
	GetUuid() *string
	SetUuids(v string) *DescribeWebLockEventsRequest
	GetUuids() *string
}

type DescribeWebLockEventsRequest struct {
	// The UID of the Alibaba Cloud account. This parameter is automatically populated by the POP gateway based on the caller identity. If you explicitly specify a value, the specified value is used. If this parameter is empty, an invalid parameter error is returned.
	//
	// example:
	//
	// 127608589417****
	AliUid *int64 `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// The channel BID. This parameter is automatically populated by the POP gateway based on the caller identity and is not consumed by this operation. Valid values:
	//
	// - **26842**: China site.
	//
	// - **26888**: International site.
	//
	// example:
	//
	// 26842
	Bid *string `json:"Bid,omitempty" xml:"Bid,omitempty"`
	// The page number of the returned page. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether the queried web tamper-proofing events are handled. Valid values:
	//
	// - **n**: Not handled.
	//
	// - **y**: Handled.
	//
	// example:
	//
	// n
	Dealed *string `json:"Dealed,omitempty" xml:"Dealed,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The event IDs are consumed by the ModifyWebLockOperateEvents operation. Separate multiple event IDs with commas (,).
	//
	// example:
	//
	// 3555953980
	EventIds *string `json:"EventIds,omitempty" xml:"EventIds,omitempty"`
	// The name of the web tamper-proofing event. Fuzzy match is supported. You can specify a partial string of the full event name. Valid values:
	//
	// - **异常添加文件**: Abnormal file addition event.
	//
	// - **异常修改文件**: Abnormal file modification event.
	//
	// - **异常删除文件**: Abnormal file deletion event.
	//
	// > If the language is set to English (Lang=en), the valid values are **File Added**, **File Modified**, and **File Deleted**. If you specify a value that does not match any event, an empty list is returned.
	//
	// example:
	//
	// 异常修改文件
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The data source identifier. Set the value to **sas**.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The end time of the event occurrence range used by the web tamper-proofing event statistics operation. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1657244824669
	GmtEventEndTs *int64 `json:"GmtEventEndTs,omitempty" xml:"GmtEventEndTs,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The start time of the event occurrence range used by the web tamper-proofing event statistics operation. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1657244824669
	GmtEventStartTs *int64 `json:"GmtEventStartTs,omitempty" xml:"GmtEventStartTs,omitempty"`
	// The IDs of the asset groups. Separate multiple IDs with commas (,).
	//
	// > You can call the [DescribeAllGroups](~~DescribeAllGroups~~) operation to query the asset group IDs.
	//
	// example:
	//
	// 18768
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The vulnerability priority of the event. Separate multiple priorities with commas (,). Only **medium*	- (medium-risk) is supported. The specified value must include medium. Otherwise, an empty list is returned.
	//
	// example:
	//
	// medium
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The event handling operation type is consumed by the ModifyWebLockOperateEvents operation. Valid values:
	//
	// - **mark_mis_info**: Mark as false positive.
	//
	// - **rm_mark_mis_info**: Unmark as false positive.
	//
	// - **offline_handled**: Handled offline.
	//
	// - **whitelist**: Add to whitelist.
	//
	// - **rm_whitelist**: Remove from whitelist.
	//
	// example:
	//
	// whitelist
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// The number of tamper-proofing events to return on each page during a paged query. Default value: **10**. If you specify a value less than or equal to 0 or greater than 1,000,000, the default value 10 is used.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The name of the process.
	//
	// example:
	//
	// cron
	ProcessName *string `json:"ProcessName,omitempty" xml:"ProcessName,omitempty"`
	// The name of the asset.
	//
	// > Call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to query the asset name.
	//
	// example:
	//
	// test-ecs
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The statuses of the events. Separate multiple statuses with commas (,). Valid values:
	//
	// - **1**: Not handled.
	//
	// - **2**: Ignored.
	//
	// - **4**: Handled offline.
	//
	// - **8**: False positive.
	//
	// - **10**: Added to whitelist.
	//
	// - **16**: Handling.
	//
	// - **32**: Defended.
	//
	// - **64**: Invalidated.
	//
	// - **128**: Deleted.
	//
	// - **512**: Automatically handled.
	//
	// > If both Dealed and StatusList are specified, the intersection of the corresponding status sets is used.
	//
	// example:
	//
	// 1,2
	StatusList *string `json:"StatusList,omitempty" xml:"StatusList,omitempty"`
	// The IDs of the asset tags. Separate multiple IDs with commas (,).
	//
	// > You can call the [DescribeGroupedTags](~~DescribeGroupedTags~~) operation to query the asset tag IDs.
	//
	// example:
	//
	// 3897941
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result.
	//
	// example:
	//
	// 1
	TimeBegin *int64 `json:"TimeBegin,omitempty" xml:"TimeBegin,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result.
	//
	// example:
	//
	// 1
	TimeEnd *int64 `json:"TimeEnd,omitempty" xml:"TimeEnd,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The UUID of the asset instance.
	//
	// example:
	//
	// 49e25e0f-bb51-4a5a-a1b3-13a4ddaa****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// Reserved parameter. This operation does not consume this parameter, and any value does not affect the query result. The UUIDs of the asset instances. Separate multiple UUIDs with commas (,).
	//
	// example:
	//
	// bb5d2484-f10e-450d-8917-3e79667e****,0e7c2fcd-7100-42c7-a21a-db6e4f32****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s DescribeWebLockEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockEventsRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockEventsRequest) GetAliUid() *int64 {
	return s.AliUid
}

func (s *DescribeWebLockEventsRequest) GetBid() *string {
	return s.Bid
}

func (s *DescribeWebLockEventsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeWebLockEventsRequest) GetDealed() *string {
	return s.Dealed
}

func (s *DescribeWebLockEventsRequest) GetEventIds() *string {
	return s.EventIds
}

func (s *DescribeWebLockEventsRequest) GetEventName() *string {
	return s.EventName
}

func (s *DescribeWebLockEventsRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeWebLockEventsRequest) GetGmtEventEndTs() *int64 {
	return s.GmtEventEndTs
}

func (s *DescribeWebLockEventsRequest) GetGmtEventStartTs() *int64 {
	return s.GmtEventStartTs
}

func (s *DescribeWebLockEventsRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *DescribeWebLockEventsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeWebLockEventsRequest) GetLevel() *string {
	return s.Level
}

func (s *DescribeWebLockEventsRequest) GetOperation() *string {
	return s.Operation
}

func (s *DescribeWebLockEventsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeWebLockEventsRequest) GetProcessName() *string {
	return s.ProcessName
}

func (s *DescribeWebLockEventsRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribeWebLockEventsRequest) GetStatusList() *string {
	return s.StatusList
}

func (s *DescribeWebLockEventsRequest) GetTag() *string {
	return s.Tag
}

func (s *DescribeWebLockEventsRequest) GetTimeBegin() *int64 {
	return s.TimeBegin
}

func (s *DescribeWebLockEventsRequest) GetTimeEnd() *int64 {
	return s.TimeEnd
}

func (s *DescribeWebLockEventsRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeWebLockEventsRequest) GetUuids() *string {
	return s.Uuids
}

func (s *DescribeWebLockEventsRequest) SetAliUid(v int64) *DescribeWebLockEventsRequest {
	s.AliUid = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetBid(v string) *DescribeWebLockEventsRequest {
	s.Bid = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetCurrentPage(v int32) *DescribeWebLockEventsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetDealed(v string) *DescribeWebLockEventsRequest {
	s.Dealed = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetEventIds(v string) *DescribeWebLockEventsRequest {
	s.EventIds = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetEventName(v string) *DescribeWebLockEventsRequest {
	s.EventName = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetFrom(v string) *DescribeWebLockEventsRequest {
	s.From = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetGmtEventEndTs(v int64) *DescribeWebLockEventsRequest {
	s.GmtEventEndTs = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetGmtEventStartTs(v int64) *DescribeWebLockEventsRequest {
	s.GmtEventStartTs = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetGroupId(v string) *DescribeWebLockEventsRequest {
	s.GroupId = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetLang(v string) *DescribeWebLockEventsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetLevel(v string) *DescribeWebLockEventsRequest {
	s.Level = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetOperation(v string) *DescribeWebLockEventsRequest {
	s.Operation = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetPageSize(v int32) *DescribeWebLockEventsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetProcessName(v string) *DescribeWebLockEventsRequest {
	s.ProcessName = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetRemark(v string) *DescribeWebLockEventsRequest {
	s.Remark = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetStatusList(v string) *DescribeWebLockEventsRequest {
	s.StatusList = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetTag(v string) *DescribeWebLockEventsRequest {
	s.Tag = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetTimeBegin(v int64) *DescribeWebLockEventsRequest {
	s.TimeBegin = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetTimeEnd(v int64) *DescribeWebLockEventsRequest {
	s.TimeEnd = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetUuid(v string) *DescribeWebLockEventsRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeWebLockEventsRequest) SetUuids(v string) *DescribeWebLockEventsRequest {
	s.Uuids = &v
	return s
}

func (s *DescribeWebLockEventsRequest) Validate() error {
	return dara.Validate(s)
}
