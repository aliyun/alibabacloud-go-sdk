// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListHttpApiOperationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConsumerAuthorizationRuleId(v string) *ListHttpApiOperationsRequest
	GetConsumerAuthorizationRuleId() *string
	SetEnableAuth(v bool) *ListHttpApiOperationsRequest
	GetEnableAuth() *bool
	SetForDeploy(v bool) *ListHttpApiOperationsRequest
	GetForDeploy() *bool
	SetGatewayId(v string) *ListHttpApiOperationsRequest
	GetGatewayId() *string
	SetMethod(v string) *ListHttpApiOperationsRequest
	GetMethod() *string
	SetName(v string) *ListHttpApiOperationsRequest
	GetName() *string
	SetNameLike(v string) *ListHttpApiOperationsRequest
	GetNameLike() *string
	SetPageNumber(v int32) *ListHttpApiOperationsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListHttpApiOperationsRequest
	GetPageSize() *int32
	SetPathLike(v string) *ListHttpApiOperationsRequest
	GetPathLike() *string
	SetWithConsumerInEnvironmentId(v string) *ListHttpApiOperationsRequest
	GetWithConsumerInEnvironmentId() *string
	SetWithConsumerInfoById(v string) *ListHttpApiOperationsRequest
	GetWithConsumerInfoById() *string
	SetWithPluginAttachmentByPluginId(v string) *ListHttpApiOperationsRequest
	GetWithPluginAttachmentByPluginId() *string
}

type ListHttpApiOperationsRequest struct {
	// The ID of the consumer authorization rule used to filter API operations. The response only includes authorized API operations.
	//
	// example:
	//
	// cas-xxx
	ConsumerAuthorizationRuleId *string `json:"consumerAuthorizationRuleId,omitempty" xml:"consumerAuthorizationRuleId,omitempty"`
	// Specifies whether to enable the authentication filter.
	//
	// example:
	//
	// true
	EnableAuth *bool `json:"enableAuth,omitempty" xml:"enableAuth,omitempty"`
	// Specifies whether the request is for a deployment scenario.
	//
	// example:
	//
	// true
	ForDeploy *bool `json:"forDeploy,omitempty" xml:"forDeploy,omitempty"`
	// The ID of the gateway used as a filter.
	//
	// example:
	//
	// gw-001
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The HTTP request method used to filter API operations.
	//
	// example:
	//
	// GET
	Method *string `json:"method,omitempty" xml:"method,omitempty"`
	// The exact name of the API operation used for the search.
	//
	// example:
	//
	// getUserInfo
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The API operation name prefix used to search for API operations.
	//
	// example:
	//
	// GetUser
	NameLike *string `json:"nameLike,omitempty" xml:"nameLike,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The path prefix used to search for API operations.
	//
	// example:
	//
	// /v1
	PathLike *string `json:"pathLike,omitempty" xml:"pathLike,omitempty"`
	// Deprecated
	//
	// The ID of the environment. The response includes the list of authorization rules for a specified consumer in this environment for each API operation. You must also specify the withConsumerInfoById parameter.
	//
	// example:
	//
	// env-xxx
	WithConsumerInEnvironmentId *string `json:"withConsumerInEnvironmentId,omitempty" xml:"withConsumerInEnvironmentId,omitempty"`
	// Specifies whether to include the list of authorization rules for a specified consumer in a specified environment for each API operation in the response. You must also specify the withConsumerInEnvironmentId parameter.
	//
	// example:
	//
	// cs-xxx
	WithConsumerInfoById *string `json:"withConsumerInfoById,omitempty" xml:"withConsumerInfoById,omitempty"`
	// The ID of the plugin used to retrieve plugin release information.
	//
	// example:
	//
	// pl-xxx
	WithPluginAttachmentByPluginId *string `json:"withPluginAttachmentByPluginId,omitempty" xml:"withPluginAttachmentByPluginId,omitempty"`
}

func (s ListHttpApiOperationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListHttpApiOperationsRequest) GoString() string {
	return s.String()
}

func (s *ListHttpApiOperationsRequest) GetConsumerAuthorizationRuleId() *string {
	return s.ConsumerAuthorizationRuleId
}

func (s *ListHttpApiOperationsRequest) GetEnableAuth() *bool {
	return s.EnableAuth
}

func (s *ListHttpApiOperationsRequest) GetForDeploy() *bool {
	return s.ForDeploy
}

func (s *ListHttpApiOperationsRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ListHttpApiOperationsRequest) GetMethod() *string {
	return s.Method
}

func (s *ListHttpApiOperationsRequest) GetName() *string {
	return s.Name
}

func (s *ListHttpApiOperationsRequest) GetNameLike() *string {
	return s.NameLike
}

func (s *ListHttpApiOperationsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListHttpApiOperationsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListHttpApiOperationsRequest) GetPathLike() *string {
	return s.PathLike
}

func (s *ListHttpApiOperationsRequest) GetWithConsumerInEnvironmentId() *string {
	return s.WithConsumerInEnvironmentId
}

func (s *ListHttpApiOperationsRequest) GetWithConsumerInfoById() *string {
	return s.WithConsumerInfoById
}

func (s *ListHttpApiOperationsRequest) GetWithPluginAttachmentByPluginId() *string {
	return s.WithPluginAttachmentByPluginId
}

func (s *ListHttpApiOperationsRequest) SetConsumerAuthorizationRuleId(v string) *ListHttpApiOperationsRequest {
	s.ConsumerAuthorizationRuleId = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetEnableAuth(v bool) *ListHttpApiOperationsRequest {
	s.EnableAuth = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetForDeploy(v bool) *ListHttpApiOperationsRequest {
	s.ForDeploy = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetGatewayId(v string) *ListHttpApiOperationsRequest {
	s.GatewayId = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetMethod(v string) *ListHttpApiOperationsRequest {
	s.Method = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetName(v string) *ListHttpApiOperationsRequest {
	s.Name = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetNameLike(v string) *ListHttpApiOperationsRequest {
	s.NameLike = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetPageNumber(v int32) *ListHttpApiOperationsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetPageSize(v int32) *ListHttpApiOperationsRequest {
	s.PageSize = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetPathLike(v string) *ListHttpApiOperationsRequest {
	s.PathLike = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetWithConsumerInEnvironmentId(v string) *ListHttpApiOperationsRequest {
	s.WithConsumerInEnvironmentId = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetWithConsumerInfoById(v string) *ListHttpApiOperationsRequest {
	s.WithConsumerInfoById = &v
	return s
}

func (s *ListHttpApiOperationsRequest) SetWithPluginAttachmentByPluginId(v string) *ListHttpApiOperationsRequest {
	s.WithPluginAttachmentByPluginId = &v
	return s
}

func (s *ListHttpApiOperationsRequest) Validate() error {
	return dara.Validate(s)
}
