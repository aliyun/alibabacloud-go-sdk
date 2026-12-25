// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetObservabilityConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *GetObservabilityConfigRequest
	GetClientToken() *string
	SetRegionId(v string) *GetObservabilityConfigRequest
	GetRegionId() *string
}

type GetObservabilityConfigRequest struct {
	// example:
	//
	// HAGSHGAS-JHLAH-KH*^K
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetObservabilityConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetObservabilityConfigRequest) GoString() string {
	return s.String()
}

func (s *GetObservabilityConfigRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *GetObservabilityConfigRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetObservabilityConfigRequest) SetClientToken(v string) *GetObservabilityConfigRequest {
	s.ClientToken = &v
	return s
}

func (s *GetObservabilityConfigRequest) SetRegionId(v string) *GetObservabilityConfigRequest {
	s.RegionId = &v
	return s
}

func (s *GetObservabilityConfigRequest) Validate() error {
	return dara.Validate(s)
}
