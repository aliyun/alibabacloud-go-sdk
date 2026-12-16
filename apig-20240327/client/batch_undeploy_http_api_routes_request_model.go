// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUndeployHttpApiRoutesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsync(v bool) *BatchUndeployHttpApiRoutesRequest
	GetAsync() *bool
	SetRouteIds(v []*string) *BatchUndeployHttpApiRoutesRequest
	GetRouteIds() []*string
	SetUndeployAll(v bool) *BatchUndeployHttpApiRoutesRequest
	GetUndeployAll() *bool
}

type BatchUndeployHttpApiRoutesRequest struct {
	// Specifies whether to undeploy the routes asynchronously. Default value: true. If this parameter is set to true, the acceptance result of the current request is returned. If this parameter is set to false, the system waits until the batch processing is complete.
	//
	// example:
	//
	// true
	Async *bool `json:"async,omitempty" xml:"async,omitempty"`
	// The list of route IDs to be undeployed. You can query the IDs by calling ListHttpApiRoutes. If undeployAll is false or not specified, you must specify at least one route ID that belongs to the HTTP API. Duplicate IDs are processed only once.
	//
	// example:
	//
	// ["hr-cr82undlhtgr01****","hr-cr82undlhtgr02****"]
	RouteIds []*string `json:"routeIds,omitempty" xml:"routeIds,omitempty" type:"Repeated"`
	// Specifies whether to undeploy all routes under the HTTP API. Default value: false. If this parameter is set to false, routes are selected based on routeIds. If this parameter is set to true, all routes are processed even if routeIds is specified.
	//
	// example:
	//
	// false
	UndeployAll *bool `json:"undeployAll,omitempty" xml:"undeployAll,omitempty"`
}

func (s BatchUndeployHttpApiRoutesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchUndeployHttpApiRoutesRequest) GoString() string {
	return s.String()
}

func (s *BatchUndeployHttpApiRoutesRequest) GetAsync() *bool {
	return s.Async
}

func (s *BatchUndeployHttpApiRoutesRequest) GetRouteIds() []*string {
	return s.RouteIds
}

func (s *BatchUndeployHttpApiRoutesRequest) GetUndeployAll() *bool {
	return s.UndeployAll
}

func (s *BatchUndeployHttpApiRoutesRequest) SetAsync(v bool) *BatchUndeployHttpApiRoutesRequest {
	s.Async = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesRequest) SetRouteIds(v []*string) *BatchUndeployHttpApiRoutesRequest {
	s.RouteIds = v
	return s
}

func (s *BatchUndeployHttpApiRoutesRequest) SetUndeployAll(v bool) *BatchUndeployHttpApiRoutesRequest {
	s.UndeployAll = &v
	return s
}

func (s *BatchUndeployHttpApiRoutesRequest) Validate() error {
	return dara.Validate(s)
}
