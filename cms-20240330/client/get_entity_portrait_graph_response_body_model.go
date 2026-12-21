// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitGraphResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEdges(v []*GetEntityPortraitGraphResponseBodyEdges) *GetEntityPortraitGraphResponseBody
	GetEdges() []*GetEntityPortraitGraphResponseBodyEdges
	SetLimit(v int32) *GetEntityPortraitGraphResponseBody
	GetLimit() *int32
	SetNodes(v []*GetEntityPortraitGraphResponseBodyNodes) *GetEntityPortraitGraphResponseBody
	GetNodes() []*GetEntityPortraitGraphResponseBodyNodes
	SetTotal(v int32) *GetEntityPortraitGraphResponseBody
	GetTotal() *int32
	SetWorkspace(v string) *GetEntityPortraitGraphResponseBody
	GetWorkspace() *string
}

type GetEntityPortraitGraphResponseBody struct {
	// The edges between facts. These edges connect only the nodes returned in the current request.
	//
	// example:
	//
	// [{"id":"edge_01","source":"mem_01","target":"mem_02","linkType":"semantic","weight":0.8,"entityName":"nodepool"}]
	Edges []*GetEntityPortraitGraphResponseBodyEdges `json:"edges,omitempty" xml:"edges,omitempty" type:"Repeated"`
	// The actual maximum number of nodes returned in the current request.
	//
	// example:
	//
	// 1000
	Limit *int32 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The fact nodes.
	//
	// example:
	//
	// [{"id":"mem_01","label":"world","text":"The node pool uses pay-as-you-go elastic nodes.","factType":"world","context":"The node pool uses pay-as-you-go elastic nodes.","entities":"nodepool","tags":["infrastructure"],"occurredStart":"2026-12-01T06:00:00Z","mentionedAt":"2026-12-01T06:00:00Z"}]
	Nodes []*GetEntityPortraitGraphResponseBodyNodes `json:"nodes,omitempty" xml:"nodes,omitempty" type:"Repeated"`
	// The total number of facts that match the filter conditions.
	//
	// example:
	//
	// 12
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
	// The workspace.
	//
	// example:
	//
	// prod-cn-beijing
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetEntityPortraitGraphResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitGraphResponseBody) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitGraphResponseBody) GetEdges() []*GetEntityPortraitGraphResponseBodyEdges {
	return s.Edges
}

func (s *GetEntityPortraitGraphResponseBody) GetLimit() *int32 {
	return s.Limit
}

func (s *GetEntityPortraitGraphResponseBody) GetNodes() []*GetEntityPortraitGraphResponseBodyNodes {
	return s.Nodes
}

func (s *GetEntityPortraitGraphResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *GetEntityPortraitGraphResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetEntityPortraitGraphResponseBody) SetEdges(v []*GetEntityPortraitGraphResponseBodyEdges) *GetEntityPortraitGraphResponseBody {
	s.Edges = v
	return s
}

func (s *GetEntityPortraitGraphResponseBody) SetLimit(v int32) *GetEntityPortraitGraphResponseBody {
	s.Limit = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBody) SetNodes(v []*GetEntityPortraitGraphResponseBodyNodes) *GetEntityPortraitGraphResponseBody {
	s.Nodes = v
	return s
}

