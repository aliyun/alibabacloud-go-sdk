// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHttpRouteSystemParameters interface {
	dara.Model
	String() string
	GoString() string
	SetHeaderParameters(v []*HttpRouteSystemParameterMapping) *HttpRouteSystemParameters
	GetHeaderParameters() []*HttpRouteSystemParameterMapping
	SetQueryParameters(v []*HttpRouteSystemParameterMapping) *HttpRouteSystemParameters
	GetQueryParameters() []*HttpRouteSystemParameterMapping
}

type HttpRouteSystemParameters struct {
	// The mappings written to the headers of backend requests.
	HeaderParameters []*HttpRouteSystemParameterMapping `json:"headerParameters,omitempty" xml:"headerParameters,omitempty" type:"Repeated"`
	// The mappings written to the query parameters of backend requests.
	QueryParameters []*HttpRouteSystemParameterMapping `json:"queryParameters,omitempty" xml:"queryParameters,omitempty" type:"Repeated"`
}

func (s HttpRouteSystemParameters) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteSystemParameters) GoString() string {
	return s.String()
}

func (s *HttpRouteSystemParameters) GetHeaderParameters() []*HttpRouteSystemParameterMapping {
	return s.HeaderParameters
}

func (s *HttpRouteSystemParameters) GetQueryParameters() []*HttpRouteSystemParameterMapping {
	return s.QueryParameters
}

func (s *HttpRouteSystemParameters) SetHeaderParameters(v []*HttpRouteSystemParameterMapping) *HttpRouteSystemParameters {
	s.HeaderParameters = v
	return s
}

func (s *HttpRouteSystemParameters) SetQueryParameters(v []*HttpRouteSystemParameterMapping) *HttpRouteSystemParameters {
	s.QueryParameters = v
	return s
}

func (s *HttpRouteSystemParameters) Validate() error {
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
