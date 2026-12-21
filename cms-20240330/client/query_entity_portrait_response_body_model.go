// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryEntityPortraitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetItems(v []*QueryEntityPortraitResponseBodyItems) *QueryEntityPortraitResponseBody
	GetItems() []*QueryEntityPortraitResponseBodyItems
	SetRawChunks(v map[string]interface{}) *QueryEntityPortraitResponseBody
	GetRawChunks() map[string]interface{}
	SetSourceFacts(v map[string]interface{}) *QueryEntityPortraitResponseBody
	GetSourceFacts() map[string]interface{}
	SetWorkspace(v string) *QueryEntityPortraitResponseBody
	GetWorkspace() *string
}

type QueryEntityPortraitResponseBody struct {
	// The evidence.
	//
	// example:
	//
	// [{"id":"mem_01","text":"The node pool uses pay-as-you-go elastic nodes.","factType":"world","timestamp":"2026-12-01T06:00:00Z","tags":["infrastructure"],"entities":["nodepool"]}]
	Items []*QueryEntityPortraitResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The raw evidence chunks. This field is empty if needRawEvidence is set to false.
	//
	// example:
	//
	// {}
	RawChunks map[string]interface{} `json:"rawChunks,omitempty" xml:"rawChunks,omitempty"`
	// The source facts corresponding to the evidence.
	//
	// example:
	//
	// {"mem_01":{"text":"The node pool uses pay-as-you-go elastic nodes."}}
	SourceFacts map[string]interface{} `json:"sourceFacts,omitempty" xml:"sourceFacts,omitempty"`
	// The workspace.
	//
	// example:
	//
	// prod-cn-beijing
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s QueryEntityPortraitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryEntityPortraitResponseBody) GoString() string {
	return s.String()
}

func (s *QueryEntityPortraitResponseBody) GetItems() []*QueryEntityPortraitResponseBodyItems {
	return s.Items
}

func (s *QueryEntityPortraitResponseBody) GetRawChunks() map[string]interface{} {
	return s.RawChunks
}

func (s *QueryEntityPortraitResponseBody) GetSourceFacts() map[string]interface{} {
	return s.SourceFacts
}

func (s *QueryEntityPortraitResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *QueryEntityPortraitResponseBody) SetItems(v []*QueryEntityPortraitResponseBodyItems) *QueryEntityPortraitResponseBody {
	s.Items = v
	return s
}

func (s *QueryEntityPortraitResponseBody) SetRawChunks(v map[string]interface{}) *QueryEntityPortraitResponseBody {
	s.RawChunks = v
	return s
}

func (s *QueryEntityPortraitResponseBody) SetSourceFacts(v map[string]interface{}) *QueryEntityPortraitResponseBody {
	s.SourceFacts = v
	return s
}

func (s *QueryEntityPortraitResponseBody) SetWorkspace(v string) *QueryEntityPortraitResponseBody {
	s.Workspace = &v
	return s
}

func (s *QueryEntityPortraitResponseBody) Validate() error {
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

type QueryEntityPortraitResponseBodyItems struct {
	// The related entities.
	//
	// example:
	//
	// ["nodepool"]
	Entities []*string `json:"entities,omitempty" xml:"entities,omitempty" type:"Repeated"`
	// The fact type. This value is null if the evidence has no type.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// world
	FactType *string `json:"factType,omitempty" xml:"factType,omitempty"`
	// The evidence ID.
	//
	// example:
	//
	// mem_01
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The tags.
	//
	// example:
	//
	// ["infrastructure"]
	Tags []*string `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The evidence text.
	//
	// example:
	//
	// The node pool uses pay-as-you-go elastic nodes
	Text *string `json:"text,omitempty" xml:"text,omitempty"`
	// The fact time in ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ). This value is null if the evidence has no time.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 2026-12-01T06:00:00Z
	Timestamp *string `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
}

func (s QueryEntityPortraitResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s QueryEntityPortraitResponseBodyItems) GoString() string {
	return s.String()
}

func (s *QueryEntityPortraitResponseBodyItems) GetEntities() []*string {
	return s.Entities
}

func (s *QueryEntityPortraitResponseBodyItems) GetFactType() *string {
	return s.FactType
}

func (s *QueryEntityPortraitResponseBodyItems) GetId() *string {
	return s.Id
}

func (s *QueryEntityPortraitResponseBodyItems) GetTags() []*string {
	return s.Tags
}

func (s *QueryEntityPortraitResponseBodyItems) GetText() *string {
	return s.Text
}

func (s *QueryEntityPortraitResponseBodyItems) GetTimestamp() *string {
	return s.Timestamp
}

func (s *QueryEntityPortraitResponseBodyItems) SetEntities(v []*string) *QueryEntityPortraitResponseBodyItems {
	s.Entities = v
	return s
}

func (s *QueryEntityPortraitResponseBodyItems) SetFactType(v string) *QueryEntityPortraitResponseBodyItems {
	s.FactType = &v
	return s
}

func (s *QueryEntityPortraitResponseBodyItems) SetId(v string) *QueryEntityPortraitResponseBodyItems {
	s.Id = &v
	return s
}

func (s *QueryEntityPortraitResponseBodyItems) SetTags(v []*string) *QueryEntityPortraitResponseBodyItems {
	s.Tags = v
	return s
}

func (s *QueryEntityPortraitResponseBodyItems) SetText(v string) *QueryEntityPortraitResponseBodyItems {
	s.Text = &v
	return s
}

func (s *QueryEntityPortraitResponseBodyItems) SetTimestamp(v string) *QueryEntityPortraitResponseBodyItems {
	s.Timestamp = &v
	return s
}

func (s *QueryEntityPortraitResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
