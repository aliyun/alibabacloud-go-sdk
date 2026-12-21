// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEntityId(v string) *GetEntityPortraitResponseBody
	GetEntityId() *string
	SetEntityType(v string) *GetEntityPortraitResponseBody
	GetEntityType() *string
	SetSections(v []*GetEntityPortraitResponseBodySections) *GetEntityPortraitResponseBody
	GetSections() []*GetEntityPortraitResponseBodySections
	SetWorkspace(v string) *GetEntityPortraitResponseBody
	GetWorkspace() *string
}

type GetEntityPortraitResponseBody struct {
	// The entity ID.
	//
	// example:
	//
	// c1a2b3c4d5e6f7890
	EntityId *string `json:"entityId,omitempty" xml:"entityId,omitempty"`
	// The entity type.
	//
	// example:
	//
	// acs.ack.cluster
	EntityType *string `json:"entityType,omitempty" xml:"entityType,omitempty"`
	// The profile sections grouped by cognitive dimension. Each section includes the architecture source text, extraction progress, and summary context. Inspection source text is not included here and can be obtained by querying evidence or reasoning.
	//
	// example:
	//
	// [{"dimension":"infrastructure","name":"基础设施与运行底座","content":"节点池使用按量付费弹性节点。","context":"节点池使用按量付费弹性节点。","sourceDocuments":[{"docSlug":"vpc-plan","title":"生产集群 VPC 规划","source":"gitops","content":"节点池使用按量付费弹性节点。"}],"extractionStatus":"ready","structuredOutput":{"nodePool":"spot"},"isStale":false,"refreshPaused":false,"lastRefreshedAt":"2026-12-01T06:00:00Z","unconsolidatedUpdates":[]}]
	Sections []*GetEntityPortraitResponseBodySections `json:"sections,omitempty" xml:"sections,omitempty" type:"Repeated"`
	// The workspace.
	//
	// example:
	//
	// prod-cn-beijing
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetEntityPortraitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitResponseBody) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitResponseBody) GetEntityId() *string {
	return s.EntityId
}

func (s *GetEntityPortraitResponseBody) GetEntityType() *string {
	return s.EntityType
}

func (s *GetEntityPortraitResponseBody) GetSections() []*GetEntityPortraitResponseBodySections {
	return s.Sections
}

func (s *GetEntityPortraitResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetEntityPortraitResponseBody) SetEntityId(v string) *GetEntityPortraitResponseBody {
	s.EntityId = &v
	return s
}

func (s *GetEntityPortraitResponseBody) SetEntityType(v string) *GetEntityPortraitResponseBody {
	s.EntityType = &v
	return s
}

func (s *GetEntityPortraitResponseBody) SetSections(v []*GetEntityPortraitResponseBodySections) *GetEntityPortraitResponseBody {
	s.Sections = v
	return s
}

func (s *GetEntityPortraitResponseBody) SetWorkspace(v string) *GetEntityPortraitResponseBody {
	s.Workspace = &v
	return s
}

