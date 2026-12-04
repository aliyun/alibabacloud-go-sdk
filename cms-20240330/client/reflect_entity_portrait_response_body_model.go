// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReflectEntityPortraitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAnswer(v string) *ReflectEntityPortraitResponseBody
	GetAnswer() *string
	SetCitations(v *ReflectEntityPortraitResponseBodyCitations) *ReflectEntityPortraitResponseBody
	GetCitations() *ReflectEntityPortraitResponseBodyCitations
	SetStructuredOutput(v map[string]interface{}) *ReflectEntityPortraitResponseBody
	GetStructuredOutput() map[string]interface{}
	SetUngroundedWarning(v bool) *ReflectEntityPortraitResponseBody
	GetUngroundedWarning() *bool
	SetWorkspace(v string) *ReflectEntityPortraitResponseBody
	GetWorkspace() *string
}

type ReflectEntityPortraitResponseBody struct {
	// The inference answer.
	//
	// example:
	//
	// The node pool uses pay-as-you-go auto scaling nodes
	Answer *string `json:"answer,omitempty" xml:"answer,omitempty"`
	// The evidence cited in the answer.
	//
	// example:
	//
	// {"memoryIds":["mem_01"],"mentalModelIds":["infrastructure"],"directiveNames":[]}
	Citations *ReflectEntityPortraitResponseBodyCitations `json:"citations,omitempty" xml:"citations,omitempty" type:"Struct"`
	// The structured answer parsed according to the JSON Schema. This value is null if no structured answer is available.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// {"summary":"节点池使用按量付费弹性节点。"}
	StructuredOutput map[string]interface{} `json:"structuredOutput,omitempty" xml:"structuredOutput,omitempty"`
	// Indicates whether the answer lacks supporting evidence.
	//
	// example:
	//
	// false
	UngroundedWarning *bool `json:"ungroundedWarning,omitempty" xml:"ungroundedWarning,omitempty"`
	// The workspace.
	//
	// example:
	//
	// prod-cn-beijing
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ReflectEntityPortraitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReflectEntityPortraitResponseBody) GoString() string {
	return s.String()
}

func (s *ReflectEntityPortraitResponseBody) GetAnswer() *string {
	return s.Answer
}

func (s *ReflectEntityPortraitResponseBody) GetCitations() *ReflectEntityPortraitResponseBodyCitations {
	return s.Citations
}

func (s *ReflectEntityPortraitResponseBody) GetStructuredOutput() map[string]interface{} {
	return s.StructuredOutput
}

func (s *ReflectEntityPortraitResponseBody) GetUngroundedWarning() *bool {
	return s.UngroundedWarning
}

func (s *ReflectEntityPortraitResponseBody) GetWorkspace() *string {
	return s.Workspace
}

func (s *ReflectEntityPortraitResponseBody) SetAnswer(v string) *ReflectEntityPortraitResponseBody {
	s.Answer = &v
	return s
}

func (s *ReflectEntityPortraitResponseBody) SetCitations(v *ReflectEntityPortraitResponseBodyCitations) *ReflectEntityPortraitResponseBody {
	s.Citations = v
	return s
}

func (s *ReflectEntityPortraitResponseBody) SetStructuredOutput(v map[string]interface{}) *ReflectEntityPortraitResponseBody {
	s.StructuredOutput = v
	return s
}

func (s *ReflectEntityPortraitResponseBody) SetUngroundedWarning(v bool) *ReflectEntityPortraitResponseBody {
	s.UngroundedWarning = &v
	return s
}

func (s *ReflectEntityPortraitResponseBody) SetWorkspace(v string) *ReflectEntityPortraitResponseBody {
	s.Workspace = &v
	return s
}

func (s *ReflectEntityPortraitResponseBody) Validate() error {
	if s.Citations != nil {
		if err := s.Citations.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ReflectEntityPortraitResponseBodyCitations struct {
	// The names of the cited directives.
	//
	// example:
	//
	// ["prefer-spot"]
	DirectiveNames []*string `json:"directiveNames,omitempty" xml:"directiveNames,omitempty" type:"Repeated"`
	// The IDs of the cited facts.
	//
	// example:
	//
	// ["mem_01"]
	MemoryIds []*string `json:"memoryIds,omitempty" xml:"memoryIds,omitempty" type:"Repeated"`
	// The IDs of the cited mental models.
	//
	// example:
	//
	// ["infrastructure"]
	MentalModelIds []*string `json:"mentalModelIds,omitempty" xml:"mentalModelIds,omitempty" type:"Repeated"`
}

func (s ReflectEntityPortraitResponseBodyCitations) String() string {
	return dara.Prettify(s)
}

func (s ReflectEntityPortraitResponseBodyCitations) GoString() string {
	return s.String()
}

func (s *ReflectEntityPortraitResponseBodyCitations) GetDirectiveNames() []*string {
	return s.DirectiveNames
}

func (s *ReflectEntityPortraitResponseBodyCitations) GetMemoryIds() []*string {
	return s.MemoryIds
}

func (s *ReflectEntityPortraitResponseBodyCitations) GetMentalModelIds() []*string {
	return s.MentalModelIds
}

func (s *ReflectEntityPortraitResponseBodyCitations) SetDirectiveNames(v []*string) *ReflectEntityPortraitResponseBodyCitations {
	s.DirectiveNames = v
	return s
}

func (s *ReflectEntityPortraitResponseBodyCitations) SetMemoryIds(v []*string) *ReflectEntityPortraitResponseBodyCitations {
	s.MemoryIds = v
	return s
}

func (s *ReflectEntityPortraitResponseBodyCitations) SetMentalModelIds(v []*string) *ReflectEntityPortraitResponseBodyCitations {
	s.MentalModelIds = v
	return s
}

func (s *ReflectEntityPortraitResponseBodyCitations) Validate() error {
	return dara.Validate(s)
}
