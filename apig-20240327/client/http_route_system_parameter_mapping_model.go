// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHttpRouteSystemParameterMapping interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *HttpRouteSystemParameterMapping
	GetName() *string
	SetSource(v string) *HttpRouteSystemParameterMapping
	GetSource() *string
}

type HttpRouteSystemParameterMapping struct {
	// If omitted or empty, APIID, APIName, RouteId, RouteName, ConsumerID, ConsumerName, and ConsumerExtInfo use x-apig-api-id, x-apig-api-name, x-apig-route-id, x-apig-route-name, x-apig-consumer-id, x-apig-consumer-name, and x-apig-consumer-ext-info, respectively. Header and query parameters share the default names. The header cannot be Host, a pseudo-header, X-Mse-Consumer, or X-Mse-Consumer-Id.
	//
	// example:
	//
	// x-apig-route-name
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// APIID and APIName use the published ID and name of the HTTP API to which the matched route belongs. RouteId and RouteName use the resource ID and published logical name of the route. ConsumerID, ConsumerName, and ConsumerExtInfo use the ID, name, and extended information of the successfully authenticated consumer. If the source value is empty, the original request value is retained.
	//
	// example:
	//
	// RouteName
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s HttpRouteSystemParameterMapping) String() string {
	return dara.Prettify(s)
}

func (s HttpRouteSystemParameterMapping) GoString() string {
	return s.String()
}

func (s *HttpRouteSystemParameterMapping) GetName() *string {
	return s.Name
}

func (s *HttpRouteSystemParameterMapping) GetSource() *string {
	return s.Source
}

func (s *HttpRouteSystemParameterMapping) SetName(v string) *HttpRouteSystemParameterMapping {
	s.Name = &v
	return s
}

func (s *HttpRouteSystemParameterMapping) SetSource(v string) *HttpRouteSystemParameterMapping {
	s.Source = &v
	return s
}

func (s *HttpRouteSystemParameterMapping) Validate() error {
	return dara.Validate(s)
}
