// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewAiModelSourceModelEndpointsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *PreviewAiModelSourceModelEndpointsRequest
	GetAddress() *string
	SetGatewayId(v string) *PreviewAiModelSourceModelEndpointsRequest
	GetGatewayId() *string
	SetModelCardIds(v []*string) *PreviewAiModelSourceModelEndpointsRequest
	GetModelCardIds() []*string
	SetModelNames(v []*string) *PreviewAiModelSourceModelEndpointsRequest
	GetModelNames() []*string
	SetModelSourceId(v string) *PreviewAiModelSourceModelEndpointsRequest
	GetModelSourceId() *string
	SetProvider(v string) *PreviewAiModelSourceModelEndpointsRequest
	GetProvider() *string
	SetServiceId(v string) *PreviewAiModelSourceModelEndpointsRequest
	GetServiceId() *string
}

type PreviewAiModelSourceModelEndpointsRequest struct {
	// The service address in the draft, excluding credentials.
	//
	// example:
	//
	// https://ark.cn-beijing.volces.com/api/v3
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// The ID of the gateway used by the wizard.
	//
	// example:
	//
	// gw-d00000000000000000000
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The model card IDs for proactive synchronization. Specify either this parameter or model names.
	ModelCardIds []*string `json:"modelCardIds,omitempty" xml:"modelCardIds,omitempty" type:"Repeated"`
	// The model names used when creating or appending models. Specify either this parameter or model card IDs.
	ModelNames []*string `json:"modelNames,omitempty" xml:"modelNames,omitempty" type:"Repeated"`
	// The ID of the bound model source.
	//
	// example:
	//
	// ms-d00000000000000000000
	ModelSourceId *string `json:"modelSourceId,omitempty" xml:"modelSourceId,omitempty"`
	// The provider in the draft.
	//
	// example:
	//
	// doubao
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty"`
	// The ID of the existing service.
	//
	// example:
	//
	// svc-d00000000000000000000
	ServiceId *string `json:"serviceId,omitempty" xml:"serviceId,omitempty"`
}

func (s PreviewAiModelSourceModelEndpointsRequest) String() string {
	return dara.Prettify(s)
}

func (s PreviewAiModelSourceModelEndpointsRequest) GoString() string {
	return s.String()
}

func (s *PreviewAiModelSourceModelEndpointsRequest) GetAddress() *string {
	return s.Address
}

func (s *PreviewAiModelSourceModelEndpointsRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *PreviewAiModelSourceModelEndpointsRequest) GetModelCardIds() []*string {
	return s.ModelCardIds
}

func (s *PreviewAiModelSourceModelEndpointsRequest) GetModelNames() []*string {
	return s.ModelNames
}

func (s *PreviewAiModelSourceModelEndpointsRequest) GetModelSourceId() *string {
	return s.ModelSourceId
}

func (s *PreviewAiModelSourceModelEndpointsRequest) GetProvider() *string {
	return s.Provider
}

func (s *PreviewAiModelSourceModelEndpointsRequest) GetServiceId() *string {
	return s.ServiceId
}

func (s *PreviewAiModelSourceModelEndpointsRequest) SetAddress(v string) *PreviewAiModelSourceModelEndpointsRequest {
	s.Address = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsRequest) SetGatewayId(v string) *PreviewAiModelSourceModelEndpointsRequest {
	s.GatewayId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsRequest) SetModelCardIds(v []*string) *PreviewAiModelSourceModelEndpointsRequest {
	s.ModelCardIds = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsRequest) SetModelNames(v []*string) *PreviewAiModelSourceModelEndpointsRequest {
	s.ModelNames = v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsRequest) SetModelSourceId(v string) *PreviewAiModelSourceModelEndpointsRequest {
	s.ModelSourceId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsRequest) SetProvider(v string) *PreviewAiModelSourceModelEndpointsRequest {
	s.Provider = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsRequest) SetServiceId(v string) *PreviewAiModelSourceModelEndpointsRequest {
	s.ServiceId = &v
	return s
}

func (s *PreviewAiModelSourceModelEndpointsRequest) Validate() error {
	return dara.Validate(s)
}
