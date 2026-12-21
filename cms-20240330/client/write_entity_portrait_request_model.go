// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWriteEntityPortraitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *WriteEntityPortraitRequest
	GetContent() *string
	SetDimension(v string) *WriteEntityPortraitRequest
	GetDimension() *string
	SetDocSlug(v string) *WriteEntityPortraitRequest
	GetDocSlug() *string
	SetKind(v string) *WriteEntityPortraitRequest
	GetKind() *string
	SetOccurredAt(v string) *WriteEntityPortraitRequest
	GetOccurredAt() *string
	SetSource(v string) *WriteEntityPortraitRequest
	GetSource() *string
	SetSyncIngest(v bool) *WriteEntityPortraitRequest
	GetSyncIngest() *bool
	SetTitle(v string) *WriteEntityPortraitRequest
	GetTitle() *string
}

type WriteEntityPortraitRequest struct {
	// The inspection raw text or architecture description.
	//
	// This parameter is required.
	//
	// example:
	//
	// The node pool uses pay-as-you-go elastic nodes
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The cognitive dimension identifier. Valid values: user_input, infrastructure, compute, workload, delivery, dependency, security, resilience, and observability.
	//
	// This parameter is required.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The stable name of the architecture document within the dimension. This parameter is required for arch and returns a 422 error if missing. This parameter is ignored when inspection is passed.
	//
	// example:
	//
	// vpc-plan
	DocSlug *string `json:"docSlug,omitempty" xml:"docSlug,omitempty"`
	// The material type. inspection indicates inspection raw text, and arch indicates architecture documents.
	//
	// This parameter is required.
	//
	// example:
	//
	// inspection
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The inspection occurrence time in UTC. This parameter is used only for inspection. If not specified, the current server time is used. This parameter is ignored when arch is passed.
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	OccurredAt *string `json:"occurredAt,omitempty" xml:"occurredAt,omitempty"`
	// The source of the architecture document, such as gitops, wiki, or manual. This parameter is used only for arch. Default value: manual. This parameter is ignored when inspection is passed.
	//
	// example:
	//
	// manual
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// Retained for compatibility. Architecture fact extraction is always completed before this call returns, and summary refresh starts immediately. This field no longer delays these two steps. Default value: false. When a 200 status code is returned, the summary is usually not yet fully written.
	//
	// example:
	//
	// false
	SyncIngest *bool `json:"syncIngest,omitempty" xml:"syncIngest,omitempty"`
	// The title of the architecture document. This parameter is used only for arch and is ignored when inspection is passed.
	//
	// example:
	//
	// Production cluster VPC planning
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
}

func (s WriteEntityPortraitRequest) String() string {
	return dara.Prettify(s)
}

func (s WriteEntityPortraitRequest) GoString() string {
	return s.String()
}

func (s *WriteEntityPortraitRequest) GetContent() *string {
	return s.Content
}

func (s *WriteEntityPortraitRequest) GetDimension() *string {
	return s.Dimension
}

func (s *WriteEntityPortraitRequest) GetDocSlug() *string {
	return s.DocSlug
}

func (s *WriteEntityPortraitRequest) GetKind() *string {
	return s.Kind
}

func (s *WriteEntityPortraitRequest) GetOccurredAt() *string {
	return s.OccurredAt
}

func (s *WriteEntityPortraitRequest) GetSource() *string {
	return s.Source
}

func (s *WriteEntityPortraitRequest) GetSyncIngest() *bool {
	return s.SyncIngest
}

func (s *WriteEntityPortraitRequest) GetTitle() *string {
	return s.Title
}

func (s *WriteEntityPortraitRequest) SetContent(v string) *WriteEntityPortraitRequest {
	s.Content = &v
	return s
}

func (s *WriteEntityPortraitRequest) SetDimension(v string) *WriteEntityPortraitRequest {
	s.Dimension = &v
	return s
}

func (s *WriteEntityPortraitRequest) SetDocSlug(v string) *WriteEntityPortraitRequest {
	s.DocSlug = &v
	return s
}

func (s *WriteEntityPortraitRequest) SetKind(v string) *WriteEntityPortraitRequest {
	s.Kind = &v
	return s
}

func (s *WriteEntityPortraitRequest) SetOccurredAt(v string) *WriteEntityPortraitRequest {
	s.OccurredAt = &v
	return s
}

func (s *WriteEntityPortraitRequest) SetSource(v string) *WriteEntityPortraitRequest {
	s.Source = &v
	return s
}

func (s *WriteEntityPortraitRequest) SetSyncIngest(v bool) *WriteEntityPortraitRequest {
	s.SyncIngest = &v
	return s
}

func (s *WriteEntityPortraitRequest) SetTitle(v string) *WriteEntityPortraitRequest {
	s.Title = &v
	return s
}

func (s *WriteEntityPortraitRequest) Validate() error {
	return dara.Validate(s)
}
