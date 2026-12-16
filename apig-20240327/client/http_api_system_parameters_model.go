// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHttpApiSystemParameters interface {
	dara.Model
	String() string
	GoString() string
	SetHeaderParameters(v []*HttpApiSystemParameterMapping) *HttpApiSystemParameters
	GetHeaderParameters() []*HttpApiSystemParameterMapping
	SetQueryParameters(v []*HttpApiSystemParameterMapping) *HttpApiSystemParameters
	GetQueryParameters() []*HttpApiSystemParameterMapping
}

type HttpApiSystemParameters struct {
	// The backend request header system parameters. If name is omitted or is an empty string, the default name for the source is used.
	HeaderParameters []*HttpApiSystemParameterMapping `json:"headerParameters,omitempty" xml:"headerParameters,omitempty" type:"Repeated"`
	// The backend request query system parameters. If name is omitted or is an empty string, the default name for the source is used.
	QueryParameters []*HttpApiSystemParameterMapping `json:"queryParameters,omitempty" xml:"queryParameters,omitempty" type:"Repeated"`
}

func (s HttpApiSystemParameters) String() string {
	return dara.Prettify(s)
}

func (s HttpApiSystemParameters) GoString() string {
	return s.String()
}

func (s *HttpApiSystemParameters) GetHeaderParameters() []*HttpApiSystemParameterMapping {
	return s.HeaderParameters
}

func (s *HttpApiSystemParameters) GetQueryParameters() []*HttpApiSystemParameterMapping {
	return s.QueryParameters
}

func (s *HttpApiSystemParameters) SetHeaderParameters(v []*HttpApiSystemParameterMapping) *HttpApiSystemParameters {
	s.HeaderParameters = v
	return s
}

func (s *HttpApiSystemParameters) SetQueryParameters(v []*HttpApiSystemParameterMapping) *HttpApiSystemParameters {
	s.QueryParameters = v
	return s
}

func (s *HttpApiSystemParameters) Validate() error {
	if s.HeaderParameters != nil {
		for _, item := range s.HeaderParameters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.QueryParameters != nil {
		for _, item := range s.QueryParameters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
