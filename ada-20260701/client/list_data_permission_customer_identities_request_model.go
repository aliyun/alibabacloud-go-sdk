// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataPermissionCustomerIdentitiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConnectorId(v string) *ListDataPermissionCustomerIdentitiesRequest
	GetConnectorId() *string
	SetGroupId(v string) *ListDataPermissionCustomerIdentitiesRequest
	GetGroupId() *string
	SetIntegrationId(v string) *ListDataPermissionCustomerIdentitiesRequest
	GetIntegrationId() *string
	SetKeyword(v string) *ListDataPermissionCustomerIdentitiesRequest
	GetKeyword() *string
	SetMappingStatus(v string) *ListDataPermissionCustomerIdentitiesRequest
	GetMappingStatus() *string
	SetMaxResults(v int32) *ListDataPermissionCustomerIdentitiesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDataPermissionCustomerIdentitiesRequest
	GetNextToken() *string
	SetUserSourceId(v string) *ListDataPermissionCustomerIdentitiesRequest
	GetUserSourceId() *string
}

type ListDataPermissionCustomerIdentitiesRequest struct {
	// Specify either this parameter or IntegrationId.
	//
	// example:
	//
	// conn_01j8example001
	ConnectorId *string `json:"ConnectorId,omitempty" xml:"ConnectorId,omitempty"`
	// Optional. Filters by department or custom group. A value of __ungrouped__ indicates ungrouped.
	//
	// example:
	//
	// a1b2c3d4
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// Specify either this parameter or ConnectorId.
	//
	// example:
	//
	// dpint_01j8example001
	IntegrationId *string `json:"IntegrationId,omitempty" xml:"IntegrationId,omitempty"`
	// Optional. Performs a full text search by ADA ID, member name, DPI engine account, or business system user ID.
	//
	// example:
	//
	// 084102
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// Optional. Valid values: all (all members), mapped (bound members), and unmapped (unbound members).
	//
	// example:
	//
	// mapped
	MappingStatus *string `json:"MappingStatus,omitempty" xml:"MappingStatus,omitempty"`
	// Minimum value: 1. Default value: 100. If the value exceeds 100, it is processed as 100. Explicitly passing 0 results in a parameter error.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// Do not pass this parameter for the first request. For subsequent requests, pass the value returned from the previous page and keep the filter conditions consistent. An empty string indicates the last page.
	//
	// example:
	//
	// eyJvZmZzZXQiOjIwfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// Optional. Specifies the business user table used to view the binding status.
	//
	// example:
	//
	// dpus_01j8example001
	UserSourceId *string `json:"UserSourceId,omitempty" xml:"UserSourceId,omitempty"`
}

func (s ListDataPermissionCustomerIdentitiesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionCustomerIdentitiesRequest) GoString() string {
	return s.String()
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetConnectorId() *string {
	return s.ConnectorId
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetIntegrationId() *string {
	return s.IntegrationId
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetMappingStatus() *string {
	return s.MappingStatus
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDataPermissionCustomerIdentitiesRequest) GetUserSourceId() *string {
	return s.UserSourceId
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetConnectorId(v string) *ListDataPermissionCustomerIdentitiesRequest {
	s.ConnectorId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetGroupId(v string) *ListDataPermissionCustomerIdentitiesRequest {
	s.GroupId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetIntegrationId(v string) *ListDataPermissionCustomerIdentitiesRequest {
	s.IntegrationId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetKeyword(v string) *ListDataPermissionCustomerIdentitiesRequest {
	s.Keyword = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetMappingStatus(v string) *ListDataPermissionCustomerIdentitiesRequest {
	s.MappingStatus = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetMaxResults(v int32) *ListDataPermissionCustomerIdentitiesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetNextToken(v string) *ListDataPermissionCustomerIdentitiesRequest {
	s.NextToken = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) SetUserSourceId(v string) *ListDataPermissionCustomerIdentitiesRequest {
	s.UserSourceId = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesRequest) Validate() error {
	return dara.Validate(s)
}
