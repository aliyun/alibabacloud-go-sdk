// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReportGenerationTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *ReportGenerationTargetRequest
	GetBizId() *string
	SetEventId(v string) *ReportGenerationTargetRequest
	GetEventId() *string
	SetGenerationTarget(v string) *ReportGenerationTargetRequest
	GetGenerationTarget() *string
	SetProviderAppId(v string) *ReportGenerationTargetRequest
	GetProviderAppId() *string
	SetProviderTaskId(v string) *ReportGenerationTargetRequest
	GetProviderTaskId() *string
}

type ReportGenerationTargetRequest struct {
	// The ID of the business instance to which the generation task belongs. Required. The value must be 1 to 96 characters in length and can contain letters, digits, periods, underscores, colons, and hyphens.
	//
	// This parameter is required.
	//
	// example:
	//
	// WS20261206090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The event ID. It is used only for event association and can vary across different retries of the same task. Required. The value must be 1 to 96 characters in length and can contain letters, digits, periods, underscores, colons, and hyphens.
	//
	// This parameter is required.
	//
	// example:
	//
	// event-20261206-001
	EventId *string `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The target of the generation task. Required. Valid values: WXZ_1_0 and YUNQI_NATIVE.
	//
	// This parameter is required.
	//
	// example:
	//
	// YUNQI_NATIVE
	GenerationTarget *string `json:"GenerationTarget,omitempty" xml:"GenerationTarget,omitempty"`
	// The ID of the partner application bound to the business instance in the current environment. Required. The value must be 1 to 96 characters in length and can contain letters, digits, periods, underscores, colons, and hyphens.
	//
	// This parameter is required.
	//
	// example:
	//
	// app-example-001
	ProviderAppId *string `json:"ProviderAppId,omitempty" xml:"ProviderAppId,omitempty"`
	// The ID of the generation task in the partner application. Keep this value consistent during retries. Required. The value must be 1 to 96 characters in length and can contain letters, digits, periods, underscores, colons, and hyphens.
	//
	// This parameter is required.
	//
	// example:
	//
	// generation-task-001
	ProviderTaskId *string `json:"ProviderTaskId,omitempty" xml:"ProviderTaskId,omitempty"`
}

func (s ReportGenerationTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s ReportGenerationTargetRequest) GoString() string {
	return s.String()
}

func (s *ReportGenerationTargetRequest) GetBizId() *string {
	return s.BizId
}

func (s *ReportGenerationTargetRequest) GetEventId() *string {
	return s.EventId
}

func (s *ReportGenerationTargetRequest) GetGenerationTarget() *string {
	return s.GenerationTarget
}

func (s *ReportGenerationTargetRequest) GetProviderAppId() *string {
	return s.ProviderAppId
}

func (s *ReportGenerationTargetRequest) GetProviderTaskId() *string {
	return s.ProviderTaskId
}

func (s *ReportGenerationTargetRequest) SetBizId(v string) *ReportGenerationTargetRequest {
	s.BizId = &v
	return s
}

func (s *ReportGenerationTargetRequest) SetEventId(v string) *ReportGenerationTargetRequest {
	s.EventId = &v
	return s
}

func (s *ReportGenerationTargetRequest) SetGenerationTarget(v string) *ReportGenerationTargetRequest {
	s.GenerationTarget = &v
	return s
}

func (s *ReportGenerationTargetRequest) SetProviderAppId(v string) *ReportGenerationTargetRequest {
	s.ProviderAppId = &v
	return s
}

func (s *ReportGenerationTargetRequest) SetProviderTaskId(v string) *ReportGenerationTargetRequest {
	s.ProviderTaskId = &v
	return s
}

func (s *ReportGenerationTargetRequest) Validate() error {
	return dara.Validate(s)
}
