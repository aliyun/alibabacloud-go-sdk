// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPipelineDraftResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *GetPipelineDraftResponseBody
	GetCreateTime() *string
	SetDraftId(v string) *GetPipelineDraftResponseBody
	GetDraftId() *string
	SetDraftType(v string) *GetPipelineDraftResponseBody
	GetDraftType() *string
	SetPayload(v interface{}) *GetPipelineDraftResponseBody
	GetPayload() interface{}
	SetPipelineName(v string) *GetPipelineDraftResponseBody
	GetPipelineName() *string
	SetRequestId(v string) *GetPipelineDraftResponseBody
	GetRequestId() *string
	SetSummary(v interface{}) *GetPipelineDraftResponseBody
	GetSummary() interface{}
	SetUpdateTime(v string) *GetPipelineDraftResponseBody
	GetUpdateTime() *string
}

type GetPipelineDraftResponseBody struct {
	// The creation time of the draft in UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-12-10T02:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The unique identifier of the draft. For published snapshots, use published:<pipelineName>.
	//
	// example:
	//
	// published:my-pipeline
	DraftId *string `json:"draftId,omitempty" xml:"draftId,omitempty"`
	// The draft type. DRAFT indicates an unpublished draft, and PUBLISHED indicates a published snapshot.
	//
	// example:
	//
	// PUBLISHED
	DraftType *string `json:"draftType,omitempty" xml:"draftType,omitempty"`
	// The full JSON content of the draft, which is used to restore the editing state.
	//
	// example:
	//
	// {"version":1,"taskId":"task-uuid-1","scope":{"regionId":"cn-hangzhou","agentSpaceName":"my-agent-space","sourceProject":"demo-project","sourceLogstore":"demo-logstore","modeKey":"create"},"rowModel":"trace","fieldRecords":{},"createdAt":1796868000000,"updatedAt":1796868300000}
	Payload interface{} `json:"payload,omitempty" xml:"payload,omitempty"`
	// The name of the associated pipeline. An empty string is returned for newly created drafts.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
	// The request ID used to trace the call.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F60-0123456789AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The lightweight JSON summary used to display the draft, which includes information such as the source, number of fields, and time.
	//
	// example:
	//
	// {"rowModel":"trace","sourceProject":"demo-project","sourceLogstore":"demo-logstore","modeKey":"create","totalFields":0,"pickerRecordCount":0,"previewNames":"","hasEntryState":false,"createdAt":1796868000000,"updatedAt":1796868300000}
	Summary interface{} `json:"summary,omitempty" xml:"summary,omitempty"`
	// The time when the draft was last saved in UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-12-10T02:05:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s GetPipelineDraftResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineDraftResponseBody) GoString() string {
	return s.String()
}

func (s *GetPipelineDraftResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetPipelineDraftResponseBody) GetDraftId() *string {
	return s.DraftId
}

func (s *GetPipelineDraftResponseBody) GetDraftType() *string {
	return s.DraftType
}

func (s *GetPipelineDraftResponseBody) GetPayload() interface{} {
	return s.Payload
}

func (s *GetPipelineDraftResponseBody) GetPipelineName() *string {
	return s.PipelineName
}

func (s *GetPipelineDraftResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPipelineDraftResponseBody) GetSummary() interface{} {
	return s.Summary
}

func (s *GetPipelineDraftResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetPipelineDraftResponseBody) SetCreateTime(v string) *GetPipelineDraftResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetPipelineDraftResponseBody) SetDraftId(v string) *GetPipelineDraftResponseBody {
	s.DraftId = &v
	return s
}

func (s *GetPipelineDraftResponseBody) SetDraftType(v string) *GetPipelineDraftResponseBody {
	s.DraftType = &v
	return s
}

func (s *GetPipelineDraftResponseBody) SetPayload(v interface{}) *GetPipelineDraftResponseBody {
	s.Payload = v
	return s
}

func (s *GetPipelineDraftResponseBody) SetPipelineName(v string) *GetPipelineDraftResponseBody {
	s.PipelineName = &v
	return s
}

func (s *GetPipelineDraftResponseBody) SetRequestId(v string) *GetPipelineDraftResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPipelineDraftResponseBody) SetSummary(v interface{}) *GetPipelineDraftResponseBody {
	s.Summary = v
	return s
}

func (s *GetPipelineDraftResponseBody) SetUpdateTime(v string) *GetPipelineDraftResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetPipelineDraftResponseBody) Validate() error {
	return dara.Validate(s)
}
