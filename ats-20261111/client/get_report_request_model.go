// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetReportId(v string) *GetReportRequest
	GetReportId() *string
	SetRevision(v int64) *GetReportRequest
	GetRevision() *int64
	SetTaskRef(v *GetReportRequestTaskRef) *GetReportRequest
	GetTaskRef() *GetReportRequestTaskRef
	SetWorkspaceId(v string) *GetReportRequest
	GetWorkspaceId() *string
}

type GetReportRequest struct {
	// 报告 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// dd16db5f-5870-5714-ba84-04815d924c4b
	ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// 修订版本。
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 任务引用。
	//
	// This parameter is required.
	TaskRef *GetReportRequestTaskRef `json:"TaskRef,omitempty" xml:"TaskRef,omitempty" type:"Struct"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetReportRequest) String() string {
	return dara.Prettify(s)
}

func (s GetReportRequest) GoString() string {
	return s.String()
}

func (s *GetReportRequest) GetReportId() *string {
	return s.ReportId
}

func (s *GetReportRequest) GetRevision() *int64 {
	return s.Revision
}

func (s *GetReportRequest) GetTaskRef() *GetReportRequestTaskRef {
	return s.TaskRef
}

func (s *GetReportRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetReportRequest) SetReportId(v string) *GetReportRequest {
	s.ReportId = &v
	return s
}

func (s *GetReportRequest) SetRevision(v int64) *GetReportRequest {
	s.Revision = &v
	return s
}

func (s *GetReportRequest) SetTaskRef(v *GetReportRequestTaskRef) *GetReportRequest {
	s.TaskRef = v
	return s
}

func (s *GetReportRequest) SetWorkspaceId(v string) *GetReportRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetReportRequest) Validate() error {
	if s.TaskRef != nil {
		if err := s.TaskRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetReportRequestTaskRef struct {
	// 业务任务 ID。
	//
	// example:
	//
	// 63921e09-38ec-515f-b50f-7c914f1f10e0
	BusinessTaskId *string `json:"BusinessTaskId,omitempty" xml:"BusinessTaskId,omitempty"`
	// 对话 ID。
	//
	// example:
	//
	// f82b63b0-3703-54e8-9fde-1b967ef09b8e
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// 所引用资源的标识，须与引用类型匹配。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// testing_task
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetReportRequestTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetReportRequestTaskRef) GoString() string {
	return s.String()
}

func (s *GetReportRequestTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetReportRequestTaskRef) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetReportRequestTaskRef) GetId() *string {
	return s.Id
}

func (s *GetReportRequestTaskRef) GetType() *string {
	return s.Type
}

func (s *GetReportRequestTaskRef) SetBusinessTaskId(v string) *GetReportRequestTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *GetReportRequestTaskRef) SetConversationId(v string) *GetReportRequestTaskRef {
	s.ConversationId = &v
	return s
}

func (s *GetReportRequestTaskRef) SetId(v string) *GetReportRequestTaskRef {
	s.Id = &v
	return s
}

func (s *GetReportRequestTaskRef) SetType(v string) *GetReportRequestTaskRef {
	s.Type = &v
	return s
}

func (s *GetReportRequestTaskRef) Validate() error {
	return dara.Validate(s)
}
