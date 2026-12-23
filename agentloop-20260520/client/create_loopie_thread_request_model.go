// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieThreadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentspace(v string) *CreateLoopieThreadRequest
	GetAgentspace() *string
	SetAttributes(v map[string]*string) *CreateLoopieThreadRequest
	GetAttributes() map[string]*string
	SetTitle(v string) *CreateLoopieThreadRequest
	GetTitle() *string
	SetVariables(v *CreateLoopieThreadRequestVariables) *CreateLoopieThreadRequest
	GetVariables() *CreateLoopieThreadRequestVariables
}

type CreateLoopieThreadRequest struct {
	// **[Deprecated]*	- This parameter does not take effect. Specify the AgentSpace to which the session belongs by using attributes.agentspace.
	//
	// example:
	//
	// demo-space
	Agentspace *string `json:"agentspace,omitempty" xml:"agentspace,omitempty"`
	// The attributes of the session. For a global assistant session, you must set agentspace to the name of the AgentSpace, entry_type to global_assistant, and business_region to the ID of the region where your business is located.
	//
	// example:
	//
	// {"agentspace":"demo-space","entry_type":"global_assistant","business_region":"cn-beijing"}
	Attributes map[string]*string `json:"attributes,omitempty" xml:"attributes,omitempty"`
	// The title of the session, which helps identify the session in the session list.
	//
	// example:
	//
	// Analyze evaluation results
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// Optional. The workspace and Simple Log Service project associated with the session. You do not need to specify this parameter when you use the global assistant.
	//
	// example:
	//
	// {"workspace":"demo-workspace","project":"demo-project"}
	Variables *CreateLoopieThreadRequestVariables `json:"variables,omitempty" xml:"variables,omitempty" type:"Struct"`
}

func (s CreateLoopieThreadRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieThreadRequest) GoString() string {
	return s.String()
}

func (s *CreateLoopieThreadRequest) GetAgentspace() *string {
	return s.Agentspace
}

func (s *CreateLoopieThreadRequest) GetAttributes() map[string]*string {
	return s.Attributes
}

func (s *CreateLoopieThreadRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateLoopieThreadRequest) GetVariables() *CreateLoopieThreadRequestVariables {
	return s.Variables
}

func (s *CreateLoopieThreadRequest) SetAgentspace(v string) *CreateLoopieThreadRequest {
	s.Agentspace = &v
	return s
}

func (s *CreateLoopieThreadRequest) SetAttributes(v map[string]*string) *CreateLoopieThreadRequest {
	s.Attributes = v
	return s
}

func (s *CreateLoopieThreadRequest) SetTitle(v string) *CreateLoopieThreadRequest {
	s.Title = &v
	return s
}

func (s *CreateLoopieThreadRequest) SetVariables(v *CreateLoopieThreadRequestVariables) *CreateLoopieThreadRequest {
	s.Variables = v
	return s
}

func (s *CreateLoopieThreadRequest) Validate() error {
	if s.Variables != nil {
		if err := s.Variables.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateLoopieThreadRequestVariables struct {
	// The name of the Simple Log Service project.
	//
	// example:
	//
	// demo-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// demo-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateLoopieThreadRequestVariables) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieThreadRequestVariables) GoString() string {
	return s.String()
}

func (s *CreateLoopieThreadRequestVariables) GetProject() *string {
	return s.Project
}

func (s *CreateLoopieThreadRequestVariables) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateLoopieThreadRequestVariables) SetProject(v string) *CreateLoopieThreadRequestVariables {
	s.Project = &v
	return s
}

func (s *CreateLoopieThreadRequestVariables) SetWorkspace(v string) *CreateLoopieThreadRequestVariables {
	s.Workspace = &v
	return s
}

func (s *CreateLoopieThreadRequestVariables) Validate() error {
	return dara.Validate(s)
}
