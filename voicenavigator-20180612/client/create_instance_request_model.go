// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConcurrency(v int64) *CreateInstanceRequest
	GetConcurrency() *int64
	SetDescription(v string) *CreateInstanceRequest
	GetDescription() *string
	SetName(v string) *CreateInstanceRequest
	GetName() *string
	SetNluServiceParamsJson(v string) *CreateInstanceRequest
	GetNluServiceParamsJson() *string
	SetUnionInstanceId(v string) *CreateInstanceRequest
	GetUnionInstanceId() *string
	SetUnionSource(v string) *CreateInstanceRequest
	GetUnionSource() *string
}

type CreateInstanceRequest struct {
	// The maximum number of concurrent sessions. The value must be a non-negative integer and cannot exceed the current available concurrency quota.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Concurrency *int64 `json:"Concurrency,omitempty" xml:"Concurrency,omitempty"`
	// The description of the scenario. The description can be up to 100 characters in length.
	//
	// example:
	//
	// This is a test scenario
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the scenario.
	//
	// This parameter is required.
	//
	// example:
	//
	// Test scenario
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The parameter settings of the natural language understanding (NLU) service, represented as a JSON character string. The parameters correspond to the type of NLU service used.
	//
	// example:
	//
	// {"agentKey":"20791f5f886b4826b3d9b676a029c33d","agentId":"1340201","isCCCAgent":false,"agentName":"Cloud Chatbot Business Workspace 1","agentLlm":true}
	NluServiceParamsJson *string `json:"NluServiceParamsJson,omitempty" xml:"NluServiceParamsJson,omitempty"`
	// The instance ID of the integration source. When `UnionSource` is set to `CCC`, specify the ID of the Cloud Call Center instance to be associated.
	//
	// example:
	//
	// demo-lctms
	UnionInstanceId *string `json:"UnionInstanceId,omitempty" xml:"UnionInstanceId,omitempty"`
	// The integration source of the intelligent navigation. When you integrate with Cloud Call Center, set the value to `CCC` and specify the associated Cloud Call Center instance by using `UnionInstanceId`.
	//
	// example:
	//
	// CCC
	UnionSource *string `json:"UnionSource,omitempty" xml:"UnionSource,omitempty"`
}

func (s CreateInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreateInstanceRequest) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *CreateInstanceRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateInstanceRequest) GetName() *string {
	return s.Name
}

func (s *CreateInstanceRequest) GetNluServiceParamsJson() *string {
	return s.NluServiceParamsJson
}

func (s *CreateInstanceRequest) GetUnionInstanceId() *string {
	return s.UnionInstanceId
}

func (s *CreateInstanceRequest) GetUnionSource() *string {
	return s.UnionSource
}

func (s *CreateInstanceRequest) SetConcurrency(v int64) *CreateInstanceRequest {
	s.Concurrency = &v
	return s
}

func (s *CreateInstanceRequest) SetDescription(v string) *CreateInstanceRequest {
	s.Description = &v
	return s
}

func (s *CreateInstanceRequest) SetName(v string) *CreateInstanceRequest {
	s.Name = &v
	return s
}

func (s *CreateInstanceRequest) SetNluServiceParamsJson(v string) *CreateInstanceRequest {
	s.NluServiceParamsJson = &v
	return s
}

func (s *CreateInstanceRequest) SetUnionInstanceId(v string) *CreateInstanceRequest {
	s.UnionInstanceId = &v
	return s
}

func (s *CreateInstanceRequest) SetUnionSource(v string) *CreateInstanceRequest {
	s.UnionSource = &v
	return s
}

func (s *CreateInstanceRequest) Validate() error {
	return dara.Validate(s)
}
