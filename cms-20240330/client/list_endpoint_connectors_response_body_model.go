// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEndpointConnectorsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEndpointConnectors(v []*ListEndpointConnectorsResponseBodyEndpointConnectors) *ListEndpointConnectorsResponseBody
	GetEndpointConnectors() []*ListEndpointConnectorsResponseBodyEndpointConnectors
	SetMaxResults(v int32) *ListEndpointConnectorsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEndpointConnectorsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEndpointConnectorsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListEndpointConnectorsResponseBody
	GetTotalCount() *int32
}

type ListEndpointConnectorsResponseBody struct {
	// The list of endpoint connectors returned in the current query.
	EndpointConnectors []*ListEndpointConnectorsResponseBodyEndpointConnectors `json:"endpointConnectors,omitempty" xml:"endpointConnectors,omitempty" type:"Repeated"`
	// The maximum number of items returned per page during paging in the current paged query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to retrieve the next page of results. The value is a string. To retrieve the next page, pass the nextToken returned in the current response to the next request.
	//
	// example:
	//
	// c2FtcGxlLXBhZ2UtMw==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 7D21C4A9-6BE3-4E50-92D8-157AC6B034FE
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of endpoint connectors that meet the query conditions.
	//
	// example:
	//
	// 25
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListEndpointConnectorsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointConnectorsResponseBody) GoString() string {
	return s.String()
}

func (s *ListEndpointConnectorsResponseBody) GetEndpointConnectors() []*ListEndpointConnectorsResponseBodyEndpointConnectors {
	return s.EndpointConnectors
}

func (s *ListEndpointConnectorsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEndpointConnectorsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEndpointConnectorsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEndpointConnectorsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListEndpointConnectorsResponseBody) SetEndpointConnectors(v []*ListEndpointConnectorsResponseBodyEndpointConnectors) *ListEndpointConnectorsResponseBody {
	s.EndpointConnectors = v
	return s
}

func (s *ListEndpointConnectorsResponseBody) SetMaxResults(v int32) *ListEndpointConnectorsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEndpointConnectorsResponseBody) SetNextToken(v string) *ListEndpointConnectorsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEndpointConnectorsResponseBody) SetRequestId(v string) *ListEndpointConnectorsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEndpointConnectorsResponseBody) SetTotalCount(v int32) *ListEndpointConnectorsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListEndpointConnectorsResponseBody) Validate() error {
	if s.EndpointConnectors != nil {
		for _, item := range s.EndpointConnectors {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEndpointConnectorsResponseBodyEndpointConnectors struct {
	// The display alias of the endpoint connector.
	//
	// example:
	//
	// Demo model
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// The ID of the endpoint connector.
	//
	// example:
	//
	// connector-demo-001
	ConnectorId *string `json:"connectorId,omitempty" xml:"connectorId,omitempty"`
	// The time when the endpoint connector was created.
	//
	// example:
	//
	// 1782816000
	CreatedAt *int32 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The configuration description of the endpoint connector.
	//
	// example:
	//
	// Model service connector for demonstration
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The service endpoint URL configured for the endpoint connector.
	//
	// example:
	//
	// https://model.example.com
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The configuration name of the endpoint connector. The name is unique within the same workspace and connector type.
	//
	// example:
	//
	// demo-model
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The extended configuration specific to the connector type. Each key represents a configuration item, and the value is a string. The actual properties depend on the connector configuration. The example shows the key-value structure of custom properties.
	//
	// example:
	//
	// {"model":"demo-model"}
	Properties map[string]*string `json:"properties,omitempty" xml:"properties,omitempty"`
	// The connector type. Valid values: `model_service` (model service) and `agent_app` (agent application).
	//
	// example:
	//
	// model_service
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The time when the endpoint connector was updated.
	//
	// example:
	//
	// 1782816600
	UpdatedAt *int32 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The name of the workspace to which the endpoint connector belongs.
	//
	// example:
	//
	// demo-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEndpointConnectorsResponseBodyEndpointConnectors) String() string {
	return dara.Prettify(s)
}

func (s ListEndpointConnectorsResponseBodyEndpointConnectors) GoString() string {
	return s.String()
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetAlias() *string {
	return s.Alias
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetConnectorId() *string {
	return s.ConnectorId
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetCreatedAt() *int32 {
	return s.CreatedAt
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetDescription() *string {
	return s.Description
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetName() *string {
	return s.Name
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetProperties() map[string]*string {
	return s.Properties
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetType() *string {
	return s.Type
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetUpdatedAt() *int32 {
	return s.UpdatedAt
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetAlias(v string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.Alias = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetConnectorId(v string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.ConnectorId = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetCreatedAt(v int32) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.CreatedAt = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetDescription(v string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.Description = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetEndpoint(v string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.Endpoint = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetName(v string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.Name = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetProperties(v map[string]*string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.Properties = v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetType(v string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.Type = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetUpdatedAt(v int32) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.UpdatedAt = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) SetWorkspace(v string) *ListEndpointConnectorsResponseBodyEndpointConnectors {
	s.Workspace = &v
	return s
}

func (s *ListEndpointConnectorsResponseBodyEndpointConnectors) Validate() error {
	return dara.Validate(s)
}
