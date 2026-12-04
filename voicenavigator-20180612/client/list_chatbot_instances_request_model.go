// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChatbotInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *ListChatbotInstancesRequest
	GetInstanceId() *string
	SetNluServiceParamsJson(v string) *ListChatbotInstancesRequest
	GetNluServiceParamsJson() *string
	SetNluServiceType(v string) *ListChatbotInstancesRequest
	GetNluServiceType() *string
	SetPageNumber(v int32) *ListChatbotInstancesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListChatbotInstancesRequest
	GetPageSize() *int32
	SetUnionSource(v string) *ListChatbotInstancesRequest
	GetUnionSource() *string
}

type ListChatbotInstancesRequest struct {
	// The instance ID.
	//
	// example:
	//
	// af81a389-91f0-4157-8d82-720edd02b66a
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The parameters of the Natural Language Understanding (NLU) service, represented as a JSON object string. The specific content varies based on the service type used.
	//
	// example:
	//
	// {"agentId":"1609032","agentLlm":"true","isCCCAgent":"false","agentKey":"930def31e0d7dd2f7e9bc0927781c93d"}
	NluServiceParamsJson *string `json:"NluServiceParamsJson,omitempty" xml:"NluServiceParamsJson,omitempty"`
	// The type of the Natural Language Understanding (NLU) service.
	//
	// example:
	//
	// CCC_AUTHORIZED
	NluServiceType *string `json:"NluServiceType,omitempty" xml:"NluServiceType,omitempty"`
	// The page number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The integration source of the associated instance. Set this parameter to CCC when integrating with Cloud Call Center.
	//
	// example:
	//
	// CCC
	UnionSource *string `json:"UnionSource,omitempty" xml:"UnionSource,omitempty"`
}

func (s ListChatbotInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListChatbotInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListChatbotInstancesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListChatbotInstancesRequest) GetNluServiceParamsJson() *string {
	return s.NluServiceParamsJson
}

func (s *ListChatbotInstancesRequest) GetNluServiceType() *string {
	return s.NluServiceType
}

func (s *ListChatbotInstancesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListChatbotInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListChatbotInstancesRequest) GetUnionSource() *string {
	return s.UnionSource
}

func (s *ListChatbotInstancesRequest) SetInstanceId(v string) *ListChatbotInstancesRequest {
	s.InstanceId = &v
	return s
}

func (s *ListChatbotInstancesRequest) SetNluServiceParamsJson(v string) *ListChatbotInstancesRequest {
	s.NluServiceParamsJson = &v
	return s
}

func (s *ListChatbotInstancesRequest) SetNluServiceType(v string) *ListChatbotInstancesRequest {
	s.NluServiceType = &v
	return s
}

func (s *ListChatbotInstancesRequest) SetPageNumber(v int32) *ListChatbotInstancesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListChatbotInstancesRequest) SetPageSize(v int32) *ListChatbotInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *ListChatbotInstancesRequest) SetUnionSource(v string) *ListChatbotInstancesRequest {
	s.UnionSource = &v
	return s
}

func (s *ListChatbotInstancesRequest) Validate() error {
	return dara.Validate(s)
}
