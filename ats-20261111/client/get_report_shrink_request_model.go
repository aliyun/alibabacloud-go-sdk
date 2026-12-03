// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReportShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetReportId(v string) *GetReportShrinkRequest
	GetReportId() *string
	SetRevision(v int64) *GetReportShrinkRequest
	GetRevision() *int64
	SetTaskRefShrink(v string) *GetReportShrinkRequest
	GetTaskRefShrink() *string
	SetWorkspaceId(v string) *GetReportShrinkRequest
	GetWorkspaceId() *string
}

type GetReportShrinkRequest struct {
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
	TaskRefShrink *string `json:"TaskRef,omitempty" xml:"TaskRef,omitempty"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetReportShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetReportShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetReportShrinkRequest) GetReportId() *string {
	return s.ReportId
}

func (s *GetReportShrinkRequest) GetRevision() *int64 {
	return s.Revision
}

func (s *GetReportShrinkRequest) GetTaskRefShrink() *string {
	return s.TaskRefShrink
}

func (s *GetReportShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetReportShrinkRequest) SetReportId(v string) *GetReportShrinkRequest {
	s.ReportId = &v
	return s
}

func (s *GetReportShrinkRequest) SetRevision(v int64) *GetReportShrinkRequest {
	s.Revision = &v
	return s
}

func (s *GetReportShrinkRequest) SetTaskRefShrink(v string) *GetReportShrinkRequest {
	s.TaskRefShrink = &v
	return s
}

func (s *GetReportShrinkRequest) SetWorkspaceId(v string) *GetReportShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetReportShrinkRequest) Validate() error {
	return dara.Validate(s)
}
