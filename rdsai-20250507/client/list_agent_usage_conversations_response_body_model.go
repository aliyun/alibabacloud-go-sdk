// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentUsageConversationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAgentUsageConversationsResponseBodyData) *ListAgentUsageConversationsResponseBody
	GetData() *ListAgentUsageConversationsResponseBodyData
	SetRequestId(v string) *ListAgentUsageConversationsResponseBody
	GetRequestId() *string
}

type ListAgentUsageConversationsResponseBody struct {
	// The settled usage. Intelligent O&M records are aggregated by TaskId, while records from other sources are aggregated by session. The usage type can be free, postpay, included, or mixed.
	Data *ListAgentUsageConversationsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique identifier of the API request.
	//
	// example:
	//
	// 20B57C06-AB61-4A87-9F43-D3AD4399319F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAgentUsageConversationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageConversationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentUsageConversationsResponseBody) GetData() *ListAgentUsageConversationsResponseBodyData {
	return s.Data
}

func (s *ListAgentUsageConversationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentUsageConversationsResponseBody) SetData(v *ListAgentUsageConversationsResponseBodyData) *ListAgentUsageConversationsResponseBody {
	s.Data = v
	return s
}

func (s *ListAgentUsageConversationsResponseBody) SetRequestId(v string) *ListAgentUsageConversationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentUsageConversationsResponseBodyData struct {
	// The session, inspection, or alert analysis usage records on the current page.
	Items []*ListAgentUsageConversationsResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The cursor for the next page. This field is empty when the end of the list is reached.
	//
	// example:
	//
	// 2026-12-02T08:15:42|14bd2b24-0cb1-4b13-8c58-ec472830824f
	NextCursor *string `json:"NextCursor,omitempty" xml:"NextCursor,omitempty"`
	// The total number of sessions and tasks that meet the filter conditions. Intelligent O&M records are aggregated by executed tasks, while records from other sources are aggregated by session. The total count is not affected by the page size or cursor.
	//
	// example:
	//
	// 100
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAgentUsageConversationsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageConversationsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAgentUsageConversationsResponseBodyData) GetItems() []*ListAgentUsageConversationsResponseBodyDataItems {
	return s.Items
}

func (s *ListAgentUsageConversationsResponseBodyData) GetNextCursor() *string {
	return s.NextCursor
}

func (s *ListAgentUsageConversationsResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAgentUsageConversationsResponseBodyData) SetItems(v []*ListAgentUsageConversationsResponseBodyDataItems) *ListAgentUsageConversationsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyData) SetNextCursor(v string) *ListAgentUsageConversationsResponseBodyData {
	s.NextCursor = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyData) SetTotalCount(v int64) *ListAgentUsageConversationsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyData) Validate() error {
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

type ListAgentUsageConversationsResponseBodyDataItems struct {
	// The time when the alert occurred, in UTC ISO 8601 format. You can use this time to set the filter range for alert records.
	//
	// example:
	//
	// 2026-12-02T08:10:00Z
	AlertTime *string `json:"AlertTime,omitempty" xml:"AlertTime,omitempty"`
	// The UUID of the associated IM channel. This field can be empty if there is no associated IM channel or if the channel is invisible to the caller.
	//
	// example:
	//
	// c72ca8e4-70f7-4a2a-9a09-c3c35c4738ec
	ChannelId *string `json:"ChannelId,omitempty" xml:"ChannelId,omitempty"`
	// The type of the visible IM channel. Valid values: dingtalk (DingTalk), feishu (Lark), and wechat (WeCom). This field is empty when the type is unknown.
	//
	// example:
	//
	// dingtalk
	ChannelType *string `json:"ChannelType,omitempty" xml:"ChannelType,omitempty"`
	// The UUID of the session. Inspection or alert analysis records are identified by TaskId.
	//
	// example:
	//
	// 14bd2b24-0cb1-4b13-8c58-ec472830824f
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// The ID of the associated connection flow. This field can be empty when there is no visible association.
	//
	// example:
	//
	// flow-0bf1640de8714271a2d5
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// Indicates whether the associated scheduled task or IM channel is deleted. If deleted, you can still view the usage details, but the related redirect fields are empty. This field is not returned for other sources or when the association is missing.
	IsDeleted *bool `json:"IsDeleted,omitempty" xml:"IsDeleted,omitempty"`
	// The execution completion time corresponding to the most recent usage settlement for this record. The time is recorded in UTC, with the date and time separated by T. Fractional seconds are allowed, and the time zone suffix is omitted.
	//
	// example:
	//
	// 2026-12-02T08:15:42
	LastUsedAt *string `json:"LastUsedAt,omitempty" xml:"LastUsedAt,omitempty"`
	// The list of model IDs that generated the usage.
	Models []*string `json:"Models,omitempty" xml:"Models,omitempty" type:"Repeated"`
	// The session title or the display name of the inspection or alert analysis record.
	//
	// example:
	//
	// Query instances in the Beijing region
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The execution type of intelligent O&M. Valid values: inspection and alert. This field is empty for session records.
	//
	// example:
	//
	// inspection
	RecordType *string `json:"RecordType,omitempty" xml:"RecordType,omitempty"`
	// The ID of the scheduled task associated with the current session. You can use this ID together with ConversationId to open the task run records.
	//
	// example:
	//
	// 68c91a09-59e0-4050-b477-5188653c82d4
	ScheduleId *string `json:"ScheduleId,omitempty" xml:"ScheduleId,omitempty"`
	// The name of the scheduled task. This field is returned only for scheduled task sessions and when the task is associated with the same Alibaba Cloud account and application.
	//
	// example:
	//
	// Daily instance check
	ScheduleName *string `json:"ScheduleName,omitempty" xml:"ScheduleName,omitempty"`
	// The ID of the scheduled inspection plan. You can use this ID to access the inspection report list of the plan. This field is empty for manual inspections.
	//
	// example:
	//
	// 97317830-5092-48a1-a1e2-15a7dc9fd204
	ScheduledId *string `json:"ScheduledId,omitempty" xml:"ScheduledId,omitempty"`
	// The usage source. A value of chat indicates a normal conversation, im indicates an IM channel, scheduled_task indicates a scheduled task, and ai_post indicates inspection or alert analysis.
	//
	// example:
	//
	// im
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The time when the inspection record was generated, in UTC ISO 8601 format. You can use this time to locate the inspection report.
	//
	// example:
	//
	// 2026-12-02T08:00:00Z
	StartedAt *string `json:"StartedAt,omitempty" xml:"StartedAt,omitempty"`
	// The ID of the task executed by intelligent O&M.
	//
	// example:
	//
	// 7aede8570a9945e08053a17a32fc3756
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The settled usage for this record, in credits, rounded to one decimal place.
	//
	// example:
	//
	// 48.5
	TotalCredits *string `json:"TotalCredits,omitempty" xml:"TotalCredits,omitempty"`
	// The usage type. A value of free indicates free quota, postpay indicates pay-as-you-go, included indicates usage within a plan, and mixed indicates a combination of multiple usage types.
	//
	// example:
	//
	// free
	UsageType *string `json:"UsageType,omitempty" xml:"UsageType,omitempty"`
}

func (s ListAgentUsageConversationsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageConversationsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetAlertTime() *string {
	return s.AlertTime
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetChannelId() *string {
	return s.ChannelId
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetChannelType() *string {
	return s.ChannelType
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetFlowId() *string {
	return s.FlowId
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetIsDeleted() *bool {
	return s.IsDeleted
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetLastUsedAt() *string {
	return s.LastUsedAt
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetModels() []*string {
	return s.Models
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetRecordType() *string {
	return s.RecordType
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetScheduleId() *string {
	return s.ScheduleId
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetScheduleName() *string {
	return s.ScheduleName
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetScheduledId() *string {
	return s.ScheduledId
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetSource() *string {
	return s.Source
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetStartedAt() *string {
	return s.StartedAt
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetTaskId() *string {
	return s.TaskId
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetTotalCredits() *string {
	return s.TotalCredits
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) GetUsageType() *string {
	return s.UsageType
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetAlertTime(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.AlertTime = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetChannelId(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.ChannelId = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetChannelType(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.ChannelType = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetConversationId(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.ConversationId = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetFlowId(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.FlowId = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetIsDeleted(v bool) *ListAgentUsageConversationsResponseBodyDataItems {
	s.IsDeleted = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetLastUsedAt(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.LastUsedAt = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetModels(v []*string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.Models = v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetName(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetRecordType(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.RecordType = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetScheduleId(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.ScheduleId = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetScheduleName(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.ScheduleName = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetScheduledId(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.ScheduledId = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetSource(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.Source = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetStartedAt(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.StartedAt = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetTaskId(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.TaskId = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetTotalCredits(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.TotalCredits = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) SetUsageType(v string) *ListAgentUsageConversationsResponseBodyDataItems {
	s.UsageType = &v
	return s
}

func (s *ListAgentUsageConversationsResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
