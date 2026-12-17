// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutPipelineDraftRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDraftType(v string) *PutPipelineDraftRequest
	GetDraftType() *string
	SetPayload(v interface{}) *PutPipelineDraftRequest
	GetPayload() interface{}
	SetPipelineName(v string) *PutPipelineDraftRequest
	GetPipelineName() *string
	SetSummary(v interface{}) *PutPipelineDraftRequest
	GetSummary() interface{}
}

type PutPipelineDraftRequest struct {
	// The draft type. DRAFT indicates an unpublished draft, and PUBLISHED indicates a published snapshot. If omitted, the default value is DRAFT.
	//
	// example:
	//
	// PUBLISHED
	DraftType *string `json:"draftType,omitempty" xml:"draftType,omitempty"`
	// The full JSON content of the draft used to restore the editing state. Maximum size: 2 MiB.
	//
	// example:
	//
	// {"version":1,"taskId":"task-uuid-1","scope":{"regionId":"cn-hangzhou","agentSpaceName":"my-agent-space","sourceProject":"demo-project","sourceLogstore":"demo-logstore","modeKey":"create"},"rowModel":"trace","fieldRecords":{},"createdAt":1796868000000,"updatedAt":1796868300000}
	Payload interface{} `json:"payload,omitempty" xml:"payload,omitempty"`
	// The associated pipeline name. This parameter is required for PUBLISHED and must be omitted or left as an empty string for DRAFT.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
	// The optional JSON summary used to display information such as the source and field count. Maximum size: 16 KiB. If omitted, the server extracts it from the full content.
	//
	// example:
	//
	// {"rowModel":"trace","sourceProject":"demo-project","sourceLogstore":"demo-logstore","modeKey":"create","totalFields":0,"pickerRecordCount":0,"previewNames":"","hasEntryState":false,"createdAt":1796868000000,"updatedAt":1796868300000}
	Summary interface{} `json:"summary,omitempty" xml:"summary,omitempty"`
}

func (s PutPipelineDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s PutPipelineDraftRequest) GoString() string {
	return s.String()
}

func (s *PutPipelineDraftRequest) GetDraftType() *string {
	return s.DraftType
}

func (s *PutPipelineDraftRequest) GetPayload() interface{} {
	return s.Payload
}

func (s *PutPipelineDraftRequest) GetPipelineName() *string {
	return s.PipelineName
}

func (s *PutPipelineDraftRequest) GetSummary() interface{} {
	return s.Summary
}

func (s *PutPipelineDraftRequest) SetDraftType(v string) *PutPipelineDraftRequest {
	s.DraftType = &v
	return s
}

func (s *PutPipelineDraftRequest) SetPayload(v interface{}) *PutPipelineDraftRequest {
	s.Payload = v
	return s
}

func (s *PutPipelineDraftRequest) SetPipelineName(v string) *PutPipelineDraftRequest {
	s.PipelineName = &v
	return s
}

func (s *PutPipelineDraftRequest) SetSummary(v interface{}) *PutPipelineDraftRequest {
	s.Summary = v
	return s
}

func (s *PutPipelineDraftRequest) Validate() error {
	return dara.Validate(s)
}
