// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeatureTestingReferencesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListFeatureTestingReferencesResponseBodyData) *ListFeatureTestingReferencesResponseBody
	GetData() *ListFeatureTestingReferencesResponseBodyData
	SetRequestId(v string) *ListFeatureTestingReferencesResponseBody
	GetRequestId() *string
}

type ListFeatureTestingReferencesResponseBody struct {
	// This parameter is required.
	Data *ListFeatureTestingReferencesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListFeatureTestingReferencesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureTestingReferencesResponseBody) GoString() string {
	return s.String()
}

func (s *ListFeatureTestingReferencesResponseBody) GetData() *ListFeatureTestingReferencesResponseBodyData {
	return s.Data
}

func (s *ListFeatureTestingReferencesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListFeatureTestingReferencesResponseBody) SetData(v *ListFeatureTestingReferencesResponseBodyData) *ListFeatureTestingReferencesResponseBody {
	s.Data = v
	return s
}

func (s *ListFeatureTestingReferencesResponseBody) SetRequestId(v string) *ListFeatureTestingReferencesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFeatureTestingReferencesResponseBodyData struct {
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// This parameter is required.
	Items []*ListFeatureTestingReferencesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 本页最多返回的条数，默认 20。
	//
	// This parameter is required.
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 同一 Action 和筛选条件下上一页返回的游标。
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListFeatureTestingReferencesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureTestingReferencesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListFeatureTestingReferencesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListFeatureTestingReferencesResponseBodyData) GetItems() []*ListFeatureTestingReferencesResponseBodyDataItems {
	return s.Items
}

func (s *ListFeatureTestingReferencesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeatureTestingReferencesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeatureTestingReferencesResponseBodyData) SetHasMore(v bool) *ListFeatureTestingReferencesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyData) SetItems(v []*ListFeatureTestingReferencesResponseBodyDataItems) *ListFeatureTestingReferencesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyData) SetMaxResults(v int32) *ListFeatureTestingReferencesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyData) SetNextToken(v string) *ListFeatureTestingReferencesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyData) Validate() error {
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

type ListFeatureTestingReferencesResponseBodyDataItems struct {
	// This parameter is required.
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	ExecutionId    *string `json:"ExecutionId,omitempty" xml:"ExecutionId,omitempty"`
	// 功能目录中的真实功能 UUID。
	//
	// This parameter is required.
	FeatureId *string `json:"FeatureId,omitempty" xml:"FeatureId,omitempty"`
	// 确认任务时保存的功能修订。
	FeatureRevision *int64 `json:"FeatureRevision,omitempty" xml:"FeatureRevision,omitempty"`
	// task_scope 读取已确认任务，execution 读取已持久化执行范围中的引用。
	//
	// This parameter is required.
	ReferenceType *string `json:"ReferenceType,omitempty" xml:"ReferenceType,omitempty"`
	ReportId      *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// 执行报告当前的修订号。
	ReportRevision *int64 `json:"ReportRevision,omitempty" xml:"ReportRevision,omitempty"`
	// 已确认的会话任务 ID。
	//
	// This parameter is required.
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ListFeatureTestingReferencesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListFeatureTestingReferencesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetFeatureId() *string {
	return s.FeatureId
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetFeatureRevision() *int64 {
	return s.FeatureRevision
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetReferenceType() *string {
	return s.ReferenceType
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetReportId() *string {
	return s.ReportId
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetReportRevision() *int64 {
	return s.ReportRevision
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) GetTaskId() *string {
	return s.TaskId
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetConversationId(v string) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.ConversationId = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetExecutionId(v string) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.ExecutionId = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetFeatureId(v string) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.FeatureId = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetFeatureRevision(v int64) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.FeatureRevision = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetReferenceType(v string) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.ReferenceType = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetReportId(v string) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.ReportId = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetReportRevision(v int64) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.ReportRevision = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) SetTaskId(v string) *ListFeatureTestingReferencesResponseBodyDataItems {
	s.TaskId = &v
	return s
}

func (s *ListFeatureTestingReferencesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
