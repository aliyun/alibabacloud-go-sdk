// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutPipelineDraftResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *PutPipelineDraftResponseBody
	GetCreateTime() *string
	SetDraftId(v string) *PutPipelineDraftResponseBody
	GetDraftId() *string
	SetDraftType(v string) *PutPipelineDraftResponseBody
	GetDraftType() *string
	SetPayload(v interface{}) *PutPipelineDraftResponseBody
	GetPayload() interface{}
	SetPipelineName(v string) *PutPipelineDraftResponseBody
	GetPipelineName() *string
	SetRequestId(v string) *PutPipelineDraftResponseBody
	GetRequestId() *string
	SetSummary(v interface{}) *PutPipelineDraftResponseBody
	GetSummary() interface{}
	SetUpdateTime(v string) *PutPipelineDraftResponseBody
	GetUpdateTime() *string
}

type PutPipelineDraftResponseBody struct {
	// The creation time of the draft in UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-12-10T02:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The draft ID after saving. For published snapshots, the value is published:<pipelineName>.
	//
	// example:
	//
	// published:my-pipeline
	DraftId *string `json:"draftId,omitempty" xml:"draftId,omitempty"`
	// The draft type after saving. DRAFT indicates an unpublished draft, and PUBLISHED indicates a published snapshot.
	//
	// example:
	//
	// PUBLISHED
	DraftType *string `json:"draftType,omitempty" xml:"draftType,omitempty"`
	// The full JSON content of the draft after saving, used to restore the editing state.
	//
	// example:
	//
	// {"version":1,"taskId":"task-uuid-1","scope":{"regionId":"cn-hangzhou","agentSpaceName":"my-agent-space","sourceProject":"demo-project","sourceLogstore":"demo-logstore","modeKey":"create"},"rowModel":"trace","fieldRecords":{},"createdAt":1796868000000,"updatedAt":1796868300000}
	Payload interface{} `json:"payload,omitempty" xml:"payload,omitempty"`
	// The associated pipeline name. An empty string is returned for newly created drafts.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
	// The request ID used to trace this call.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F60-0123456789AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The lightweight JSON summary after saving, used for list display.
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

func (s PutPipelineDraftResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PutPipelineDraftResponseBody) GoString() string {
	return s.String()
}

func (s *PutPipelineDraftResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *PutPipelineDraftResponseBody) GetDraftId() *string {
	return s.DraftId
}

func (s *PutPipelineDraftResponseBody) GetDraftType() *string {
	return s.DraftType
}

func (s *PutPipelineDraftResponseBody) GetPayload() interface{} {
	return s.Payload
}

func (s *PutPipelineDraftResponseBody) GetPipelineName() *string {
	return s.PipelineName
}

func (s *PutPipelineDraftResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PutPipelineDraftResponseBody) GetSummary() interface{} {
	return s.Summary
}

func (s *PutPipelineDraftResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *PutPipelineDraftResponseBody) SetCreateTime(v string) *PutPipelineDraftResponseBody {
	s.CreateTime = &v
	return s
}

func (s *PutPipelineDraftResponseBody) SetDraftId(v string) *PutPipelineDraftResponseBody {
	s.DraftId = &v
	return s
}

func (s *PutPipelineDraftResponseBody) SetDraftType(v string) *PutPipelineDraftResponseBody {
	s.DraftType = &v
	return s
}

func (s *PutPipelineDraftResponseBody) SetPayload(v interface{}) *PutPipelineDraftResponseBody {
	s.Payload = v
	return s
}

func (s *PutPipelineDraftResponseBody) SetPipelineName(v string) *PutPipelineDraftResponseBody {
	s.PipelineName = &v
	return s
}

func (s *PutPipelineDraftResponseBody) SetRequestId(v string) *PutPipelineDraftResponseBody {
	s.RequestId = &v
	return s
}

func (s *PutPipelineDraftResponseBody) SetSummary(v interface{}) *PutPipelineDraftResponseBody {
	s.Summary = v
	return s
}

func (s *PutPipelineDraftResponseBody) SetUpdateTime(v string) *PutPipelineDraftResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *PutPipelineDraftResponseBody) Validate() error {
	return dara.Validate(s)
}
