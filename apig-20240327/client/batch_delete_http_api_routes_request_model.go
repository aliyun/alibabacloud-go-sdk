// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteHttpApiRoutesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeleteAll(v bool) *BatchDeleteHttpApiRoutesRequest
	GetDeleteAll() *bool
	SetRouteIds(v []*string) *BatchDeleteHttpApiRoutesRequest
	GetRouteIds() []*string
}

type BatchDeleteHttpApiRoutesRequest struct {
	// Specifies whether to delete all routes under the HTTP API. Default value: false. If this parameter is set to false, routes are selected based on routeIds. If this parameter is set to true, all routes are processed even if routeIds is specified.
	//
	// example:
	//
	// false
	DeleteAll *bool `json:"deleteAll,omitempty" xml:"deleteAll,omitempty"`
	// The list of IDs of the routes to be deleted. You can query the IDs by calling ListHttpApiRoutes. If deleteAll is set to false or not specified, you must specify at least one route ID that belongs to the HTTP API. Duplicate IDs are processed only once.
	//
	// example:
	//
	// ["hr-cr82undlhtgr01****","hr-cr82undlhtgr02****"]
	RouteIds []*string `json:"routeIds,omitempty" xml:"routeIds,omitempty" type:"Repeated"`
}

func (s BatchDeleteHttpApiRoutesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteHttpApiRoutesRequest) GoString() string {
	return s.String()
}

func (s *BatchDeleteHttpApiRoutesRequest) GetDeleteAll() *bool {
	return s.DeleteAll
}

func (s *BatchDeleteHttpApiRoutesRequest) GetRouteIds() []*string {
	return s.RouteIds
}

func (s *BatchDeleteHttpApiRoutesRequest) SetDeleteAll(v bool) *BatchDeleteHttpApiRoutesRequest {
	s.DeleteAll = &v
	return s
}

func (s *BatchDeleteHttpApiRoutesRequest) SetRouteIds(v []*string) *BatchDeleteHttpApiRoutesRequest {
	s.RouteIds = v
	return s
}

func (s *BatchDeleteHttpApiRoutesRequest) Validate() error {
	return dara.Validate(s)
}
