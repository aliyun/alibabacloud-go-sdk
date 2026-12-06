// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAppLoginFlow interface {
	dara.Model
	String() string
	GoString() string
	SetExpiresAt(v string) *AppLoginFlow
	GetExpiresAt() *string
	SetId(v string) *AppLoginFlow
	GetId() *string
	SetMethods(v []*string) *AppLoginFlow
	GetMethods() []*string
	SetNext(v *AppLoginFlowNext) *AppLoginFlow
	GetNext() *AppLoginFlowNext
}

type AppLoginFlow struct {
	// The expiration time of the logon flow, in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-12-06T08:50:00Z
	ExpiresAt *string `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// The logon flow ID, which is passed back as FlowId in subsequent requests.
	//
	// example:
	//
	// 3ef1fb5b-ddcf-4050-b3e2-294cc8fa4538
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The allowed logon methods, with code supported in the initial version.
	Methods []*string `json:"Methods,omitempty" xml:"Methods,omitempty" type:"Repeated"`
	// The steps that can be submitted for the current flow and their validation information. To continue the logon, select a value from `Steps` as `Step` and pass `Generation` as is to `ExpectedGeneration`. When the flow ends, `Steps` is empty.
	Next *AppLoginFlowNext `json:"Next,omitempty" xml:"Next,omitempty" type:"Struct"`
}

func (s AppLoginFlow) String() string {
	return dara.Prettify(s)
}

func (s AppLoginFlow) GoString() string {
	return s.String()
}

func (s *AppLoginFlow) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *AppLoginFlow) GetId() *string {
	return s.Id
}

func (s *AppLoginFlow) GetMethods() []*string {
	return s.Methods
}

func (s *AppLoginFlow) GetNext() *AppLoginFlowNext {
	return s.Next
}

func (s *AppLoginFlow) SetExpiresAt(v string) *AppLoginFlow {
	s.ExpiresAt = &v
	return s
}

func (s *AppLoginFlow) SetId(v string) *AppLoginFlow {
	s.Id = &v
	return s
}

func (s *AppLoginFlow) SetMethods(v []*string) *AppLoginFlow {
	s.Methods = v
	return s
}

func (s *AppLoginFlow) SetNext(v *AppLoginFlowNext) *AppLoginFlow {
	s.Next = v
	return s
}

func (s *AppLoginFlow) Validate() error {
	if s.Next != nil {
		if err := s.Next.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AppLoginFlowNext struct {
	// The expiration time of the verification code, in ISO 8601 UTC format. This is returned only during the challenge stage.
	//
	// example:
	//
	// 2026-12-06T08:45:00Z
	CodeExpiresAt *string `json:"CodeExpiresAt,omitempty" xml:"CodeExpiresAt,omitempty"`
	// The current verification code generation, which is initially 0. Pass it as is to ExpectedGeneration when submitting the next step.
	//
	// example:
	//
	// 1
	Generation *int32 `json:"Generation,omitempty" xml:"Generation,omitempty"`
	// The remaining seconds until a code can be resent. This is returned when a code-sending step already exists.
	//
	// example:
	//
	// 60
	ResendAfterSeconds *int32 `json:"ResendAfterSeconds,omitempty" xml:"ResendAfterSeconds,omitempty"`
	// The submittable steps for the current stage. Resending still requires meeting the cooldown period. An empty array is returned in the terminal state.
	Steps []*string `json:"Steps,omitempty" xml:"Steps,omitempty" type:"Repeated"`
}

func (s AppLoginFlowNext) String() string {
	return dara.Prettify(s)
}

func (s AppLoginFlowNext) GoString() string {
	return s.String()
}

func (s *AppLoginFlowNext) GetCodeExpiresAt() *string {
	return s.CodeExpiresAt
}

func (s *AppLoginFlowNext) GetGeneration() *int32 {
	return s.Generation
}

func (s *AppLoginFlowNext) GetResendAfterSeconds() *int32 {
	return s.ResendAfterSeconds
}

func (s *AppLoginFlowNext) GetSteps() []*string {
	return s.Steps
}

func (s *AppLoginFlowNext) SetCodeExpiresAt(v string) *AppLoginFlowNext {
	s.CodeExpiresAt = &v
	return s
}

func (s *AppLoginFlowNext) SetGeneration(v int32) *AppLoginFlowNext {
	s.Generation = &v
	return s
}

func (s *AppLoginFlowNext) SetResendAfterSeconds(v int32) *AppLoginFlowNext {
	s.ResendAfterSeconds = &v
	return s
}

func (s *AppLoginFlowNext) SetSteps(v []*string) *AppLoginFlowNext {
	s.Steps = v
	return s
}

func (s *AppLoginFlowNext) Validate() error {
	return dara.Validate(s)
}
