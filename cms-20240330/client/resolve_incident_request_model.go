// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveIncidentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOperatorContactId(v string) *ResolveIncidentRequest
	GetOperatorContactId() *string
	SetOperatorName(v string) *ResolveIncidentRequest
	GetOperatorName() *string
	SetRootCauseCategory(v string) *ResolveIncidentRequest
	GetRootCauseCategory() *string
	SetSolution(v string) *ResolveIncidentRequest
	GetSolution() *string
	SetWorkspace(v string) *ResolveIncidentRequest
	GetWorkspace() *string
}

type ResolveIncidentRequest struct {
	// The contact ID of the operator.
	//
	// example:
	//
	// user-contact-001
	OperatorContactId *string `json:"operatorContactId,omitempty" xml:"operatorContactId,omitempty"`
	// The name of the operator.
	//
	// example:
	//
	// Zhang San
	OperatorName *string `json:"operatorName,omitempty" xml:"operatorName,omitempty"`
	// The root cause category.
	//
	// example:
	//
	// CONFIGURATION_ERROR
	RootCauseCategory *string `json:"rootCauseCategory,omitempty" xml:"rootCauseCategory,omitempty"`
	// The description of the Solutions.
	//
	// example:
	//
	// Normal operation restored after restarting the service
	Solution *string `json:"solution,omitempty" xml:"solution,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ResolveIncidentRequest) String() string {
	return dara.Prettify(s)
}

func (s ResolveIncidentRequest) GoString() string {
	return s.String()
}

func (s *ResolveIncidentRequest) GetOperatorContactId() *string {
	return s.OperatorContactId
}

func (s *ResolveIncidentRequest) GetOperatorName() *string {
	return s.OperatorName
}

func (s *ResolveIncidentRequest) GetRootCauseCategory() *string {
	return s.RootCauseCategory
}

func (s *ResolveIncidentRequest) GetSolution() *string {
	return s.Solution
}

func (s *ResolveIncidentRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ResolveIncidentRequest) SetOperatorContactId(v string) *ResolveIncidentRequest {
	s.OperatorContactId = &v
	return s
}

func (s *ResolveIncidentRequest) SetOperatorName(v string) *ResolveIncidentRequest {
	s.OperatorName = &v
	return s
}

func (s *ResolveIncidentRequest) SetRootCauseCategory(v string) *ResolveIncidentRequest {
	s.RootCauseCategory = &v
	return s
}

func (s *ResolveIncidentRequest) SetSolution(v string) *ResolveIncidentRequest {
	s.Solution = &v
	return s
}

func (s *ResolveIncidentRequest) SetWorkspace(v string) *ResolveIncidentRequest {
	s.Workspace = &v
	return s
}

func (s *ResolveIncidentRequest) Validate() error {
	return dara.Validate(s)
}
