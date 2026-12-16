// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHttpApiSystemParameterMapping interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *HttpApiSystemParameterMapping
	GetName() *string
	SetSource(v string) *HttpApiSystemParameterMapping
	GetSource() *string
}

type HttpApiSystemParameterMapping struct {
	// Optional. If this parameter is omitted or is an empty string, the default name based on the source is used. The default names for Header and Query are the same. The header name must be valid and cannot be Host, a pseudo-header, X-Mse-Consumer, or X-Mse-Consumer-Id.
	//
	// example:
	//
	// x-apig-api-id
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Required when configuring each mapping. The request is rejected if this parameter is omitted or empty. APIID and APIName represent the identifier and name of the current API. OperationId and OperationName represent the identifier and name of the current operation. ConsumerID, ConsumerName, and ConsumerExtInfo represent the identifier, name, and extended information of the currently authenticated consumer.
	//
	// example:
	//
	// APIID
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s HttpApiSystemParameterMapping) String() string {
	return dara.Prettify(s)
}

func (s HttpApiSystemParameterMapping) GoString() string {
	return s.String()
}

func (s *HttpApiSystemParameterMapping) GetName() *string {
	return s.Name
}

func (s *HttpApiSystemParameterMapping) GetSource() *string {
	return s.Source
}

func (s *HttpApiSystemParameterMapping) SetName(v string) *HttpApiSystemParameterMapping {
	s.Name = &v
	return s
}

func (s *HttpApiSystemParameterMapping) SetSource(v string) *HttpApiSystemParameterMapping {
	s.Source = &v
	return s
}

func (s *HttpApiSystemParameterMapping) Validate() error {
	return dara.Validate(s)
}