func (s *GetEntityPortraitGraphResponseBody) SetTotal(v int32) *GetEntityPortraitGraphResponseBody {
	s.Total = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBody) SetWorkspace(v string) *GetEntityPortraitGraphResponseBody {
	s.Workspace = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBody) Validate() error {
	if s.Edges != nil {
		for _, item := range s.Edges {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Nodes != nil {
		for _, item := range s.Nodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEntityPortraitGraphResponseBodyEdges struct {
	// The name of the entity on the relationship.
	//
	// example:
	//
	// nodepool
	EntityName *string `json:"entityName,omitempty" xml:"entityName,omitempty"`
	// The edge ID.
	//
	// example:
	//
	// edge_01
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The relationship type.
	//
	// example:
	//
	// semantic
	LinkType *string `json:"linkType,omitempty" xml:"linkType,omitempty"`
	// The source node.
	//
	// example:
	//
	// mem_01
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The target node.
	//
	// example:
	//
	// mem_02
	Target *string `json:"target,omitempty" xml:"target,omitempty"`
	// The relationship weight.
	//
	// example:
	//
	// 0.8
	Weight *float64 `json:"weight,omitempty" xml:"weight,omitempty"`
}

func (s GetEntityPortraitGraphResponseBodyEdges) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitGraphResponseBodyEdges) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitGraphResponseBodyEdges) GetEntityName() *string {
	return s.EntityName
}

func (s *GetEntityPortraitGraphResponseBodyEdges) GetId() *string {
	return s.Id
}

func (s *GetEntityPortraitGraphResponseBodyEdges) GetLinkType() *string {
	return s.LinkType
}

func (s *GetEntityPortraitGraphResponseBodyEdges) GetSource() *string {
	return s.Source
}

func (s *GetEntityPortraitGraphResponseBodyEdges) GetTarget() *string {
	return s.Target
}

func (s *GetEntityPortraitGraphResponseBodyEdges) GetWeight() *float64 {
	return s.Weight
}

func (s *GetEntityPortraitGraphResponseBodyEdges) SetEntityName(v string) *GetEntityPortraitGraphResponseBodyEdges {
	s.EntityName = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyEdges) SetId(v string) *GetEntityPortraitGraphResponseBodyEdges {
	s.Id = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyEdges) SetLinkType(v string) *GetEntityPortraitGraphResponseBodyEdges {
	s.LinkType = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyEdges) SetSource(v string) *GetEntityPortraitGraphResponseBodyEdges {
	s.Source = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyEdges) SetTarget(v string) *GetEntityPortraitGraphResponseBodyEdges {
	s.Target = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyEdges) SetWeight(v float64) *GetEntityPortraitGraphResponseBodyEdges {
	s.Weight = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyEdges) Validate() error {
	return dara.Validate(s)
}

type GetEntityPortraitGraphResponseBodyNodes struct {
	// The context.
	//
	// example:
	//
	// The node pool uses pay-as-you-go elastic nodes
	Context *string `json:"context,omitempty" xml:"context,omitempty"`
	// The time when the fact was written in the ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ). This value is null if the write time is not available.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The entities.
	//
	// example:
	//
	// nodepool
	Entities *string `json:"entities,omitempty" xml:"entities,omitempty"`
	// The event date of the fact in the YYYY-MM-DD HH:mm format. This value is null if the event date is not available.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01 06:00
	EventDate *string `json:"eventDate,omitempty" xml:"eventDate,omitempty"`
	// The fact type. This value is null if the node does not have a type.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// world
	FactType *string `json:"factType,omitempty" xml:"factType,omitempty"`
	// The node ID.
	//
	// example:
	//
	// mem_01
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The node label.
	//
	// example:
	//
	// world
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The time when the fact was mentioned. This value is null if the mention time is not available.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	MentionedAt *string `json:"mentionedAt,omitempty" xml:"mentionedAt,omitempty"`
	// The time when the fact occurrence ended. This value is null if the end time is not available.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T08:00:00Z
	OccurredEnd *string `json:"occurredEnd,omitempty" xml:"occurredEnd,omitempty"`
	// The time when the fact occurred. This value is null if the occurrence time is not available.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	OccurredStart *string `json:"occurredStart,omitempty" xml:"occurredStart,omitempty"`
	// The tags.
	//
	// example:
	//
	// ["infrastructure"]
	Tags []*string `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The fact text.
	//
	// example:
	//
	// The node pool uses pay-as-you-go elastic nodes
	Text *string `json:"text,omitempty" xml:"text,omitempty"`
}

func (s GetEntityPortraitGraphResponseBodyNodes) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitGraphResponseBodyNodes) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetContext() *string {
	return s.Context
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetEntities() *string {
	return s.Entities
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetEventDate() *string {
	return s.EventDate
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetFactType() *string {
	return s.FactType
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetId() *string {
	return s.Id
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetLabel() *string {
	return s.Label
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetMentionedAt() *string {
	return s.MentionedAt
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetOccurredEnd() *string {
	return s.OccurredEnd
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetOccurredStart() *string {
	return s.OccurredStart
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetTags() []*string {
	return s.Tags
}

func (s *GetEntityPortraitGraphResponseBodyNodes) GetText() *string {
	return s.Text
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetContext(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.Context = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetCreatedAt(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.CreatedAt = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetEntities(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.Entities = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetEventDate(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.EventDate = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetFactType(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.FactType = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetId(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.Id = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetLabel(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.Label = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetMentionedAt(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.MentionedAt = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetOccurredEnd(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.OccurredEnd = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetOccurredStart(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.OccurredStart = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetTags(v []*string) *GetEntityPortraitGraphResponseBodyNodes {
	s.Tags = v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) SetText(v string) *GetEntityPortraitGraphResponseBodyNodes {
	s.Text = &v
	return s
}

func (s *GetEntityPortraitGraphResponseBodyNodes) Validate() error {
	return dara.Validate(s)
}
