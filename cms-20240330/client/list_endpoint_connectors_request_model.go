// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEndpointConnectorsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListEndpointConnectorsRequest
	GetMaxResults() *int32
	SetName(v string) *ListEndpointConnectorsRequest
	GetName() *string
	SetNextToken(v string) *ListEndpointConnectorsRequest
	GetNextToken() *string
	SetType(v string) *ListEndpointConnectorsRequest
	GetType() *string
	SetWorkspace(v string) *ListEndpointConnectorsRequest
	GetWorkspace() *string
}

type ListEndpointConnectorsRequest struct {
	// The maximum number of endpoint connectors to return per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The configuration name used to filter endpoint connectors.
	//
	// example:
	//
	// demo-model
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The pagination token used to retrieve the next page of results. The value is a string. To retrieve the next page, pass the nextToken returned in the previous response.
	//
	// example:
	//
	// VGhpcy1pcy1hLXNhbXBsZQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The connector type used for filtering. Valid values: `model_service` (model service) and `agent_app` (agent application).
	//
	// example:
	//
	// model_service
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The name of the workspace where the endpoint connectors are queried.
	//
	// example:
	//
	// demo-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEndpointConnectorsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointConnectorsRequest) GoString() string {
	return s.String()
}

func (s *ListEndpointConnectorsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEndpointConnectorsRequest) GetName() *string {
	return s.Name
}

func (s *ListEndpointConnectorsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEndpointConnectorsRequest) GetType() *string {
	return s.Type
}

func (s *ListEndpointConnectorsRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEndpointConnectorsRequest) SetMaxResults(v int32) *ListEndpointConnectorsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEndpointConnectorsRequest) SetName(v string) *ListEndpointConnectorsRequest {
	s.Name = &v
	return s
}

func (s *ListEndpointConnectorsRequest) SetNextToken(v string) *ListEndpointConnectorsRequest {
	s.NextToken = &v
	return s
}

func (s *ListEndpointConnectorsRequest) SetType(v string) *ListEndpointConnectorsRequest {
	s.Type = &v
	return s
}

func (s *ListEndpointConnectorsRequest) SetWorkspace(v string) *ListEndpointConnectorsRequest {
	s.Workspace = &v
	return s
}

func (s *ListEndpointConnectorsRequest) Validate() error {
	return dara.Validate(s)
}