func (s *GetEntityPortraitResponseBody) Validate() error {
	if s.Sections != nil {
		for _, item := range s.Sections {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEntityPortraitResponseBodySections struct {
	// The main profile text, which is identical to the context.
	//
	// example:
	//
	// The node pool uses pay-as-you-go elastic nodes
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The profile context after summary extraction. If the summary has not been generated, this parameter is an empty string.
	//
	// example:
	//
	// The node pool uses pay-as-you-go elastic nodes
	Context *string `json:"context,omitempty" xml:"context,omitempty"`
	// The dimension ID.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The extraction progress. Valid values: none (no architecture source text is available), pending (the source text is saved but fact extraction is incomplete), extracting (facts are extracted but the summary is not up to date), ready (the summary is up to date), and failed (the most recent summary refresh failed).
	//
	// example:
	//
	// ready
	ExtractionStatus *string `json:"extractionStatus,omitempty" xml:"extractionStatus,omitempty"`
	// The types of facts read for this dimension.
	//
	// example:
	//
	// ["observation"]
	FactTypes []*string `json:"factTypes,omitempty" xml:"factTypes,omitempty" type:"Repeated"`
	// Indicates whether the profile is stale.
	//
	// example:
	//
	// false
	IsStale *bool `json:"isStale,omitempty" xml:"isStale,omitempty"`
	// The memory watermark read by the profile. If the profile has not been refreshed, this parameter is null.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T11:51:00Z
	LastMemorySeenAt *string `json:"lastMemorySeenAt,omitempty" xml:"lastMemorySeenAt,omitempty"`
	// The time of the most recent refresh. If the profile has not been refreshed, this parameter is null.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	LastRefreshedAt *string `json:"lastRefreshedAt,omitempty" xml:"lastRefreshedAt,omitempty"`
	// The dimension name.
	//
	// example:
	//
	// Infrastructure and runtime foundation
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Indicates whether the profile refresh is paused.
	//
	// example:
	//
	// false
	RefreshPaused *bool `json:"refreshPaused,omitempty" xml:"refreshPaused,omitempty"`
	// The architecture source documents written for this dimension. Multiple documents can exist for the same dimension. Inspection notes are not included here.
	//
	// example:
	//
	// [{"docSlug":"vpc-plan","title":"生产集群 VPC 规划","source":"gitops","content":"节点池使用按量付费弹性节点。"}]
	SourceDocuments []*GetEntityPortraitResponseBodySectionsSourceDocuments `json:"sourceDocuments,omitempty" xml:"sourceDocuments,omitempty" type:"Repeated"`
	// The structured output. If no structured result is available, this parameter is null.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// {"nodePool":"spot"}
	StructuredOutput map[string]interface{} `json:"structuredOutput,omitempty" xml:"structuredOutput,omitempty"`
	// The mental model tags, such as layer:arch and dim:security.
	//
	// example:
	//
	// ["layer:arch","dim:security"]
	Tags []*string `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The updates that have not been consolidated into the profile.
	//
	// example:
	//
	// ["新增一条节点池说明"]
	UnconsolidatedUpdates []*string `json:"unconsolidatedUpdates,omitempty" xml:"unconsolidatedUpdates,omitempty" type:"Repeated"`
}

func (s GetEntityPortraitResponseBodySections) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitResponseBodySections) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitResponseBodySections) GetContent() *string {
	return s.Content
}

func (s *GetEntityPortraitResponseBodySections) GetContext() *string {
	return s.Context
}

func (s *GetEntityPortraitResponseBodySections) GetDimension() *string {
	return s.Dimension
}

func (s *GetEntityPortraitResponseBodySections) GetExtractionStatus() *string {
	return s.ExtractionStatus
}

func (s *GetEntityPortraitResponseBodySections) GetFactTypes() []*string {
	return s.FactTypes
}

func (s *GetEntityPortraitResponseBodySections) GetIsStale() *bool {
	return s.IsStale
}

func (s *GetEntityPortraitResponseBodySections) GetLastMemorySeenAt() *string {
	return s.LastMemorySeenAt
}

func (s *GetEntityPortraitResponseBodySections) GetLastRefreshedAt() *string {
	return s.LastRefreshedAt
}

func (s *GetEntityPortraitResponseBodySections) GetName() *string {
	return s.Name
}

func (s *GetEntityPortraitResponseBodySections) GetRefreshPaused() *bool {
	return s.RefreshPaused
}

func (s *GetEntityPortraitResponseBodySections) GetSourceDocuments() []*GetEntityPortraitResponseBodySectionsSourceDocuments {
	return s.SourceDocuments
}

func (s *GetEntityPortraitResponseBodySections) GetStructuredOutput() map[string]interface{} {
	return s.StructuredOutput
}

func (s *GetEntityPortraitResponseBodySections) GetTags() []*string {
	return s.Tags
}

func (s *GetEntityPortraitResponseBodySections) GetUnconsolidatedUpdates() []*string {
	return s.UnconsolidatedUpdates
}

func (s *GetEntityPortraitResponseBodySections) SetContent(v string) *GetEntityPortraitResponseBodySections {
	s.Content = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetContext(v string) *GetEntityPortraitResponseBodySections {
	s.Context = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetDimension(v string) *GetEntityPortraitResponseBodySections {
	s.Dimension = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetExtractionStatus(v string) *GetEntityPortraitResponseBodySections {
	s.ExtractionStatus = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetFactTypes(v []*string) *GetEntityPortraitResponseBodySections {
	s.FactTypes = v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetIsStale(v bool) *GetEntityPortraitResponseBodySections {
	s.IsStale = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetLastMemorySeenAt(v string) *GetEntityPortraitResponseBodySections {
	s.LastMemorySeenAt = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetLastRefreshedAt(v string) *GetEntityPortraitResponseBodySections {
	s.LastRefreshedAt = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetName(v string) *GetEntityPortraitResponseBodySections {
	s.Name = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetRefreshPaused(v bool) *GetEntityPortraitResponseBodySections {
	s.RefreshPaused = &v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetSourceDocuments(v []*GetEntityPortraitResponseBodySectionsSourceDocuments) *GetEntityPortraitResponseBodySections {
	s.SourceDocuments = v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetStructuredOutput(v map[string]interface{}) *GetEntityPortraitResponseBodySections {
	s.StructuredOutput = v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetTags(v []*string) *GetEntityPortraitResponseBodySections {
	s.Tags = v
	return s
}

func (s *GetEntityPortraitResponseBodySections) SetUnconsolidatedUpdates(v []*string) *GetEntityPortraitResponseBodySections {
	s.UnconsolidatedUpdates = v
	return s
}

func (s *GetEntityPortraitResponseBodySections) Validate() error {
	if s.SourceDocuments != nil {
		for _, item := range s.SourceDocuments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEntityPortraitResponseBodySectionsSourceDocuments struct {
	// The original text of the architecture document at the time of writing.
	//
	// example:
	//
	// The node pool uses pay-as-you-go elastic nodes
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The stable name of the architecture document within the dimension.
	//
	// example:
	//
	// vpc-plan
	DocSlug *string `json:"docSlug,omitempty" xml:"docSlug,omitempty"`
	// The source of the architecture document. If no source is provided, this parameter is null.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// gitops
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The title of the architecture document. If no title is provided, this parameter is null.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Production cluster VPC planning
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
}

func (s GetEntityPortraitResponseBodySectionsSourceDocuments) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitResponseBodySectionsSourceDocuments) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) GetContent() *string {
	return s.Content
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) GetDocSlug() *string {
	return s.DocSlug
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) GetSource() *string {
	return s.Source
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) GetTitle() *string {
	return s.Title
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) SetContent(v string) *GetEntityPortraitResponseBodySectionsSourceDocuments {
	s.Content = &v
	return s
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) SetDocSlug(v string) *GetEntityPortraitResponseBodySectionsSourceDocuments {
	s.DocSlug = &v
	return s
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) SetSource(v string) *GetEntityPortraitResponseBodySectionsSourceDocuments {
	s.Source = &v
	return s
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) SetTitle(v string) *GetEntityPortraitResponseBodySectionsSourceDocuments {
	s.Title = &v
	return s
}

func (s *GetEntityPortraitResponseBodySectionsSourceDocuments) Validate() error {
	return dara.Validate(s)
}
